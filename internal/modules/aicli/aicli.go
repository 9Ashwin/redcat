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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	ProviderClaude = "claude"
	ProviderCodex  = "codex"

	PreferredAuto = "auto"

	invokeTimeout = 55 * time.Second
)

type providerSpec struct {
	id          string
	label       string
	description string
	binary      string
}

var specs = []providerSpec{
	{
		id:          ProviderClaude,
		label:       "Claude Code",
		description: "本机已登录的 Claude Code CLI（claude -p）。",
		binary:      "claude",
	},
	{
		id:          ProviderCodex,
		label:       "Codex CLI",
		description: "本机已登录的 Codex CLI（codex exec）。",
		binary:      "codex",
	},
}

// ProviderConfig is what the user chose for one provider. Enabled defaults to
// true when no saved entry exists, so newly detected CLIs are auto-imported.
type ProviderConfig struct {
	Enabled bool   `json:"enabled"`
	Binary  string `json:"binary,omitempty"`
	Model   string `json:"model,omitempty"`
}

type Config struct {
	Preferred string                    `json:"preferred,omitempty"`
	Providers map[string]ProviderConfig `json:"providers,omitempty"`
}

type ProviderView struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Detected    bool   `json:"detected"`
	Available   bool   `json:"available"`
	Enabled     bool   `json:"enabled"`
	Binary      string `json:"binary,omitempty"`
	Override    string `json:"binaryOverride,omitempty"`
	Version     string `json:"version,omitempty"`
	Model       string `json:"model,omitempty"`
	Source      string `json:"source"`
}

type ProvidersResponse struct {
	Preferred string         `json:"preferred"`
	Providers []ProviderView `json:"providers"`
}

type ProviderUpdate struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
	Binary  string `json:"binary,omitempty"`
	Model   string `json:"model,omitempty"`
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
	case "", PreferredAuto, ProviderClaude, ProviderCodex:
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
		if len(binary) > 512 || len(model) > 120 || strings.ContainsAny(binary+model, "\r\n") {
			m.mu.Unlock()
			return ProvidersResponse{}, errors.New("AI 工具路径或模型名过长或包含非法字符")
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
	if provider.ID == ProviderClaude {
		return invokeClaude(tctx, provider, prompt)
	}
	return invokeCodex(tctx, provider, prompt)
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
