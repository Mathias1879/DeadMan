//go:build darwin

// cmd/deadman-agent/install_darwin.go
package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/mathias1879/deadman/internal/service"
)

const launchdPlistPath = "/Library/LaunchDaemons/com.mathias1879.deadman.plist"

// installLaunchd writes the LaunchDaemon plist for the agent binary and loads
// it via launchctl so it starts at boot (and immediately, via RunAtLoad).
func installLaunchd() {
	bin, err := os.Executable()
	if err != nil {
		bin = os.Args[0]
	}
	plist := service.LaunchdPlist(bin)
	if err := os.WriteFile(launchdPlistPath, []byte(plist), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "install: write plist:", err)
		os.Exit(1)
	}
	out, err := exec.Command("launchctl", "load", launchdPlistPath).CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "install: launchctl load failed: %v\n%s\n", err, out)
		os.Exit(1)
	}
	fmt.Printf("installed: %s loaded via launchctl (%s)\n", launchdPlistPath, bin)
}
