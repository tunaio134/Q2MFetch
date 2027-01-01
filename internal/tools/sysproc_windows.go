//go:build windows

package tools

import (
	"os/exec"
	"syscall"
)

// hideWindow 避免每次跑 --version 时闪出控制台窗口。
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
