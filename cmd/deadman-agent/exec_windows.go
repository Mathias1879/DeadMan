//go:build windows

// cmd/deadman-agent/exec_windows.go
package main

import "github.com/mathias1879/deadman/internal/executor"

func platformExecutor(r executor.CommandRunner) executor.Executor { return executor.NewWindows(r) }

func installService() { installWinsvc() }
