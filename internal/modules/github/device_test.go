package github

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

func stubKeyring(t *testing.T) map[string]string {
	t.Helper()
	store := map[string]string{}
	oldGet, oldSet, oldDelete := keyringGet, keyringSet, keyringDelete
	keyringGet = func(service, user string) (string, error) {
		value, ok := store[service+"|"+user]
		if !ok {
			return "", keyring.ErrNotFound
		}
		return value, nil
	}
	keyringSet = func(service, user, value string) error {
		store[service+"|"+user] = value
		return nil
	}
	keyringDelete = func(service, user string) error {
		key := service + "|" + user
		if _, ok := store[key]; !ok {
			return keyring.ErrNotFound
		}
		delete(store, key)
		return nil
	}
	t.Cleanup(func() {
		keyringGet, keyringSet, keyringDelete = oldGet, oldSet, oldDelete
	})
	return store
}

func TestDeviceFlowPendingThenAuthenticated(t *testing.T) {
	store := stubKeyring(t)
	polls := 0
	oauth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/login/device/code":
			if r.Form.Get("client_id") != "client-id" {
				t.Errorf("client_id = %q", r.Form.Get("client_id"))
			}
			if r.Form.Get("scope") != "read:user notifications repo" {
				t.Errorf("scope = %q", r.Form.Get("scope"))
			}
			_, _ = w.Write([]byte(`{"device_code":"dev-1","user_code":"ABCD-EFGH","verification_uri":"https://github.com/login/device","expires_in":900,"interval":5}`))
		case "/login/oauth/access_token":
			if r.Form.Get("device_code") != "dev-1" {
				t.Errorf("device_code = %q", r.Form.Get("device_code"))
			}
			polls++
			if polls == 1 {
				_, _ = w.Write([]byte(`{"error":"authorization_pending","error_description":"pending"}`))
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"test-access-token","token_type":"bearer","scope":"read:user notifications repo"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer oauth.Close()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-access-token" {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"login":"octocat"}`))
	}))
	defer api.Close()

	svc := &Service{
		apiBase:   api.URL,
		oauthBase: oauth.URL,
		client:    oauth.Client(),
		clientID:  "client-id",
		now:       time.Now,
	}
	code, err := svc.StartDeviceFlow(t.Context(), true)
	if err != nil {
		t.Fatalf("StartDeviceFlow: %v", err)
	}
	if code.UserCode != "ABCD-EFGH" || code.DeviceCode != "dev-1" || code.Interval != 5 {
		t.Fatalf("device code = %+v", code)
	}

	pending, err := svc.PollDeviceFlow(t.Context(), code.DeviceCode)
	if err != nil {
		t.Fatalf("first poll: %v", err)
	}
	if pending.Status != "pending" {
		t.Fatalf("pending status = %+v", pending)
	}
	if _, found := store[keyringService+"|"+keyringUser]; found {
		t.Fatal("token must not be stored while authorization is pending")
	}

	done, err := svc.PollDeviceFlow(t.Context(), code.DeviceCode)
	if err != nil {
		t.Fatalf("second poll: %v", err)
	}
	if done.Status != "authenticated" || done.Login != "octocat" {
		t.Fatalf("authenticated = %+v", done)
	}
	if got := store[keyringService+"|"+keyringUser]; got != "test-access-token" {
		t.Errorf("stored token = %q", got)
	}
	if got := svc.authToken(); got != "test-access-token" {
		t.Errorf("authToken = %q", got)
	}
	if got := svc.AuthSource(); got != "keychain" {
		t.Errorf("AuthSource = %q, want keychain", got)
	}

	if err := svc.Logout(t.Context()); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, found := store[keyringService+"|"+keyringUser]; found {
		t.Error("keyring token still present after Logout")
	}
	if svc.useGhCLI {
		t.Error("Logout should suppress gh CLI fallback")
	}
	if got := svc.authToken(); got != "" {
		t.Errorf("authToken after Logout = %q, want empty", got)
	}
	if got := svc.AuthSource(); got != "none" {
		t.Errorf("AuthSource after Logout = %q, want none", got)
	}
}

func TestAuthSourceEnvSurvivesLogout(t *testing.T) {
	stubKeyring(t)
	svc := &Service{token: "env-token", useGhCLI: true}
	if got := svc.authToken(); got != "env-token" {
		t.Fatalf("authToken = %q", got)
	}
	if got := svc.AuthSource(); got != "env" {
		t.Fatalf("AuthSource = %q, want env", got)
	}
	if err := svc.Logout(t.Context()); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if got := svc.authToken(); got != "env-token" {
		t.Fatalf("env authToken after Logout = %q", got)
	}
	if got := svc.AuthSource(); got != "env" {
		t.Fatalf("AuthSource after Logout = %q, want env", got)
	}
}

func TestDeviceFlowUnconfigured(t *testing.T) {
	stubKeyring(t)
	svc := &Service{}
	if _, err := svc.StartDeviceFlow(t.Context(), false); !errors.Is(err, ErrDeviceFlowUnconfigured) {
		t.Fatalf("StartDeviceFlow err = %v", err)
	}
	if _, err := svc.PollDeviceFlow(t.Context(), "dev"); !errors.Is(err, ErrDeviceFlowUnconfigured) {
		t.Fatalf("PollDeviceFlow err = %v", err)
	}
	if svc.AuthOptions().DeviceFlow {
		t.Error("DeviceFlow should be false without a client ID")
	}
}

func TestDeviceFlowErrorMapping(t *testing.T) {
	oauth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":"slow_down","error_description":"slow down","interval":10}`))
	}))
	defer oauth.Close()
	svc := &Service{oauthBase: oauth.URL, client: oauth.Client(), clientID: "client-id"}
	result, err := svc.PollDeviceFlow(t.Context(), "dev-1")
	if err != nil {
		t.Fatalf("PollDeviceFlow: %v", err)
	}
	if result.Status != "slow_down" || result.Interval != 10 {
		t.Errorf("result = %+v", result)
	}
}

func TestSetOAuthClientIDSavedOverridesEnvAndEmptyFallsBack(t *testing.T) {
	svc := &Service{envClientID: "env-client", clientID: "env-client"}
	if !svc.AuthOptions().DeviceFlow {
		t.Fatal("env client ID should enable Device Flow")
	}
	svc.SetOAuthClientID("saved-client")
	if got := svc.oauthClientID(); got != "saved-client" {
		t.Fatalf("saved client ID = %q", got)
	}
	svc.SetOAuthClientID("  ")
	if got := svc.oauthClientID(); got != "env-client" {
		t.Fatalf("cleared client ID should restore env default, got %q", got)
	}

	bare := &Service{}
	bare.SetOAuthClientID("saved-only")
	if !bare.AuthOptions().DeviceFlow {
		t.Fatal("saved client ID should enable Device Flow without env")
	}
	bare.SetOAuthClientID("")
	if bare.AuthOptions().DeviceFlow {
		t.Fatal("clearing without env should disable Device Flow")
	}
}

func TestNewUsesBuiltInDefaultOAuthClientID(t *testing.T) {
	t.Setenv("REDCAT_GITHUB_CLIENT_ID", "")
	svc := New()
	if got := svc.oauthClientID(); got != defaultOAuthClientID {
		t.Fatalf("default client ID = %q, want %q", got, defaultOAuthClientID)
	}
	if !svc.AuthOptions().DeviceFlow {
		t.Fatal("New() should enable Device Flow out of the box")
	}

	t.Setenv("REDCAT_GITHUB_CLIENT_ID", "custom-env-client")
	custom := New()
	if got := custom.oauthClientID(); got != "custom-env-client" {
		t.Fatalf("env override client ID = %q, want custom-env-client", got)
	}
}
