package executor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStubFireWritesMarker(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "FIRED")
	e := NewStub(marker)
	if err := e.PreflightEncrypted(); err != nil {
		t.Fatalf("stub preflight must pass: %v", err)
	}
	if err := e.Fire(); err != nil {
		t.Fatalf("stub fire: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("marker not written: %v", err)
	}
}
