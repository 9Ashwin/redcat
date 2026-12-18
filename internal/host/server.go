// Package host is the framework-free core: it owns the loopback HTTP API,
// command parsing, static SPA serving and the token gate. It must not import
// MyGo; internal/shell is the only package that talks to the desktop toolkit.
package host

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	gh "github.com/9Ashwin/redcat/internal/modules/github"
)

const Version = "0.1.0"

type Discoverer interface {
	Discover(context.Context, gh.DiscoverRequest) (gh.DiscoverResponse, error)
}

type Options struct {
	Github Discoverer
	Static fs.FS
	Token  string
}

type Server struct {
	github Discoverer
	static fs.FS
	token  string
	h      http.Handler
}

func New(opts Options) *Server {
	s := &Server{github: opts.Github, static: opts.Static, token: opts.Token}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/github/discover", s.handleDiscover)
	mux.HandleFunc("/", s.handleStatic)

	s.h = s.withCommon(mux)
	return s
}

func (s *Server) Handler() http.Handler { return s.h }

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
			if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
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

func (s *Server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	if s.github == nil {
		writeError(w, http.StatusServiceUnavailable, "github_unavailable", "GitHub 数据源未初始化")
		return
	}

	q := r.URL.Query()
	window := q.Get("window")
	if window == "" {
		window = "24h"
	}
	if !gh.ValidWindow(window) {
		writeError(w, http.StatusBadRequest, "invalid_window", "window 只能是 24h、3d 或 7d")
		return
	}
	channel := q.Get("channel")
	if channel == "" {
		channel = "推荐"
	}
	if !gh.ValidChannel(channel) {
		writeError(w, http.StatusBadRequest, "invalid_channel", "未知的 channel")
		return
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

func writeGitHubError(w http.ResponseWriter, err error) {
	var apiErr *gh.APIError
	switch {
	case errors.As(err, &apiErr) && apiErr.RateLimited:
		writeError(w, http.StatusTooManyRequests, "rate_limited",
			"GitHub 搜索接口已限流，请稍后再试；设置 GITHUB_TOKEN 可提高额度。")
	case errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnprocessableEntity:
		writeError(w, http.StatusBadRequest, "github_bad_query", "GitHub 无法理解这个搜索："+apiErr.Message)
	case errors.As(err, &apiErr):
		writeError(w, http.StatusBadGateway, "github_upstream", "GitHub 返回错误："+apiErr.Message)
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout, "timeout", "GitHub 响应太慢，请稍后重试")
	default:
		writeError(w, http.StatusBadGateway, "github_unavailable", "GitHub 暂时不可用，请稍后重试")
	}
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
