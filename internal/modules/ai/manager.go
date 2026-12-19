// Package aicli integrates local AI coding CLIs and hosted model APIs as
// on-demand analysis providers. CLI logins stay with each CLI; API keys live
// only in the OS keychain and is never returned to the browser.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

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
	case "", PreferredAuto, ProviderClaude, ProviderCodex, ProviderOpenCode, ProviderAgy, ProviderAPI:
		return true
	default:
		return false
	}
}

// Discover probes the local binaries and merges them with saved preferences.
// Detection alone never imports or enables a provider; only a saved Update
// entry with Enabled=true makes it available.
func (m *Manager) Discover(ctx context.Context) ProvidersResponse {
	m.mu.Lock()
	m.loadLocked()
	preferred := m.cfg.Preferred
	if preferred == "" {
		preferred = PreferredAuto
	}
	providers := make(map[string]ProviderConfig, len(m.cfg.Providers))
	for id, pref := range m.cfg.Providers {
		pref.Headers = copyHeaders(pref.Headers)
		providers[id] = pref
	}
	m.mu.Unlock()

	resp := ProvidersResponse{Preferred: preferred}
	for _, spec := range specs {
		pref, saved := providers[spec.id]
		// Discovery is passive: finding a local binary must not import or use it.
		// The user explicitly enables/imports a provider via Update.
		enabled := false
		if saved {
			enabled = pref.Enabled
		}
		if spec.kind == "api" {
			baseURL := strings.TrimSpace(pref.BaseURL)
			model := strings.TrimSpace(pref.Model)
			protocol := normalizeProtocol(pref.Protocol)
			detected := baseURL != "" && model != ""
			resp.Providers = append(resp.Providers, ProviderView{
				ID:            spec.id,
				Label:         spec.label,
				Description:   spec.description,
				Kind:          "api",
				Detected:      detected,
				Available:     detected && pref.HasAPIKey && enabled,
				Enabled:       enabled,
				Model:         model,
				BaseURL:       baseURL,
				Protocol:      protocol,
				CatalogSource: pref.CatalogSource,
				Headers:       copyHeaders(pref.Headers),
				HasAPIKey:     pref.HasAPIKey,
				Source:        "custom",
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
		protocol := strings.ToLower(strings.TrimSpace(update.Protocol))
		catalogSource := strings.TrimSpace(update.CatalogSource)
		headers, headerErr := normalizeHeaders(update.Headers)
		if len(binary) > 512 || len(model) > 120 || len(baseURL) > 512 || len(catalogSource) > 100 || strings.ContainsAny(binary+model+baseURL+catalogSource, "\r\n") {
			m.mu.Unlock()
			return ProvidersResponse{}, errors.New("AI 工具路径或模型名过长或包含非法字符")
		}
		if headerErr != nil {
			m.mu.Unlock()
			return ProvidersResponse{}, headerErr
		}
		if update.ID == ProviderAPI {
			if protocol == "" {
				protocol = "openai"
			}
			if !validProtocol(protocol) {
				m.mu.Unlock()
				return ProvidersResponse{}, fmt.Errorf("不支持的模型 API 协议：%s", protocol)
			}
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
				Enabled:       update.Enabled,
				Model:         model,
				BaseURL:       baseURL,
				Protocol:      protocol,
				CatalogSource: catalogSource,
				Headers:       headers,
				HasAPIKey:     hasKey,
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

// Generate runs a feature-agnostic prompt with the preferred enabled provider,
// falling back to other available providers. Callers usually depend on
// Generator/JSONCompleter rather than calling the Manager directly.
func (m *Manager) Generate(ctx context.Context, req Request) (Result, error) {
	return m.GenerateStream(ctx, req, nil)
}

// GenerateStream runs a prompt and invokes onDelta with incremental text chunks
// when the active provider supports streaming. Providers without streaming
// invoke onDelta once with the complete text.
func (m *Manager) GenerateStream(ctx context.Context, req Request, onDelta func(string)) (Result, error) {
	prompt := buildPrompt(req)
	if strings.TrimSpace(prompt) == "" {
		return Result{}, errors.New("AI 请求缺少 prompt")
	}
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
		emitted := false
		var deltaFn func(string)
		if onDelta != nil {
			deltaFn = func(chunk string) {
				if chunk == "" {
					return
				}
				emitted = true
				onDelta(chunk)
			}
		}
		text, model, err := invokeStreamWithTimeout(ctx, req.Timeout, provider, prompt, deltaFn)
		if err != nil {
			if emitted {
				return Result{}, err
			}
			lastErr = err
			continue
		}
		if strings.TrimSpace(text) == "" {
			lastErr = fmt.Errorf("%s 返回了空结果", provider.Label)
			continue
		}
		return Result{Text: strings.TrimSpace(text), Provider: provider.ID, Model: model, Task: req.Task}, nil
	}
	if lastErr != nil {
		return Result{}, lastErr
	}
	return Result{}, ErrNoProvider
}

// Analyze is retained as a thin legacy alias; new integrations should call
// Generate with a Request so task, system, locale and JSON hints are explicit.
func (m *Manager) Analyze(ctx context.Context, prompt string) (Result, error) {
	return m.Generate(ctx, Request{Prompt: prompt})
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
	for _, dir := range fallbackBinDirs(home) {
		candidate := filepath.Join(dir, spec.binary)
		if isExecutableFile(candidate) {
			return candidate, true, "auto"
		}
	}
	return "", false, "auto"
}

// fallbackBinDirs are extra search locations when PATH lacks a CLI. It is a
// variable so tests can stay isolated from CLIs installed on the host.
var fallbackBinDirs = func(home string) []string {
	return []string{
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, ".cargo", "bin"),
		filepath.Join(home, "go", "bin"),
		"/opt/homebrew/bin",
		"/usr/local/bin",
	}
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
	hideCLIConsole(cmd)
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
