// cmd/deadman-agent/main.go
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mathias1879/deadman/internal/agent"
	"github.com/mathias1879/deadman/internal/executor"
	"github.com/mathias1879/deadman/internal/notify"
	"github.com/mathias1879/deadman/internal/service"
)

func loadPub() (ed25519.PublicKey, error) {
	b, err := os.ReadFile(service.PubKeyPath())
	if err != nil {
		return nil, err
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil {
		return nil, err
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("pubkey: want %d bytes, got %d", ed25519.PublicKeySize, len(raw))
	}
	return ed25519.PublicKey(raw), nil
}

// resolveMachine determines this host's machine identity for control-token
// scoping. DEADMAN_MACHINE overrides (used by the test harness and for
// manual overrides); otherwise the OS hostname; never empty, since an empty
// identity would defeat the machine-scoping check in agent.Tick.
func resolveMachine() string {
	if m := os.Getenv("DEADMAN_MACHINE"); m != "" {
		return m
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "unknown-host"
}

func realExecutor() executor.Executor {
	switch os.Getenv("GOOS_OVERRIDE") { // allow harness to force stub
	case "stub":
		return executor.NewStub(service.TokenPath() + ".FIRED")
	}
	return platformExecutor(executor.DefaultRunner)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: deadman-agent [run|once|install]")
		os.Exit(2)
	}
	cmd := os.Args[1]
	if cmd == "install" {
		installService()
		return
	}

	pub, err := loadPub()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load pubkey:", err)
		os.Exit(1)
	}
	cfg := agent.Config{
		PubKey:    pub,
		StatePath: service.StatePath(),
		TokenPath: service.TokenPath(),
		Machine:   resolveMachine(),
		Exec:      realExecutor(),
		Notifier:  notify.NewLogNotifier(os.Stderr),
		Now:       func() time.Time { return time.Now().UTC() },
	}
	switch cmd {
	case "once":
		d, err := agent.Tick(cfg)
		fmt.Fprintf(os.Stderr, "decision=%s reason=%q err=%v\n", d.Action, d.Reason, err)
		if err != nil {
			os.Exit(1)
		}
	case "run":
		agent.Run(cfg, 5*time.Minute, make(chan struct{}))
	default:
		fmt.Fprintln(os.Stderr, "unknown:", cmd)
		os.Exit(2)
	}
}
