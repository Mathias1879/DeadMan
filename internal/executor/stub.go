package executor

import "os"

// stub writes a marker file instead of wiping. For VM harness use only.
type stub struct{ markerPath string }

func NewStub(markerPath string) Executor { return &stub{markerPath: markerPath} }

func (s *stub) PreflightEncrypted() error { return nil }

func (s *stub) Fire() error {
	return os.WriteFile(s.markerPath, []byte("FIRED\n"), 0o600)
}
