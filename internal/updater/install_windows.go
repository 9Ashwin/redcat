package updater

import (
	"context"
	_ "embed"
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf16"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\app.redcat.desktop`

//go:embed install_windows.ps1
var windowsInstallScript string

func installedWindowsExecutable() string {
	key, err := registry.OpenKey(registry.CURRENT_USER, uninstallKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	dir, _, err := key.GetStringValue("InstallLocation")
	if err != nil || !filepath.IsAbs(dir) {
		return ""
	}
	exe, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Clean(exe), filepath.Join(dir, "redcat.exe")) {
		return ""
	}
	return exe
}

func (s *Service) installWindows(ctx context.Context, installer, version string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	exe := installedWindowsExecutable()
	if exe == "" {
		return errors.New("找不到当前 RedCat 的 Windows 安装位置，请手动下载安装包")
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	var encoded []byte
	for _, unit := range utf16.Encode([]rune(windowsInstallScript)) {
		encoded = append(encoded, byte(unit), byte(unit>>8))
	}
	// The installer must outlive the request context and the desktop process.
	cmd := exec.CommandContext(context.Background(), filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"),
		"-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded))
	cmd.Dir = system
	cmd.Env = append(os.Environ(),
		"REDCAT_INSTALLER="+installer,
		"REDCAT_UPDATE_EXE="+exe,
		"REDCAT_UPDATE_PID="+strconv.Itoa(os.Getpid()),
		"REDCAT_UPDATE_VERSION="+strings.SplitN(version, "-", 2)[0],
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			// If the original process is still alive (for example, quitting was
			// cancelled), let the user retry instead of leaving the UI busy.
			s.setState(func(st *State) {
				st.Status = StatusError
				st.Message = "更新未完成，请关闭 RedCat 后重试，或从发布页下载安装包。"
			})
		}
	}()
	return nil
}
