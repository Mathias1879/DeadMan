//go:build darwin

package executor

import (
	"errors"
	"strings"
	"testing"
)

type fakeRunner struct {
	responses map[string]string
	err       map[string]error
	calls     []string
}

func (f *fakeRunner) Run(name string, args ...string) ([]byte, error) {
	key := name + " " + strings.Join(args, " ")
	f.calls = append(f.calls, key)
	for k, v := range f.responses {
		if strings.HasPrefix(key, k) {
			return []byte(v), f.err[k]
		}
	}
	return nil, errors.New("no fake for: " + key)
}

func TestDarwinPreflightPassesWhenFileVaultOn(t *testing.T) {
	r := &fakeRunner{responses: map[string]string{"fdesetup status": "FileVault is On."}}
	if err := NewDarwin(r).PreflightEncrypted(); err != nil {
		t.Fatalf("preflight should pass: %v", err)
	}
}

func TestDarwinPreflightFailsWhenFileVaultOff(t *testing.T) {
	r := &fakeRunner{responses: map[string]string{"fdesetup status": "FileVault is Off."}}
	if err := NewDarwin(r).PreflightEncrypted(); err == nil {
		t.Fatal("preflight must fail when FileVault Off")
	}
}
