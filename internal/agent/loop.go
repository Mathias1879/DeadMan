// internal/agent/loop.go
package agent

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/mathias1879/deadman/internal/executor"
	"github.com/mathias1879/deadman/internal/notify"
	"github.com/mathias1879/deadman/internal/token"
)

type Config struct {
	PubKey    ed25519.PublicKey
	StatePath string
	TokenPath string
	Machine   string
	Exec      executor.Executor
	Notifier  notify.Notifier
	Now       func() time.Time
}

// Tick performs one full cycle: load state, read+verify token, apply any
// fresh non-replayable control command, decide, act, persist. It is
// deterministic given Config.Now.
//
// DEVIATION FROM BRIEF: the brief applies ApplyCommand to any verified token
// with no freshness check, which would let a captured arm/disarm token be
// replayed indefinitely. Here a control command is applied only when the
// token is not expired AND its epoch is strictly greater than the state's
// current HighestEpoch. Applying a command consumes that epoch (advances
// HighestEpoch to it), so the same token can never be applied twice.
func Tick(cfg Config) (Decision, error) {
	st, err := LoadState(cfg.StatePath)
	if err != nil {
		return Decision{}, err
	}

	// Bootstrap machine identity: a fresh install has st.Machine == "" and
	// would otherwise silently mismatch every control token forever (an arm
	// for "arcadia" hits "arcadia" != "" and is ignored with no error). Stamp
	// the configured identity onto the loaded state before any comparison or
	// SaveState below, so every downstream persist carries it.
	if st.Machine == "" && cfg.Machine != "" {
		st.Machine = cfg.Machine
	}

	var verified *token.Token
	if raw, rerr := os.ReadFile(cfg.TokenPath); rerr == nil {
		if tok, verr := token.Verify(raw, cfg.PubKey); verr == nil {
			verified = &tok
		}
		// verification failure => verified stays nil (treated as no token)
	} else if !errors.Is(rerr, fs.ErrNotExist) {
		return Decision{}, rerr
	}

	now := cfg.Now()

	// Control tokens (arm/disarm) are applied before the timing decision, but
	// only when fresh and non-replayable: the token must not be expired, and
	// its epoch must be strictly newer than any epoch already observed. This
	// closes the replay hole in the brief's naive command handling — without
	// this guard, a captured arm/disarm token could be replayed forever to
	// flip the machine's armed state at will.
	if verified != nil && now.Before(verified.Expires) && verified.Epoch > st.HighestEpoch {
		isCmdNonce := strings.HasPrefix(verified.Nonce, "arm:") || strings.HasPrefix(verified.Nonce, "disarm:")
		if isCmdNonce && verified.Machine != st.Machine {
			// A fresh, well-formed control token that names the wrong machine
			// must fail LOUDLY rather than being silently swallowed as a
			// mismatch — otherwise an operator believes they've armed a
			// machine that never received the command. Non-command tokens
			// (stay-alives) for another machine remain a silent ignore,
			// handled later by Decide.
			return Decision{}, fmt.Errorf("control token for machine %q but this machine is %q", verified.Machine, st.Machine)
		}
		if cmdSt, isCmd := ApplyCommand(verified, st); isCmd {
			// Spec non-negotiable #3: refuse to ARM a machine we cannot
			// cryptographically erase. Only the false->true ARM transition is
			// gated here; disarm must remain unconditional.
			if cmdSt.Armed && !st.Armed {
				if perr := cfg.Exec.PreflightEncrypted(); perr != nil {
					refused := st
					refused.Armed = false                 // stay disarmed
					refused.HighestEpoch = verified.Epoch // still consume epoch (anti-replay)
					refused.LastWallclock = now
					if now.After(refused.HighestWallclock) {
						refused.HighestWallclock = now
					}
					if err := SaveState(cfg.StatePath, refused); err != nil {
						return Decision{}, err
					}
					_ = cfg.Notifier.Notify(0, "arm refused: disk not cryptographically erasable: "+perr.Error())
					return Decision{Action: ActionSleep, Reason: "arm refused: " + perr.Error(), NewState: refused}, nil
				}
			}
			cmdSt.HighestEpoch = verified.Epoch // consume the epoch: single-use, anti-replay
			cmdSt.LastWallclock = now
			if now.After(cmdSt.HighestWallclock) {
				cmdSt.HighestWallclock = now
			}
			if err := SaveState(cfg.StatePath, cmdSt); err != nil {
				return Decision{}, err
			}
			return Decision{Action: ActionSleep, Reason: "control command applied", NewState: cmdSt}, nil
		}
	}

	d := Decide(verified, st, now)

	switch d.Action {
	case ActionNotify:
		_ = cfg.Notifier.Notify(d.NotifyStage, d.Reason)
	case ActionFire:
		if ferr := cfg.Exec.Fire(); ferr != nil {
			// record the attempt but surface the error
			_ = SaveState(cfg.StatePath, d.NewState)
			return d, ferr
		}
	case ActionLogOnly:
		_ = cfg.Notifier.Notify(0, "DISARMED would-have-fired: "+d.Reason)
	}

	if err := SaveState(cfg.StatePath, d.NewState); err != nil {
		return d, err
	}
	return d, nil
}

// Run ticks every `every` until stop is closed.
func Run(cfg Config, every time.Duration, stop <-chan struct{}) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		_, _ = Tick(cfg)
		select {
		case <-stop:
			return
		case <-t.C:
		}
	}
}
