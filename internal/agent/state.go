// internal/agent/state.go
package agent

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// State is the agent's persisted memory. It is the anti-replay and anti-clock
// -tampering high-water mark, and it records whether this machine is armed.
type State struct {
	Machine           string    `json:"machine"`
	Armed             bool      `json:"armed"`
	HighestEpoch      uint64    `json:"highest_epoch"`
	HighestExpires    time.Time `json:"highest_expires"`
	LastWallclock     time.Time `json:"last_wallclock"`
	HighestWallclock  time.Time `json:"highest_wallclock"`
	NotifyStage       int       `json:"notify_stage"`
}

// LoadState reads state from path. A missing file is not an error: it yields a
// zero-value (DISARMED) State so a fresh install cannot fire on its own.
func LoadState(path string) (State, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return State{}, nil
	}
	if err != nil {
		return State{}, err
	}
	var s State
	if err := json.Unmarshal(b, &s); err != nil {
		return State{}, err
	}
	return s, nil
}

// SaveState atomically writes state with 0600 perms, creating the parent dir.
func SaveState(path string, s State) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
