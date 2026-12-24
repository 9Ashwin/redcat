// Package host is the framework-free core: it owns the loopback HTTP API,
// command parsing, static SPA serving and the token gate. It must not import
// MyGo; internal/shell is the only package that talks to the desktop toolkit.
package host

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
	gh "github.com/9Ashwin/redcat/internal/modules/github"
	"github.com/9Ashwin/redcat/internal/modules/modelcatalog"
	"github.com/9Ashwin/redcat/internal/modules/translate"
	"github.com/9Ashwin/redcat/internal/plugins"
	"github.com/9Ashwin/redcat/internal/plugins/digest"
	ghplugin "github.com/9Ashwin/redcat/internal/plugins/github"
	"github.com/9Ashwin/redcat/internal/updater"
)

const Version = "0.2.7"

type Discoverer interface {
	Discover(context.Context, gh.DiscoverRequest) (gh.DiscoverResponse, error)
}

type Personal interface {
	Profile(context.Context, bool) gh.Profile
	Notifications(context.Context, int, bool) gh.NotificationsResponse
	MarkRead(context.Context, string) error
	MarkAllRead(context.Context) error
	Pulls(context.Context, string, bool) gh.PullsResponse
	Issues(context.Context, string, bool) gh.IssuesResponse
	Repos(context.Context, bool) gh.ReposResponse
}

type starredFetcher interface {
	Starred(context.Context, int, int, bool) gh.StarredResponse
}

type MediaFetcher interface {
	FetchMedia(context.Context, string) (gh.MediaResult, error)
}

// Starrer is implemented by the real GitHub service; lightweight test doubles
// may omit it and receive 501 from the star endpoint.
type Starrer interface {
	SetStar(context.Context, string, bool) error
}

type Authenticator interface {
	AuthOptions() gh.AuthOptions
	StartDeviceFlow(context.Context, bool) (gh.DeviceCode, error)
	PollDeviceFlow(context.Context, string) (gh.DevicePoll, error)
	Logout(context.Context) error
}

// oauthClientIDSetter is implemented by the real GitHub service; it is
// optional so lightweight test authenticators keep compiling.
type oauthClientIDSetter interface {
	SetOAuthClientID(string)
}

type ghCLIToggle interface {
	SetUseGhCLI(bool)
}

type aiToggle interface {
	SetAIEnabled(bool)
}

// browserOAuth is implemented by the real GitHub service; lightweight test
// authenticators may omit it and receive 501 from browser-flow endpoints.
type browserOAuth interface {
	SetOAuthClientSecret(string) error
	StartBrowserFlow(context.Context, bool, string) (gh.BrowserFlowStart, error)
	CompleteBrowserFlow(context.Context, string, string, string) (gh.BrowserFlowPoll, error)
	PollBrowserFlow(string) (gh.BrowserFlowPoll, error)
}

type Analyst interface {
	Readme(context.Context, string, bool) (gh.ReadmeResponse, error)
	Analyze(context.Context, string, string, bool) (gh.TrendingAnalysis, error)
}

type Options struct {
	Github     Discoverer
	Personal   Personal
	Media      MediaFetcher
	Auth       Authenticator
	Analyst    Analyst
	AI         *ai.Manager
	Digest     *digest.Service
	Catalog    *modelcatalog.Service
	Updates    *updater.Service
	Translator *translate.Service
	State      *StateStore
	Static     fs.FS
	Token      string
	// CallbackBase is the loopback origin (http://127.0.0.1:<port>) used as
	// redirect_uri for the browser authorization-code flow.
	CallbackBase string
}

type Server struct {
	github       Discoverer
	personal     Personal
	media        MediaFetcher
	auth         Authenticator
	starrer      Starrer
	analyst      Analyst
	ai           *ai.Manager
	digest       *digest.Service
	catalog      *modelcatalog.Service
	updates      *updater.Service
	translator   *translate.Service
	state        *StateStore
	static       fs.FS
	token        string
	callbackBase string
	h            http.Handler
}

func New(opts Options) *Server {
	media := opts.Media
	if media == nil {
		media = gh.NewMediaProxy()
	}
	state := opts.State
	if state == nil {
		state = NewStateStore("")
	}
	aiManager := opts.AI
	if aiManager == nil {
		aiManager = ai.NewManager("")
	}
	analyst := opts.Analyst
	if analyst == nil {
		if candidate, ok := opts.Github.(Analyst); ok {
			analyst = candidate
		}
	}
	var starrer Starrer
	if candidate, ok := opts.Github.(Starrer); ok {
		starrer = candidate
	} else if candidate, ok := opts.Personal.(Starrer); ok {
		starrer = candidate
	}
	updates := opts.Updates
	if updates == nil {
		updates = updater.NewService(Version)
	}
	translator := opts.Translator
	if translator == nil {
		translator = translate.NewService(translate.Config{AI: aiManager})
	}
	s := &Server{
		github: opts.Github, personal: opts.Personal, media: media, auth: opts.Auth,
		starrer: starrer,
		analyst: analyst, ai: aiManager, digest: opts.Digest, catalog: opts.Catalog, updates: updates,
		translator: translator, state: state, static: opts.Static, token: opts.Token, callbackBase: strings.TrimRight(opts.CallbackBase, "/"),
	}
	if loaded, err := state.Load(); err == nil {
		s.applyOAuthClientID(loaded.GitHubClientID)
		s.applyGhCLI(!loaded.GitHubDisableGhCli)
		s.applyGitHubAI(!loaded.GitHubDisableAI)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("POST /api/system/open", s.handleOpenExternal)
	mux.HandleFunc("GET /api/state", s.handleGetState)
	mux.HandleFunc("PUT /api/state", s.handlePutState)
	mux.HandleFunc("GET /api/ai/providers", s.handleAIProviders)
	mux.HandleFunc("PUT /api/ai/providers", s.handleAIProvidersUpdate)
	mux.HandleFunc("GET /api/ai/catalog", s.handleAICatalog)
	mux.HandleFunc("POST /api/translate", s.handleTranslate)
	mux.HandleFunc("GET /api/plugins", s.handlePlugins)
	mux.HandleFunc("GET /api/updates/status", s.handleUpdateStatus)
	mux.HandleFunc("POST /api/updates/check", s.handleUpdateCheck)
	mux.HandleFunc("POST /api/updates/apply", s.handleUpdateApply)
	mux.HandleFunc("/", s.handleStatic)
	s.installPlugins(mux)

	s.h = s.withCommon(mux)
	return s
}

// hostPlugin is a built-in plugin registration. Adding a manifest plus its
// route registrar is all it takes to mount another first-party feature.
type hostPlugin struct {
	manifest plugins.Manifest
	routes   func(*http.ServeMux)
}

func (s *Server) hostPlugins() []hostPlugin {
	return []hostPlugin{
		{manifest: ghplugin.Manifest, routes: s.registerGitHubPluginRoutes},
		{manifest: digest.Manifest, routes: s.registerDigestPluginRoutes},
	}
}

func (s *Server) installPlugins(mux *http.ServeMux) {
	for _, plugin := range s.hostPlugins() {
		plugin.routes(mux)
	}
}

func (s *Server) pluginManifests() []plugins.Manifest {
	registered := s.hostPlugins()
	manifests := make([]plugins.Manifest, 0, len(registered))
	for _, plugin := range registered {
		manifests = append(manifests, plugin.manifest)
	}
	return manifests
}

// registerGitHubPluginRoutes mounts the first-party GitHub source plugin.
func (s *Server) registerGitHubPluginRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/github/discover", s.handleDiscover)
	mux.HandleFunc("GET /api/github/discover/stream", s.handleDiscoverStream)
	mux.HandleFunc("GET /api/github/media", s.handleMedia)
	mux.HandleFunc("GET /api/github/profile", s.handleProfile)
	mux.HandleFunc("GET /api/github/notifications", s.handleNotifications)
	mux.HandleFunc("POST /api/github/notifications/read", s.handleNotificationRead)
	mux.HandleFunc("POST /api/github/notifications/read-all", s.handleNotificationsReadAll)
	mux.HandleFunc("GET /api/github/pulls", s.handlePulls)
	mux.HandleFunc("GET /api/github/issues", s.handleIssues)
	mux.HandleFunc("GET /api/github/repos", s.handleRepos)
	mux.HandleFunc("GET /api/github/starred", s.handleStarred)
	mux.HandleFunc("GET /api/github/auth/options", s.handleAuthOptions)
	mux.HandleFunc("PUT /api/github/auth/client-secret", s.handleAuthClientSecret)
	mux.HandleFunc("POST /api/github/auth/browser/start", s.handleAuthBrowserStart)
	mux.HandleFunc("GET /api/github/auth/browser/status", s.handleAuthBrowserStatus)
	mux.HandleFunc("POST /api/github/auth/device", s.handleAuthDevice)
	mux.HandleFunc("POST /api/github/auth/device/poll", s.handleAuthDevicePoll)
	mux.HandleFunc("POST /api/github/auth/logout", s.handleAuthLogout)
	mux.HandleFunc("GET /api/github/readme", s.handleReadme)
	mux.HandleFunc("GET /api/github/analysis", s.handleAnalysis)
	mux.HandleFunc("GET /api/github/analysis/stream", s.handleAnalysisStream)
	mux.HandleFunc("POST /api/github/star", s.handleStar)
}

// registerDigestPluginRoutes mounts the built-in AI daily digest feature plugin.
func (s *Server) registerDigestPluginRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/plugins/digest", s.handleDigestGet)
	mux.HandleFunc("POST /api/plugins/digest/run", s.handleDigestRun)
	mux.HandleFunc("GET /api/plugins/digest/archive", s.handleDigestArchive)
	mux.HandleFunc("GET /api/plugins/digest/weekly", s.handleDigestWeekly)
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// GitHub redirects the system browser to the loopback root with ?code
		// &state (or ?error&state). Handle those top-level navigations before
		// the SPA catch-all without applying the per-launch API token gate.
		if r.Method == http.MethodGet && r.URL.Path == "/" && isBrowserOAuthCallback(r.URL.Query()) {
			if !loopbackHost(r.Host) {
				http.Error(w, "loopback only", http.StatusForbidden)
				return
			}
			s.handleBrowserOAuthCallback(w, r)
			return
		}
		s.h.ServeHTTP(w, r)
	})
}

func isBrowserOAuthCallback(query url.Values) bool {
	return strings.TrimSpace(query.Get("state")) != "" &&
		(strings.TrimSpace(query.Get("code")) != "" || strings.TrimSpace(query.Get("error")) != "")
}

func (s *Server) withCommon(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")

		if !loopbackHost(r.Host) {
			writeError(w, http.StatusForbidden, "invalid_host", "只接受本机地址访问")
			return
		}

		if s.token != "" && strings.HasPrefix(r.URL.Path, "/api/") {
			got := r.Header.Get("Authorization")
			want := "Bearer " + s.token
			authorized := subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
			// <img> requests cannot send headers; GET API calls may carry the
			// same per-launch token as a query parameter instead.
			if !authorized && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
				queryToken := r.URL.Query().Get("token")
				authorized = subtle.ConstantTimeCompare([]byte(queryToken), []byte(s.token)) == 1
			}
			if !authorized {
				writeError(w, http.StatusUnauthorized, "unauthorized", "缺少或无效的 API token")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// loopbackHost blocks DNS-rebinding-style Host headers even in local dev.
func loopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"service": "redcat",
		"version": Version,
	})
}

const maxStateBody = 512 << 10

func (s *Server) handleGetState(w http.ResponseWriter, _ *http.Request) {
	state, err := s.state.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "state_read_failed", "读取本地状态失败")
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) handlePutState(w http.ResponseWriter, r *http.Request) {
	var state State
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxStateBody))
	if err := decoder.Decode(&state); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_state", "状态不是有效的 JSON")
		return
	}
	if err := validateState(state); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_state", err.Error())
		return
	}
	state.Version = StateVersion
	if err := s.state.Save(state); err != nil {
		writeError(w, http.StatusInternalServerError, "state_write_failed", "保存本地状态失败")
		return
	}
	s.applyOAuthClientID(state.GitHubClientID)
	s.applyGhCLI(!state.GitHubDisableGhCli)
	s.applyGitHubAI(!state.GitHubDisableAI)
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) applyOAuthClientID(clientID string) {
	if setter, ok := s.auth.(oauthClientIDSetter); ok {
		setter.SetOAuthClientID(clientID)
	}
}

func (s *Server) applyGhCLI(enabled bool) {
	if setter, ok := s.auth.(ghCLIToggle); ok {
		setter.SetUseGhCLI(enabled)
	}
}

func (s *Server) applyGitHubAI(enabled bool) {
	if toggle, ok := s.github.(aiToggle); ok {
		toggle.SetAIEnabled(enabled)
		return
	}
	if toggle, ok := s.personal.(aiToggle); ok {
		toggle.SetAIEnabled(enabled)
	}
}

func (s *Server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	if s.github == nil {
		writeError(w, http.StatusServiceUnavailable, "github_unavailable", "GitHub 数据源未初始化")
		return
	}

	q := r.URL.Query()
	mode := q.Get("mode")
	if mode == "" {
		mode = gh.ModeHome
	}
	if !gh.ValidMode(mode) {
		writeError(w, http.StatusBadRequest, "invalid_mode", "mode 只能是 home、latest 或 following")
		return
	}
	window := q.Get("window")
	if window == "" {
		window = "24h"
	}
	if !gh.ValidWindow(window) {
		writeError(w, http.StatusBadRequest, "invalid_window", "window 只能是 24h、3d 或 7d")
		return
	}
	channel := q.Get("channel")
	if mode == gh.ModeHome {
		if channel == "" {
			channel = "推荐"
		}
		if !gh.ValidChannel(channel) {
			writeError(w, http.StatusBadRequest, "invalid_channel", "未知的 channel")
			return
		}
	}
	page, ok := positiveInt(q.Get("page"), 1, 1, 100)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_page", "page 必须是正整数")
		return
	}
	limit, ok := positiveInt(q.Get("limit"), gh.DefaultLimit, 1, gh.MaxLimit)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_limit", "limit 超出允许范围")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	resp, err := s.github.Discover(ctx, gh.DiscoverRequest{
		Window:   window,
		Channel:  channel,
		Language: q.Get("language"),
		Search:   q.Get("q"),
		Mode:     mode,
		Page:     page,
		Limit:    limit,
		Refresh:  q.Get("refresh") == "1",
	})
	if err != nil {
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleMedia(w http.ResponseWriter, r *http.Request) {
	rawURL := strings.TrimSpace(r.URL.Query().Get("url"))
	if rawURL == "" {
		writeError(w, http.StatusBadRequest, "missing_url", "缺少 url 参数")
		return
	}
	if !gh.AllowedMediaURL(rawURL) {
		writeError(w, http.StatusForbidden, "media_host_not_allowed", "只允许 GitHub 的图片或附件地址")
		return
	}
	if s.media == nil {
		writeError(w, http.StatusServiceUnavailable, "media_unavailable", "媒体代理未初始化")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	result, err := s.media.FetchMedia(ctx, rawURL)
	if err != nil {
		writeError(w, http.StatusBadGateway, "media_upstream", "图片读取失败或来源不受支持")
		return
	}
	w.Header().Set("Content-Type", result.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=86400, immutable")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(result.Data)
}

func (s *Server) personalReady(w http.ResponseWriter) bool {
	if s.personal == nil {
		writeError(w, http.StatusServiceUnavailable, "github_unavailable", "GitHub 账户服务未初始化")
		return false
	}
	return true
}

func refreshRequested(r *http.Request) bool {
	return r.URL.Query().Get("refresh") == "1"
}

func (s *Server) handleStar(w http.ResponseWriter, r *http.Request) {
	if s.starrer == nil {
		writeError(w, http.StatusNotImplemented, "github_auth_unavailable", "GitHub Star 服务不可用")
		return
	}
	var body struct {
		Repo    string `json:"repo"`
		Starred bool   `json:"starred"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "请求体不是有效的 JSON")
		return
	}
	repo := strings.TrimSpace(body.Repo)
	if repo == "" {
		writeError(w, http.StatusBadRequest, "missing_repo", "缺少仓库名")
		return
	}
	if !gh.ValidRepo(repo) {
		writeError(w, http.StatusBadRequest, "invalid_request", "仓库名格式应为 owner/name")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := s.starrer.SetStar(ctx, repo, body.Starred); err != nil {
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"repo": repo, "starred": body.Starred})
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	if !s.personalReady(w) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, s.personal.Profile(ctx, refreshRequested(r)))
}

func (s *Server) handleNotifications(w http.ResponseWriter, r *http.Request) {
	if !s.personalReady(w) {
		return
	}
	limit, ok := positiveInt(r.URL.Query().Get("limit"), gh.NotificationLimitDefault, 1, gh.NotificationLimitMax)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_limit", "limit 必须在 1 到 100 之间")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, s.personal.Notifications(ctx, limit, refreshRequested(r)))
}

func (s *Server) handleNotificationRead(w http.ResponseWriter, r *http.Request) {
	if !s.personalReady(w) {
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || strings.TrimSpace(body.ID) == "" {
		writeError(w, http.StatusBadRequest, "invalid_id", "缺少通知 id")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := s.personal.MarkRead(ctx, body.ID); err != nil {
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleNotificationsReadAll(w http.ResponseWriter, r *http.Request) {
	if !s.personalReady(w) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := s.personal.MarkAllRead(ctx); err != nil {
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePulls(w http.ResponseWriter, r *http.Request) {
	if !s.personalReady(w) {
		return
	}
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "review"
	}
	switch filter {
	case "review", "authored", "assigned":
	default:
		writeError(w, http.StatusBadRequest, "invalid_filter", "filter 只能是 review、authored 或 assigned")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, s.personal.Pulls(ctx, filter, refreshRequested(r)))
}

func (s *Server) handleIssues(w http.ResponseWriter, r *http.Request) {
	if !s.personalReady(w) {
		return
	}
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "assigned"
	}
	if filter != "assigned" {
		writeError(w, http.StatusBadRequest, "invalid_filter", "filter 只能是 assigned")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, s.personal.Issues(ctx, filter, refreshRequested(r)))
}

func (s *Server) handleRepos(w http.ResponseWriter, r *http.Request) {
	if !s.personalReady(w) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, s.personal.Repos(ctx, refreshRequested(r)))
}

func (s *Server) handleStarred(w http.ResponseWriter, r *http.Request) {
	if !s.personalReady(w) {
		return
	}
	fetcher, ok := s.personal.(starredFetcher)
	if !ok {
		writeError(w, http.StatusNotImplemented, "github_starred_unavailable", "已标星仓库列表暂不可用")
		return
	}
	q := r.URL.Query()
	page, ok := positiveInt(q.Get("page"), 1, 1, 100)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_page", "page 必须是正整数")
		return
	}
	limit, ok := positiveInt(q.Get("limit"), gh.DefaultLimit, 1, gh.MaxLimit)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_limit", "limit 超出允许范围")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, fetcher.Starred(ctx, page, limit, refreshRequested(r)))
}

func (s *Server) authReady(w http.ResponseWriter) bool {
	if s.auth == nil {
		writeError(w, http.StatusServiceUnavailable, "github_auth_unavailable", "GitHub 登录服务未初始化")
		return false
	}
	return true
}

func (s *Server) handleAuthOptions(w http.ResponseWriter, r *http.Request) {
	if !s.authReady(w) {
		return
	}
	writeJSON(w, http.StatusOK, s.auth.AuthOptions())
}

func (s *Server) browserAuthReady(w http.ResponseWriter) (browserOAuth, bool) {
	if !s.authReady(w) {
		return nil, false
	}
	browser, ok := s.auth.(browserOAuth)
	if !ok {
		writeError(w, http.StatusNotImplemented, "browser_auth_unavailable", "当前 GitHub 登录服务不支持浏览器授权。")
		return nil, false
	}
	return browser, true
}

func validClientSecret(secret string) bool {
	if len(secret) > 256 {
		return false
	}
	for i := 0; i < len(secret); i++ {
		if secret[i] <= 0x20 || secret[i] >= 0x7f {
			return false
		}
	}
	return true
}

func (s *Server) handleAuthClientSecret(w http.ResponseWriter, r *http.Request) {
	browser, ok := s.browserAuthReady(w)
	if !ok {
		return
	}
	var body struct {
		ClientSecret string `json:"clientSecret"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "请求体不是有效的 JSON")
		return
	}
	secret := strings.TrimSpace(body.ClientSecret)
	if !validClientSecret(secret) {
		writeError(w, http.StatusBadRequest, "invalid_client_secret", "OAuth Client Secret 格式不正确。")
		return
	}
	if err := browser.SetOAuthClientSecret(secret); err != nil {
		writeError(w, http.StatusInternalServerError, "github_secret_save_failed", "保存 GitHub Client Secret 失败，请检查系统钥匙串。")
		return
	}
	writeJSON(w, http.StatusOK, s.auth.AuthOptions())
}

func (s *Server) oauthCallbackBase(r *http.Request) string {
	if s.callbackBase != "" {
		return s.callbackBase
	}
	if loopbackHost(r.Host) {
		return "http://" + r.Host
	}
	return ""
}

func (s *Server) handleAuthBrowserStart(w http.ResponseWriter, r *http.Request) {
	browser, ok := s.browserAuthReady(w)
	if !ok {
		return
	}
	var body struct {
		IncludePrivate bool `json:"includePrivate"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "请求体不是有效的 JSON")
		return
	}
	base := s.oauthCallbackBase(r)
	if base == "" {
		writeError(w, http.StatusInternalServerError, "browser_auth_unavailable", "无法确定 GitHub 授权回调地址。")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	flow, err := browser.StartBrowserFlow(ctx, body.IncludePrivate, base)
	if err != nil {
		if errors.Is(err, gh.ErrBrowserFlowUnavailable) {
			writeError(w, http.StatusConflict, "browser_flow_unconfigured", "请先在设置填写 OAuth Client ID 与 Client Secret。")
			return
		}
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, flow)
}

func (s *Server) handleAuthBrowserStatus(w http.ResponseWriter, r *http.Request) {
	browser, ok := s.browserAuthReady(w)
	if !ok {
		return
	}
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	if state == "" {
		writeError(w, http.StatusBadRequest, "invalid_state", "缺少授权 state")
		return
	}
	result, err := browser.PollBrowserFlow(state)
	if err != nil {
		if errors.Is(err, gh.ErrBrowserFlowState) {
			writeError(w, http.StatusNotFound, "browser_flow_expired", "授权会话不存在或已过期，请重新开始。")
			return
		}
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleBrowserOAuthCallback(w http.ResponseWriter, r *http.Request) {
	browser, ok := s.auth.(browserOAuth)
	if !ok {
		writeBrowserCallbackPage(w, http.StatusNotImplemented, false, "无法完成 GitHub 登录", "当前服务不支持浏览器授权，请回到 redcat 重试。")
		return
	}
	query := r.URL.Query()
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	result, err := browser.CompleteBrowserFlow(ctx, query.Get("state"), query.Get("code"), query.Get("error"))
	if err != nil {
		writeBrowserCallbackPage(w, http.StatusBadRequest, false, "登录会话已失效", "请回到 redcat 重新发起浏览器授权。")
		return
	}
	switch result.Status {
	case "authenticated":
		who := "GitHub"
		if result.Login != "" {
			who = "GitHub @" + result.Login
		}
		message := fmt.Sprintf("已通过 %s 授权。可以关闭此页面并返回 redcat。", who)
		if result.Warning != "" {
			message += " " + result.Warning
		}
		writeBrowserCallbackPage(w, http.StatusOK, true, "GitHub 登录完成", message)
	case "error":
		message := result.Error
		if message == "" {
			message = "GitHub 授权失败，请回到 redcat 重试。"
		}
		writeBrowserCallbackPage(w, http.StatusBadRequest, false, "GitHub 登录未完成", message+" 可以关闭此页面并返回 redcat。")
	default:
		writeBrowserCallbackPage(w, http.StatusAccepted, false, "正在等待 GitHub 授权", "请回到 redcat 等待授权完成。")
	}
}

func writeBrowserCallbackPage(w http.ResponseWriter, status int, success bool, title, message string) {
	icon := "!"
	color := "#ff2347"
	bg := "#fff7f8"
	if success {
		icon = "✓"
		color = "#15803d"
		bg = "#f3faf5"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>redcat · %s</title>
<style>
*{box-sizing:border-box}body{margin:0;min-height:100vh;display:grid;place-items:center;background:#f7f5f1;color:#1c1b19;font:15px/1.6 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}
main{width:min(92vw,420px);padding:32px 28px;border:1px solid #e7e5e1;border-radius:20px;background:#fff;box-shadow:0 18px 50px rgba(28,27,25,.08);text-align:center}
.mark{width:44px;height:44px;margin:0 auto 16px;border-radius:50%%;display:grid;place-items:center;background:%s;color:%s;font-size:22px;font-weight:700}
h1{margin:0 0 8px;font-size:19px;letter-spacing:-.01em}p{margin:0;color:#5a5752;font-size:13.5px}.back{margin-top:20px;font-size:11.5px;color:#8a8780}
</style></head><body><main><div class="mark">%s</div><h1>%s</h1><p>%s</p><div class="back">redcat · 小红猫</div></main></body></html>`,
		html.EscapeString(title), bg, color, icon, html.EscapeString(title), html.EscapeString(message))
}

func (s *Server) handleAuthDevice(w http.ResponseWriter, r *http.Request) {
	if !s.authReady(w) {
		return
	}
	var body struct {
		IncludePrivate bool `json:"includePrivate"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "请求体不是有效的 JSON")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	code, err := s.auth.StartDeviceFlow(ctx, body.IncludePrivate)
	if err != nil {
		if errors.Is(err, gh.ErrDeviceFlowUnconfigured) {
			writeError(w, http.StatusServiceUnavailable, "device_flow_unconfigured",
				"未配置 GitHub OAuth App Client ID（REDCAT_GITHUB_CLIENT_ID），暂时无法使用 Device Flow。")
			return
		}
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, code)
}

func (s *Server) handleAuthDevicePoll(w http.ResponseWriter, r *http.Request) {
	if !s.authReady(w) {
		return
	}
	var body struct {
		DeviceCode string `json:"deviceCode"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || strings.TrimSpace(body.DeviceCode) == "" {
		writeError(w, http.StatusBadRequest, "invalid_device_code", "缺少 deviceCode")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	result, err := s.auth.PollDeviceFlow(ctx, body.DeviceCode)
	if err != nil {
		if errors.Is(err, gh.ErrDeviceFlowUnconfigured) {
			writeError(w, http.StatusServiceUnavailable, "device_flow_unconfigured", "未配置 GitHub OAuth App Client ID。")
			return
		}
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	if !s.authReady(w) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := s.auth.Logout(ctx); err != nil {
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleReadme(w http.ResponseWriter, r *http.Request) {
	if s.analyst == nil {
		writeError(w, http.StatusServiceUnavailable, "github_analysis_unavailable", "README 读取服务未初始化")
		return
	}
	repo := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repo == "" {
		writeError(w, http.StatusBadRequest, "missing_repo", "缺少 repo 参数")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	response, err := s.analyst.Readme(ctx, repo, refreshRequested(r))
	if err != nil {
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleAnalysis(w http.ResponseWriter, r *http.Request) {
	if s.analyst == nil {
		writeError(w, http.StatusServiceUnavailable, "github_analysis_unavailable", "README 分析服务未初始化")
		return
	}
	repo := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repo == "" {
		writeError(w, http.StatusBadRequest, "missing_repo", "缺少 repo 参数")
		return
	}
	description := r.URL.Query().Get("description")
	ctx, cancel := context.WithTimeout(r.Context(), 300*time.Second)
	defer cancel()
	response, err := s.analyst.Analyze(ctx, repo, description, refreshRequested(r))
	if err != nil {
		writeGitHubError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleAIProviders(w http.ResponseWriter, r *http.Request) {
	if s.ai == nil {
		writeError(w, http.StatusServiceUnavailable, "ai_unavailable", "AI 工具服务未初始化")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, s.ai.Discover(ctx))
}

func (s *Server) handleAIProvidersUpdate(w http.ResponseWriter, r *http.Request) {
	if s.ai == nil {
		writeError(w, http.StatusServiceUnavailable, "ai_unavailable", "AI 工具服务未初始化")
		return
	}
	var body ai.UpdateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_config", "AI 工具配置不是有效的 JSON")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	response, err := s.ai.Update(ctx, body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_ai_config", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleAICatalog(w http.ResponseWriter, r *http.Request) {
	if s.catalog == nil {
		writeError(w, http.StatusServiceUnavailable, "catalog_unavailable", "模型目录服务未初始化")
		return
	}
	source := strings.TrimSpace(r.URL.Query().Get("source"))
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()
	var (
		response modelcatalog.Response
		err      error
	)
	if source == "" {
		response, err = s.catalog.Providers(ctx)
	} else {
		response, err = s.catalog.Provider(ctx, source)
	}
	if err != nil {
		if errors.Is(err, modelcatalog.ErrProviderNotFound) {
			writeError(w, http.StatusNotFound, "catalog_provider_not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadGateway, "catalog_unavailable", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handlePlugins(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"plugins": s.pluginManifests(),
	})
}

func (s *Server) handleUpdateStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.updates.Status())
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	state, err := s.updates.Check(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, "update_check_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) handleUpdateApply(w http.ResponseWriter, _ *http.Request) {
	state, err := s.updates.Apply()
	if err != nil {
		writeError(w, http.StatusBadRequest, "update_apply_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) handleDigestGet(w http.ResponseWriter, r *http.Request) {
	if s.digest == nil {
		writeError(w, http.StatusServiceUnavailable, "digest_unavailable", "AI 日报插件未初始化")
		return
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date == "" {
		date = s.digest.Today()
	}
	value, ok, err := s.digest.Load(date)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_digest_date", err.Error())
		return
	}
	var digestPtr *digest.Digest
	if ok {
		digestPtr = &value
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"date":   date,
		"exists": ok,
		"digest": digestPtr,
	})
}

func (s *Server) handleDigestRun(w http.ResponseWriter, r *http.Request) {
	if s.digest == nil {
		writeError(w, http.StatusServiceUnavailable, "digest_unavailable", "AI 日报插件未初始化")
		return
	}
	var body struct {
		Date  string `json:"date"`
		Force bool   `json:"force"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_digest_request", "请求体不是有效的 JSON")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 300*time.Second)
	defer cancel()
	value, err := s.digest.Run(ctx, strings.TrimSpace(body.Date), body.Force)
	if err != nil {
		if _, ok := errors.AsType[*gh.APIError](err); ok {
			writeGitHubError(w, err)
			return
		}
		writeError(w, http.StatusBadGateway, "digest_failed", "生成 AI 日报失败："+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, value)
}

func (s *Server) handleDigestArchive(w http.ResponseWriter, _ *http.Request) {
	if s.digest == nil {
		writeError(w, http.StatusServiceUnavailable, "digest_unavailable", "AI 日报插件未初始化")
		return
	}
	entries, err := s.digest.Archive()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "digest_archive_failed", "读取 AI 日报存档失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": entries})
}

func (s *Server) handleDigestWeekly(w http.ResponseWriter, r *http.Request) {
	if s.digest == nil {
		writeError(w, http.StatusServiceUnavailable, "digest_unavailable", "AI 日报插件未初始化")
		return
	}
	days := 7
	if raw := strings.TrimSpace(r.URL.Query().Get("days")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 || parsed > 30 {
			writeError(w, http.StatusBadRequest, "invalid_digest_request", "days 必须在 1 到 30 之间")
			return
		}
		days = parsed
	}
	response, err := s.digest.Weekly(days)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "digest_archive_failed", "读取 AI 日报周报失败")
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func writeGitHubError(w http.ResponseWriter, err error) {
	if apiErr, ok := errors.AsType[*gh.APIError](err); ok {
		switch {
		case apiErr.StatusCode == http.StatusUnauthorized:
			writeError(w, http.StatusUnauthorized, "github_auth_required", "尚未登录 GitHub：设置 GITHUB_TOKEN，或先运行 gh auth login。")
		case apiErr.StatusCode == http.StatusBadRequest:
			writeError(w, http.StatusBadRequest, "invalid_request", apiErr.Message)
		case apiErr.RateLimited:
			writeError(w, http.StatusTooManyRequests, "rate_limited",
				"GitHub 搜索接口已限流，请稍后再试；设置 GITHUB_TOKEN 可提高额度。")
		case apiErr.StatusCode == http.StatusUnprocessableEntity:
			writeError(w, http.StatusBadRequest, "github_bad_query", "GitHub 无法理解这个搜索："+apiErr.Message)
		default:
			writeError(w, http.StatusBadGateway, "github_upstream", "GitHub 返回错误："+apiErr.Message)
		}
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		writeError(w, http.StatusGatewayTimeout, "timeout", "GitHub 响应太慢，请稍后重试")
		return
	}
	writeError(w, http.StatusBadGateway, "github_unavailable", "GitHub 暂时不可用，请稍后重试")
}

func positiveInt(raw string, fallback, min, max int) (int, bool) {
	if raw == "" {
		return fallback, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < min || n > max {
		return 0, false
	}
	return n, true
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 GET")
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "not_found", "未知 API")
		return
	}
	if s.static == nil {
		http.NotFound(w, r)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" || name == "." {
		name = "index.html"
	}
	data, err := fs.ReadFile(s.static, name)
	if err != nil {
		data, err = fs.ReadFile(s.static, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		name = "index.html"
	}

	ct := mime.TypeByExtension(path.Ext(name))
	if ct == "" {
		ct = http.DetectContentType(data)
	}
	w.Header().Set("Content-Type", ct)
	if name == "index.html" {
		w.Header().Set("Cache-Control", "no-cache")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(data)
}

type errorPayload struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	var payload errorPayload
	payload.Error.Code = code
	payload.Error.Message = message
	writeJSON(w, status, payload)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
