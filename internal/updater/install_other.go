//go:build !windows

package updater

import (
	"context"
	"errors"
)

func installedWindowsExecutable() string { return "" }

func (*Service) installWindows(context.Context, string, string) error {
	return errors.New("当前平台无法运行 Windows 安装程序")
}
