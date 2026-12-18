package github

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zalando/go-keyring"
)

const (
	browserFlowTTL        = 10 * time.Minute
	browserFlowResultTTL  = 5 * time.Minute
	browserFlowMaxPending = 16
)

var (
	// ErrBrowserFlowUnavailable means a Client ID or Client Secret is missing.
	ErrBrowserFlowUnavailable = errors.New("github browser flow is not configured")
	// ErrBrowserFlowState means the state is unknown, already cleaned up or expired.
	ErrBrowserFlowState = errors.New("github browser flow state is unknown or expired")
)

// BrowserFlowStart is returned when the app should open the system browser for
// GitHub's authorization-code page.
type BrowserFlowStart struct {
	State        string `json:"state"`
	AuthorizeURL string `json:"authorizeUrl"`
	ExpiresIn    int    `json:"expiresIn"`
}

type BrowserFlowPoll struct {
	Status  string `json:"status"` // pending | authenticated | error
	Login   string `json:"login,omitempty"`
	Error   string `json:"error,omitempty"`
	Warning string `json:"warning,omitempty"`
}

type browserFlow struct {
	verifier    string
	redirectURI string
	expiresAt   time.Time
	status      string
	login       string
	errorText   string
	warning     string
}

func (s *Service) currentTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// hasOAuthClientSecret lazily loads the write-only Client Secret from the
// system keychain. The secret never enters state.json or an API response.
func (s *Service) hasOAuthClientSecret() bool {
	s.secretMu.Lock()
	defer s.secretMu.Unlock()
	if !s.secretLoaded {
		s.secretLoaded = true
		if secret, err := keyringGet(keyringService, keyringClientSecretUser); err == nil {
			s.clientSecret = strings.TrimSpace(secret)
		}
	}
	return s.clientSecret != ""
}

func (s *Service) oauthClientSecret() string {
	s.secretMu.Lock()
	defer s.secretMu.Unlock()
	if !s.secretLoaded {
		s.secretLoaded = true
		if secret, err := keyringGet(keyringService, keyringClientSecretUser); err == nil {
			s.clientSecret = strings.TrimSpace(secret)
		}
	}
	return s.clientSecret
}

// SetOAuthClientSecret stores the locally supplied OAuth App secret in the
// system keychain. An empty value clears it.
func (s *Service) SetOAuthClientSecret(secret string) error {
	secret = strings.TrimSpace(secret)
	if len(secret) > 256 || strings.ContainsAny(secret, " \t\r\n") {
		return errors.New("OAuth Client Secret 格式不正确")
	}
	if secret != "" {
		if err := keyringSet(keyringService, keyringClientSecretUser, secret); err != nil {
			return fmt.Errorf("保存 GitHub Client Secret 到系统钥匙串失败: %w", err)
		}
	} else if err := keyringDelete(keyringService, keyringClientSecretUser); err != nil &&
		!errors.Is(err, keyring.ErrNotFound) && !errors.Is(err, keyring.ErrUnsupportedPlatform) {
		return fmt.Errorf("清除系统钥匙串里的 GitHub Client Secret 失败: %w", err)
	}
	s.secretMu.Lock()
	s.clientSecret = secret
	s.secretLoaded = true
	s.secretMu.Unlock()
	return nil
}

func randomURLToken(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (s *Service) cleanupBrowserFlowsLocked(now time.Time) {
	for key, flow := range s.browserFlows {
		if now.After(flow.expiresAt) {
			delete(s.browserFlows, key)
		}
	}
}

// StartBrowserFlow creates the authorization-code URL for the system browser.
// PKCE (S256) plus state bind the callback to this host; the Client Secret is
// only used server-side when exchanging the one-time code.
func (s *Service) StartBrowserFlow(_ context.Context, includePrivate bool, callbackBase string) (BrowserFlowStart, error) {
	clientID := s.oauthClientID()
	if clientID == "" || !s.hasOAuthClientSecret() {
		return BrowserFlowStart{}, ErrBrowserFlowUnavailable
	}
	verifier, err := randomURLToken(32)
	if err != nil {
		return BrowserFlowStart{}, err
	}
	state, err := randomURLToken(24)
	if err != nil {
		return BrowserFlowStart{}, err
	}
	challengeBytes := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(challengeBytes[:])
	redirectURI := strings.TrimRight(callbackBase, "/") + "/"
	scope := "read:user notifications"
	if includePrivate {
		scope += " repo"
	}
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("scope", scope)
	params.Set("state", state)
	params.Set("code_challenge", challenge)
	params.Set("code_challenge_method", "S256")
	authorizeURL := strings.TrimRight(s.oauthBase, "/") + "/login/oauth/authorize?" + params.Encode()

	now := s.currentTime()
	s.browserMu.Lock()
	if s.browserFlows == nil {
		s.browserFlows = make(map[string]*browserFlow)
	}
	s.cleanupBrowserFlowsLocked(now)
	if len(s.browserFlows) >= browserFlowMaxPending {
		s.browserMu.Unlock()
		return BrowserFlowStart{}, errors.New("too many pending GitHub sign-in attempts")
	}
	s.browserFlows[state] = &browserFlow{
		verifier:    verifier,
		redirectURI: redirectURI,
		expiresAt:   now.Add(browserFlowTTL),
		status:      "pending",
	}
	s.browserMu.Unlock()
	return BrowserFlowStart{
		State:        state,
		AuthorizeURL: authorizeURL,
		ExpiresIn:    int(browserFlowTTL / time.Second),
	}, nil
}

// PollBrowserFlow reports the pending result for a browser sign-in state.
func (s *Service) PollBrowserFlow(state string) (BrowserFlowPoll, error) {
	state = strings.TrimSpace(state)
	now := s.currentTime()
	s.browserMu.Lock()
	defer s.browserMu.Unlock()
	flow, ok := s.browserFlows[state]
	if !ok {
		return BrowserFlowPoll{}, ErrBrowserFlowState
	}
	if now.After(flow.expiresAt) {
		delete(s.browserFlows, state)
		return BrowserFlowPoll{Status: "error", Error: "授权超时，请重新开始。"}, nil
	}
	return browserFlowPoll(flow), nil
}

func browserFlowPoll(flow *browserFlow) BrowserFlowPoll {
	status := flow.status
	if status == "exchanging" {
		status = "pending"
	}
	return BrowserFlowPoll{Status: status, Login: flow.login, Error: flow.errorText, Warning: flow.warning}
}

func browserOAuthErrorMessage(code string) string {
	switch code {
	case "access_denied":
		return "你取消了 GitHub 授权。"
	case "bad_verification_code", "expired_token":
		return "授权码无效或已过期，请重试。"
	case "incorrect_client_credentials", "unauthorized_client":
		return "OAuth App Client ID 或 Client Secret 无效。"
	default:
		return "GitHub 登录失败。"
	}
}

// CompleteBrowserFlow redeems the one-time authorization code from the
// loopback callback. Only the host calls it with the validated state; the
// Client Secret stays in the keychain and only travels to GitHub's token
// endpoint.
func (s *Service) CompleteBrowserFlow(ctx context.Context, state, code, oauthError string) (BrowserFlowPoll, error) {
	state = strings.TrimSpace(state)
	code = strings.TrimSpace(code)
	oauthError = strings.TrimSpace(oauthError)
	now := s.currentTime()

	s.browserMu.Lock()
	flow, ok := s.browserFlows[state]
	if !ok {
		s.browserMu.Unlock()
		return BrowserFlowPoll{}, ErrBrowserFlowState
	}
	if now.After(flow.expiresAt) {
		delete(s.browserFlows, state)
		s.browserMu.Unlock()
		return BrowserFlowPoll{Status: "error", Error: "授权超时，请重新开始。"}, nil
	}
	if flow.status != "pending" {
		result := browserFlowPoll(flow)
		s.browserMu.Unlock()
		return result, nil
	}
	if oauthError != "" || code == "" {
		flow.status = "error"
		flow.errorText = browserOAuthErrorMessage(oauthError)
		flow.expiresAt = now.Add(browserFlowResultTTL)
		result := browserFlowPoll(flow)
		s.browserMu.Unlock()
		return result, nil
	}
	flow.status = "exchanging"
	verifier := flow.verifier
	redirectURI := flow.redirectURI
	s.browserMu.Unlock()

	fail := func(message string) (BrowserFlowPoll, error) {
		s.browserMu.Lock()
		if current, exists := s.browserFlows[state]; exists {
			current.status = "error"
			current.errorText = message
			current.expiresAt = s.currentTime().Add(browserFlowResultTTL)
			result := browserFlowPoll(current)
			s.browserMu.Unlock()
			return result, nil
		}
		s.browserMu.Unlock()
		return BrowserFlowPoll{Status: "error", Error: message}, nil
	}

	clientID := s.oauthClientID()
	clientSecret := s.oauthClientSecret()
	if clientID == "" || clientSecret == "" {
		return fail("GitHub 登录失败。")
	}
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("code_verifier", verifier)
	form.Set("grant_type", "authorization_code")
	var payload struct {
		AccessToken      string `json:"access_token"`
		TokenType        string `json:"token_type"`
		Scope            string `json:"scope"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := s.oauthPost(ctx, "/login/oauth/access_token", form, &payload); err != nil {
		return fail(browserOAuthErrorMessage(payload.Error))
	}
	if payload.Error != "" {
		return fail(browserOAuthErrorMessage(payload.Error))
	}
	token := strings.TrimSpace(payload.AccessToken)
	if token == "" {
		return fail("GitHub 登录失败。")
	}

	s.authMu.Lock()
	s.userToken = token
	s.userLoaded = true
	s.authSource = "keychain"
	s.authMu.Unlock()
	s.clearProfileCache()
	s.clearFollowingDiscoverCache()
	warning := ""
	if err := keyringSet(keyringService, keyringUser, token); err != nil {
		warning = "系统钥匙串不可用，登录仅在本次会话有效。"
	}

	login := ""
	var viewer struct {
		Login string `json:"login"`
	}
	if _, err := s.apiRequest(ctx, http.MethodGet, "/user", nil, &viewer); err == nil {
		login = strings.TrimSpace(viewer.Login)
	}

	s.browserMu.Lock()
	if current, exists := s.browserFlows[state]; exists {
		current.status = "authenticated"
		current.login = login
		current.warning = warning
		current.errorText = ""
		current.expiresAt = s.currentTime().Add(browserFlowResultTTL)
		result := browserFlowPoll(current)
		s.browserMu.Unlock()
		return result, nil
	}
	s.browserMu.Unlock()
	return BrowserFlowPoll{Status: "authenticated", Login: login, Warning: warning}, nil
}
