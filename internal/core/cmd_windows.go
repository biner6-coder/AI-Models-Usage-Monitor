//go:build windows

package core

import (
	"context"
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

func runHiddenCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	return cmd.Output()
}
