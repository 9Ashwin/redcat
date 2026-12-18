package host

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	gh "github.com/9Ashwin/redcat/internal/modules/github"
)

type fakeStreamGitHub struct{}

func (f *fakeStreamGitHub) Discover(_ context.Context, req gh.DiscoverRequest) (gh.DiscoverResponse, error) {
	return gh.DiscoverResponse{Mode: req.Mode, Window: req.Window, Page: 1, Limit: req.Limit}, nil
}

func (f *fakeStreamGitHub) Readme(_ context.Context, repo string, _ bool) (gh.ReadmeResponse, error) {
	return gh.ReadmeResponse{Repo: repo}, nil
}

func (f *fakeStreamGitHub) Analyze(_ context.Context, repo, _ string, _ bool) (gh.TrendingAnalysis, error) {
	return gh.TrendingAnalysis{Repo: repo}, nil
}

func (f *fakeStreamGitHub) DiscoverStream(_ context.Context, req gh.DiscoverRequest, emit func(gh.DiscoverStreamEvent)) (gh.DiscoverResponse, error) {
	resp := gh.DiscoverResponse{
		Mode:   req.Mode,
		Window: req.Window,
		Page:   1,
		Limit:  req.Limit,
		Total:  1,
		Cards:  []gh.Card{{ID: "acme/demo", FullName: "acme/demo", CoverKind: "poster"}},
	}
	emit(gh.DiscoverStreamEvent{Type: "snapshot", Response: &resp})
	emit(gh.DiscoverStreamEvent{Type: "cover", CardID: "acme/demo", CoverKind: "readme", CoverURL: "https://raw.githubusercontent.com/acme/demo/HEAD/hero.png"})
	resp.Cards[0].CoverKind = "readme"
	return resp, nil
}

func (f *fakeStreamGitHub) AnalyzeStream(_ context.Context, repo, _ string, _ bool, emit func(gh.AnalysisStreamEvent)) (gh.TrendingAnalysis, error) {
	emit(gh.AnalysisStreamEvent{Type: "status", Stage: "analyzing"})
	partial := gh.TrendingAnalysis{Repo: repo, HookTitle: "标题", Summary: "摘要"}
	emit(gh.AnalysisStreamEvent{Type: "partial", Partial: &partial})
	final := gh.TrendingAnalysis{Repo: repo, HookTitle: "标题", Summary: "摘要", Engine: "api"}
	emit(gh.AnalysisStreamEvent{Type: "done", Analysis: &final})
	return final, nil
}

func TestDiscoverAndAnalysisSSEEndpoints(t *testing.T) {
	fg := &fakeStreamGitHub{}
	srv := New(Options{Github: fg, Analyst: fg})

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://127.0.0.1:7788/api/github/discover/stream?mode=home&window=24h", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("discover stream status = %d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Errorf("Content-Type = %q", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{"event: snapshot", "event: cover", "event: done"} {
		if !strings.Contains(body, want) {
			t.Errorf("discover stream missing %q in:\n%s", want, body)
		}
	}

	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://127.0.0.1:7788/api/github/analysis/stream?repo=acme/demo", nil)
	srv.Handler().ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("analysis stream status = %d body=%s", rec2.Code, rec2.Body.String())
	}
	body2 := rec2.Body.String()
	for _, want := range []string{"event: status", "event: partial", "event: done"} {
		if !strings.Contains(body2, want) {
			t.Errorf("analysis stream missing %q in:\n%s", want, body2)
		}
	}
}
