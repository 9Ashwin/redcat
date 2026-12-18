package github

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestBrowserFlowAuthorizationCodePKCEAndSecretKeychain(t *testing.T) {
	store := stubKeyring(t)
	var tokenRequests int
	var challenge string
	oauth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/login/oauth/access_token" {
			http.NotFound(w, r)
			return
		}
		tokenRequests++
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		if r.Form.Get("client_id") != "client-id" || r.Form.Get("client_secret") != "client-secret" {
			t.Errorf("client credentials = %q / %q", r.Form.Get("client_id"), r.Form.Get("client_secret"))
		}
		if r.Form.Get("code") != "auth-code-123" || r.Form.Get("grant_type") != "authorization_code" {
			t.Errorf("code grant = %q / %q", r.Form.Get("code"), r.Form.Get("grant_type"))
		}
		if r.Form.Get("redirect_uri") != "http://127.0.0.1:43210/" {
			t.Errorf("redirect_uri = %q", r.Form.Get("redirect_uri"))
		}
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if got := base64.RawURLEncoding.EncodeToString(sum[:]); got != challenge {
			t.Errorf("code_verifier does not match code_challenge: got %q, challenge %q", got, challenge)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"browser-token","token_type":"bearer","scope":"read:user notifications repo"}`))
	}))
	defer oauth.Close()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user" || r.Header.Get("Authorization") != "Bearer browser-token" {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"login": "octocat"})
	}))
	defer api.Close()

	svc := &Service{
		apiBase:   api.URL,
		oauthBase: oauth.URL,
		client:    oauth.Client(),
		now:       time.Now,
	}
	svc.SetOAuthClientID("client-id")
	if svc.AuthOptions().BrowserFlow || svc.AuthOptions().HasClientSecret {
		t.Fatal("browser flow should be unavailable before the Client Secret is saved")
	}
	if _, err := svc.StartBrowserFlow(t.Context(), false, "http://127.0.0.1:43210"); !errors.Is(err, ErrBrowserFlowUnavailable) {
		t.Fatalf("StartBrowserFlow without secret = %v", err)
	}
	if err := svc.SetOAuthClientSecret("client-secret"); err != nil {
		t.Fatalf("SetOAuthClientSecret: %v", err)
	}
	if got := store[keyringService+"|"+keyringClientSecretUser]; got != "client-secret" {
		t.Errorf("client secret should live in keychain, got %q", got)
	}
	options := svc.AuthOptions()
	if !options.DeviceFlow || !options.BrowserFlow || !options.HasClientSecret {
		t.Fatalf("options = %+v", options)
	}

	start, err := svc.StartBrowserFlow(t.Context(), true, "http://127.0.0.1:43210")
	if err != nil {
		t.Fatalf("StartBrowserFlow: %v", err)
	}
	if start.State == "" || start.ExpiresIn != 600 {
		t.Fatalf("start = %+v", start)
	}
	parsed, err := url.Parse(start.AuthorizeURL)
	if err != nil {
		t.Fatalf("parse authorize URL: %v", err)
	}
	if parsed.Path != "/login/oauth/authorize" {
		t.Errorf("authorize path = %q", parsed.Path)
	}
	q := parsed.Query()
	if q.Get("client_id") != "client-id" || q.Get("redirect_uri") != "http://127.0.0.1:43210/" {
		t.Errorf("authorize params = %v", q)
	}
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		t.Errorf("PKCE params missing: %v", q)
	}
	challenge = q.Get("code_challenge")
	if q.Get("state") != start.State || !strings.Contains(q.Get("scope"), "repo") {
		t.Errorf("state/scope params = %v", q)
	}
	if strings.Contains(start.AuthorizeURL, "client-secret") {
		t.Error("Client Secret must never appear in the authorize URL")
	}

	if pending, err := svc.PollBrowserFlow(start.State); err != nil || pending.Status != "pending" {
		t.Fatalf("pending poll = %+v, %v", pending, err)
	}
	done, err := svc.CompleteBrowserFlow(t.Context(), start.State, "auth-code-123", "")
	if err != nil {
		t.Fatalf("CompleteBrowserFlow: %v", err)
	}
	if done.Status != "authenticated" || done.Login != "octocat" {
		t.Fatalf("complete = %+v", done)
	}
	if tokenRequests != 1 {
		t.Fatalf("token requests = %d, want 1", tokenRequests)
	}
	if got := store[keyringService+"|"+keyringUser]; got != "browser-token" {
		t.Errorf("access token should be stored in keychain, got %q", got)
	}
	if got := svc.authToken(); got != "browser-token" {
		t.Errorf("authToken = %q", got)
	}
	if got := svc.AuthSource(); got != "keychain" {
		t.Errorf("AuthSource = %q, want keychain", got)
	}
	if polled, err := svc.PollBrowserFlow(start.State); err != nil || polled.Status != "authenticated" || polled.Login != "octocat" {
		t.Fatalf("polled = %+v, %v", polled, err)
	}
	// A duplicate callback must not redeem the one-time code twice.
	if again, err := svc.CompleteBrowserFlow(t.Context(), start.State, "auth-code-123", ""); err != nil || again.Status != "authenticated" {
		t.Fatalf("replay complete = %+v, %v", again, err)
	}
	if tokenRequests != 1 {
		t.Fatalf("token requests after replay = %d, want 1", tokenRequests)
	}
	if err := svc.SetOAuthClientSecret(""); err != nil {
		t.Fatalf("clear secret: %v", err)
	}
	if _, found := store[keyringService+"|"+keyringClientSecretUser]; found {
		t.Error("client secret still present after clear")
	}
	if svc.AuthOptions().BrowserFlow || svc.AuthOptions().HasClientSecret {
		t.Error("BrowserFlow should be false after clearing the secret")
	}
}

func TestBrowserFlowDeniedExpiredAndUnknownState(t *testing.T) {
	stubKeyring(t)
	now := time.Now()
	svc := &Service{oauthBase: "https://github.com", client: &http.Client{}, now: func() time.Time { return now }}
	svc.SetOAuthClientID("client-id")
	if err := svc.SetOAuthClientSecret("client-secret"); err != nil {
		t.Fatalf("SetOAuthClientSecret: %v", err)
	}
	start, err := svc.StartBrowserFlow(t.Context(), false, "http://127.0.0.1:5555")
	if err != nil {
		t.Fatalf("StartBrowserFlow: %v", err)
	}
	denied, err := svc.CompleteBrowserFlow(t.Context(), start.State, "", "access_denied")
	if err != nil {
		t.Fatalf("denied CompleteBrowserFlow: %v", err)
	}
	if denied.Status != "error" || denied.Error != "你取消了 GitHub 授权。" {
		t.Fatalf("denied = %+v", denied)
	}
	if _, err := svc.PollBrowserFlow("no-such-state"); !errors.Is(err, ErrBrowserFlowState) {
		t.Fatalf("unknown state err = %v", err)
	}
	if _, err := svc.CompleteBrowserFlow(t.Context(), "no-such-state", "code", ""); !errors.Is(err, ErrBrowserFlowState) {
		t.Fatalf("unknown complete err = %v", err)
	}

	expired, err := svc.StartBrowserFlow(t.Context(), false, "http://127.0.0.1:5555")
	if err != nil {
		t.Fatalf("second StartBrowserFlow: %v", err)
	}
	now = now.Add(browserFlowTTL + time.Second)
	poll, err := svc.PollBrowserFlow(expired.State)
	if err != nil {
		t.Fatalf("expired poll: %v", err)
	}
	if poll.Status != "error" || poll.Error == "" {
		t.Fatalf("expired poll = %+v", poll)
	}
}

func TestBrowserFlowRejectsBadSecretFormat(t *testing.T) {
	stubKeyring(t)
	svc := &Service{}
	for _, bad := range []string{"has space", "line\nbreak", strings.Repeat("x", 257)} {
		if err := svc.SetOAuthClientSecret(bad); err == nil {
			t.Errorf("SetOAuthClientSecret(%q) should fail", bad)
		}
	}
	if err := svc.SetOAuthClientSecret("valid-secret-123"); err != nil {
		t.Fatalf("valid secret rejected: %v", err)
	}
}
