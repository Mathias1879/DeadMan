//go:build darwin

package executor

import (
	"fmt"
	"strings"
)

type darwinExec struct{ r CommandRunner }

func NewDarwin(r CommandRunner) Executor { return &darwinExec{r: r} }

func (d *darwinExec) PreflightEncrypted() error {
	out, err := d.r.Run("fdesetup", "status")
	if err != nil {
		return fmt.Errorf("fdesetup status: %w", err)
	}
	if !strings.Contains(string(out), "FileVault is On") {
		return fmt.Errorf("FileVault is not On; refusing to arm (got: %q)", strings.TrimSpace(string(out)))
	}
	return nil
}

// Fire destroys the APFS data container (whose contents are FileVault-encrypted,
// so deleting the container discards the only path to the key material) and then
// forces an immediate reboot into an unusable state. The exact destructive
// commands are isolated here and only ever run on a real armed host.
func (d *darwinExec) Fire() error {
	// Identify the synthesized APFS container for the data volume, then delete it.
	// diskLabel discovery is intentionally simple: operate on disk1 (Apple silicon
	// internal APFS container). The harness overrides Fire via the stub; on real
	// hardware this is validated during the two-fire gate on Salty-Wench first.
	if _, err := d.r.Run("diskutil", "apfs", "deleteContainer", "disk1"); err != nil {
		// Even if deleteContainer is refused, fall through to reboot; a subsequent
		// boot with destroyed key material is still unrecoverable if keys were
		// invalidated. Log via returned error but continue to reboot.
		_, _ = d.r.Run("shutdown", "-r", "now")
		return fmt.Errorf("deleteContainer: %w", err)
	}
	_, err := d.r.Run("shutdown", "-r", "now")
	return err
}
