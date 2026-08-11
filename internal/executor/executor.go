package executor

import "os/exec"

// Executor performs the platform-specific pre-arm check and the actual wipe.
type Executor interface {
	// PreflightEncrypted returns nil only if this host can be cryptographically
	// erased (disk encryption present with a destroyable key). Arming refuses
	// otherwise.
	PreflightEncrypted() error
	// Fire renders the volume unrecoverable and (on real executors) reboots.
	Fire() error
}

// CommandRunner abstracts shelling out so executors unit-test with a fake.
type CommandRunner interface {
	Run(name string, args ...string) ([]byte, error)
}

type execRunner struct{}

func (execRunner) Run(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

// DefaultRunner runs real commands.
var DefaultRunner CommandRunner = execRunner{}
