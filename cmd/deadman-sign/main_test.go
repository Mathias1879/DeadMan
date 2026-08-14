// cmd/deadman-sign/main_test.go
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mathias1879/deadman/internal/token"
)

func TestKeygenThenSignVerifies(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "deadman.key")
	pubPath := filepath.Join(dir, "deadman.pub")

	if err := runKeygen(keyPath, pubPath); err != nil {
		t.Fatalf("keygen: %v", err)
	}
	info, err := os.Stat(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("private key mode = %v, want 0600", info.Mode().Perm())
	}

	env, err := runSign(keyPath, token.Token{
		Machine: "arcadia",
		Issued:  time.Now().UTC(),
		Expires: time.Now().UTC().Add(24 * time.Hour),
		Nonce:   "abcd",
		Epoch:   1,
		Wipe:    false,
	})
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	pubB64, err := os.ReadFile(pubPath)
	if err != nil {
		t.Fatal(err)
	}
	pubRaw, err := base64.StdEncoding.DecodeString(string(pubB64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := token.Verify(env, ed25519.PublicKey(pubRaw)); err != nil {
		t.Fatalf("verify with generated pub: %v", err)
	}
}

// TestLoadPrivToleratesTrailingNewline verifies FIX 4: loadPriv must tolerate
// a trailing newline in the key file (e.g. appended by an editor or `echo`)
// via strings.TrimSpace before base64-decoding.
func TestLoadPrivToleratesTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "deadman.key")
	pubPath := filepath.Join(dir, "deadman.pub")

	if err := runKeygen(keyPath, pubPath); err != nil {
		t.Fatalf("keygen: %v", err)
	}

	b, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, append(b, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}

	priv, err := loadPriv(keyPath)
	if err != nil {
		t.Fatalf("loadPriv with trailing newline: %v", err)
	}

	env, err := token.Sign(token.Token{
		Machine: "arcadia",
		Issued:  time.Now().UTC(),
		Expires: time.Now().UTC().Add(24 * time.Hour),
		Nonce:   "abcd",
		Epoch:   1,
	}, priv)
	if err != nil {
		t.Fatalf("sign with loaded key: %v", err)
	}

	pubB64, err := os.ReadFile(pubPath)
	if err != nil {
		t.Fatal(err)
	}
	pubRaw, err := base64.StdEncoding.DecodeString(string(pubB64))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := token.Verify(env, ed25519.PublicKey(pubRaw)); err != nil {
		t.Fatalf("verify signature produced by trailing-newline-tolerant key: %v", err)
	}
}
