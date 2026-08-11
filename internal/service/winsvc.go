//go:build windows

// internal/service/winsvc.go
package service

// InstallCommand returns the sc.exe invocation that registers the agent as an
// auto-start Windows service running SYSTEM. Kept as returned args so it is
// testable and the caller runs it with elevation.
func InstallCommand(binPath string) []string {
	return []string{"sc", "create", "DeadMan",
		"binPath=", binPath + " run", "start=", "auto", "obj=", "LocalSystem"}
}
