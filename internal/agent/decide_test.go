package agent

import (
	"testing"
	"time"

	"github.com/mathias1879/deadman/internal/token"
)

var base = time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)

func armed(machine string) State {
	return State{Machine: machine, Armed: true, LastWallclock: base}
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
