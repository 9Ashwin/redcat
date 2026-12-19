package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestVersionComparison(t *testing.T) {
	cases := []struct {
		tag, current string
		want         bool
	}{
		{"v0.2.1", "0.2.0", true},
		{"v0.2.15", "0.2.0", true},
		{"v0.2.0", "0.2.0", false},
		{"v0.1.9", "0.2.0", false},
		{"v0.3.0", "0.2.15", true},
		{"v0.2.0", "0.2.0-rc.1", true},
		{"v0.2.0-rc.1", "0.2.0", false},
		{"v0.2.0-preview.10", "0.2.0-preview.2", true},
		{"v0.2.0-preview.2", "0.2.0-preview.10", false},
		{"v0.2.0-preview.1", "0.2.0-preview", true},
		{"v0.2.0-alpha.beta", "0.2.0-alpha.1", true},
		{"not-a-version", "0.2.0", false},
	}
	for _, tc := range cases {
		if got := IsNewer(tc.tag, tc.current); got != tc.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", tc.tag, tc.current, got, tc.want)
		}
	}
}

func TestRecoveredUpdateStatus(t *testing.T) {
	t.Setenv("REDCAT_UPDATE_RECOVERED", "1")
	if state := NewService("0.2.2").Status(); state.Status != StatusError || !state.Recovered {
		t.Fatalf("recovery status = %+v", state)
	}
	if state := NewService("0.2.2").Status(); state.Recovered {
		t.Fatalf("recovery should be consumed once: %+v", state)
	}
}

func TestCheckSelectsNewestReleaseAndAsset(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/9Ashwin/redcat/releases" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Accept"); got != "application/vnd.github+json" {
			t.Errorf("Accept = %q", got)
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"tag_name": "v0.1.0", "name": "old", "html_url": "https://github.com/9Ashwin/redcat/releases/tag/v0.1.0", "assets": []any{}},
			{"tag_name": "v0.2.5", "name": "redcat v0.2.5", "html_url": "https://github.com/9Ashwin/redcat/releases/tag/v0.2.5", "prerelease": true, "body": "notes", "assets": []map[string]string{
				{"name": "redcat-setup-0.2.5-amd64.exe", "browser_download_url": "https://github.com/9Ashwin/redcat/releases/download/v0.2.5/redcat-setup-0.2.5-amd64.exe"},
				{"name": "redcat-0.2.5.dmg", "browser_download_url": "https://github.com/9Ashwin/redcat/releases/download/v0.2.5/redcat-0.2.5.dmg"},
				{"name": "SHA256SUMS.txt", "browser_download_url": "https://github.com/9Ashwin/redcat/releases/download/v0.2.5/SHA256SUMS.txt"},
			}},
			{"tag_name": "v0.2.9", "name": "draft", "draft": true, "assets": []any{}},
		})
	}))
	defer api.Close()

	svc := NewService("0.2.0")
	svc.goos = "darwin"
	svc.goarch = "arm64"
	svc.apiBase = api.URL
	svc.client = api.Client()
	state, err := svc.Check(context.Background())
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if state.Status != StatusAvailable || state.LatestVersion != "0.2.5" || state.Prerelease != true {
		t.Fatalf("state = %+v", state)
	}
	if !strings.HasSuffix(state.AssetURL, "redcat-0.2.5.dmg") || !strings.HasSuffix(state.ChecksumURL, "SHA256SUMS.txt") {
		t.Errorf("asset = %q checksum = %q", state.AssetURL, state.ChecksumURL)
	}
	if !state.CanApply {
		t.Error("macOS should offer in-app installation")
	}
	if state.ReleaseTitle != "redcat v0.2.5" || state.Notes != "notes" {
		t.Errorf("release meta = %+v", state)
	}
	if !strings.HasPrefix(state.ReleaseURL, "https://github.com/") {
		t.Errorf("releaseUrl = %q", state.ReleaseURL)
	}

	svcWin := NewService("0.2.0")
	svcWin.goos = "windows"
	svcWin.goarch = "amd64"
	svcWin.apiBase = api.URL
	svcWin.client = api.Client()
	winState, err := svcWin.Check(context.Background())
	if err != nil {
		t.Fatalf("Check windows: %v", err)
	}
	if !strings.HasSuffix(winState.AssetURL, "redcat-setup-0.2.5-amd64.exe") {
		t.Errorf("windows asset = %q", winState.AssetURL)
	}
	if winState.CanApply || winState.ReleaseURL == "" {
		t.Errorf("Windows should direct users to the release page: %+v", winState)
	}
	svcWin.windowsInstalled = true
	if state, err := svcWin.Check(t.Context()); err != nil || !state.CanApply {
		t.Fatalf("registered Windows install should offer in-app update: %+v, %v", state, err)
	}
	if name, _ := selectAsset(release{Assets: []releaseAsset{{Name: "redcat-setup-0.2.5-amd64.exe"}}}, "windows", "arm64"); name != "" {
		t.Fatalf("selected a package for the wrong architecture: %q", name)
	}

	svcLinux := NewService("0.2.0")
	svcLinux.goos = "linux"
	svcLinux.goarch = "amd64"
	svcLinux.apiBase = api.URL
	svcLinux.client = api.Client()
	linuxState, err := svcLinux.Check(context.Background())
	if err != nil {
		t.Fatalf("Check linux: %v", err)
	}
	if linuxState.AssetURL != "" || linuxState.Message == "" {
		t.Errorf("linux state = %+v", linuxState)
	}

	svc2 := NewService("0.2.5")
	svc2.goos = "darwin"
	svc2.goarch = "arm64"
	svc2.apiBase = api.URL
	svc2.client = api.Client()
	upToDate, err := svc2.Check(context.Background())
	if err != nil {
		t.Fatalf("Check up to date: %v", err)
	}
	if upToDate.Status != StatusUpToDate || upToDate.Message != "" {
		t.Errorf("upToDate = %+v", upToDate)
	}
}

func TestApplyDownloadsVerifiesAndInstalls(t *testing.T) {
	payload := make([]byte, 300*1024)
	for i := range payload {
		payload[i] = byte(i % 251)
	}
	sum := sha256.Sum256(payload)
	digest := hex.EncodeToString(sum[:])
	assetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redcat-0.2.9.dmg":
			_, _ = w.Write(payload)
		case "/SHA256SUMS.txt":
			_, _ = fmt.Fprintf(w, "%s  ./redcat-0.2.9.dmg\n", digest)
		default:
			http.NotFound(w, r)
		}
	}))
	defer assetServer.Close()

	var installedSize int
	var exitCode atomic.Int32
	exitCode.Store(-1)
	svc := NewService("0.2.0")
	svc.goos = "darwin"
	svc.allowLoopback = true
	svc.apiBase = assetServer.URL
	svc.client = assetServer.Client()
	svc.installFn = func(_ context.Context, path, version string) error {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		installedSize = int(info.Size())
		if version != "0.2.9" {
			t.Errorf("install version = %q", version)
		}
		return nil
	}
	svc.exitFn = func(code int) { exitCode.Store(int32(code)) }
	svc.state = State{
		Status:         StatusAvailable,
		CurrentVersion: "0.2.0",
		LatestVersion:  "0.2.9",
		AssetName:      "redcat-0.2.9.dmg",
		AssetURL:       assetServer.URL + "/redcat-0.2.9.dmg",
		ChecksumURL:    assetServer.URL + "/SHA256SUMS.txt",
	}

	state, err := svc.Apply()
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if state.Status != StatusDownloading {
		t.Fatalf("initial apply state = %+v", state)
	}
	deadline := time.Now().Add(5 * time.Second)
	for exitCode.Load() < 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if installedSize != len(payload) {
		t.Fatalf("installedSize = %d, want %d; state = %+v", installedSize, len(payload), svc.Status())
	}
	if exitCode.Load() != 0 {
		t.Fatalf("exit code = %d, want 0", exitCode.Load())
	}
}

func TestApplyRejectsBadChecksumAndUntrustedURL(t *testing.T) {
	payload := make([]byte, 300*1024)
	assetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redcat-0.2.9.dmg":
			_, _ = w.Write(payload)
		case "/SHA256SUMS.txt":
			_, _ = fmt.Fprintf(w, "%s  redcat-0.2.9.dmg\n", strings.Repeat("0", 64))
		}
	}))
	defer assetServer.Close()

	installed := false
	svc := NewService("0.2.0")
	svc.goos = "darwin"
	svc.allowLoopback = true
	svc.client = assetServer.Client()
	svc.installFn = func(context.Context, string, string) error { installed = true; return nil }
	svc.exitFn = func(int) {}
	svc.state = State{
		Status: StatusAvailable, CurrentVersion: "0.2.0", LatestVersion: "0.2.9",
		AssetName: "redcat-0.2.9.dmg", AssetURL: assetServer.URL + "/redcat-0.2.9.dmg", ChecksumURL: assetServer.URL + "/SHA256SUMS.txt",
	}
	if _, err := svc.Apply(); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for svc.Status().Status == StatusDownloading && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if svc.Status().Status != StatusError || !strings.Contains(svc.Status().Message, "SHA-256") {
		t.Errorf("state = %+v", svc.Status())
	}
	if installed {
		t.Error("installer must not run on checksum mismatch")
	}

	svc2 := NewService("0.2.0")
	svc2.goos = "darwin"
	svc2.allowLoopback = true
	svc2.state = State{
		Status: StatusAvailable, CurrentVersion: "0.2.0", LatestVersion: "0.2.9",
		AssetName: "x.dmg", AssetURL: "http://evil.example/x.dmg",
	}
	if _, err := svc2.Apply(); err == nil || !strings.Contains(err.Error(), "安全校验") {
		t.Errorf("untrusted apply err = %v", err)
	}

	svc3 := NewService("0.2.0")
	svc3.goos = "linux"
	svc3.allowLoopback = true
	svc3.state = State{
		Status: StatusAvailable, CurrentVersion: "0.2.0", LatestVersion: "0.2.9",
		AssetName: "redcat-0.2.9.dmg", AssetURL: assetServer.URL + "/redcat-0.2.9.dmg", ChecksumURL: assetServer.URL + "/SHA256SUMS.txt",
	}
	if _, err := svc3.Apply(); err == nil || !strings.Contains(err.Error(), "暂不支持一键更新") {
		t.Errorf("unsupported platform apply err = %v", err)
	}
}
