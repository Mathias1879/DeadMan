// internal/agent/command_test.go
package agent

import (
	"testing"
	"time"

	"github.com/mathias1879/deadman/internal/token"
)

func cmdTok(machine, nonce string, epoch uint64) *token.Token {
	return &token.Token{Machine: machine, Issued: time.Now().UTC(),
		Expires: time.Now().UTC().Add(time.Minute), Nonce: nonce, Epoch: epoch}
}

func TestArmCommandArmsMatchingMachine(t *testing.T) {
	st := State{Machine: "arcadia", Armed: false}
	out, ok := ApplyCommand(cmdTok("arcadia", "arm:xyz", 100), st)
	if !ok || !out.Armed {
		t.Fatalf("arm command should arm: ok=%v armed=%v", ok, out.Armed)
	}
}

func TestDisarmCommandDisarms(t *testing.T) {
	st := State{Machine: "arcadia", Armed: true}
	out, ok := ApplyCommand(cmdTok("arcadia", "disarm:xyz", 101), st)
	if !ok || out.Armed {
		t.Fatalf("disarm command should disarm: ok=%v armed=%v", ok, out.Armed)
	}
}

func TestCommandForOtherMachineIgnored(t *testing.T) {
	st := State{Machine: "arcadia", Armed: false}
	_, ok := ApplyCommand(cmdTok("salty-wench", "arm:xyz", 100), st)
	if ok {
		t.Fatal("command for another machine must be ignored")
	}
}

func TestNonCommandTokenReturnsFalse(t *testing.T) {
	st := State{Machine: "arcadia"}
	_, ok := ApplyCommand(cmdTok("arcadia", "plain-nonce", 100), st)
	if ok {
		t.Fatal("ordinary token must not be treated as a command")
	}
}
