//go:build darwin

// internal/service/launchd.go
package service

import "fmt"

// LaunchdPlist returns a LaunchDaemon plist that runs the agent at load and
// keeps it alive. The agent's own 5-min ticker drives cadence; KeepAlive just
// restarts it if it exits.
func LaunchdPlist(binPath string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>com.mathias1879.deadman</string>
  <key>ProgramArguments</key>
  <array><string>%s</string><string>run</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardErrorPath</key><string>/var/log/deadman.log</string>
  <key>StandardOutPath</key><string>/var/log/deadman.log</string>
</dict>
</plist>
`, binPath)
}
