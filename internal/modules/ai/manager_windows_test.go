package ai

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func init() {
	if os.Getenv("REDCAT_TEST_CLI") == "1" && filepath.Base(os.Args[0]) == "claude.exe" {
		fmt.Println("fake-native-claude")
		os.Exit(0)
	}
}

func TestDiscoverWindowsCLIOutsidePath(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "claude.exe")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", t.TempDir())
	t.Setenv("REDCAT_TEST_CLI", "1")
	manager := NewManager(filepath.Join(home, "ai-providers.json"))
	claude := findProvider(t, manager.Discover(t.Context()), ProviderClaude)
	if !claude.Detected || claude.Binary != path || claude.Version != "fake-native-claude" {
		t.Fatalf("did not discover native CLI: %+v", claude)
	}
}
