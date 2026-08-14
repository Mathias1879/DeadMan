// internal/agent/command.go
package agent

import (
	"strings"

	"github.com/mathias1879/deadman/internal/token"
)

// ApplyCommand handles arm/disarm control tokens. It returns (newState, true)
// when verified is a recognized, machine-matched command, else (st, false).
// Command tokens are signed exactly like stay-alive tokens, so only the holder
// of the signing key can arm or disarm a machine.
func ApplyCommand(verified *token.Token, st State) (State, bool) {
	if verified == nil || verified.Wipe || verified.Machine != st.Machine {
		return st, false
	}
	switch {
	case strings.HasPrefix(verified.Nonce, "arm:"):
		st.Armed = true
		return st, true
	case strings.HasPrefix(verified.Nonce, "disarm:"):
		st.Armed = false
		return st, true
	default:
		return st, false
	}
}
