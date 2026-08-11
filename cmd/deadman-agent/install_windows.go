//go:build windows

// cmd/deadman-agent/install_windows.go
package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/mathias1879/deadman/internal/service"
)

// installWinsvc registers the agent binary as an auto-start SYSTEM service
// via sc.exe, using the exact args service.InstallCommand builds.
func installWinsvc() {
	args := service.InstallCommand(os.Args[0])
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "install: empty sc.exe command")
		os.Exit(1)
	}
	out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "install: sc.exe failed: %v\n%s\n", err, out)
		os.Exit(1)
	}
	fmt.Printf("installed: DeadMan service registered (%s)\n%s\n", os.Args[0], out)
}
