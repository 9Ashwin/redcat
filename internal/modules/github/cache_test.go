package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/9Ashwin/redcat/internal/modules/ai"
)

type countingGenerator struct {
	calls int
	text  string
}

func (g *countingGenerator) Generate(context.Context, ai.Request) (ai.Result, error) {
	g.calls++
	return ai.Result{Text: g.text, Provider: "claude", Model: "test-model"}, nil
}

func TestPersistentDiscoverCacheAcrossInstances(t *testing.T) {
	var calls atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(discoverFixture))
	}))
	defer api.Close()

	dir := t.TempDir()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	req := DiscoverRequest{Window: "24h", Channel: "AI", Language: "Go", Page: 1, Limit: 2}

	first := New()
	first.apiBase = api.URL
	first.client = api.Client()
	first.token = "test-token"
	first.covers = nil
	first.now = func() time.Time { return now }
	first.SetCacheDir(dir)
	resp, err := first.Discover(context.Background(), req)
	if err != nil {
		t.Fatalf("first Discover: %v", err)
	}
	if resp.Cached || calls.Load() != 1 {
		t.Fatalf("first resp cached=%v calls=%d", resp.Cached, calls.Load())
	}

	// A fresh service backed by the same cache dir serves the persisted feed
	// without hitting GitHub again within the TTL window.
	second := New()
	second.apiBase = api.URL
	second.client = api.Client()
	second.token = "test-token"
	second.covers = nil
	second.now = func() time.Time { return now.Add(10 * time.Minute) }
	second.SetCacheDir(dir)
	again, err := second.Discover(context.Background(), req)
	if err != nil {
		t.Fatalf("second Discover: %v", err)
	}
	if !again.Cached || len(again.Cards) != 2 || calls.Load() != 1 {
		t.Errorf("second cached=%v cards=%d calls=%d", again.Cached, len(again.Cards), calls.Load())
	}

	info, err := os.Stat(filepath.Join(dir, "discover.json"))
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Fatalf("discover cache file err=%v mode=%v", err, info)
	}
}

func TestDiscoveStaleCacheRefreshesInBackground(t *testing.T) {
	var calls atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(discoverFixture))
	}))
	defer api.Close()

	dir := t.TempDir()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	svc := New()
	svc.apiBase = api.URL
	svc.client = api.Client()
	svc.token = "test-token"
	svc.covers = nil
	svc.now = func() time.Time { return now }
	svc.SetCacheDir(dir)
	req := DiscoverRequest{Window: "24h", Channel: "AI", Language: "Go", Page: 1, Limit: 2}
	if _, err := svc.Discover(context.Background(), req); err != nil {
		t.Fatalf("seed Discover: %v", err)
	}

	// Expire the entry: the stale feed is returned immediately while a
	// background revalidation fetches fresh data.
	svc.now = func() time.Time { return now.Add(30 * time.Minute) }
	stale, err := svc.Discover(context.Background(), req)
	if err != nil || !stale.Cached || len(stale.Cards) != 2 {
		t.Fatalf("stale resp=%+v err=%v", stale, err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for calls.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if calls.Load() < 2 {
		t.Errorf("background refresh calls = %d, want 2", calls.Load())
	}
}

func TestSetAIEnabledSkipsAndClearsAnalysis(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/acme/demo/readme" {
			_, _ = w.Write([]byte("# Demo\n\nA tiny Go tool for developers.\n"))
			return
		}
		http.NotFound(w, r)
	}))
	defer api.Close()

	gen := &countingGenerator{text: `{"hookTitle":"AI 标题","summary":"AI 摘要","category":"工具"}`}
	svc := &Service{apiBase: api.URL, client: api.Client(), now: time.Now, ai: gen}
	svc.SetCacheDir(t.TempDir())
	svc.SetAIEnabled(false)

	first, err := svc.Analyze(context.Background(), "acme/demo", "A tiny Go tool", false)
	if err != nil {
		t.Fatalf("Analyze disabled: %v", err)
	}
	if first.Engine != "heuristic" || gen.calls != 0 {
		t.Errorf("disabled analysis engine=%q calls=%d", first.Engine, gen.calls)
	}

	svc.SetAIEnabled(true)
	fresh, err := svc.Analyze(context.Background(), "acme/demo", "A tiny Go tool", false)
	if err != nil {
		t.Fatalf("Analyze enabled: %v", err)
	}
	if fresh.Engine != "claude" || fresh.Cached || gen.calls != 1 {
		t.Errorf("enabled analysis engine=%q cached=%v calls=%d", fresh.Engine, fresh.Cached, gen.calls)
	}

	svc.SetAIEnabled(false)
	disabledAgain, err := svc.Analyze(context.Background(), "acme/demo", "A tiny Go tool", false)
	if err != nil {
		t.Fatalf("Analyze disabled again: %v", err)
	}
	if disabledAgain.Engine != "heuristic" || gen.calls != 1 {
		t.Errorf("re-disabled analysis engine=%q calls=%d", disabledAgain.Engine, gen.calls)
	}
}

func TestDiscoverDoesNotCacheAuthRequiredFollowing(t *testing.T) {
	cacheDir := t.TempDir()
	svc := New()
	svc.SetCacheDir(cacheDir)
	svc.token = ""
	svc.useGhCLI = false
	svc.userLoaded = true

	first, err := svc.Discover(context.Background(), DiscoverRequest{Mode: ModeFollowing, Window: "24h"})
	if err != nil {
		t.Fatalf("Discover unauthenticated: %v", err)
	}
	if !first.AuthRequired {
		t.Fatalf("expected AuthRequired=true, got %+v", first)
	}

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/user":
			_, _ = w.Write([]byte(`{"login":"alice"}`))
		case "/users/alice/received_events":
			_, _ = w.Write([]byte(`[]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	svc.apiBase = api.URL
	svc.client = api.Client()
	svc.token = "test-token"
	second, err := svc.Discover(context.Background(), DiscoverRequest{Mode: ModeFollowing, Window: "24h"})
	if err != nil {
		t.Fatalf("Discover authenticated: %v", err)
	}
	if second.AuthRequired || second.Cached {
		t.Fatalf("expected fresh authenticated response, got %+v", second)
	}
}

func TestColdStartRefreshPreservesDiskReadmeCache(t *testing.T) {
	cacheDir := t.TempDir()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("# " + r.URL.Path + "\n"))
	}))
	defer api.Close()

	first := New()
	first.apiBase = api.URL
	first.client = api.Client()
	first.SetCacheDir(cacheDir)
	if _, err := first.Readme(context.Background(), "acme/one", false); err != nil {
		t.Fatalf("Readme acme/one: %v", err)
	}

	second := New()
	second.apiBase = api.URL
	second.client = api.Client()
	second.SetCacheDir(cacheDir)
	if _, err := second.Readme(context.Background(), "acme/two", true); err != nil {
		t.Fatalf("Readme acme/two refresh: %v", err)
	}

	third := New()
	third.apiBase = "http://127.0.0.1:1"
	third.SetCacheDir(cacheDir)
	cached, err := third.Readme(context.Background(), "acme/one", false)
	if err != nil || !cached.Cached {
		t.Fatalf("expected acme/one preserved on disk, got cached=%v err=%v", cached.Cached, err)
	}
}
