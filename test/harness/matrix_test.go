//go:build harness

// test/harness/matrix_test.go
package harness

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mathias1879/deadman/internal/agent"
	"github.com/mathias1879/deadman/internal/executor"
	"github.com/mathias1879/deadman/internal/notify"
	"github.com/mathias1879/deadman/internal/token"
)

// runLifecycle runs a full lifecycle against the stub executor and returns whether
// the marker fired. clockAt supplies the agent's notion of "now" per tick.
func runLifecycle(t *testing.T, setup func(dir string, priv ed25519.PrivateKey, statePath, tokPath string), clocks []time.Time) bool {
	t.Helper()
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	statePath := filepath.Join(dir, "state.json")
	tokPath := filepath.Join(dir, "token.json")
	marker := filepath.Join(dir, "FIRED")
	setup(dir, priv, statePath, tokPath)

	idx := 0
	cfg := agent.Config{PubKey: pub, StatePath: statePath, TokenPath: tokPath,
		Exec: executor.NewStub(marker), Notifier: notify.NewLogNotifier(&bytes.Buffer{}),
		Now: func() time.Time {
			tm := clocks[idx]
			if idx < len(clocks)-1 {
				idx++
			}
			return tm
		}}

	for range clocks {
		_, _ = agent.Tick(cfg)
	}
	_, err := os.Stat(marker)
	return err == nil
}

func armedState(machine string, at time.Time) agent.State {
	return agent.State{Machine: machine, Armed: true, LastWallclock: at}
}

func TestGate_NormalExpiryFires(t *testing.T) {
	start := time.Now().UTC()
	fired := runLifecycle(t, func(dir string, priv ed25519.PrivateKey, sp, tp string) {
		_ = agent.SaveState(sp, armedState("vm", start))
		env, _ := token.Sign(token.Token{Machine: "vm", Issued: start,
			Expires: start.Add(2 * time.Minute), Nonce: "n", Epoch: 1}, priv)
		_ = os.WriteFile(tp, env, 0o600)
	}, []time.Time{start, start.Add(90 * time.Second), start.Add(3 * time.Minute)})
	if !fired {
		t.Fatal("GATE FAIL: normal expiry did not fire")
	}
}

func TestGate_PanicTokenFiresImmediately(t *testing.T) {
	start := time.Now().UTC()
	fired := runLifecycle(t, func(dir string, priv ed25519.PrivateKey, sp, tp string) {
		_ = agent.SaveState(sp, armedState("vm", start))
		env, _ := token.Sign(token.Token{Machine: "vm", Issued: start,
			Expires: start.Add(24 * time.Hour), Nonce: "n", Epoch: 2, Wipe: true}, priv)
		_ = os.WriteFile(tp, env, 0o600)
	}, []time.Time{start})
	if !fired {
		t.Fatal("GATE FAIL: panic token did not fire")
	}
}

func TestGate_DisarmedNeverFires(t *testing.T) {
	start := time.Now().UTC()
	fired := runLifecycle(t, func(dir string, priv ed25519.PrivateKey, sp, tp string) {
		st := armedState("vm", start)
		st.Armed = false
		st.HighestExpires = start.Add(-time.Minute)
		_ = agent.SaveState(sp, st)
	}, []time.Time{start, start.Add(time.Minute)})
	if fired {
		t.Fatal("GATE FAIL: disarmed machine fired")
	}
}
