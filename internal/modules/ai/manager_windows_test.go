package ai

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func init() {
	if os.Getenv("REDCAT_TEST_CLI") != "1" {
		return
	}
	switch filepath.Base(os.Args[0]) {
	case "claude.exe":
		if slices.Equal(os.Args[1:], []string{"--version"}) {
			fmt.Println("fake-claude 1.0")
		} else {
			fmt.Println(`{"result":"{\"hookTitle\":\"from-claude\"}","model":"claude-model"}`)
		}
		os.Exit(0)
	case "codex.exe":
		if slices.Equal(os.Args[1:], []string{"--version"}) {
			fmt.Println("fake-codex 1.0")
			os.Exit(0)
		}
		if i := slices.Index(os.Args, "--output-last-message"); i >= 0 && i+1 < len(os.Args) {
			if err := os.WriteFile(os.Args[i+1], []byte(`{"provider":"codex"}`), 0o600); err == nil {
				os.Exit(0)
			}
		}
		os.Exit(1)
	case "broken-codex.exe":
		os.Exit(2)
	}
}

func TestDiscoverWindowsCLIOutsidePath(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := writeFakeCLI(t, dir, "claude", "")
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", t.TempDir())
	manager := NewManager(filepath.Join(home, "ai-providers.json"))
	claude := findProvider(t, manager.Discover(t.Context()), ProviderClaude)
	if !claude.Detected || !strings.EqualFold(claude.Binary, path) || claude.Version != "fake-claude 1.0" {
		t.Fatalf("did not discover native CLI: %+v", claude)
	}
}
