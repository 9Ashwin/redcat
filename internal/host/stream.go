package host

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	gh "github.com/9Ashwin/redcat/internal/modules/github"
)

type discoverStreamer interface {
	DiscoverStream(context.Context, gh.DiscoverRequest, func(gh.DiscoverStreamEvent)) (gh.DiscoverResponse, error)
}

type analysisStreamer interface {
	AnalyzeStream(context.Context, string, string, bool, func(gh.AnalysisStreamEvent)) (gh.TrendingAnalysis, error)
}

func startSSE(w http.ResponseWriter) (http.Flusher, func(event string, payload any)) {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	if flusher != nil {
		flusher.Flush()
	}
	var mu sync.Mutex
	send := func(event string, payload any) {
		raw, err := json.Marshal(payload)
		if err != nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, raw)
		if flusher != nil {
			flusher.Flush()
		}
	}
	return flusher, send
}

func githubErrorPayload(err error) map[string]any {
	code := "github_unavailable"
	message := "GitHub 暂时不可用，请稍后重试"
	if apiErr, ok := errors.AsType[*gh.APIError](err); ok {
		switch {
		case apiErr.StatusCode == http.StatusUnauthorized:
			code = "github_auth_required"
			message = "尚未登录 GitHub：设置 GITHUB_TOKEN，或先运行 gh auth login。"
		case apiErr.StatusCode == http.StatusBadRequest:
			code = "invalid_request"
			message = apiErr.Message
		case apiErr.RateLimited:
			code = "rate_limited"
			message = "GitHub 搜索接口已限流，请稍后再试；设置 GITHUB_TOKEN 可提高额度。"
		case apiErr.StatusCode == http.StatusUnprocessableEntity:
			code = "github_bad_query"
			message = "GitHub 无法理解这个搜索：" + apiErr.Message
		default:
			code = "github_upstream"
			message = "GitHub 返回错误：" + apiErr.Message
		}
	} else if errors.Is(err, context.DeadlineExceeded) {
		code = "timeout"
		message = "GitHub 响应太慢，请稍后重试"
	}
	return map[string]any{"code": code, "message": message}
}

func (s *Server) handleDiscoverStream(w http.ResponseWriter, r *http.Request) {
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
	req := gh.DiscoverRequest{
		Window:   window,
		Channel:  channel,
		Language: q.Get("language"),
		Search:   q.Get("q"),
		Mode:     mode,
		Page:     page,
		Limit:    limit,
		Refresh:  q.Get("refresh") == "1",
	}

	_, send := startSSE(w)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	if streamer, ok := s.github.(discoverStreamer); ok {
		resp, err := streamer.DiscoverStream(ctx, req, func(ev gh.DiscoverStreamEvent) {
			if ctx.Err() != nil {
				return
			}
			send(ev.Type, ev)
		})
		if err != nil {
			if ctx.Err() == nil {
				send("error", githubErrorPayload(err))
			}
			return
		}
		send("done", map[string]any{"total": resp.Total, "hasMore": resp.HasMore, "updatedAt": resp.UpdatedAt})
		return
	}

	resp, err := s.github.Discover(ctx, req)
	if err != nil {
		if ctx.Err() == nil {
			send("error", githubErrorPayload(err))
		}
		return
	}
	send("snapshot", gh.DiscoverStreamEvent{Type: "snapshot", Response: &resp})
	send("done", map[string]any{"total": resp.Total, "hasMore": resp.HasMore, "updatedAt": resp.UpdatedAt})
}

func (s *Server) handleAnalysisStream(w http.ResponseWriter, r *http.Request) {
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

	_, send := startSSE(w)
	ctx, cancel := context.WithTimeout(r.Context(), 300*time.Second)
	defer cancel()

	if streamer, ok := s.analyst.(analysisStreamer); ok {
		_, err := streamer.AnalyzeStream(ctx, repo, description, refreshRequested(r), func(ev gh.AnalysisStreamEvent) {
			if ctx.Err() != nil {
				return
			}
			send(ev.Type, ev)
		})
		if err != nil && ctx.Err() == nil {
			send("error", githubErrorPayload(err))
		}
		return
	}

	response, err := s.analyst.Analyze(ctx, repo, description, refreshRequested(r))
	if err != nil {
		if ctx.Err() == nil {
			send("error", githubErrorPayload(err))
		}
		return
	}
	send("done", gh.AnalysisStreamEvent{Type: "done", Analysis: &response})
}
