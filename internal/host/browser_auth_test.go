package host

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	gh "github.com/9Ashwin/redcat/internal/modules/github"
)

type fakeBrowserAuth struct {
	secret   string
	base     string
	state    string
	complete bool
}

func (f *fakeBrowserAuth) AuthOptions() gh.AuthOptions {
	return gh.AuthOptions{DeviceFlow: true, BrowserFlow: f.secret != "", HasClientSecret: f.secret != ""}
}
func (f *fakeBrowserAuth) StartDeviceFlow(context.Context, bool) (gh.DeviceCode, error) {
	return gh.DeviceCode{}, nil
}
func (f *fakeBrowserAuth) PollDeviceFlow(context.Context, string) (gh.DevicePoll, error) {
	return gh.DevicePoll{Status: "pending"}, nil
}
func (f *fakeBrowserAuth) Logout(context.Context) error { return nil }
func (f *fakeBrowserAuth) SetOAuthClientSecret(secret string) error {
	f.secret = secret
	return nil
}
func (f *fakeBrowserAuth) StartBrowserFlow(_ context.Context, _ bool, base string) (gh.BrowserFlowStart, error) {
	if f.secret == "" {
		return gh.BrowserFlowStart{}, gh.ErrBrowserFlowUnavailable
	}
	f.base = base
	f.state = "browser-state"
	return gh.BrowserFlowStart{State: f.state, AuthorizeURL: "https://github.com/login/oauth/authorize?state=" + f.state, ExpiresIn: 600}, nil
}
func (f *fakeBrowserAuth) CompleteBrowserFlow(_ context.Context, state, code, oauthError string) (gh.BrowserFlowPoll, error) {
	if state != f.state {
		return gh.BrowserFlowPoll{}, gh.ErrBrowserFlowState
	}
	if oauthError != "" || code == "" {
		return gh.BrowserFlowPoll{Status: "error", Error: "你取消了 GitHub 授权。"}, nil
	}
	f.complete = true
	return gh.BrowserFlowPoll{Status: "authenticated", Login: "octocat"}, nil
}
func (f *fakeBrowserAuth) PollBrowserFlow(state string) (gh.BrowserFlowPoll, error) {
	if state != f.state {
		return gh.BrowserFlowPoll{}, gh.ErrBrowserFlowState
	}
	if f.complete {
		return gh.BrowserFlowPoll{Status: "authenticated", Login: "octocat"}, nil
	}
	return gh.BrowserFlowPoll{Status: "pending"}, nil
}

func TestBrowserAuthEndpointsAndCallback(t *testing.T) {
	auth := &fakeBrowserAuth{}
	h := testServer(t, Options{Auth: auth, CallbackBase: "http://127.0.0.1:4321", State: NewStateStore("")})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/api/github/auth/options", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"browserFlow":false`) {
		t.Fatalf("initial options = %d %s", rec.Code, rec.Body.String())
	}

	// Saving a secret is write-only: the response only exposes booleans.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "PUT", "/api/github/auth/client-secret", strings.NewReader(`{"clientSecret":"super-secret-value"}`)))
	if rec.Code != 200 {
		t.Fatalf("PUT secret = %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"hasClientSecret":true`) || !strings.Contains(body, `"browserFlow":true`) {
		t.Fatalf("secret response = %s", body)
	}
	if strings.Contains(body, "super-secret-value") {
		t.Fatal("client secret was echoed back")
	}
	if auth.secret != "super-secret-value" {
		t.Fatalf("auth.secret = %q", auth.secret)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "PUT", "/api/github/auth/client-secret", strings.NewReader(`{"clientSecret":"bad secret"}`)))
	if rec.Code != 400 {
		t.Fatalf("invalid secret = %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "POST", "/api/github/auth/browser/start", strings.NewReader(`{"includePrivate":true}`)))
	if rec.Code != 200 {
		t.Fatalf("browser start = %d %s", rec.Code, rec.Body.String())
	}
	if auth.base != "http://127.0.0.1:4321" {
		t.Fatalf("callback base = %q", auth.base)
	}
	if !strings.Contains(rec.Body.String(), `"state":"browser-state"`) {
		t.Fatalf("start body = %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/api/github/auth/browser/status?state=browser-state", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"pending"`) {
		t.Fatalf("status pending = %d %s", rec.Code, rec.Body.String())
	}

	// The loopback callback is a top-level browser navigation, not token-gated API.
	gated := testServer(t, Options{Auth: auth, Token: "launch-token", State: NewStateStore("")})
	rec = httptest.NewRecorder()
	gated.ServeHTTP(rec, localRequest(t, "GET", "/?state=browser-state&code=auth-code", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "octocat") {
		t.Fatalf("callback = %d %s", rec.Code, rec.Body.String())
	}
	if !auth.complete {
		t.Fatal("callback did not complete the browser flow")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/api/github/auth/browser/status?state=browser-state", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"authenticated"`) {
		t.Fatalf("status authenticated = %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/?state=unknown&error=access_denied", nil))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "登录会话已失效") {
		t.Fatalf("bad callback = %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "GET", "/api/github/auth/browser/status?state=unknown", nil))
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), "browser_flow_expired") {
		t.Fatalf("unknown status = %d %s", rec.Code, rec.Body.String())
	}
}

func TestBrowserAuthUnavailableWithoutCapability(t *testing.T) {
	auth := &fakeBrowserAuth{}
	h := testServer(t, Options{Auth: auth, State: NewStateStore("")})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "POST", "/api/github/auth/browser/start", strings.NewReader(`{}`)))
	// fakeBrowserAuth supports browser flow, so an unconfigured secret gives 409.
	if rec.Code != 409 {
		t.Fatalf("start without secret = %d %s", rec.Code, rec.Body.String())
	}

	plain := &fakeAuthenticatorNoBrowser{}
	h = testServer(t, Options{Auth: plain, State: NewStateStore("")})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "PUT", "/api/github/auth/client-secret", strings.NewReader(`{"clientSecret":"x"}`)))
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("unsupported browser auth = %d %s", rec.Code, rec.Body.String())
	}
}

type fakeAuthenticatorNoBrowser struct{}

func (f *fakeAuthenticatorNoBrowser) AuthOptions() gh.AuthOptions { return gh.AuthOptions{} }
func (f *fakeAuthenticatorNoBrowser) StartDeviceFlow(context.Context, bool) (gh.DeviceCode, error) {
	return gh.DeviceCode{}, nil
}
func (f *fakeAuthenticatorNoBrowser) PollDeviceFlow(context.Context, string) (gh.DevicePoll, error) {
	return gh.DevicePoll{}, nil
}
func (f *fakeAuthenticatorNoBrowser) Logout(context.Context) error { return nil }

type ghToggleAuth struct {
	fakeAuthenticatorNoBrowser
	ghEnabled bool
}

func (a *ghToggleAuth) SetUseGhCLI(enabled bool) { a.ghEnabled = enabled }
func (a *ghToggleAuth) SetOAuthClientID(string)  {}

func TestStatePutAppliesGhCLIToggleAndClientID(t *testing.T) {
	auth := &ghToggleAuth{ghEnabled: true}
	h := testServer(t, Options{Auth: auth, State: NewStateStore(t.TempDir())})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "PUT", "/api/state", strings.NewReader(`{"githubDisableGhCli":true}`)))
	if rec.Code != 200 {
		t.Fatalf("PUT state = %d %s", rec.Code, rec.Body.String())
	}
	if auth.ghEnabled {
		t.Fatal("PUT githubDisableGhCli:true did not disable gh CLI fallback at runtime")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "PUT", "/api/state", strings.NewReader(`{"githubDisableGhCli":false}`)))
	if rec.Code != 200 || !auth.ghEnabled {
		t.Fatalf("re-enable gh CLI = code %d enabled %v", rec.Code, auth.ghEnabled)
	}
}
