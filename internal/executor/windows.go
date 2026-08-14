//go:build windows

package executor

import (
	"fmt"
	"strings"
)

type windowsExec struct{ r CommandRunner }

func NewWindows(r CommandRunner) Executor { return &windowsExec{r: r} }

func (w *windowsExec) PreflightEncrypted() error {
	out, err := w.r.Run("manage-bde", "-status", "C:")
	if err != nil {
		return fmt.Errorf("manage-bde status: %w", err)
	}
	if !strings.Contains(string(out), "Protection On") {
		return fmt.Errorf("BitLocker protection not On; refusing to arm")
	}
	return nil
}

// Fire deletes all key protectors for C: (discarding the sealed volume master
// key) and forces an immediate reboot. Without protectors the volume cannot be
// unlocked on next boot.
func (w *windowsExec) Fire() error {
	if _, err := w.r.Run("manage-bde", "-protectors", "-delete", "C:"); err != nil {
		_, _ = w.r.Run("shutdown", "/r", "/t", "0")
		return fmt.Errorf("delete protectors: %w", err)
	}
	_, err := w.r.Run("shutdown", "/r", "/t", "0")
	return err
}
