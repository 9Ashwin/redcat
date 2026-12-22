package host

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	gh "github.com/9Ashwin/redcat/internal/modules/github"
)

type fakeDiscoverer struct {
	requests []gh.DiscoverRequest
	response gh.DiscoverResponse
	err      error
}

func (f *fakeDiscoverer) Discover(_ context.Context, req gh.DiscoverRequest) (gh.DiscoverResponse, error) {
	f.requests = append(f.requests, req)
	return f.response, f.err
}

func localRequest(t *testing.T, method, target string, body io.Reader) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, body)
	req.Host = "127.0.0.1:7788"
	return req
}

func testServer(t *testing.T, opts Options) http.Handler {
	t.Helper()
	if opts.Github == nil {
		opts.Github = &fakeDiscoverer{}
	}
	return New(opts).Handler()
}

func decodeError(t *testing.T, body string) (code, message string) {
	t.Helper()
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("decode error body: %v (%s)", err, body)
	}
	return payload.Error.Code, payload.Error.Message
}

func TestRejectsNonLoopbackHost(t *testing.T) {
	h := testServer(t, Options{})
	req := httptest.NewRequestWithContext(t.Context(), "GET", "/api/health", nil) // Host: example.com
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	code, _ := decodeError(t, rec.Body.String())
	if code != "invalid_host" {
		t.Errorf("code = %q", code)
	}
}

func TestHealth(t *testing.T) {
	h := testServer(t, Options{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/api/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got struct {
		OK      bool   `json:"ok"`
		Service string `json:"service"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.OK || got.Service != "redcat" || got.Version == "" {
		t.Errorf("health = %+v", got)
	}
}

func TestDiscoverPassesNormalizedParams(t *testing.T) {
	fake := &fakeDiscoverer{response: gh.DiscoverResponse{Window: "3d", Channel: "AI", Page: 2, Limit: 10, Total: 1, Cards: []gh.Card{{
		ID: "acme/rocket", FullName: "acme/rocket", Owner: "acme", RepoName: "rocket",
		URL: "https://github.com/acme/rocket", Stars: 10,
	}}}}
	h := testServer(t, Options{Github: fake})

	q := url.Values{}
	q.Set("window", "3d")
	q.Set("channel", "AI")
	q.Set("language", "Go")
	q.Set("q", "cli tool")
	q.Set("page", "2")
	q.Set("limit", "10")
	q.Set("refresh", "1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/api/github/discover?"+q.Encode(), nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if len(fake.requests) != 1 {
		t.Fatalf("requests = %d", len(fake.requests))
	}
	got := fake.requests[0]
	if got.Window != "3d" || got.Channel != "AI" || got.Language != "Go" || got.Search != "cli tool" {
		t.Errorf("request = %+v", got)
	}
	if got.Page != 2 || got.Limit != 10 || !got.Refresh {
		t.Errorf("request paging = %+v", got)
	}
	var out gh.DiscoverResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Cards) != 1 || out.Cards[0].ID != "acme/rocket" {
		t.Errorf("response = %+v", out)
	}
}

func TestDiscoverDefaultsAndRejectsBadFilters(t *testing.T) {
	fake := &fakeDiscoverer{}
	h := testServer(t, Options{Github: fake})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/api/github/discover", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("default status = %d", rec.Code)
	}
	if len(fake.requests) != 1 || fake.requests[0].Window != "24h" || fake.requests[0].Channel != "推荐" || fake.requests[0].Page != 1 || fake.requests[0].Limit != 24 {
		t.Errorf("defaults = %+v", fake.requests)
	}

	for _, path := range []string{
		"/api/github/discover?window=30d",
		"/api/github/discover?channel=nope",
		"/api/github/discover?page=0",
		"/api/github/discover?limit=999",
	} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(t, "GET", path, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s status = %d body=%s", path, rec.Code, rec.Body.String())
		}
		code, _ := decodeError(t, rec.Body.String())
		if code == "" {
			t.Errorf("%s missing error code", path)
		}
	}
}

func TestDiscoverMapsUpstreamErrors(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		wantCode int
		wantKey  string
	}{
		{"rate limit", &gh.APIError{StatusCode: http.StatusForbidden, RateLimited: true, Message: "API rate limit exceeded"}, http.StatusTooManyRequests, "rate_limited"},
		{"deadline", context.DeadlineExceeded, http.StatusGatewayTimeout, "timeout"},
		{"bad query", &gh.APIError{StatusCode: http.StatusUnprocessableEntity, Message: "Validation Failed"}, http.StatusBadRequest, "github_bad_query"},
		{"upstream", &gh.APIError{StatusCode: http.StatusBadGateway, Message: "boom"}, http.StatusBadGateway, "github_upstream"},
		{"unknown", errors.New("boom"), http.StatusBadGateway, "github_unavailable"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := testServer(t, Options{Github: &fakeDiscoverer{err: tc.err}})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, localRequest(t, "GET", "/api/github/discover", nil))
			if rec.Code != tc.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantCode)
			}
			code, message := decodeError(t, rec.Body.String())
			if code != tc.wantKey || message == "" {
				t.Errorf("error = %s %q", code, message)
			}
		})
	}
}

func TestTokenGate(t *testing.T) {
	h := testServer(t, Options{Token: "s3cret"})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/api/health", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token status = %d", rec.Code)
	}
	code, _ := decodeError(t, rec.Body.String())
	if code != "unauthorized" {
		t.Errorf("code = %q", code)
	}

	req := localRequest(t, "GET", "/api/health", nil)
	req.Header.Set("Authorization", "Bearer s3cret")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("good token status = %d", rec.Code)
	}
}

func TestStaticSPAFallback(t *testing.T) {
	static := fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><div id=root></div>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	h := testServer(t, Options{Static: static})

	cases := []struct {
		path       string
		wantStatus int
		wantBody   string
	}{
		{"/", 200, "id=root"},
		{"/some/route", 200, "id=root"},
		{"/assets/app.js", 200, "console.log(1)"},
		{"/api/nope", 404, "not_found"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(t, "GET", tc.path, nil))
		if rec.Code != tc.wantStatus || !strings.Contains(rec.Body.String(), tc.wantBody) {
			t.Errorf("%s -> %d %q", tc.path, rec.Code, rec.Body.String())
		}
	}
	if ct := httptest.NewRecorder(); true {
		h.ServeHTTP(ct, localRequest(t, "GET", "/assets/app.js", nil))
		if !strings.Contains(ct.Header().Get("Content-Type"), "javascript") {
			t.Errorf("content-type = %q", ct.Header().Get("Content-Type"))
		}
	}
}

func TestStartServesOnLoopbackWithToken(t *testing.T) {
	running, err := Start(StartOptions{Token: "tok", Github: &fakeDiscoverer{}})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() { _ = running.Close() })
	if !strings.HasPrefix(running.Addr, "127.0.0.1:") {
		t.Errorf("addr = %q", running.Addr)
	}
	if !strings.Contains(running.URL, "token=tok") {
		t.Errorf("url = %q", running.URL)
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, strings.Split(running.URL, "?")[0]+"api/health", nil)
	if err != nil {
		t.Fatalf("new health request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer tok")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET health: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), `"ok":true`) {
		t.Errorf("health = %d %s", res.StatusCode, body)
	}
	if err := running.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}

type fakeStarredPersonal struct {
	gotPage  int
	gotLimit int
	resp     gh.StarredResponse
}

func (f *fakeStarredPersonal) Profile(context.Context, bool) gh.Profile { return gh.Profile{} }
func (f *fakeStarredPersonal) Notifications(context.Context, int, bool) gh.NotificationsResponse {
	return gh.NotificationsResponse{}
}
func (f *fakeStarredPersonal) MarkRead(context.Context, string) error { return nil }
func (f *fakeStarredPersonal) MarkAllRead(context.Context) error      { return nil }
func (f *fakeStarredPersonal) Pulls(context.Context, string, bool) gh.PullsResponse {
	return gh.PullsResponse{}
}
func (f *fakeStarredPersonal) Issues(context.Context, string, bool) gh.IssuesResponse {
	return gh.IssuesResponse{}
}
func (f *fakeStarredPersonal) Repos(context.Context, bool) gh.ReposResponse {
	return gh.ReposResponse{}
}
func (f *fakeStarredPersonal) Starred(_ context.Context, page, limit int, _ bool) gh.StarredResponse {
	f.gotPage = page
	f.gotLimit = limit
	return f.resp
}

func TestStarredEndpoint(t *testing.T) {
	fake := &fakeStarredPersonal{
		resp: gh.StarredResponse{
			Authenticated: true,
			Page:          2,
			Limit:         12,
			HasMore:       true,
			Items:         []gh.Card{{ID: "acme/flow", FullName: "acme/flow", RepoName: "flow", Owner: "acme", URL: "https://github.com/acme/flow"}},
		},
	}
	h := testServer(t, Options{Personal: fake})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/api/github/starred?page=2&limit=12", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
	}
	if fake.gotPage != 2 || fake.gotLimit != 12 {
		t.Errorf("got page=%d limit=%d", fake.gotPage, fake.gotLimit)
	}
	var got gh.StarredResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !got.Authenticated || !got.HasMore || len(got.Items) != 1 || got.Items[0].FullName != "acme/flow" {
		t.Errorf("got = %+v", got)
	}
}
