package agent

import (
	"testing"
	"time"

	"github.com/mathias1879/deadman/internal/token"
)

var base = time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)

func armed(machine string) State {
	return State{Machine: machine, Armed: true, LastWallclock: base, HighestWallclock: base}
}

func liveTok(machine string, epoch uint64, expires time.Time) *token.Token {
	return &token.Token{Machine: machine, Issued: expires.Add(-24 * time.Hour),
		Expires: expires, Nonce: "n", Epoch: epoch}
}

func TestValidFutureTokenSleeps(t *testing.T) {
	st := armed("arcadia")
	d := Decide(liveTok("arcadia", 1, base.Add(24*time.Hour)), st, base)
	if d.Action != ActionSleep {
		t.Fatalf("want Sleep, got %v (%s)", d.Action, d.Reason)
	}
	if d.NewState.HighestEpoch != 1 || !d.NewState.HighestExpires.Equal(base.Add(24*time.Hour)) {
		t.Fatalf("high-water not advanced: %+v", d.NewState)
	}
}

func TestExpiredPersistedHighWaterFires(t *testing.T) {
	st := armed("arcadia")
	st.HighestExpires = base.Add(-1 * time.Minute) // already past
	d := Decide(nil, st, base)
	if d.Action != ActionFire {
		t.Fatalf("want Fire, got %v (%s)", d.Action, d.Reason)
	}
}

func TestDisarmedDowngradesFireToLogOnlyReal(t *testing.T) {
	st := armed("arcadia")
	st.Armed = false
	st.HighestExpires = base.Add(-1 * time.Minute)
	d := Decide(nil, st, base)
	if d.Action != ActionLogOnly {
		t.Fatalf("disarmed must not fire; got %v", d.Action)
	}
}

func TestMachineMismatchIgnoredThenFiresOnHighWater(t *testing.T) {
	st := armed("arcadia")
	st.HighestExpires = base.Add(-1 * time.Minute)
	// token for a different machine must not keep arcadia alive
	d := Decide(liveTok("salty-wench", 5, base.Add(24*time.Hour)), st, base)
	if d.Action != ActionFire {
		t.Fatalf("mismatched-machine token must be ignored; got %v", d.Action)
	}
}

func TestWipeFlagFiresImmediately(t *testing.T) {
	st := armed("arcadia")
	st.HighestExpires = base.Add(48 * time.Hour) // even with lots of life left
	tok := liveTok("arcadia", 9, base.Add(24*time.Hour))
	tok.Wipe = true
	d := Decide(tok, st, base)
	if d.Action != ActionFire {
		t.Fatalf("wipe token must fire; got %v", d.Action)
	}
}

func TestEpochReplayIgnored(t *testing.T) {
	st := armed("arcadia")
	st.HighestEpoch = 47
	st.HighestExpires = base.Add(-1 * time.Minute)
	// replayed old token (epoch 46) must not revive
	d := Decide(liveTok("arcadia", 46, base.Add(24*time.Hour)), st, base)
	if d.Action != ActionFire {
		t.Fatalf("replayed epoch must be ignored; got %v", d.Action)
	}
}

func TestClockBackBeyondThresholdFires(t *testing.T) {
	st := armed("arcadia")
	st.HighestExpires = base.Add(10 * time.Hour) // token still live
	st.LastWallclock = base
	now := base.Add(-90 * time.Minute) // jumped back 90 min > 1h
	d := Decide(liveTok("arcadia", 1, base.Add(10*time.Hour)), st, now)
	if d.Action != ActionFire {
		t.Fatalf("clock-back > 1h must fire; got %v (%s)", d.Action, d.Reason)
	}
}

func TestSmallClockBackTolerated(t *testing.T) {
	st := armed("arcadia")
	st.HighestExpires = base.Add(10 * time.Hour)
	st.LastWallclock = base
	now := base.Add(-30 * time.Minute) // within 1h tolerance (DST/NTP)
	d := Decide(liveTok("arcadia", 1, base.Add(10*time.Hour)), st, now)
	if d.Action == ActionFire {
		t.Fatalf("small clock-back must be tolerated; got Fire (%s)", d.Reason)
	}
}

func TestNotifyStagesAdvance(t *testing.T) {
	st := armed("arcadia")
	expires := base.Add(1 * time.Hour) // 1h remaining -> stage 3
	st.HighestExpires = expires
	st.NotifyStage = 0
	d := Decide(nil, st, base)
	if d.Action != ActionNotify || d.NotifyStage != 3 {
		t.Fatalf("want Notify stage 3, got action=%v stage=%d", d.Action, d.NotifyStage)
	}
}

func TestNotifyDoesNotRepeatSameStage(t *testing.T) {
	st := armed("arcadia")
	st.HighestExpires = base.Add(1 * time.Hour)
	st.NotifyStage = 3 // already sent stage 3
	d := Decide(nil, st, base)
	if d.Action == ActionNotify {
		t.Fatalf("stage 3 already sent; must not re-notify")
	}
}

// Fix 1: Notify stage reset on token renewal
func TestNotifyStageResetOnRenewal(t *testing.T) {
	st := armed("arcadia")
	st.HighestExpires = base.Add(1 * time.Hour) // stage 3
	st.NotifyStage = 3
	// Accept a renewal token with a later expiry
	tok := liveTok("arcadia", 5, base.Add(24*time.Hour))
	d := Decide(tok, st, base)
	if d.NewState.NotifyStage != 0 {
		t.Fatalf("renewal should reset NotifyStage; got %d", d.NewState.NotifyStage)
	}
	// Verify that a subsequent countdown can produce stage 1 again
	st2 := d.NewState
	st2.HighestExpires = base.Add(5 * time.Hour) // 5h remaining -> stage 1
	d2 := Decide(nil, st2, base)
	if d2.Action != ActionNotify || d2.NotifyStage != 1 {
		t.Fatalf("after reset, stage 1 should fire; got action=%v stage=%d", d2.Action, d2.NotifyStage)
	}
}

// Fix 2: Incremental clock-rollback bypass prevention
func TestIncrementalClockRollbackBypassClosed(t *testing.T) {
	st := armed("arcadia")
	// Set expiry in the future so expiry checks don't interfere
	st.HighestExpires = base.Add(48 * time.Hour)
	// Simulate three successive ticks stepping back ~30-40 minutes each,
	// accumulating to > 1h from the high-water (base). Without high-water
	// wallclock tracking, incremental steps under 1h each would never fire.
	now1 := base.Add(-30 * time.Minute)
	d1 := Decide(nil, st, now1)
	if d1.Action != ActionSleep {
		t.Fatalf("tick 1 (back 30m within tolerance): should sleep, got %v", d1.Action)
	}
	st1 := d1.NewState

	now2 := base.Add(-60 * time.Minute) // at 1h boundary, still tolerated
	d2 := Decide(nil, st1, now2)
	if d2.Action != ActionSleep {
		t.Fatalf("tick 2 (back 60m at tolerance boundary): should sleep, got %v", d2.Action)
	}
	st2 := d2.NewState

	now3 := base.Add(-90 * time.Minute) // > 1h back from high-water
	d3 := Decide(nil, st2, now3)
	if d3.Action != ActionFire {
		t.Fatalf("tick 3 (back 90m > 1h from high-water): should fire, got %v (%s)", d3.Action, d3.Reason)
	}
}

// Fix 3: Wipe token for different machine → must NOT fire (ignored as mismatch)
func TestWipeFlagDifferentMachineMismatchIgnored(t *testing.T) {
	st := armed("arcadia")
	st.HighestExpires = base.Add(48 * time.Hour) // live expiry
	tok := liveTok("salty-wench", 9, base.Add(24*time.Hour))
	tok.Wipe = true
	d := Decide(tok, st, base)
	if d.Action == ActionFire {
		t.Fatalf("wipe token for different machine must be ignored; got %v", d.Action)
	}
	if d.Action != ActionSleep {
		t.Fatalf("expected Sleep with live expiry, got %v", d.Action)
	}
}

// Fix 3: Zero high-water expiry + nil token on fresh armed state → ActionSleep
func TestFreshArmedNoTokenNoFire(t *testing.T) {
	st := armed("arcadia")
	// HighestExpires is zero (fresh state, no token ever received)
	d := Decide(nil, st, base)
	if d.Action != ActionSleep {
		t.Fatalf("fresh armed with no expiry must sleep, got %v (%s)", d.Action, d.Reason)
	}
}

// Fix 3: Exact-equality expiry: now == HighestExpires → fire
func TestExactEqualityExpiryFires(t *testing.T) {
	st := armed("arcadia")
	expiry := base.Add(1 * time.Hour)
	st.HighestExpires = expiry
	d := Decide(nil, st, expiry)
	if d.Action != ActionFire {
		t.Fatalf("now == expiry should fire, got %v (%s)", d.Action, d.Reason)
	}
}

// Fix 3: epoch == HighestEpoch → accepted (not replay)
func TestEpochEqualityAccepted(t *testing.T) {
	st := armed("arcadia")
	st.HighestEpoch = 47
	st.HighestExpires = base.Add(10 * time.Hour) // live
	tok := liveTok("arcadia", 47, base.Add(20*time.Hour)) // same epoch, later expiry
	d := Decide(tok, st, base)
	if d.Action != ActionSleep {
		t.Fatalf("same-epoch token should be accepted; got %v", d.Action)
	}
	if d.NewState.HighestExpires != base.Add(20*time.Hour) {
		t.Fatalf("same-epoch token should advance expiry; got %v", d.NewState.HighestExpires)
	}
}

// Fix 3 (this wave): a panic/wipe token must fire even when its epoch is far
// below the state's HighestEpoch. Before the reorder, the epoch-replay check
// ran before the Wipe check, so a low-epoch panic token was silently ignored
// as a "replay" — exactly the scenario a panic button must never hit.
func TestWipeTokenFiresDespiteLowEpoch(t *testing.T) {
	st := armed("arcadia")
	st.HighestEpoch = 47
	st.HighestExpires = base.Add(48 * time.Hour) // far future, plenty of life left
	tok := liveTok("arcadia", 1, base.Add(24*time.Hour))
	tok.Wipe = true
	d := Decide(tok, st, base)
	if d.Action != ActionFire {
		t.Fatalf("low-epoch wipe token must fire; got %v (%s)", d.Action, d.Reason)
	}
}

// Boundary test: exactly 1h clock back (at tolerance edge) → tolerated
func TestClockBackExactly1hTolerated(t *testing.T) {
	st := armed("arcadia")
	st.HighestExpires = base.Add(10 * time.Hour)
	// now is exactly 1h before high-water
	now := base.Add(-1 * time.Hour)
	d := Decide(liveTok("arcadia", 1, base.Add(10*time.Hour)), st, now)
	if d.Action == ActionFire {
		t.Fatalf("clock-back of exactly 1h should be tolerated (boundary); got Fire (%s)", d.Reason)
	}
}
