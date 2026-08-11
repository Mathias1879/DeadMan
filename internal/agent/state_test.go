// internal/agent/state_test.go
package agent

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadMissingReturnsDisarmedZero(t *testing.T) {
	s, err := LoadState(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatalf("LoadState missing: %v", err)
	}
	if s.Armed {
		t.Fatal("missing state must default to DISARMED")
	}
	if !s.HighestExpires.IsZero() || s.HighestEpoch != 0 {
		t.Fatal("missing state must be zero-valued")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "state.json")
	in := State{
		Machine:        "arcadia",
		Armed:          true,
		HighestEpoch:   47,
		HighestExpires: time.Date(2026, 8, 11, 22, 15, 0, 0, time.UTC),
		LastWallclock:  time.Date(2026, 8, 10, 22, 20, 0, 0, time.UTC),
		NotifyStage:    2,
	}
	if err := SaveState(p, in); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	out, err := LoadState(p)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if !out.HighestExpires.Equal(in.HighestExpires) || !out.LastWallclock.Equal(in.LastWallclock) ||
		out.Machine != in.Machine || out.Armed != in.Armed ||
		out.HighestEpoch != in.HighestEpoch || out.NotifyStage != in.NotifyStage {
		t.Fatalf("round trip mismatch: %+v vs %+v", out, in)
	}
}
