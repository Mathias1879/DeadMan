//go:build windows

package executor

import (
	"errors"
	"strings"
	"testing"
)

type fakeRunner struct {
	responses map[string]string
	calls     []string
}

func (f *fakeRunner) Run(name string, args ...string) ([]byte, error) {
	key := name + " " + strings.Join(args, " ")
	f.calls = append(f.calls, key)
	for k, v := range f.responses {
		if strings.HasPrefix(key, k) {
			return []byte(v), nil
		}
	}
	return nil, errors.New("no fake for: " + key)
}

func TestWindowsPreflightPassesWhenProtectionOn(t *testing.T) {
	r := &fakeRunner{responses: map[string]string{
		"manage-bde -status C:": "Protection Status: Protection On",
	}}
	if err := NewWindows(r).PreflightEncrypted(); err != nil {
		t.Fatalf("preflight should pass: %v", err)
	}
}

func TestWindowsPreflightFailsWhenProtectionOff(t *testing.T) {
	r := &fakeRunner{responses: map[string]string{
		"manage-bde -status C:": "Protection Status: Protection Off",
	}}
	if err := NewWindows(r).PreflightEncrypted(); err == nil {
		t.Fatal("preflight must fail when protection off")
	}
}
