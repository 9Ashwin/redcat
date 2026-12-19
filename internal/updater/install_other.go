//go:build !windows

package updater

import (
	"context"
	"errors"
)

func installedWindowsExecutable() string { return "" }

func (*Service) installWindows(context.Context, string, string) error {
	return errors.New("Windows 安装程序无法在当前平台运行")
}
