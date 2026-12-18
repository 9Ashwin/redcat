package github

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
)

func TestReadmeCachesAndHandlesMissing(t *testing.T) {
	readmeHits := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/acme/demo/readme":
			readmeHits++
			if got := r.Header.Get("Accept"); got != "application/vnd.github.raw" {
				t.Errorf("Accept = %q", got)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
				t.Errorf("Authorization = %q", got)
			}
			_, _ = w.Write([]byte("# Demo\n\nA tiny **Go** tool.\n"))
		case "/repos/acme/empty/readme":
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	svc := &Service{apiBase: api.URL, token: "test-token", client: api.Client(), now: time.Now}
	first, err := svc.Readme(t.Context(), "acme/demo", false)
	if err != nil {
		t.Fatalf("Readme: %v", err)
	}
	if first.Repo != "acme/demo" || first.Characters == 0 || !strings.Contains(first.Text, "tiny **Go** tool") {
		t.Errorf("first = %+v", first)
	}
	if first.Cached {
		t.Error("first response should not be cached")
	}
	second, err := svc.Readme(t.Context(), "acme/demo", false)
	if err != nil {
		t.Fatalf("Readme cached: %v", err)
	}
	if !second.Cached || readmeHits != 1 {
		t.Errorf("second cached=%v hits=%d, want cached and 1 hit", second.Cached, readmeHits)
	}
	if _, err := svc.Readme(t.Context(), "acme/demo", true); err != nil {
		t.Fatalf("Readme refresh: %v", err)
	}
	if readmeHits != 2 {
		t.Errorf("hits after refresh = %d, want 2", readmeHits)
	}

	empty, err := svc.Readme(t.Context(), "acme/empty", false)
	if err != nil {
		t.Fatalf("Readme empty: %v", err)
	}
	if empty.Text != "" || empty.Characters != 0 {
		t.Errorf("empty = %+v", empty)
	}
	if _, err := svc.Readme(t.Context(), "not-a-repo", false); err == nil {
		t.Error("invalid repo name should fail")
	}
}

func TestAnalyzeHeuristicFallbackAndCache(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/acme/demo/readme" {
			_, _ = w.Write([]byte("# Demo\n\nA blazing fast Rust CLI for developers. Built with React and Docker.\n"))
			return
		}
		http.NotFound(w, r)
	}))
	defer api.Close()

	svc := &Service{apiBase: api.URL, client: api.Client(), now: time.Now, ai: nil}
	analysis, err := svc.Analyze(t.Context(), "acme/demo", "A fast CLI tool", false)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if analysis.Engine != "heuristic" || !analysis.Degraded || analysis.Repo != "acme/demo" {
		t.Errorf("analysis = %+v", analysis)
	}
	if analysis.Summary != "A fast CLI tool" || !strings.Contains(analysis.Intro, "Rust CLI") {
		t.Errorf("summary/intro = %q / %q", analysis.Summary, analysis.Intro)
	}
	if len(analysis.Stack) == 0 || analysis.Stack[0] != "Rust" {
		t.Errorf("stack = %v", analysis.Stack)
	}
	if analysis.Category != "工具" {
		t.Errorf("category = %q", analysis.Category)
	}

	cached, err := svc.Analyze(t.Context(), "acme/demo", "A fast CLI tool", false)
	if err != nil {
		t.Fatalf("Analyze cached: %v", err)
	}
	if !cached.Cached {
		t.Error("second analysis should be cached")
	}
	fresh, err := svc.Analyze(t.Context(), "acme/demo", "A fast CLI tool", true)
	if err != nil {
		t.Fatalf("Analyze refresh: %v", err)
	}
	if fresh.Cached {
		t.Error("refreshed analysis should not be cached")
	}
}

func TestParseAnalysis(t *testing.T) {
	raw := "```json\n" + `{
		"hookTitle": "用 Go 写的小工具",
		"summary": "一个用于本地分析的命令行工具",
		"intro": "它读取本地文件并生成报告。",
		"features": ["本地运行", "本地运行", "快速", "支持导出"],
		"category": "开发者工具",
		"tags": ["#Go", "#CLI"],
		"stack": ["Go", "SQLite"],
		"audience": "开发者",
		"caution": ""
	}` + "\n```"
	analysis, err := parseAnalysis("acme/tool", raw)
	if err != nil {
		t.Fatalf("parseAnalysis: %v", err)
	}
	if analysis.Category != "工具" {
		t.Errorf("category = %q", analysis.Category)
	}
	if len(analysis.Features) != 3 {
		t.Errorf("features = %v (duplicates should be removed)", analysis.Features)
	}
	if len(analysis.Tags) != 2 || analysis.Tags[0] != "Go" {
		t.Errorf("tags = %v", analysis.Tags)
	}
	if _, err := parseAnalysis("acme/tool", "not json"); err == nil {
		t.Error("expected parse error")
	}
}

type failingGenerator struct{ err error }

func (g failingGenerator) Generate(context.Context, ai.Request) (ai.Result, error) {
	return ai.Result{}, g.err
}

func TestAnalyzeRecordsDegradedReasonAndRetriesDegradedCache(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/acme/demo/readme" {
			_, _ = w.Write([]byte("# Demo\n\nCLI tool.\n"))
			return
		}
		http.NotFound(w, r)
	}))
	defer api.Close()
	now := time.Now()
	svc := &Service{apiBase: api.URL, client: api.Client(), now: func() time.Time { return now }, ai: failingGenerator{err: errors.New("Claude Code：AI CLI 响应超时")}}
	first, err := svc.Analyze(t.Context(), "acme/demo", "A fast CLI tool", false)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if first.Engine != "heuristic" || !first.Degraded || !strings.Contains(first.DegradedReason, "Claude Code") {
		t.Fatalf("analysis = %+v", first)
	}
	now = now.Add(3 * time.Minute)
	retried, err := svc.Analyze(t.Context(), "acme/demo", "A fast CLI tool", false)
	if err != nil {
		t.Fatalf("Analyze retry: %v", err)
	}
	if retried.Cached {
		t.Errorf("degraded analysis should expire after short TTL, got cached")
	}
}
