# DeadMan test harness

Two-fire arming gate (spec §6). NO real machine is armed until BOTH pass twice:

1. `go test -tags harness ./test/harness/ -v` — deterministic matrix (all PASS)
2. `bash test/harness/run.sh` inside a disposable VM — real binary, stub executor,
   prints `GATE PASS: stub fired`

Run item 2 twice on a throwaway VM. Only then arm Salty-Wench (secondary). Arm
Arcadia (primary) only after Salty-Wench has run armed for at least several days
with successful daily check-ins. Before arming ANY real machine, replace the stub
by removing `GOOS_OVERRIDE=stub` and confirm `PreflightEncrypted()` passes
(FileVault On / BitLocker On) — the agent refuses to arm an unencrypted disk.
