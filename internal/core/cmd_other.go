//go:build !windows

package core

import (
	"context"
	"os/exec"
)

func runHiddenCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.Output()
}
