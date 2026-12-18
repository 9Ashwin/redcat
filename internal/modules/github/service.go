package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
)

const (
	DefaultLimit    = 24
	MaxLimit        = 48
	defaultAPIBase  = "https://api.github.com"
	defaultCacheTTL = 15 * time.Minute
	maxResponseBody = 8 << 20
	// defaultOAuthClientID is the public GitHub OAuth App Client ID for redcat's
	// Device Flow sign-in (no client secret required; users can still override it
	// via REDCAT_GITHUB_CLIENT_ID or Settings -> GitHub).
	defaultOAuthClientID = "Ov23liguxDeygeQUH00l"
)

var secretPattern = regexp.MustCompile(`(gh[pousr]_[A-Za-z0-9]{12,}|github_pat_[A-Za-z0-9_]{12,}|Bearer\s+\S+)`)

type cacheEntry struct {
	at       time.Time
	response DiscoverResponse
}

// Service talks to GitHub's REST API and keeps a tiny in-memory cache so
// flipping channels and windows does not burn the search quota.
type Service struct {
	apiBase  string
	token    string
	client   *http.Client
	now      func() time.Time
	cacheTTL time.Duration

	authMu      sync.Mutex
	userToken   string
	userLoaded  bool
	ghToken     string
	ghChecked   bool
	useGhCLI    bool
	authSource  string
	clientID    string
	envClientID string
	oauthBase   string

	secretMu     sync.Mutex
	clientSecret string
	secretLoaded bool

	cacheDir        string
	cacheDiskLoaded bool
	refreshing      map[string]bool

	profileMu     sync.Mutex
	profileCache  Profile
	profileAt     time.Time
	profileLoaded bool

	aiMu       sync.Mutex
	aiDisabled bool

	browserMu    sync.Mutex
	browserFlows map[string]*browserFlow

	mu     sync.Mutex
	cache  map[string]cacheEntry
	covers *coverResolver

	ai ai.Generator

	readmeMu         sync.Mutex
	readmeCache      map[string]readmeCacheEntry
	readmeDiskLoaded bool

	analysisMu         sync.Mutex
	analysisCache      map[string]analysisCacheEntry
	analysisDiskLoaded bool
}

func New() *Service {
	base := strings.TrimSpace(os.Getenv("REDCAT_GITHUB_API_BASE"))
	if base == "" {
		base = defaultAPIBase
	}
	token := strings.TrimSpace(os.Getenv("REDCAT_GITHUB_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	}
	clientID := strings.TrimSpace(os.Getenv("REDCAT_GITHUB_CLIENT_ID"))
	if clientID == "" {
		clientID = defaultOAuthClientID
	}
	oauthBase := strings.TrimRight(strings.TrimSpace(os.Getenv("REDCAT_GITHUB_OAUTH_BASE")), "/")
	if oauthBase == "" {
		oauthBase = "https://github.com"
	}
	return &Service{
		apiBase:     strings.TrimRight(base, "/"),
		token:       token,
		clientID:    clientID,
		envClientID: clientID,
		oauthBase:   oauthBase,
		useGhCLI:    true,
		client:      &http.Client{Timeout: 15 * time.Second},
		now:         time.Now,
		cacheTTL:    defaultCacheTTL,
		cache:       make(map[string]cacheEntry),
		refreshing:  make(map[string]bool),
		covers:      newCoverResolver(),
		ai:          ai.NewManager(""),
	}
}

// SetAI replaces the on-demand analysis manager (and its persisted config).
func (s *Service) SetAI(generator ai.Generator) {
	s.ai = generator
}

// authToken returns the env token, or quietly borrows the local `gh` CLI's
// token for read-only API calls. The value never leaves the host.
func (s *Service) authToken() string {
	s.authMu.Lock()
	defer s.authMu.Unlock()
	if s.token != "" {
		s.authSource = "env"
		return s.token
	}
	if !s.userLoaded {
		s.userLoaded = true
		if secret, err := keyringGet(keyringService, keyringUser); err == nil {
			s.userToken = strings.TrimSpace(secret)
		}
	}
	if s.userToken != "" {
		s.authSource = "keychain"
		return s.userToken
	}
	if s.useGhCLI {
		if !s.ghChecked {
			s.ghChecked = true
			s.ghToken = readGhToken()
		}
		if s.ghToken != "" {
			s.authSource = "gh"
			return s.ghToken
		}
	}
	s.authSource = "none"
	return ""
}

// Token returns the host-side GitHub token for trusted in-process modules.
// It must never be exposed through an HTTP route or logged.
func (s *Service) Token() string {
	return s.authToken()
}

// AuthSource reports where the most recent authToken came from:
// "env", "keychain", "gh", or "none".
func (s *Service) AuthSource() string {
	s.authMu.Lock()
	defer s.authMu.Unlock()
	if s.authSource == "" {
		return "none"
	}
	return s.authSource
}

// SetUseGhCLI controls whether the host may borrow the local gh CLI token.
func (s *Service) SetUseGhCLI(enabled bool) {
	s.authMu.Lock()
	s.useGhCLI = enabled
	s.ghToken = ""
	s.ghChecked = false
	s.authMu.Unlock()
	s.clearProfileCache()
	s.clearFollowingDiscoverCache()
}

func readGhToken() string {
	ghPath := resolveGhBinary()
	if ghPath == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, ghPath, "auth", "token").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// resolveGhBinary checks PATH first, then common install locations. Apps
// launched from Finder inherit a minimal PATH without Homebrew or user bins.
func resolveGhBinary() string {
	if path, err := exec.LookPath("gh"); err == nil {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	for _, candidate := range []string{
		filepath.Join(home, ".local", "bin", "gh"),
		filepath.Join(home, ".cargo", "bin", "gh"),
		filepath.Join(home, "go", "bin", "gh"),
		filepath.Join("/opt/homebrew/bin", "gh"),
		filepath.Join("/usr/local/bin", "gh"),
	} {
		if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return candidate
		}
	}
	return ""
}

// Discover returns one page of repository cards for the chosen mode.
func (s *Service) Discover(ctx context.Context, req DiscoverRequest) (DiscoverResponse, error) {
	if req.Window == "" {
		req.Window = "24h"
	}
	if req.Mode == "" {
		req.Mode = ModeHome
	}
	if !ValidWindow(req.Window) {
		return DiscoverResponse{}, fmt.Errorf("invalid window %q", req.Window)
	}
	if !ValidMode(req.Mode) {
		return DiscoverResponse{}, fmt.Errorf("invalid mode %q", req.Mode)
	}
	if req.Mode == ModeHome {
		if req.Channel == "" {
			req.Channel = "推荐"
		}
		if !ValidChannel(req.Channel) {
			return DiscoverResponse{}, fmt.Errorf("invalid channel %q", req.Channel)
		}
	} else {
		req.Channel = ""
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = DefaultLimit
	}
	if req.Limit > MaxLimit {
		req.Limit = MaxLimit
	}

	now := s.now()
	key := strings.Join([]string{
		req.Mode, req.Window, req.Channel, strings.ToLower(strings.TrimSpace(req.Language)),
		strings.TrimSpace(req.Search), strconv.Itoa(req.Page), strconv.Itoa(req.Limit),
	}, "|")

	if !req.Refresh {
		if hit, ok := s.cacheGet(key, now); ok {
			return hit, nil
		}
		if stale, ok := s.cacheGetStale(key, now); ok {
			if s.beginRefresh(key) {
				refreshCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				go func() {
					defer cancel()
					s.refreshDiscover(refreshCtx, key, req)
				}()
			}
			return stale, nil
		}
	}

	resp, err := s.fetchDiscover(ctx, req, now)
	if err != nil {
		if stale, ok := s.cacheGetStale(key, now); ok {
			return stale, nil
		}
		return DiscoverResponse{}, err
	}

	if shouldCacheDiscover(resp) {
		s.cachePut(key, resp, now)
	}
	return resp, nil
}

func shouldCacheDiscover(resp DiscoverResponse) bool {
	if resp.AuthRequired {
		return false
	}
	if resp.Mode == ModeFollowing && resp.Note != "" && len(resp.Cards) == 0 {
		return false
	}
	return true
}

func (s *Service) fetchDiscover(ctx context.Context, req DiscoverRequest, now time.Time) (DiscoverResponse, error) {
	var (
		resp DiscoverResponse
		err  error
	)
	switch req.Mode {
	case ModeLatest:
		resp, err = s.discoverSearch(ctx, req, now)
	case ModeFollowing:
		resp, err = s.discoverFollowing(ctx, req, now)
	default:
		resp, err = s.discoverSearch(ctx, req, now)
	}
	return resp, err
}

func (s *Service) discoverSearch(ctx context.Context, req DiscoverRequest, now time.Time) (DiscoverResponse, error) {
	sortKey, order := "stars", "desc"
	search := buildSearch(req, now)
	if req.Mode == ModeLatest {
		sortKey = "updated"
		search = buildLatestSearch(req, now)
	}
	payload, err := s.fetch(ctx, search, req.Page, req.Limit, sortKey, order)
	if err != nil {
		return DiscoverResponse{}, err
	}

	cards := make([]Card, 0, len(payload.Items))
	for _, item := range payload.Items {
		if card, ok := cardFromSearchItem(item); ok {
			cards = append(cards, card)
		}
	}
	s.enrichCards(ctx, cards)

	hasMore := req.Page*req.Limit < payload.TotalCount && req.Page*req.Limit < 1000
	return DiscoverResponse{
		Mode:      req.Mode,
		Window:    req.Window,
		Channel:   req.Channel,
		Language:  normalizedLanguage(req.Language),
		Search:    strings.TrimSpace(req.Search),
		Page:      req.Page,
		Limit:     req.Limit,
		Total:     payload.TotalCount,
		HasMore:   hasMore,
		UpdatedAt: utcTimestamp(now),
		Cards:     cards,
	}, nil
}

func buildSearch(req DiscoverRequest, now time.Time) string {
	parts := make([]string, 0, 3)
	if q := strings.TrimSpace(req.Search); q != "" {
		parts = append(parts, "("+q+")")
	} else if q := channelQualifiers[req.Channel]; q != "" {
		parts = append(parts, q)
	}
	parts = append(parts, "created:>"+windowStart(req.Window, now))
	if lang := strings.TrimSpace(req.Language); lang != "" && !strings.EqualFold(lang, "all") && lang != "全部语言" {
		parts = append(parts, fmt.Sprintf("language:%q", lang))
	}
	return strings.Join(parts, " ")
}

// buildLatestSearch is the "最新" mode: repositories that were created in
// the window, have at least a little traction, and were updated most recently.
func buildLatestSearch(req DiscoverRequest, now time.Time) string {
	parts := make([]string, 0, 3)
	if q := strings.TrimSpace(req.Search); q != "" {
		parts = append(parts, "("+q+")")
	}
	parts = append(parts, "created:>"+windowStart(req.Window, now), "stars:>=5")
	if lang := strings.TrimSpace(req.Language); lang != "" && !strings.EqualFold(lang, "all") && lang != "全部语言" {
		parts = append(parts, fmt.Sprintf("language:%q", lang))
	}
	return strings.Join(parts, " ")
}

func windowStart(window string, now time.Time) string {
	days := windowDays[window]
	return now.UTC().Add(-time.Duration(days) * 24 * time.Hour).Format("2006-01-02")
}

func normalizedLanguage(raw string) string {
	lang := strings.TrimSpace(raw)
	if lang == "" || strings.EqualFold(lang, "all") || lang == "全部语言" {
		return "all"
	}
	return lang
}

func splitName(fullName string) (string, string) {
	if i := strings.IndexByte(fullName, '/'); i > 0 && i < len(fullName)-1 {
		return fullName[:i], fullName[i+1:]
	}
	return "", fullName
}

type searchItem struct {
	FullName        string   `json:"full_name"`
	HTMLURL         string   `json:"html_url"`
	Description     string   `json:"description"`
	Language        string   `json:"language"`
	StargazersCount int      `json:"stargazers_count"`
	ForksCount      int      `json:"forks_count"`
	OpenIssuesCount int      `json:"open_issues_count"`
	Topics          []string `json:"topics"`
	CreatedAt       string   `json:"created_at"`
	PushedAt        string   `json:"pushed_at"`
	UpdatedAt       string   `json:"updated_at"`
	Archived        bool     `json:"archived"`
	Owner           struct {
		Login     string `json:"login"`
		AvatarURL string `json:"avatar_url"`
	} `json:"owner"`
}

type searchPayload struct {
	TotalCount int          `json:"total_count"`
	Items      []searchItem `json:"items"`
}

func cardFromSearchItem(item searchItem) (Card, bool) {
	fullName := strings.TrimSpace(item.FullName)
	if fullName == "" {
		return Card{}, false
	}
	owner, repoName := splitName(fullName)
	if owner == "" {
		owner = strings.TrimSpace(item.Owner.Login)
	}
	avatar := item.Owner.AvatarURL
	if avatar == "" && owner != "" {
		avatar = "https://github.com/" + url.PathEscape(owner) + ".png?size=96"
	}
	link := item.HTMLURL
	if link == "" {
		link = "https://github.com/" + fullName
	}
	topics := item.Topics
	if topics == nil {
		topics = []string{}
	}
	return Card{
		ID:          fullName,
		FullName:    fullName,
		Owner:       owner,
		RepoName:    repoName,
		URL:         link,
		Description: strings.TrimSpace(item.Description),
		Language:    item.Language,
		Stars:       item.StargazersCount,
		Forks:       item.ForksCount,
		OpenIssues:  item.OpenIssuesCount,
		Topics:      topics,
		CreatedAt:   item.CreatedAt,
		PushedAt:    item.PushedAt,
		UpdatedAt:   item.UpdatedAt,
		OwnerAvatar: avatar,
		IsArchived:  item.Archived,
	}, true
}

func (s *Service) fetch(ctx context.Context, search string, page, limit int, sortKey, order string) (searchPayload, error) {
	var out searchPayload

	endpoint := s.apiBase + "/search/repositories"
	query := url.Values{}
	query.Set("q", search)
	query.Set("sort", sortKey)
	query.Set("order", order)
	query.Set("per_page", strconv.Itoa(limit))
	query.Set("page", strconv.Itoa(page))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return out, err
	}
	httpReq.Header.Set("Accept", "application/vnd.github+json")
	httpReq.Header.Set("User-Agent", "redcat/0.1")
	httpReq.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if token := s.authToken(); token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := s.client.Do(httpReq)
	if err != nil {
		return out, fmt.Errorf("github request: %w", err)
	}
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBody))
	if err != nil {
		return out, fmt.Errorf("github response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return out, apiErrorFromResponse(res, body)
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, fmt.Errorf("github response is not JSON: %w", err)
	}
	return out, nil
}

func apiErrorFromResponse(res *http.Response, body []byte) *APIError {
	apiErr := &APIError{StatusCode: res.StatusCode}
	var problem struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &problem) == nil {
		apiErr.Message = scrubSecret(strings.TrimSpace(problem.Message))
	}
	lowerMessage := strings.ToLower(apiErr.Message)
	apiErr.RateLimited = res.StatusCode == http.StatusTooManyRequests ||
		(res.StatusCode == http.StatusForbidden &&
			(res.Header.Get("X-RateLimit-Remaining") == "0" ||
				strings.Contains(lowerMessage, "rate limit") ||
				strings.Contains(lowerMessage, "secondary rate")))
	if apiErr.Message == "" {
		apiErr.Message = "GitHub API: " + res.Status
	}
	return apiErr
}

func scrubSecret(message string) string {
	return secretPattern.ReplaceAllString(message, "[redacted]")
}

func friendlyError(err error) string {
	if apiErr, ok := errors.AsType[*APIError](err); ok {
		switch {
		case apiErr.StatusCode == http.StatusUnauthorized:
			return "GitHub 登录已失效或缺少权限，请检查 GITHUB_TOKEN，或重新运行 gh auth login。"
		case apiErr.RateLimited:
			return "GitHub API 已限流，请稍后再试。"
		case apiErr.Message != "":
			return "GitHub API：" + apiErr.Message
		}
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "GitHub 响应超时，请稍后重试。"
	default:
		return "暂时无法连接 GitHub，请稍后重试。"
	}
}

func isUnauthorized(err error) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && apiErr.StatusCode == http.StatusUnauthorized
}

func (s *Service) cacheGet(key string, now time.Time) (DiscoverResponse, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadDiscoverDiskLocked()
	entry, ok := s.cache[key]
	if !ok || now.Sub(entry.at) > s.cacheTTL {
		return DiscoverResponse{}, false
	}
	resp := entry.response
	resp.Cards = slices.Clone(resp.Cards)
	resp.Cached = true
	return resp, true
}

func (s *Service) cacheGetStale(key string, now time.Time) (DiscoverResponse, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadDiscoverDiskLocked()
	entry, ok := s.cache[key]
	if !ok || now.Sub(entry.at) > discoverStaleTTL {
		return DiscoverResponse{}, false
	}
	resp := entry.response
	resp.Cards = slices.Clone(resp.Cards)
	resp.Cached = true
	return resp, true
}

func (s *Service) cachePut(key string, response DiscoverResponse, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loadDiscoverDiskLocked()
	entry := response
	entry.Cached = false
	entry.Cards = slices.Clone(response.Cards)
	s.cache[key] = cacheEntry{at: now, response: entry}
	if len(s.cache) > maxDiscoverCache {
		type pair struct {
			key string
			at  time.Time
		}
		pairs := make([]pair, 0, len(s.cache))
		for k, e := range s.cache {
			pairs = append(pairs, pair{key: k, at: e.at})
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i].at.Before(pairs[j].at) })
		for len(pairs) > maxDiscoverCache {
			delete(s.cache, pairs[0].key)
			pairs = pairs[1:]
		}
	}
	s.writeDiscoverDiskLocked()
}
