package ai

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func writeFakeCLI(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	raw := []byte("#!/bin/sh\n" + body)
	if runtime.GOOS == "windows" {
		path += ".exe"
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		raw, err = os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("REDCAT_TEST_CLI", "1")
	}
	if err := os.WriteFile(path, raw, 0o755); err != nil {
		t.Fatalf("write fake CLI: %v", err)
	}
	return path
}

func findProvider(t *testing.T, response ProvidersResponse, id string) ProviderView {
	t.Helper()
	for _, provider := range response.Providers {
		if provider.ID == id {
			return provider
		}
	}
	t.Fatalf("provider %s not found", id)
	return ProviderView{}
}

func TestDiscoverAutoImportsLocalCLIAndPersistsPreferences(t *testing.T) {
	fallback := fallbackBinDirs
	fallbackBinDirs = func(string) []string { return nil }
	t.Cleanup(func() { fallbackBinDirs = fallback })

	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFakeCLI(t, dir, "claude", "if [ \"$1\" = \"--version\" ]; then echo 'fake-claude 1.0'; exit 0; fi\nexit 0\n")
	t.Setenv("PATH", dir)
	t.Setenv("HOME", home)

	configPath := filepath.Join(dir, "ai-providers.json")
	manager := NewManager(configPath)
	response := manager.Discover(t.Context())
	claude := findProvider(t, response, ProviderClaude)
	if !claude.Detected || claude.Enabled || claude.Available || claude.Source != "auto" {
		t.Fatalf("claude provider = %+v", claude)
	}
	if claude.Version != "fake-claude 1.0" {
		t.Errorf("claude version = %q", claude.Version)
	}
	codex := findProvider(t, response, ProviderCodex)
	if codex.Detected || codex.Available {
		t.Errorf("codex should not be detected: %+v", codex)
	}

	updated, err := manager.Update(t.Context(), UpdateRequest{
		Preferred: ProviderClaude,
		Providers: []ProviderUpdate{
			{ID: ProviderClaude, Enabled: true},
			{ID: ProviderCodex, Enabled: false},
			{ID: ProviderOpenCode, Enabled: false},
			{ID: ProviderAgy, Enabled: false},
			{ID: ProviderAPI, Enabled: false},
		},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Preferred != ProviderClaude {
		t.Errorf("preferred = %q", updated.Preferred)
	}
	claude = findProvider(t, updated, ProviderClaude)
	if !claude.Enabled || !claude.Available {
		t.Errorf("imported claude = %+v", claude)
	}

	disabled, err := manager.Update(t.Context(), UpdateRequest{
		Preferred: ProviderClaude,
		Providers: []ProviderUpdate{
			{ID: ProviderClaude, Enabled: false},
		},
	})
	if err != nil {
		t.Fatalf("disable Update: %v", err)
	}
	claude = findProvider(t, disabled, ProviderClaude)
	if claude.Enabled || claude.Available {
		t.Errorf("disabled claude = %+v", claude)
	}

	reloaded := NewManager(configPath).Discover(t.Context())
	claude = findProvider(t, reloaded, ProviderClaude)
	if claude.Enabled || claude.Available || reloaded.Preferred != ProviderClaude {
		t.Errorf("persisted config not applied: %+v", reloaded)
	}
}

func TestAnalyzeUsesPreferredProviderAndFallsBack(t *testing.T) {
	dir := t.TempDir()
	claudePath := writeFakeCLI(t, dir, "claude", `
if [ "$1" = "--version" ]; then echo 'fake-claude 1.0'; exit 0; fi
cat >/dev/null
printf '%s\n' '{"result":"{\"hookTitle\":\"from-claude\"}","model":"claude-model"}'
`)
	codexPath := writeFakeCLI(t, dir, "codex", `
if [ "$1" = "--version" ]; then echo 'fake-codex 1.0'; exit 0; fi
out=""
while [ "$#" -gt 0 ]; do
  if [ "$1" = "--output-last-message" ]; then shift; out="$1"; fi
  shift
done
cat >/dev/null
if [ -n "$out" ]; then printf '%s' '{"provider":"codex"}' > "$out"; fi
`)
	manager := NewManager(filepath.Join(dir, "ai.json"))
	if _, err := manager.Update(context.Background(), UpdateRequest{
		Preferred: ProviderCodex,
		Providers: []ProviderUpdate{
			{ID: ProviderClaude, Enabled: true, Binary: claudePath},
			{ID: ProviderCodex, Enabled: true, Binary: codexPath},
		},
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	result, err := manager.Analyze(context.Background(), "hello")
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if result.Provider != ProviderCodex || !strings.Contains(result.Text, `"provider":"codex"`) {
		t.Errorf("result = %+v", result)
	}

	// If the preferred CLI fails, the other enabled CLI is used.
	brokenCodex := writeFakeCLI(t, dir, "broken-codex", "exit 2\n")
	if _, err := manager.Update(context.Background(), UpdateRequest{
		Preferred: ProviderCodex,
		Providers: []ProviderUpdate{
			{ID: ProviderClaude, Enabled: true, Binary: claudePath},
			{ID: ProviderCodex, Enabled: true, Binary: brokenCodex},
		},
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	result, err = manager.Analyze(context.Background(), "hello")
	if err != nil {
		t.Fatalf("fallback Analyze: %v", err)
	}
	if result.Provider != ProviderClaude || !strings.Contains(result.Text, `"from-claude"`) || result.Model != "claude-model" {
		t.Errorf("fallback result = %+v", result)
	}
}

func TestAnalyzeWithoutProvider(t *testing.T) {
	dir := t.TempDir()
	manager := NewManager(filepath.Join(dir, "ai.json"))
	if _, err := manager.Update(context.Background(), UpdateRequest{
		Preferred: PreferredAuto,
		Providers: []ProviderUpdate{
			{ID: ProviderClaude, Enabled: false},
			{ID: ProviderCodex, Enabled: false, Binary: filepath.Join(dir, "missing")},
			{ID: ProviderOpenCode, Enabled: false, Binary: filepath.Join(dir, "missing")},
			{ID: ProviderAgy, Enabled: false, Binary: filepath.Join(dir, "missing")},
			{ID: ProviderAPI, Enabled: false},
		},
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, err := manager.Analyze(context.Background(), "hello"); err == nil {
		t.Fatal("expected error without available providers")
	}
}

func TestManagerConcurrentDiscoverAndUpdate(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	prevDirs := fallbackBinDirs
	fallbackBinDirs = func(string) []string { return nil }
	t.Cleanup(func() { fallbackBinDirs = prevDirs })

	manager := NewManager("")
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 20 {
				_ = manager.Discover(context.Background())
			}
		})
	}
	wg.Go(func() {
		for range 20 {
			_, _ = manager.Update(context.Background(), UpdateRequest{
				Preferred: ProviderAPI,
				Providers: []ProviderUpdate{{
					ID:      ProviderAPI,
					Enabled: true,
					BaseURL: "https://example.com/v1",
					Model:   "gpt-4.1-mini",
					Headers: map[string]string{"X-Test": "1"},
				}},
			})
		}
	})
	wg.Wait()
}
