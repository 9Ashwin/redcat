package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/zalando/go-keyring"
)

const (
	keyringService          = "app.redcat.desktop"
	keyringUser             = "github-oauth-token"
	keyringClientSecretUser = "github-oauth-client-secret"
)

// These are package variables so tests can substitute an in-memory keychain.
var (
	keyringGet    = keyring.Get
	keyringSet    = keyring.Set
	keyringDelete = keyring.Delete
)

// ErrDeviceFlowUnconfigured means the build has no public OAuth App Client ID.
var ErrDeviceFlowUnconfigured = errors.New("github device flow is not configured")

type AuthOptions struct {
	DeviceFlow      bool `json:"deviceFlow"`
	BrowserFlow     bool `json:"browserFlow"`
	HasClientSecret bool `json:"hasClientSecret"`
}

type DeviceCode struct {
	DeviceCode              string `json:"deviceCode"`
	UserCode                string `json:"userCode"`
	VerificationURI         string `json:"verificationUri"`
	VerificationURIComplete string `json:"verificationUriComplete,omitempty"`
	ExpiresIn               int    `json:"expiresIn"`
	Interval                int    `json:"interval"`
}

type DevicePoll struct {
	Status   string `json:"status"` // pending | slow_down | authenticated | error
	Login    string `json:"login,omitempty"`
	Interval int    `json:"interval,omitempty"`
	Error    string `json:"error,omitempty"`
	Warning  string `json:"warning,omitempty"`
}

func (s *Service) AuthOptions() AuthOptions {
	device := s.oauthClientID() != ""
	hasSecret := s.hasOAuthClientSecret()
	return AuthOptions{
		DeviceFlow:      device,
		BrowserFlow:     device && hasSecret,
		HasClientSecret: hasSecret,
	}
}

// SetOAuthClientID lets the host apply the public OAuth App Client ID saved in
// state.json without restarting. Empty restores the env-provided default.
func (s *Service) SetOAuthClientID(clientID string) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		clientID = strings.TrimSpace(s.envClientID)
	}
	s.authMu.Lock()
	s.clientID = clientID
	s.authMu.Unlock()
}

func (s *Service) oauthClientID() string {
	s.authMu.Lock()
	defer s.authMu.Unlock()
	return strings.TrimSpace(s.clientID)
}

func (s *Service) StartDeviceFlow(ctx context.Context, includePrivate bool) (DeviceCode, error) {
	clientID := s.oauthClientID()
	if clientID == "" {
		return DeviceCode{}, ErrDeviceFlowUnconfigured
	}
	scope := "read:user notifications"
	if includePrivate {
		scope += " repo"
	}
	var payload struct {
		DeviceCode              string `json:"device_code"`
		UserCode                string `json:"user_code"`
		VerificationURI         string `json:"verification_uri"`
		VerificationURIComplete string `json:"verification_uri_complete"`
		ExpiresIn               int    `json:"expires_in"`
		Interval                int    `json:"interval"`
		Error                   string `json:"error"`
		ErrorDescription        string `json:"error_description"`
	}
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("scope", scope)
	if err := s.oauthPost(ctx, "/login/device/code", form, &payload); err != nil {
		return DeviceCode{}, err
	}
	if payload.Error != "" {
		return DeviceCode{}, &APIError{StatusCode: http.StatusBadRequest, Message: deviceErrorMessage(payload.Error, payload.ErrorDescription)}
	}
	if payload.DeviceCode == "" || payload.UserCode == "" {
		return DeviceCode{}, errors.New("GitHub 没有返回设备验证码")
	}
	if payload.Interval <= 0 {
		payload.Interval = 5
	}
	return DeviceCode{
		DeviceCode:              payload.DeviceCode,
		UserCode:                payload.UserCode,
		VerificationURI:         payload.VerificationURI,
		VerificationURIComplete: payload.VerificationURIComplete,
		ExpiresIn:               payload.ExpiresIn,
		Interval:                payload.Interval,
	}, nil
}

func (s *Service) PollDeviceFlow(ctx context.Context, deviceCode string) (DevicePoll, error) {
	clientID := s.oauthClientID()
	if clientID == "" {
		return DevicePoll{}, ErrDeviceFlowUnconfigured
	}
	deviceCode = strings.TrimSpace(deviceCode)
	if deviceCode == "" {
		return DevicePoll{}, &APIError{StatusCode: http.StatusBadRequest, Message: "缺少 deviceCode"}
	}
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("device_code", deviceCode)
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")

	var payload struct {
		AccessToken      string `json:"access_token"`
		TokenType        string `json:"token_type"`
		Scope            string `json:"scope"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
		Interval         int    `json:"interval"`
	}
	if err := s.oauthPost(ctx, "/login/oauth/access_token", form, &payload); err != nil {
		return DevicePoll{Status: "error", Error: friendlyError(err)}, nil
	}
	if payload.AccessToken != "" {
		return s.finishDeviceLogin(ctx, payload.AccessToken), nil
	}
	switch payload.Error {
	case "authorization_pending":
		return DevicePoll{Status: "pending"}, nil
	case "slow_down":
		interval := payload.Interval
		if interval <= 0 {
			interval = 10
		}
		return DevicePoll{Status: "slow_down", Interval: interval}, nil
	case "expired_token":
		return DevicePoll{Status: "error", Error: "验证码已过期，请重新获取。"}, nil
	case "access_denied":
		return DevicePoll{Status: "error", Error: "你取消了 GitHub 授权。"}, nil
	default:
		message := deviceErrorMessage(payload.Error, payload.ErrorDescription)
		return DevicePoll{Status: "error", Error: message}, nil
	}
}

func (s *Service) finishDeviceLogin(ctx context.Context, token string) DevicePoll {
	token = strings.TrimSpace(token)
	s.authMu.Lock()
	s.userToken = token
	s.userLoaded = true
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
	return DevicePoll{Status: "authenticated", Login: login, Warning: warning}
}

func (s *Service) Logout(_ context.Context) error {
	s.authMu.Lock()
	s.userToken = ""
	s.userLoaded = true
	// An explicit sign-out must actually take effect even when the local gh
	// CLI still holds a token. The host persists this choice in state.json so
	// it survives a restart until gh sign-in is re-enabled or Device Flow
	// signs in again.
	s.useGhCLI = false
	s.ghToken = ""
	s.ghChecked = false
	s.authSource = ""
	s.authMu.Unlock()
	s.clearProfileCache()
	s.clearFollowingDiscoverCache()

	err := keyringDelete(keyringService, keyringUser)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) && !errors.Is(err, keyring.ErrUnsupportedPlatform) {
		return fmt.Errorf("删除系统钥匙串凭据失败: %w", err)
	}
	return nil
}

func (s *Service) oauthPost(ctx context.Context, path string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.oauthBase+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "redcat/0.1")

	res, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("github oauth request: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("github oauth response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		apiErr := &APIError{StatusCode: res.StatusCode}
		var problem struct {
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
			Message          string `json:"message"`
		}
		if json.Unmarshal(raw, &problem) == nil {
			apiErr.Message = scrubSecret(firstNonEmpty(problem.ErrorDescription, problem.Message, problem.Error))
		}
		if apiErr.Message == "" {
			apiErr.Message = "GitHub OAuth: " + res.Status
		}
		return apiErr
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("github oauth response is not JSON: %w", err)
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func deviceErrorMessage(code, description string) string {
	switch code {
	case "device_flow_disabled":
		return "这个 OAuth App 还没有启用 Device Flow。"
	case "unauthorized_client", "incorrect_client_credentials":
		return "OAuth App Client ID 无效。"
	case "unsupported_grant_type", "incorrect_device_code":
		return "GitHub 设备授权请求无效，请重新获取验证码。"
	case "":
		if desc := strings.TrimSpace(description); desc != "" {
			return scrubSecret(desc)
		}
		return "GitHub 登录失败。"
	default:
		if desc := strings.TrimSpace(description); desc != "" {
			return scrubSecret(desc)
		}
		return "GitHub 登录失败：" + scrubSecret(code)
	}
}
