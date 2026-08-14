// internal/agent/loop_test.go
package agent

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mathias1879/deadman/internal/notify"
	"github.com/mathias1879/deadman/internal/token"
)

type markerExec struct{ fired bool }

func (m *markerExec) PreflightEncrypted() error { return nil }
func (m *markerExec) Fire() error               { m.fired = true; return nil }

// preflightFailExec simulates an executor whose disk cannot be
// cryptographically erased (spec non-negotiable #3): PreflightEncrypted
// always fails, and Fire must never be called as a result of arming.
type preflightFailExec struct{ fired bool }

func (p *preflightFailExec) PreflightEncrypted() error { return errors.New("not encrypted") }
func (p *preflightFailExec) Fire() error               { p.fired = true; return nil }

func writeToken(t *testing.T, path string, priv ed25519.PrivateKey, tok token.Token) {
	t.Helper()
	env, err := token.Sign(tok, priv)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, env, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTickLiveTokenSleeps(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")

	// arm the machine first via saved state
	must(t, SaveState(statePath, State{Machine: "arcadia", Armed: true, LastWallclock: base}))

	now := base
	writeToken(t, tokPath, priv, token.Token{Machine: "arcadia", Issued: now,
		Expires: now.Add(24 * time.Hour), Nonce: "n", Epoch: 1})

	ex := &markerExec{}
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	d, err := Tick(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if d.Action != ActionSleep || ex.fired {
		t.Fatalf("expected sleep, got %v fired=%v", d.Action, ex.fired)
	}
}

func TestTickExpiredFires(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")

	// state armed, with an old high-water expiry already in the past
	must(t, SaveState(statePath, State{Machine: "arcadia", Armed: true,
		HighestEpoch: 1, HighestExpires: base.Add(-time.Minute), LastWallclock: base}))

	// stale token on disk (epoch 1, already expired) — must not save the machine
	writeToken(t, tokPath, priv, token.Token{Machine: "arcadia", Issued: base.Add(-25 * time.Hour),
		Expires: base.Add(-time.Minute), Nonce: "n", Epoch: 1})

	ex := &markerExec{}
	now := base
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	d, err := Tick(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if d.Action != ActionFire || !ex.fired {
		t.Fatalf("expected fire, got %v fired=%v", d.Action, ex.fired)
	}
}

func TestTickArmCommandArmsAndPersists(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")
	must(t, SaveState(statePath, State{Machine: "arcadia", Armed: false, LastWallclock: base}))

	now := base
	writeToken(t, tokPath, priv, token.Token{Machine: "arcadia", Issued: now,
		Expires: now.Add(time.Minute), Nonce: "arm:1", Epoch: 10})

	ex := &markerExec{}
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	if _, err := Tick(cfg); err != nil {
		t.Fatal(err)
	}
	st, _ := LoadState(statePath)
	if !st.Armed {
		t.Fatal("arm command via Tick did not persist Armed=true")
	}
	if st.HighestEpoch != 10 {
		t.Fatalf("expected HighestEpoch=10 after arm, got %d", st.HighestEpoch)
	}
}

// TestTickArmCommandReplayRejected verifies the anti-replay guard: once an
// arm command at epoch 10 has been applied (HighestEpoch -> 10), a captured
// disarm-style token at epoch 5 (<= HighestEpoch) must NOT be applied — the
// machine must stay armed. A fresh disarm token at epoch 11 (> HighestEpoch)
// must then be applied.
func TestTickArmCommandReplayRejected(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")
	must(t, SaveState(statePath, State{Machine: "arcadia", Armed: false, LastWallclock: base}))

	now := base

	// Step 1: arm with epoch 10 — should arm and advance HighestEpoch to 10.
	writeToken(t, tokPath, priv, token.Token{Machine: "arcadia", Issued: now,
		Expires: now.Add(time.Minute), Nonce: "arm:1", Epoch: 10})
	ex := &markerExec{}
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}
	if _, err := Tick(cfg); err != nil {
		t.Fatal(err)
	}
	st, _ := LoadState(statePath)
	if !st.Armed || st.HighestEpoch != 10 {
		t.Fatalf("setup failed: expected armed with HighestEpoch=10, got armed=%v epoch=%d", st.Armed, st.HighestEpoch)
	}

	// Step 2: replay a captured disarm token at epoch 5 (<= HighestEpoch=10).
	// This simulates an attacker replaying an old captured control token.
	writeToken(t, tokPath, priv, token.Token{Machine: "arcadia", Issued: now,
		Expires: now.Add(time.Minute), Nonce: "disarm:1", Epoch: 5})
	if _, err := Tick(cfg); err != nil {
		t.Fatal(err)
	}
	st, _ = LoadState(statePath)
	if !st.Armed {
		t.Fatal("replayed disarm token at epoch <= HighestEpoch was applied — replay guard failed")
	}
	if st.HighestEpoch != 10 {
		t.Fatalf("HighestEpoch must not move backward on rejected replay, got %d", st.HighestEpoch)
	}

	// Step 3: a genuinely fresh disarm token at epoch 11 (> HighestEpoch=10)
	// must be applied.
	writeToken(t, tokPath, priv, token.Token{Machine: "arcadia", Issued: now,
		Expires: now.Add(time.Minute), Nonce: "disarm:2", Epoch: 11})
	if _, err := Tick(cfg); err != nil {
		t.Fatal(err)
	}
	st, _ = LoadState(statePath)
	if st.Armed {
		t.Fatal("fresh disarm token at epoch > HighestEpoch was not applied")
	}
	if st.HighestEpoch != 11 {
		t.Fatalf("expected HighestEpoch=11 after fresh disarm, got %d", st.HighestEpoch)
	}
}

// TestTickFreshDisarmApplies verifies that from an armed state with
// HighestEpoch=10, a not-yet-expired disarm token at epoch 11 disarms the
// machine and advances HighestEpoch to 11.
func TestTickFreshDisarmApplies(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")
	must(t, SaveState(statePath, State{Machine: "arcadia", Armed: true,
		HighestEpoch: 10, LastWallclock: base}))

	now := base
	writeToken(t, tokPath, priv, token.Token{Machine: "arcadia", Issued: now,
		Expires: now.Add(time.Minute), Nonce: "disarm:1", Epoch: 11})

	ex := &markerExec{}
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	if _, err := Tick(cfg); err != nil {
		t.Fatal(err)
	}
	st, _ := LoadState(statePath)
	if st.Armed {
		t.Fatal("expected machine to be disarmed after fresh disarm token")
	}
	if st.HighestEpoch != 11 {
		t.Fatalf("expected HighestEpoch=11 after disarm, got %d", st.HighestEpoch)
	}
}

// TestTickDisarmedExpiredLogsOnly pins the single most important safety
// property at the integration level: a DISARMED machine whose high-water
// expiry has already passed, with no live token to revive it, must never
// call Exec.Fire(). It must downgrade to ActionLogOnly instead.
func TestTickDisarmedExpiredLogsOnly(t *testing.T) {
	dir := t.TempDir()
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json") // deliberately not created — no token file

	must(t, SaveState(statePath, State{
		Machine:        "arcadia",
		Armed:          false,
		HighestEpoch:   5,
		HighestExpires: base.Add(-time.Minute),
		LastWallclock:  base,
	}))

	ex := &markerExec{}
	now := base
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	d, err := Tick(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if d.Action != ActionLogOnly {
		t.Fatalf("expected ActionLogOnly for disarmed+expired, got %v", d.Action)
	}
	if ex.fired {
		t.Fatal("SAFETY VIOLATION: Exec.Fire() was called on a DISARMED machine")
	}
	st, _ := LoadState(statePath)
	if st.Armed {
		t.Fatal("expected machine to remain disarmed")
	}
}

// TestTickTamperedTokenTreatedAsNoToken verifies a token signed by a key
// other than cfg.PubKey (i.e. tampered or forged) fails verification and is
// treated as if no token were present at all — it must not be able to keep
// an armed, expired machine alive.
func TestTickTamperedTokenTreatedAsNoToken(t *testing.T) {
	dir := t.TempDir()
	pub, _, _ := ed25519.GenerateKey(rand.Reader)       // the key cfg trusts
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader) // NOT cfg's key
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")

	must(t, SaveState(statePath, State{
		Machine:        "arcadia",
		Armed:          true,
		HighestEpoch:   1,
		HighestExpires: base.Add(-time.Minute),
		LastWallclock:  base,
	}))

	now := base
	// Signed with a different key than cfg.PubKey trusts — Verify must fail.
	writeToken(t, tokPath, otherPriv, token.Token{Machine: "arcadia", Issued: now,
		Expires: now.Add(24 * time.Hour), Nonce: "n", Epoch: 99})

	ex := &markerExec{}
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	d, err := Tick(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if d.Action != ActionFire || !ex.fired {
		t.Fatalf("expected fire (tampered token ignored, high-water expired), got %v fired=%v", d.Action, ex.fired)
	}
}

// TestTickReadErrorSurfaced verifies Tick surfaces genuine token-read errors
// (anything other than fs.ErrNotExist) rather than silently swallowing them.
// A directory at TokenPath makes os.ReadFile return a non-ErrNotExist error
// on every platform this project targets (darwin/linux/windows).
func TestTickReadErrorSurfaced(t *testing.T) {
	dir := t.TempDir()
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")

	must(t, SaveState(statePath, State{Machine: "arcadia", Armed: false, LastWallclock: base}))
	if err := os.MkdirAll(tokPath, 0o755); err != nil {
		t.Fatal(err)
	}

	ex := &markerExec{}
	now := base
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	_, err := Tick(cfg)
	if err == nil {
		t.Fatal("expected Tick to surface a non-ErrNotExist read error for a directory at TokenPath, got nil")
	}
}

// TestTickArmRefusedWhenPreflightFails verifies spec non-negotiable #3: the
// agent must refuse to transition a machine from disarmed to armed when
// Exec.PreflightEncrypted() fails (disk cannot be cryptographically erased).
// The machine must stay disarmed, the token's epoch must still be consumed
// (anti-replay), and Fire must never be called.
func TestTickArmRefusedWhenPreflightFails(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")
	must(t, SaveState(statePath, State{Machine: "arcadia", Armed: false, LastWallclock: base}))

	now := base
	writeToken(t, tokPath, priv, token.Token{Machine: "arcadia", Issued: now,
		Expires: now.Add(time.Minute), Nonce: "arm:1", Epoch: 10})

	ex := &preflightFailExec{}
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	d, err := Tick(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if d.Action != ActionSleep {
		t.Fatalf("expected ActionSleep on arm refusal, got %v", d.Action)
	}
	if ex.fired {
		t.Fatal("SAFETY VIOLATION: Exec.Fire() was called when arm was refused")
	}
	st, loadErr := LoadState(statePath)
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if st.Armed {
		t.Fatal("expected machine to remain disarmed when PreflightEncrypted fails")
	}
	if st.HighestEpoch != 10 {
		t.Fatalf("expected HighestEpoch=10 (epoch consumed for anti-replay) even on refusal, got %d", st.HighestEpoch)
	}
}

// TestTickBootstrapsMachineIdentity verifies FIX 1: a fresh install (state
// with Machine == "") bootstraps st.Machine from cfg.Machine on the very
// first Tick, so a legitimate arm token for that machine is no longer
// silently ignored by a "arcadia" != "" mismatch.
func TestTickBootstrapsMachineIdentity(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")
	// Fresh state: no file on disk at all == zero-value State{} (Machine "").

	now := base
	writeToken(t, tokPath, priv, token.Token{Machine: "arcadia", Issued: now,
		Expires: now.Add(time.Minute), Nonce: "arm:1", Epoch: 1})

	ex := &markerExec{}
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath, Machine: "arcadia",
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	if _, err := Tick(cfg); err != nil {
		t.Fatal(err)
	}
	st, err := LoadState(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Machine != "arcadia" {
		t.Fatalf("expected bootstrapped Machine=arcadia, got %q", st.Machine)
	}
	if !st.Armed {
		t.Fatal("expected Armed=true after arm token applied post-bootstrap")
	}
}

// TestTickMismatchedArmCommandErrors verifies FIX 1: a fresh, well-formed arm
// (or disarm) token whose Machine does not match this machine's identity
// must fail LOUDLY — Tick returns a non-nil error — instead of silently
// no-op'ing. State must not be armed as a result.
func TestTickMismatchedArmCommandErrors(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")
	must(t, SaveState(statePath, State{Machine: "arcadia", Armed: false, LastWallclock: base}))

	now := base
	writeToken(t, tokPath, priv, token.Token{Machine: "salty-wench", Issued: now,
		Expires: now.Add(time.Minute), Nonce: "arm:1", Epoch: 1})

	ex := &markerExec{}
	cfg := Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath, Machine: "arcadia",
		Exec: ex, Notifier: notify.NewLogNotifier(&bytes.Buffer{}), Now: func() time.Time { return now }}

	_, err := Tick(cfg)
	if err == nil {
		t.Fatal("expected Tick to return a non-nil error for a mismatched-machine arm token")
	}
	st, loadErr := LoadState(statePath)
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if st.Armed {
		t.Fatal("state must remain Armed=false when a mismatched-machine arm token errors out")
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
