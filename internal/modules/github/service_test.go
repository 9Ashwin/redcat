package github

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const discoverFixture = `{
  "total_count": 120,
  "incomplete_results": false,
  "items": [
    {
      "full_name": "acme/rocket",
      "html_url": "https://github.com/acme/rocket",
      "description": "A tiny rocket launcher for developers",
      "language": "Go",
      "stargazers_count": 4321,
      "forks_count": 42,
      "open_issues_count": 7,
      "topics": ["ai", "cli"],
      "created_at": "2026-12-17T08:00:00Z",
      "pushed_at": "2026-12-18T01:00:00Z",
      "updated_at": "2026-12-18T01:02:00Z",
      "archived": false,
      "owner": {"login": "acme", "avatar_url": "https://avatars.githubusercontent.com/u/1?v=4"}
    },
    {
      "full_name": "other/second",
      "html_url": "https://github.com/other/second",
      "description": null,
      "language": null,
      "stargazers_count": 99,
      "forks_count": 3,
      "open_issues_count": 0,
      "topics": null,
      "created_at": "2026-12-17T09:00:00Z",
      "pushed_at": "2026-12-17T09:00:00Z",
      "updated_at": "2026-12-17T09:00:00Z",
      "owner": {"login": "other"}
    }
  ]
}`

func newTestService(t *testing.T, handler http.HandlerFunc) (*Service, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		handler(w, r)
	}))
	t.Cleanup(srv.Close)

	svc := New()
	svc.apiBase = srv.URL
	svc.client = srv.Client()
	svc.token = "test-token"
	svc.covers = nil
	svc.now = func() time.Time { return time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC) }
	return svc, &calls
}

func TestDiscoverBuildsQueryMapsCardsAndCaches(t *testing.T) {
	var gotQuery string
	var gotPath string
	var gotAuth string
	svc, calls := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/repositories" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(discoverFixture))
	})

	resp, err := svc.Discover(context.Background(), DiscoverRequest{
		Window: "24h", Channel: "AI", Language: "Go", Page: 1, Limit: 2,
	})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if gotPath != "/search/repositories" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotAuth != "Bearer test-token" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	for _, want := range []string{
		"q=" + "topic%3Aai+created%3A%3E2026-12-17+language%3A%22Go%22",
		"sort=stars", "order=desc", "per_page=2", "page=1",
	} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("query %q missing %q", gotQuery, want)
		}
	}

	if resp.Total != 120 || resp.Page != 1 || resp.Limit != 2 || !resp.HasMore || resp.Cached {
		t.Fatalf("unexpected envelope: %+v", resp)
	}
	if len(resp.Cards) != 2 {
		t.Fatalf("cards = %d", len(resp.Cards))
	}
	first := resp.Cards[0]
	if first.ID != "acme/rocket" || first.Owner != "acme" || first.RepoName != "rocket" {
		t.Errorf("first card identity: %+v", first)
	}
	if first.Stars != 4321 || first.Forks != 42 || first.OpenIssues != 7 || first.Language != "Go" {
		t.Errorf("first card stats: %+v", first)
	}
	if len(first.Topics) != 2 || first.Topics[0] != "ai" {
		t.Errorf("first card topics: %+v", first.Topics)
	}
	if first.OwnerAvatar == "" || first.OwnerAvatar != "https://avatars.githubusercontent.com/u/1?v=4" {
		t.Errorf("avatar = %q", first.OwnerAvatar)
	}
	second := resp.Cards[1]
	if second.Topics == nil || len(second.Topics) != 0 {
		t.Errorf("null topics should become an empty array: %#v", second.Topics)
	}
	if second.OwnerAvatar == "" {
		t.Error("owner avatar fallback should be filled")
	}

	// Same request is answered from the in-memory cache.
	again, err := svc.Discover(context.Background(), DiscoverRequest{
		Window: "24h", Channel: "AI", Language: "Go", Page: 1, Limit: 2,
	})
	if err != nil {
		t.Fatalf("cached Discover: %v", err)
	}
	if !again.Cached {
		t.Error("second response should be marked cached")
	}
	if calls.Load() != 1 {
		t.Errorf("calls = %d, want 1", calls.Load())
	}

	// Refresh explicitly bypasses the cache.
	if _, err := svc.Discover(context.Background(), DiscoverRequest{
		Window: "24h", Channel: "AI", Language: "Go", Page: 1, Limit: 2, Refresh: true,
	}); err != nil {
		t.Fatalf("refresh Discover: %v", err)
	}
	if calls.Load() != 2 {
		t.Errorf("calls after refresh = %d, want 2", calls.Load())
	}
}

func TestDiscoverSearchOverridesChannelAndWindowShapes(t *testing.T) {
	var gotQuery string
	svc, _ := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total_count":0,"items":[]}`))
	})

	resp, err := svc.Discover(context.Background(), DiscoverRequest{
		Window: "7d", Channel: "前端", Language: "all", Search: "cli tool", Page: 2, Limit: 24,
	})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if !strings.Contains(gotQuery, "q=%28cli+tool%29+created%3A%3E2026-12-11") {
		t.Errorf("search query not as expected: %s", gotQuery)
	}
	if strings.Contains(gotQuery, "topic%3Afrontend") {
		t.Error("search should replace the channel qualifier")
	}
	if strings.Contains(gotQuery, "language") {
		t.Error("language=all should not add a language qualifier")
	}
	if resp.HasMore || resp.Total != 0 || len(resp.Cards) != 0 {
		t.Errorf("unexpected empty response: %+v", resp)
	}
	if resp.Language != "all" {
		t.Errorf("normalized language = %q", resp.Language)
	}
}

func TestDiscoverMapsRateLimit(t *testing.T) {
	svc, _ := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"API rate limit exceeded for 1.2.3.4."}`))
	})

	_, err := svc.Discover(context.Background(), DiscoverRequest{Window: "24h", Channel: "推荐"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want APIError, got %T %v", err, err)
	}
	if !apiErr.RateLimited || apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("unexpected APIError: %+v", apiErr)
	}
	if !strings.Contains(apiErr.Error(), "rate limit") {
		t.Errorf("message = %q", apiErr.Error())
	}
}

func TestDiscoverRejectsInvalidFilters(t *testing.T) {
	svc := New()
	if _, err := svc.Discover(context.Background(), DiscoverRequest{Window: "30d"}); err == nil {
		t.Error("invalid window should fail")
	}
	if _, err := svc.Discover(context.Background(), DiscoverRequest{Channel: "不存在"}); err == nil {
		t.Error("invalid channel should fail")
	}
}

func TestReadGhTokenFallsBackOutsidePath(t *testing.T) {
	home := t.TempDir()
	binDir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	fakeGh := filepath.Join(binDir, "gh")
	script := "#!/bin/sh\nif [ \"$1\" = \"auth\" ] && [ \"$2\" = \"token\" ]; then echo gho_fake_token; exit 0; fi\nexit 1\n"
	raw := []byte(script)
	if runtime.GOOS == "windows" {
		fakeGh += ".exe"
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		raw, err = os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("USERPROFILE", home)
		t.Setenv("REDCAT_TEST_GH", "1")
	}
	if err := os.WriteFile(fakeGh, raw, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", t.TempDir())

	if got := resolveGhBinary(); got != fakeGh {
		t.Fatalf("resolveGhBinary = %q, want %q", got, fakeGh)
	}
	if got := readGhToken(); got != "gho_fake_token" {
		t.Fatalf("readGhToken = %q", got)
	}
}

func TestSetStarUsesStarredEndpoint(t *testing.T) {
	var methods []string
	var path, auth string
	svc, _ := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		path = r.URL.Path
		auth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	})
	if err := svc.SetStar(context.Background(), "acme/rocket", true); err != nil {
		t.Fatalf("SetStar true: %v", err)
	}
	if err := svc.SetStar(context.Background(), "acme/rocket", false); err != nil {
		t.Fatalf("SetStar false: %v", err)
	}
	if len(methods) != 2 || methods[0] != http.MethodPut || methods[1] != http.MethodDelete {
		t.Errorf("methods = %v", methods)
	}
	if path != "/user/starred/acme/rocket" || auth != "Bearer test-token" {
		t.Errorf("path = %q auth = %q", path, auth)
	}
	if err := svc.SetStar(context.Background(), "../bad", true); err == nil {
		t.Error("invalid repo should be rejected before the request")
	}
	if err := svc.SetStar(context.Background(), "acme/rocket/extra", true); err == nil {
		t.Error("nested repo path should be rejected")
	}
}

func TestStarredReturnsCardsAndHasMore(t *testing.T) {
	var gotPath string
	svc, _ := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/user/starred") {
			gotPath = r.URL.RequestURI()
			w.Header().Set("Link", `<https://api.github.com/user/starred?page=2>; rel="next"`)
			_, _ = w.Write([]byte(`[{
				"id": 42,
				"full_name": "excalidraw/excalidraw",
				"name": "excalidraw",
				"html_url": "https://github.com/excalidraw/excalidraw",
				"description": "Virtual whiteboard for sketching hand-drawn like diagrams",
				"language": "TypeScript",
				"stargazers_count": 95000,
				"forks_count": 9000,
				"open_issues_count": 120,
				"topics": ["diagram", "flowchart"],
				"created_at": "2020-01-01T00:00:00Z",
				"pushed_at": "2026-12-17T00:00:00Z",
				"updated_at": "2026-12-17T00:00:00Z",
				"owner": {"login": "excalidraw", "avatar_url": "https://avatars.githubusercontent.com/u/1?v=4"}
			}]`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	svc.token = "test-token"

	resp := svc.Starred(context.Background(), 1, 20, false)
	if !resp.Authenticated || resp.Error != "" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if !strings.Contains(gotPath, "/user/starred?sort=created&direction=desc&per_page=20&page=1") {
		t.Errorf("path = %q", gotPath)
	}
	if !resp.HasMore || len(resp.Items) != 1 {
		t.Fatalf("hasMore=%v len=%d", resp.HasMore, len(resp.Items))
	}
	if resp.Items[0].FullName != "excalidraw/excalidraw" {
		t.Errorf("card = %+v", resp.Items[0])
	}
}

func TestStarredRequiresAuth(t *testing.T) {
	svc := New()
	svc.SetUseGhCLI(false)
	resp := svc.Starred(context.Background(), 1, 20, false)
	if resp.Authenticated || resp.Error == "" || len(resp.Items) != 0 {
		t.Errorf("unexpected unauth response: %+v", resp)
	}
}
