//go:build darwin

// cmd/deadman-agent/exec_darwin.go
package main

import "github.com/mathias1879/deadman/internal/executor"

func platformExecutor(r executor.CommandRunner) executor.Executor { return executor.NewDarwin(r) }

func installService() { installLaunchd() }
