package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultRepo   = "9Ashwin/redcat"
	DefaultAPI    = "https://api.github.com"
	maxAssetBytes = 256 << 20
)

type Status string

const (
	StatusIdle        Status = "idle"
	StatusChecking    Status = "checking"
	StatusUpToDate    Status = "up_to_date"
	StatusAvailable   Status = "available"
	StatusDownloading Status = "downloading"
	StatusInstalling  Status = "installing"
	StatusError       Status = "error"
)

type State struct {
	Status         Status `json:"status"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion,omitempty"`
	TagName        string `json:"tagName,omitempty"`
	ReleaseTitle   string `json:"releaseTitle,omitempty"`
	ReleaseURL     string `json:"releaseUrl,omitempty"`
	AssetName      string `json:"assetName,omitempty"`
	AssetURL       string `json:"assetUrl,omitempty"`
	ChecksumURL    string `json:"checksumUrl,omitempty"`
	CanApply       bool   `json:"canApply,omitempty"`
	Recovered      bool   `json:"recovered,omitempty"`
	Notes          string `json:"notes,omitempty"`
	PublishedAt    string `json:"publishedAt,omitempty"`
	Prerelease     bool   `json:"prerelease,omitempty"`
	Message        string `json:"message,omitempty"`
	CheckedAt      string `json:"checkedAt,omitempty"`
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type release struct {
	TagName     string         `json:"tag_name"`
	Name        string         `json:"name"`
	HTMLURL     string         `json:"html_url"`
	Draft       bool           `json:"draft"`
	Prerelease  bool           `json:"prerelease"`
	PublishedAt string         `json:"published_at"`
	Body        string         `json:"body"`
	Assets      []releaseAsset `json:"assets"`
}

type Service struct {
	mu               sync.Mutex
	state            State
	repo             string
	apiBase          string
	client           *http.Client
	now              func() time.Time
	installFn        func(ctx context.Context, dmgPath, version string) error
	exitFn           func(int)
	goos             string
	goarch           string
	allowLoopback    bool
	applying         bool
	windowsInstalled bool
}

func NewService(defaultVersion string) *Service {
	repo := strings.TrimSpace(os.Getenv("REDCAT_UPDATE_REPO"))
	if repo == "" {
		repo = DefaultRepo
	}
	apiBase := strings.TrimRight(strings.TrimSpace(os.Getenv("REDCAT_UPDATE_API_BASE")), "/")
	if apiBase == "" {
		apiBase = DefaultAPI
	}
	s := &Service{
		repo:    repo,
		apiBase: apiBase,
		now:     time.Now,
		exitFn:  os.Exit,
		goos:    runtime.GOOS,
		goarch:  runtime.GOARCH,
		state:   State{Status: StatusIdle, CurrentVersion: ResolveCurrentVersion(defaultVersion)},
	}
	s.client = &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 8 {
				return errors.New("重定向过多")
			}
			if !s.trustedURL(req.URL.String()) {
				return errors.New("更新地址未通过安全校验")
			}
			return nil
		},
	}
	s.installFn = s.installDarwin
	if s.goos == "windows" {
		s.windowsInstalled = installedWindowsExecutable() != ""
		s.installFn = s.installWindows
	}
	if os.Getenv("REDCAT_UPDATE_RECOVERED") == "1" {
		_ = os.Unsetenv("REDCAT_UPDATE_RECOVERED")
		s.state.Status = StatusError
		s.state.Recovered = true
	}
	return s
}

// WithQuit lets the desktop shell save window state and close normally before
// the updater replaces application files.
func (s *Service) WithQuit(quit func()) *Service {
	s.exitFn = func(int) { quit() }
	return s
}

func (s *Service) supportsInstall() bool {
	return s.goos == "darwin" || (s.goos == "windows" && s.windowsInstalled)
}

// ResolveCurrentVersion reads REDCAT_VERSION, then the macOS bundle's
// Info.plist, falling back to the version compiled into the host.
func ResolveCurrentVersion(fallback string) string {
	if v := strings.TrimSpace(os.Getenv("REDCAT_VERSION")); v != "" {
		return strings.TrimPrefix(v, "v")
	}
	if exe, err := os.Executable(); err == nil {
		if idx := strings.Index(exe, ".app/Contents/MacOS/"); idx >= 0 {
			plistPath := exe[:idx+4] + "/Contents/Info.plist"
			if raw, err := os.ReadFile(plistPath); err == nil {
				re := regexp.MustCompile(`(?s)<key>CFBundleShortVersionString</key>\s*<string>([^<]+)</string>`)
				if m := re.FindSubmatch(raw); len(m) == 2 {
					if v := strings.TrimSpace(string(m[1])); v != "" {
						return strings.TrimPrefix(v, "v")
					}
				}
			}
		}
	}
	return fallback
}

func (s *Service) Status() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

func (s *Service) setState(update func(*State)) {
	s.mu.Lock()
	update(&s.state)
	s.mu.Unlock()
}

var semverRe = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?$`)

type semver struct {
	nums [3]int
	pre  string
}

func parseSemver(raw string) (semver, bool) {
	m := semverRe.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return semver{}, false
	}
	var v semver
	for i := range 3 {
		_, _ = fmt.Sscanf(m[i+1], "%d", &v.nums[i])
	}
	v.pre = m[4]
	return v, true
}

func compareSemver(a, b semver) int {
	for i := range 3 {
		if a.nums[i] != b.nums[i] {
			if a.nums[i] > b.nums[i] {
				return 1
			}
			return -1
		}
	}
	if a.pre == b.pre {
		return 0
	}
	if a.pre == "" {
		return 1
	}
	if b.pre == "" {
		return -1
	}
	return comparePrerelease(a.pre, b.pre)
}

func comparePrerelease(a, b string) int {
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")
	n := min(len(aParts), len(bParts))
	for i := range n {
		if aParts[i] == bParts[i] {
			continue
		}
		aNum, aErr := strconv.Atoi(aParts[i])
		bNum, bErr := strconv.Atoi(bParts[i])
		switch {
		case aErr == nil && bErr == nil:
			if aNum > bNum {
				return 1
			}
			return -1
		case aErr == nil:
			// SemVer 2.0.0: numeric identifiers always have lower precedence than non-numeric.
			return -1
		case bErr == nil:
			return 1
		case aParts[i] > bParts[i]:
			return 1
		default:
			return -1
		}
	}
	if len(aParts) > len(bParts) {
		return 1
	}
	if len(aParts) < len(bParts) {
		return -1
	}
	return 0
}

// IsNewer reports whether tag is a newer semver than current.
func IsNewer(tag, current string) bool {
	next, ok := parseSemver(tag)
	if !ok {
		return false
	}
	cur, ok := parseSemver(current)
	if !ok {
		return false
	}
	return compareSemver(next, cur) > 0
}

func (s *Service) trustedURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return false
	}
	if parsed.Scheme == "https" {
		host := strings.ToLower(parsed.Hostname())
		return host == "github.com" || strings.HasSuffix(host, ".githubusercontent.com") || host == "objects.githubusercontent.com"
	}
	if parsed.Scheme == "http" && s.allowLoopback {
		host := strings.ToLower(parsed.Hostname())
		return host == "127.0.0.1" || host == "localhost" || host == "::1"
	}
	return false
}

// Check fetches recent releases and selects the highest semver newer than the
// running version, including preview (prerelease) builds.
func (s *Service) Check(ctx context.Context) (State, error) {
	s.mu.Lock()
	if s.state.Status == StatusDownloading || s.state.Status == StatusInstalling || s.state.Status == StatusChecking {
		current := s.state
		s.mu.Unlock()
		return current, nil
	}
	s.state.Status = StatusChecking
	s.state.Message = ""
	s.mu.Unlock()

	releases, err := s.fetchReleases(ctx)
	if err != nil {
		s.setState(func(st *State) {
			st.Status = StatusError
			st.Message = err.Error()
			st.CheckedAt = s.now().UTC().Format(time.RFC3339)
		})
		return s.Status(), err
	}

	current := s.Status().CurrentVersion
	var best *release
	var bestVersion semver
	for i := range releases {
		rel := releases[i]
		if rel.Draft {
			continue
		}
		version, ok := parseSemver(rel.TagName)
		if !ok {
			continue
		}
		if best == nil || compareSemver(version, bestVersion) > 0 {
			copy := rel
			best = &copy
			bestVersion = version
		}
	}

	now := s.now().UTC().Format(time.RFC3339)
	if best == nil || !IsNewer(best.TagName, current) {
		state := State{Status: StatusUpToDate, CurrentVersion: current, CheckedAt: now}
		if best != nil {
			state.LatestVersion = strings.TrimPrefix(strings.TrimSpace(best.TagName), "v")
			state.TagName = best.TagName
		}
		s.mu.Lock()
		s.state = state
		s.mu.Unlock()
		return state, nil
	}

	assetName, assetURL := selectAsset(*best, s.goos, s.goarch)
	checksumURL := ""
	for _, asset := range best.Assets {
		if strings.EqualFold(asset.Name, "SHA256SUMS.txt") {
			checksumURL = asset.BrowserDownloadURL
			break
		}
	}
	title := strings.TrimSpace(best.Name)
	if title == "" {
		title = strings.TrimSpace(best.TagName)
	}
	state := State{
		Status:         StatusAvailable,
		CurrentVersion: current,
		LatestVersion:  strings.TrimPrefix(strings.TrimSpace(best.TagName), "v"),
		TagName:        best.TagName,
		ReleaseTitle:   title,
		ReleaseURL:     best.HTMLURL,
		AssetName:      assetName,
		CanApply:       s.supportsInstall() && s.trustedURL(assetURL) && s.trustedURL(checksumURL),
		AssetURL:       assetURL,
		ChecksumURL:    checksumURL,
		Notes:          truncate(best.Body, 4000),
		PublishedAt:    best.PublishedAt,
		Prerelease:     best.Prerelease,
		CheckedAt:      now,
	}
	if assetURL == "" {
		state.Message = "该版本没有适配当前平台的安装包，请前往发布页手动下载"
	}
	s.mu.Lock()
	s.state = state
	s.mu.Unlock()
	return state, nil
}

func (s *Service) fetchReleases(ctx context.Context) ([]release, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/releases?per_page=20", s.apiBase, s.repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "redcat/"+s.Status().CurrentVersion)
	res, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("检查更新失败：%w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
		return nil, fmt.Errorf("检查更新失败：GitHub 返回 HTTP %d", res.StatusCode)
	}
	var releases []release
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&releases); err != nil {
		return nil, errors.New("检查更新失败：发布信息不是有效 JSON")
	}
	return releases, nil
}

func selectAsset(rel release, goos, goarch string) (string, string) {
	for _, asset := range rel.Assets {
		name := strings.ToLower(asset.Name)
		switch goos {
		case "darwin":
			if strings.HasSuffix(name, ".dmg") {
				return asset.Name, asset.BrowserDownloadURL
			}
		case "windows":
			if strings.HasSuffix(name, "-"+goarch+".exe") {
				return asset.Name, asset.BrowserDownloadURL
			}
		}
	}
	return "", ""
}

// Apply starts a background download + verified install. The returned state is
// the immediate transition; callers poll Status for progress.
func (s *Service) Apply() (State, error) {
	s.mu.Lock()
	if s.applying || s.state.Status == StatusDownloading || s.state.Status == StatusInstalling {
		st := s.state
		s.mu.Unlock()
		return st, nil
	}
	st := s.state
	if st.Status != StatusAvailable {
		s.mu.Unlock()
		return st, errors.New("当前没有可安装的更新")
	}
	if st.AssetURL == "" {
		s.mu.Unlock()
		return st, errors.New("该版本没有适配当前平台的安装包")
	}
	if !s.trustedURL(st.AssetURL) || (st.ChecksumURL != "" && !s.trustedURL(st.ChecksumURL)) {
		s.mu.Unlock()
		return st, errors.New("更新地址未通过安全校验")
	}
	if !s.supportsInstall() {
		s.mu.Unlock()
		return st, errors.New("当前平台暂不支持一键更新，请前往发布页下载安装包")
	}
	s.applying = true
	s.state.Status = StatusDownloading
	s.state.Message = ""
	updated := s.state
	s.mu.Unlock()

	go s.applyAsync(updated)
	return updated, nil
}

func (s *Service) applyAsync(plan State) {
	defer func() {
		s.mu.Lock()
		s.applying = false
		s.mu.Unlock()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	fail := func(err error) {
		s.setState(func(st *State) {
			st.Status = StatusError
			st.Message = err.Error()
		})
	}

	path, err := s.downloadVerified(ctx, plan)
	if err != nil {
		fail(err)
		return
	}

	s.setState(func(st *State) {
		st.Status = StatusInstalling
		st.Message = "正在替换并重启 redcat…"
	})
	if err := s.installFn(ctx, path, plan.LatestVersion); err != nil {
		_ = os.Remove(path)
		fail(err)
		return
	}
	go func() {
		time.Sleep(600 * time.Millisecond)
		s.exitFn(0)
	}()
}

func (s *Service) downloadVerified(ctx context.Context, plan State) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, plan.AssetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "redcat/"+plan.CurrentVersion)
	client := &http.Client{Timeout: 5 * time.Minute, CheckRedirect: s.client.CheckRedirect}
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载更新安装包失败：%w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
		return "", fmt.Errorf("下载更新安装包失败：HTTP %d", res.StatusCode)
	}
	suffix := ".dmg"
	if s.goos == "windows" {
		suffix = ".exe"
	}
	tmp, err := os.CreateTemp("", "redcat-update-*"+suffix)
	if err != nil {
		return "", err
	}
	path := tmp.Name()
	hash := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(tmp, hash), io.LimitReader(res.Body, maxAssetBytes+1))
	closeErr := tmp.Close()
	if copyErr != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("保存更新安装包失败：%w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(path)
		return "", closeErr
	}
	if written > maxAssetBytes {
		_ = os.Remove(path)
		return "", errors.New("更新安装包超过大小上限")
	}
	if written < 256*1024 {
		_ = os.Remove(path)
		return "", errors.New("下载的安装包异常偏小")
	}
	actual := hex.EncodeToString(hash.Sum(nil))
	if err := s.verifyChecksum(ctx, plan, actual); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return path, nil
}

func (s *Service) verifyChecksum(ctx context.Context, plan State, actual string) error {
	if plan.ChecksumURL == "" {
		return errors.New("发布缺少 SHA256SUMS.txt，已取消安装")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, plan.ChecksumURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "redcat/"+plan.CurrentVersion)
	client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: s.client.CheckRedirect}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("下载校验文件失败：%w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("下载校验文件失败：HTTP %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 256<<10))
	if err != nil {
		return err
	}
	expected := ""
	for line := range strings.SplitSeq(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.TrimPrefix(strings.TrimPrefix(fields[1], "*"), "./") == plan.AssetName {
			expected = strings.ToLower(fields[0])
			break
		}
	}
	if expected == "" {
		return errors.New("校验文件中没有当前安装包的校验值")
	}
	if expected != strings.ToLower(actual) {
		return errors.New("安装包 SHA-256 校验失败，已取消安装")
	}
	return nil
}

func truncate(text string, limit int) string {
	text = strings.TrimSpace(text)
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}

func (s *Service) installDarwin(ctx context.Context, dmgPath, version string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	idx := strings.Index(exe, ".app/Contents/MacOS/")
	if idx < 0 {
		return errors.New("当前不是安装版 redcat.app，无法自动替换")
	}
	targetApp := exe[:idx+4]
	dir := filepath.Dir(targetApp)
	if info, err := os.Stat(targetApp); err != nil || !info.IsDir() {
		return errors.New("找不到当前 redcat.app 安装位置")
	}
	// Confirm the install directory is writable before staging anything.
	probe, err := os.CreateTemp(dir, ".redcat-write-*.tmp")
	if err != nil {
		return errors.New("没有权限写入应用目录，请手动下载更新")
	}
	probePath := probe.Name()
	_ = probe.Close()
	_ = os.Remove(probePath)

	mountDir, err := os.MkdirTemp("", "redcat-mnt-*")
	if err != nil {
		return err
	}
	attach := exec.CommandContext(ctx, "/usr/bin/hdiutil", "attach", "-nobrowse", "-readonly", "-mountpoint", mountDir, dmgPath)
	if out, err := attach.CombinedOutput(); err != nil {
		_ = os.RemoveAll(mountDir)
		return fmt.Errorf("挂载更新 DMG 失败：%s", strings.TrimSpace(string(out)))
	}
	staged := filepath.Join(mountDir, "redcat.app")
	if info, err := os.Stat(staged); err != nil || !info.IsDir() {
		_ = exec.CommandContext(ctx, "/usr/bin/hdiutil", "detach", "-quiet", mountDir).Run()
		_ = os.RemoveAll(mountDir)
		return errors.New("镜像中未找到有效的 redcat.app")
	}
	scriptFile, err := os.CreateTemp("", "redcat-apply-*.sh")
	if err != nil {
		_ = exec.CommandContext(ctx, "/usr/bin/hdiutil", "detach", "-quiet", mountDir).Run()
		_ = os.RemoveAll(mountDir)
		return err
	}
	scriptPath := scriptFile.Name()
	script := buildDarwinApplyScript(os.Getpid(), targetApp, mountDir, dmgPath, scriptPath)
	if err := scriptFile.Chmod(0o700); err != nil {
		_ = scriptFile.Close()
		_ = os.Remove(scriptPath)
		_ = exec.CommandContext(ctx, "/usr/bin/hdiutil", "detach", "-quiet", mountDir).Run()
		_ = os.RemoveAll(mountDir)
		return err
	}
	if _, err := scriptFile.WriteString(script); err != nil {
		_ = scriptFile.Close()
		_ = os.Remove(scriptPath)
		_ = exec.CommandContext(ctx, "/usr/bin/hdiutil", "detach", "-quiet", mountDir).Run()
		_ = os.RemoveAll(mountDir)
		return err
	}
	if err := scriptFile.Close(); err != nil {
		_ = os.Remove(scriptPath)
		_ = exec.CommandContext(ctx, "/usr/bin/hdiutil", "detach", "-quiet", mountDir).Run()
		_ = os.RemoveAll(mountDir)
		return err
	}
	cmd := exec.CommandContext(context.Background(), "/bin/sh", scriptPath)
	if err := cmd.Start(); err != nil {
		_ = os.Remove(scriptPath)
		_ = exec.CommandContext(ctx, "/usr/bin/hdiutil", "detach", "-quiet", mountDir).Run()
		_ = os.RemoveAll(mountDir)
		return fmt.Errorf("启动更新脚本失败：%w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func buildDarwinApplyScript(pid int, targetApp, mountDir, dmgPath, scriptPath string) string {
	quote := func(v string) string {
		return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'"
	}
	return fmt.Sprintf(`#!/bin/sh
PID=%d
TARGET=%s
MNT=%s
DMG=%s
SELF=%s

i=0
while kill -0 "$PID" 2>/dev/null && [ "$i" -lt 100 ]; do
  sleep 0.2
  i=$((i + 1))
done

BACKUP="${TARGET}.update-bak"
rm -rf "$BACKUP"
if [ -d "$TARGET" ]; then
  mv "$TARGET" "$BACKUP" || exit 1
fi
if /usr/bin/ditto "$MNT/redcat.app" "$TARGET"; then
  rm -rf "$BACKUP"
  /usr/bin/xattr -dr com.apple.quarantine "$TARGET" 2>/dev/null || true
else
  rm -rf "$TARGET"
  [ -d "$BACKUP" ] && mv "$BACKUP" "$TARGET"
  /usr/bin/hdiutil detach -quiet "$MNT" 2>/dev/null || true
  rm -rf "$MNT" "$DMG" "$SELF"
  exit 1
fi

/usr/bin/hdiutil detach -quiet "$MNT" 2>/dev/null || true
rm -rf "$MNT" "$DMG"
/usr/bin/open -n "$TARGET"
rm -f "$SELF"
`, pid, quote(targetApp), quote(mountDir), quote(dmgPath), quote(scriptPath))
}
