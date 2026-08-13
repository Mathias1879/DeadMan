package agent

import (
	"fmt"
	"time"

	"github.com/mathias1879/deadman/internal/token"
)

type Action int

const (
	ActionSleep Action = iota
	ActionNotify
	ActionFire
	ActionLogOnly // disarmed "would have fired"
)

func (a Action) String() string {
	switch a {
	case ActionSleep:
		return "Sleep"
	case ActionNotify:
		return "Notify"
	case ActionFire:
		return "Fire"
	case ActionLogOnly:
		return "LogOnly"
	}
	return "unknown"
}

type Decision struct {
	Action      Action
	NotifyStage int
	Reason      string
	NewState    State
}

const clockBackTolerance = time.Hour

// notifyStageFor maps remaining time to a stage number (0 = none).
func notifyStageFor(remaining time.Duration) int {
	switch {
	case remaining <= 15*time.Minute:
		return 4
	case remaining <= time.Hour:
		return 3
	case remaining <= 3*time.Hour:
		return 2
	case remaining <= 6*time.Hour:
		return 1
	default:
		return 0
	}
}

// Decide is pure: it reads nothing and writes nothing. verified is nil when no
// token is present or verification failed — both mean "rely on high-water".
func Decide(verified *token.Token, st State, now time.Time) Decision {
	next := st
	next.LastWallclock = now

	// Maintain a monotonic high-water of observed wall-clock time to prevent
	// incremental clock-rollback bypass (Fix 2).
	if now.After(next.HighestWallclock) {
		next.HighestWallclock = now
	}

	fire := func(reason string) Decision {
		act := ActionFire
		if !st.Armed {
			act = ActionLogOnly
		}
		return Decision{Action: act, Reason: reason, NewState: next}
	}

	// 1. Suspicious backward clock jump — can only accelerate a wipe.
	// Check against high-water to prevent incremental bypass (Fix 2).
	if !st.HighestWallclock.IsZero() && now.Before(st.HighestWallclock.Add(-clockBackTolerance)) {
		return fire(fmt.Sprintf("clock moved back > %s from high-water", clockBackTolerance))
	}

	// 2. Consider a valid token, if any survives the sanity checks.
	if verified != nil {
		switch {
		case verified.Machine != st.Machine:
			// ignore: token for another host — machine-scoping is enforced
			// first, before wipe or epoch are ever consulted, so a wipe token
			// minted for a different machine can never fire this one.
		case verified.Wipe:
			// A panic/wipe token must fire regardless of epoch — checked
			// BEFORE the replay guard below. A replayed wipe token just does
			// what a wipe token does (fires); there is no added risk from
			// letting it through, and a panic token must never be silently
			// swallowed by the anti-replay check meant for stay-alives.
			return fire("poison/panic token: wipe flag set")
		case verified.Epoch < st.HighestEpoch:
			// ignore: replayed old (non-wipe) token
		default:
			if verified.Epoch > next.HighestEpoch {
				next.HighestEpoch = verified.Epoch
			}
			if verified.Expires.After(next.HighestExpires) {
				next.HighestExpires = verified.Expires
				// Fix 1: Reset notify stage when token renewal advances expiry.
				next.NotifyStage = 0
			}
		}
	}

	// 3. Timing decision against the high-water expiry.
	exp := next.HighestExpires
	if exp.IsZero() {
		// Never seen a token and not armed-with-history: nothing to fire on yet.
		// A freshly installed agent sits here until its first token arrives.
		return Decision{Action: ActionSleep, Reason: "no expiry established", NewState: next}
	}
	if !now.Before(exp) { // now >= exp
		return fire("token expired")
	}

	remaining := exp.Sub(now)
	stage := notifyStageFor(remaining)
	if stage > st.NotifyStage {
		next.NotifyStage = stage
		return Decision{Action: ActionNotify, NotifyStage: stage,
			Reason: fmt.Sprintf("%s remaining", remaining.Round(time.Minute)), NewState: next}
	}
	return Decision{Action: ActionSleep, Reason: "token live", NewState: next}
}
