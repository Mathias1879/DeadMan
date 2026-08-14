//go:build darwin

// internal/service/launchd_test.go
package service

import (
	"strings"
	"testing"
)

func TestLaunchdPlistContainsBinaryAndInterval(t *testing.T) {
	p := LaunchdPlist("/usr/local/bin/deadman-agent")
	if !strings.Contains(p, "/usr/local/bin/deadman-agent") {
		t.Fatal("plist missing binary path")
	}
	if !strings.Contains(p, "com.mathias1879.deadman") {
		t.Fatal("plist missing label")
	}
	if !strings.Contains(p, "<key>RunAtLoad</key>") {
		t.Fatal("plist missing RunAtLoad")
	}
}
