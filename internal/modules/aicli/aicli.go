// Package aicli integrates local Claude Code and Codex CLI installations as
// on-demand analysis providers. It never contains provider credentials: each
// CLI uses the login the user already configured for it.
package aicli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/zalando/go-keyring"
)

const (
	ProviderClaude   = "claude"
	ProviderCodex    = "codex"
	ProviderOpenCode = "opencode"
	ProviderAPI      = "api"

	PreferredAuto = "auto"

	invokeTimeout = 55 * time.Second
	secretService = "app.redcat.desktop"
	secretPrefix  = "api-key:"
)

// keyring helpers are variables so tests can use an in-memory secret store.
var (
	keyringGet = keyring.Get
	keyringSet = keyring.Set
)

type providerSpec struct {
	id          string
	label       string
	description string
	binary      string
	kind        string
}

var specs = []providerSpec{
	{
		id:          ProviderClaude,
		label:       "Claude Code",
		description: "本机已登录的 Claude Code CLI（claude -p）。",
		binary:      "claude",
		kind:        "cli",
	},
	{
		id:          ProviderCodex,
		label:       "Codex CLI",
		description: "本机已登录的 Codex CLI（codex exec）。",
		binary:      "codex",
		kind:        "cli",
	},
	{
		id:          ProviderOpenCode,
		label:       "OpenCode",
		description: "本机 OpenCode CLI（opencode run），沿用 opencode.json 里的 provider、模型与 headers。",
		binary:      "opencode",
		kind:        "cli",
	},
	{
		id:          ProviderAPI,
		label:       "OpenAI 兼容 API",
		description: "直连 OpenAI 兼容 Chat Completions 接口；可填 Base URL、模型、API Key 与自定义请求头。",
		kind:        "api",
	},
}

// ProviderConfig is what the user chose for one provider. Enabled defaults to
// true when no saved entry exists, so newly detected CLIs are auto-imported.
type ProviderConfig struct {
	Enabled   bool              `json:"enabled"`
	Binary    string            `json:"binary,omitempty"`
	Model     string            `json:"model,omitempty"`
	BaseURL   string            `json:"baseUrl,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	HasAPIKey bool              `json:"hasApiKey,omitempty"`
}

type Config struct {
	Preferred string                    `json:"preferred,omitempty"`
	Providers map[string]ProviderConfig `json:"providers,omitempty"`
}

type ProviderView struct {
	ID          string            `json:"id"`
	Label       string            `json:"label"`
	Description string            `json:"description"`
	Kind        string            `json:"kind"`
	Detected    bool              `json:"detected"`
	Available   bool              `json:"available"`
	Enabled     bool              `json:"enabled"`
	Binary      string            `json:"binary,omitempty"`
	Override    string            `json:"binaryOverride,omitempty"`
	Version     string            `json:"version,omitempty"`
	Model       string            `json:"model,omitempty"`
	Source      string            `json:"source"`
	BaseURL     string            `json:"baseUrl,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	HasAPIKey   bool              `json:"hasApiKey,omitempty"`
}

type ProvidersResponse struct {
	Preferred string         `json:"preferred"`
	Providers []ProviderView `json:"providers"`
}

type ProviderUpdate struct {
	ID      string            `json:"id"`
	Enabled bool              `json:"enabled"`
	Binary  string            `json:"binary,omitempty"`
	Model   string            `json:"model,omitempty"`
	BaseURL string            `json:"baseUrl,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	APIKey  string            `json:"apiKey,omitempty"`
}

type UpdateRequest struct {
	Preferred string           `json:"preferred"`
	Providers []ProviderUpdate `json:"providers"`
}

type Result struct {
	Text     string
	Provider string
	Model    string
}

var (
	ErrNoProvider = errors.New("没有可用的 AI CLI 分析工具")
	ErrAuth       = errors.New("AI CLI 登录失效")
	ErrTimeout    = errors.New("AI CLI 响应超时")
)

type Manager struct {
	mu     sync.Mutex
	path   string
	loaded bool
	cfg    Config
}

// NewManager uses path as the persisted provider config. An empty path keeps
// configuration in memory only (tests and throwaway sessions).
func NewManager(path string) *Manager {
	return &Manager{path: path}
}

func (m *Manager) loadLocked() {
	if m.loaded {
		return
	}
	m.loaded = true
	m.cfg.Preferred = PreferredAuto
	if m.path == "" {
		return
	}
	raw, err := os.ReadFile(m.path)
	if err != nil {
		return
	}
	var cfg Config
	if json.Unmarshal(raw, &cfg) != nil {
		return
	}
	if cfg.Preferred == "" {
		cfg.Preferred = PreferredAuto
	}
	m.cfg = cfg
}

func (m *Manager) saveLocked() error {
	if m.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(m.path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(m.cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(m.path), ".ai-providers-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, m.path)
}

func validPreferred(value string) bool {
	switch value {
	case "", PreferredAuto, ProviderClaude, ProviderCodex, ProviderOpenCode, ProviderAPI:
		return true
	default:
		return false
	}
}

// Discover probes the local binaries and merges them with saved preferences.
// A provider with no saved entry is auto-enabled whenever it is detected.
func (m *Manager) Discover(ctx context.Context) ProvidersResponse {
	m.mu.Lock()
	m.loadLocked()
	cfg := m.cfg
	preferred := cfg.Preferred
	if preferred == "" {
		preferred = PreferredAuto
	}
	m.mu.Unlock()

	resp := ProvidersResponse{Preferred: preferred}
	for _, spec := range specs {
		pref, saved := cfg.Providers[spec.id]
		enabled := true
		if saved {
			enabled = pref.Enabled
		}
		if spec.kind == "api" {
			baseURL := strings.TrimSpace(pref.BaseURL)
			model := strings.TrimSpace(pref.Model)
			detected := baseURL != "" && model != ""
			resp.Providers = append(resp.Providers, ProviderView{
				ID:          spec.id,
				Label:       spec.label,
				Description: spec.description,
				Kind:        "api",
				Detected:    detected,
				Available:   detected && pref.HasAPIKey && enabled,
				Enabled:     enabled,
				Model:       model,
				BaseURL:     baseURL,
				Headers:     copyHeaders(pref.Headers),
				HasAPIKey:   pref.HasAPIKey,
				Source:      "custom",
			})
			continue
		}
		binary, detected, source := resolveBinary(spec, pref.Binary)
		version := ""
		if detected {
			probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			version = probeVersion(probeCtx, binary)
			cancel()
		}
		resp.Providers = append(resp.Providers, ProviderView{
			ID:          spec.id,
			Label:       spec.label,
			Description: spec.description,
			Kind:        "cli",
			Detected:    detected,
			Available:   detected && enabled,
			Enabled:     enabled,
			Binary:      binary,
			Override:    pref.Binary,
			Version:     version,
			Model:       pref.Model,
			Source:      source,
		})
	}
	return resp
}

func (m *Manager) Update(ctx context.Context, req UpdateRequest) (ProvidersResponse, error) {
	preferred := strings.TrimSpace(req.Preferred)
	if preferred == "" {
		preferred = PreferredAuto
	}
	if !validPreferred(preferred) {
		return ProvidersResponse{}, fmt.Errorf("不支持的 AI 工具首选值：%s", preferred)
	}
	known := map[string]bool{}
	for _, spec := range specs {
		known[spec.id] = true
	}
	m.mu.Lock()
	m.loadLocked()
	if m.cfg.Providers == nil {
		m.cfg.Providers = map[string]ProviderConfig{}
	}
	for _, update := range req.Providers {
		if !known[update.ID] {
			m.mu.Unlock()
			return ProvidersResponse{}, fmt.Errorf("未知的 AI 工具：%s", update.ID)
		}
		binary := strings.TrimSpace(update.Binary)
		model := strings.TrimSpace(update.Model)
		baseURL := strings.TrimRight(strings.TrimSpace(update.BaseURL), "/")
		headers, headerErr := normalizeHeaders(update.Headers)
		if len(binary) > 512 || len(model) > 120 || len(baseURL) > 512 || strings.ContainsAny(binary+model+baseURL, "\r\n") {
			m.mu.Unlock()
			return ProvidersResponse{}, errors.New("AI 工具路径或模型名过长或包含非法字符")
		}
		if headerErr != nil {
			m.mu.Unlock()
			return ProvidersResponse{}, headerErr
		}
		if update.ID == ProviderAPI {
			if baseURL != "" && !strings.HasPrefix(baseURL, "https://") && !strings.HasPrefix(baseURL, "http://") {
				m.mu.Unlock()
				return ProvidersResponse{}, errors.New("API Base URL 需以 https:// 或 http:// 开头")
			}
			previous := m.cfg.Providers[update.ID]
			hasKey := previous.HasAPIKey
			if apiKey := strings.TrimSpace(update.APIKey); apiKey != "" {
				if len(apiKey) > 4096 || strings.ContainsAny(apiKey, "\r\n") {
					m.mu.Unlock()
					return ProvidersResponse{}, errors.New("API Key 格式不正确")
				}
				if err := keyringSet(secretService, secretPrefix+ProviderAPI, apiKey); err != nil {
					m.mu.Unlock()
					return ProvidersResponse{}, errors.New("保存 API Key 到系统钥匙串失败")
				}
				hasKey = true
			}
			m.cfg.Providers[update.ID] = ProviderConfig{
				Enabled:   update.Enabled,
				Model:     model,
				BaseURL:   baseURL,
				Headers:   headers,
				HasAPIKey: hasKey,
			}
			continue
		}
		m.cfg.Providers[update.ID] = ProviderConfig{
			Enabled: update.Enabled,
			Binary:  binary,
			Model:   model,
		}
	}
	m.cfg.Preferred = preferred
	err := m.saveLocked()
	m.mu.Unlock()
	if err != nil {
		return ProvidersResponse{}, fmt.Errorf("保存 AI 工具配置失败：%w", err)
	}
	return m.Discover(ctx), nil
}

// Analyze runs a prompt with the preferred enabled CLI, falling back to the
// other enabled CLI. Auth errors are reported without retrying the same CLI.
func (m *Manager) Analyze(ctx context.Context, prompt string) (Result, error) {
	view := m.Discover(ctx)
	order := make([]ProviderView, 0, len(view.Providers))
	for _, provider := range view.Providers {
		if provider.ID == view.Preferred && provider.Available {
			order = append(order, provider)
		}
	}
	for _, provider := range view.Providers {
		if provider.ID != view.Preferred && provider.Available {
			order = append(order, provider)
		}
	}
	var lastErr error
	for _, provider := range order {
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		text, model, err := invoke(ctx, provider, prompt)
		if err != nil {
			lastErr = err
			continue
		}
		if strings.TrimSpace(text) == "" {
			lastErr = fmt.Errorf("%s 返回了空结果", provider.Label)
			continue
		}
		return Result{Text: strings.TrimSpace(text), Provider: provider.ID, Model: model}, nil
	}
	if lastErr != nil {
		return Result{}, lastErr
	}
	return Result{}, ErrNoProvider
}

func resolveBinary(spec providerSpec, override string) (binary string, detected bool, source string) {
	override = strings.TrimSpace(override)
	if override != "" {
		binary = resolveOverride(override)
		return binary, binary != "", "custom"
	}
	if path := lookPath(spec.binary); path != "" {
		return path, true, "auto"
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", false, "auto"
	}
	for _, candidate := range []string{
		filepath.Join(home, ".local", "bin", spec.binary),
		filepath.Join(home, ".cargo", "bin", spec.binary),
		filepath.Join(home, "go", "bin", spec.binary),
		filepath.Join("/opt/homebrew/bin", spec.binary),
		filepath.Join("/usr/local/bin", spec.binary),
	} {
		if isExecutableFile(candidate) {
			return candidate, true, "auto"
		}
	}
	return "", false, "auto"
}

func resolveOverride(value string) string {
	if strings.ContainsAny(value, `/\`) {
		if isExecutableFile(value) {
			return value
		}
		return ""
	}
	return lookPath(value)
}

func lookPath(name string) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return path
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode()&0o111 != 0
}

func probeVersion(ctx context.Context, binary string) string {
	cmd := exec.CommandContext(ctx, binary, "--version")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	if len(line) > 100 {
		line = line[:100]
	}
	return line
}

func invoke(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	tctx, cancel := context.WithTimeout(ctx, invokeTimeout)
	defer cancel()
	if provider.Kind == "api" {
		return invokeAPI(tctx, provider, prompt)
	}
	if provider.ID == ProviderClaude {
		return invokeClaude(tctx, provider, prompt)
	}
	if provider.ID == ProviderOpenCode {
		return invokeOpenCode(tctx, provider, prompt)
	}
	return invokeCodex(tctx, provider, prompt)
}

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

func invokeOpenCode(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	workDir, err := os.MkdirTemp("", "redcat-opencode-*")
	if err != nil {
		return "", "", err
	}
	defer func() { _ = os.RemoveAll(workDir) }()
	args := []string{"run"}
	if strings.TrimSpace(provider.Model) != "" {
		args = append(args, "--model", strings.TrimSpace(provider.Model))
	}
	args = append(args, prompt)
	cmd := exec.CommandContext(ctx, provider.Binary, args...)
	cmd.Dir = workDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", "", classifyInvokeError(ctx, "OpenCode", stderr.String()+stdout.String(), err)
	}
	text := strings.TrimSpace(ansiEscapeRe.ReplaceAllString(stdout.String(), ""))
	if text == "" {
		return "", "", errors.New("opencode CLI 返回了空结果")
	}
	model := provider.Model
	if model == "" {
		model = "opencode"
	}
	return text, model, nil
}

var apiHTTPClient = &http.Client{Timeout: 65 * time.Second}

func invokeAPI(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(provider.BaseURL), "/")
	if baseURL == "" || strings.TrimSpace(provider.Model) == "" {
		return "", "", errors.New("API provider 缺少 Base URL 或模型")
	}
	endpoint := baseURL
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	secret, err := keyringGet(secretService, secretPrefix+provider.ID)
	if err != nil || strings.TrimSpace(secret) == "" {
		return "", "", fmt.Errorf("API provider：%w（请先在设置中保存 API Key）", ErrAuth)
	}
	payload := struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}{
		Model: provider.Model,
		Messages: []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{{Role: "user", Content: prompt}},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(secret))
	for name, value := range provider.Headers {
		req.Header.Set(name, value)
	}
	res, err := apiHTTPClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("API provider 请求失败: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return "", "", fmt.Errorf("API provider 读取响应失败: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		if res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden {
			return "", "", fmt.Errorf("API provider：%w（HTTP %d）", ErrAuth, res.StatusCode)
		}
		return "", "", fmt.Errorf("API provider 返回 HTTP %d", res.StatusCode)
	}
	var response struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return "", "", errors.New("API provider 返回的不是有效 JSON")
	}
	if len(response.Choices) == 0 || strings.TrimSpace(response.Choices[0].Message.Content) == "" {
		return "", "", errors.New("API provider 没有返回可用内容")
	}
	model := response.Model
	if strings.TrimSpace(model) == "" {
		model = provider.Model
	}
	return response.Choices[0].Message.Content, model, nil
}

func invokeClaude(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	workDir, err := os.MkdirTemp("", "redcat-claude-*")
	if err != nil {
		return "", "", err
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	args := []string{"-p", "--tools", "", "--no-session-persistence", "--output-format", "json"}
	if provider.Model != "" {
		args = append(args, "--model", provider.Model)
	}
	cmd := exec.CommandContext(ctx, provider.Binary, args...)
	cmd.Dir = workDir
	cmd.Stdin = strings.NewReader(prompt)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", "", classifyInvokeError(ctx, "Claude Code", stderr.String()+stdout.String(), err)
	}
	var payload struct {
		Result string `json:"result"`
		Model  string `json:"model"`
	}
	raw := stdout.String()
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end <= start || json.Unmarshal([]byte(raw[start:end+1]), &payload) != nil {
		return "", "", errors.New("claude CLI 返回的不是有效的 JSON")
	}
	model := provider.Model
	if payload.Model != "" {
		model = payload.Model
	}
	return payload.Result, model, nil
}

func invokeCodex(ctx context.Context, provider ProviderView, prompt string) (string, string, error) {
	workDir, err := os.MkdirTemp("", "redcat-codex-*")
	if err != nil {
		return "", "", err
	}
	defer func() { _ = os.RemoveAll(workDir) }()
	outFile, err := os.CreateTemp("", "redcat-codex-out-*.txt")
	if err != nil {
		return "", "", err
	}
	outPath := outFile.Name()
	_ = outFile.Close()
	defer func() { _ = os.Remove(outPath) }()

	args := []string{
		"exec",
		"--skip-git-repo-check",
		"--ephemeral",
		"--sandbox", "read-only",
		"--color", "never",
		"--output-last-message", outPath,
	}
	if provider.Model != "" {
		args = append(args, "--model", provider.Model)
	}
	args = append(args, "-")
	cmd := exec.CommandContext(ctx, provider.Binary, args...)
	cmd.Dir = workDir
	cmd.Stdin = strings.NewReader(prompt)
	cmd.Stdout = io.Discard
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", "", classifyInvokeError(ctx, "Codex CLI", stderr.String(), err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		return "", "", errors.New("codex CLI 没有返回最终消息")
	}
	if len(raw) > 1<<20 {
		raw = raw[:1<<20]
	}
	model := provider.Model
	if model == "" {
		model = "codex"
	}
	return strings.TrimSpace(string(raw)), model, nil
}

func classifyInvokeError(ctx context.Context, label, output string, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%s：%w", label, ErrTimeout)
	}
	lower := strings.ToLower(output + " " + err.Error())
	for _, hint := range []string{"http 401", "http 403", "unauthorized", "invalid api key", "not logged in", "login", "authentication", "permission_error"} {
		if strings.Contains(lower, hint) {
			return fmt.Errorf("%s：%w（请先在终端登录对应 CLI）", label, ErrAuth)
		}
	}
	return fmt.Errorf("%s 调用失败", label)
}

var headerNameRe = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

func copyHeaders(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	maps.Copy(out, in)
	return out
}

func normalizeHeaders(in map[string]string) (map[string]string, error) {
	if len(in) == 0 {
		return nil, nil
	}
	if len(in) > 20 {
		return nil, errors.New("自定义请求头最多 20 个")
	}
	out := make(map[string]string, len(in))
	for name, value := range in {
		name = strings.TrimSpace(name)
		value = strings.TrimSpace(value)
		if name == "" {
			continue
		}
		if !headerNameRe.MatchString(name) || len(name) > 64 || len(value) > 1024 || strings.ContainsAny(value, "\r\n") {
			return nil, errors.New("自定义请求头名称或值不合法")
		}
		out[http.CanonicalHeaderKey(name)] = value
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}
