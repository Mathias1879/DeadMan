// internal/service/paths.go
package service

import "runtime"

func base() string {
	if runtime.GOOS == "windows" {
		return `C:\ProgramData\DeadMan`
	}
	return "/var/db/deadman"
}

func StatePath() string  { return join(base(), "state.json") }
func TokenPath() string  { return join(base(), "token.json") }
func PubKeyPath() string { return join(base(), "deadman.pub") }

func join(dir, file string) string {
	sep := "/"
	if runtime.GOOS == "windows" {
		sep = `\`
	}
	return dir + sep + file
}
