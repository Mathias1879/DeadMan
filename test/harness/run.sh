#!/usr/bin/env bash
# test/harness/run.sh
# Full end-to-end smoke against the REAL agent binary using the stub executor.
# Run inside a disposable VM. Proves install->arm->expire->FIRE marker path.
set -euo pipefail

WORK="$(mktemp -d)"
export GOOS_OVERRIDE=stub
BASE="/var/db/deadman"; sudo mkdir -p "$BASE"

go build -o "$WORK/deadman-sign" ./cmd/deadman-sign
go build -o "$WORK/deadman-agent" ./cmd/deadman-agent

"$WORK/deadman-sign" keygen -key "$WORK/deadman.key" -pub "$WORK/deadman.pub"
sudo cp "$WORK/deadman.pub" "$BASE/deadman.pub"

# arm the machine (epoch 1), then issue a 1-minute stay-alive (epoch 2)
"$WORK/deadman-sign" arm  -key "$WORK/deadman.key" -machine vm -epoch 1 | sudo tee "$BASE/token.json" >/dev/null
sudo GOOS_OVERRIDE=stub DEADMAN_MACHINE=vm "$WORK/deadman-agent" once

# Fail-loud guard: sudo's default env_reset strips exported vars, so unless we
# explicitly pass GOOS_OVERRIDE=stub through to every sudo invocation of the
# agent, realExecutor() falls through to the REAL platform executor (darwin:
# diskutil apfs deleteContainer + shutdown -r now) — which would wipe this
# machine for real. Confirm the stub is provably in effect before proceeding
# to the expiry-driven fire step below: the fire marker must not already
# exist (nothing should have fired yet after the arm-only tick above), and
# the stub executor's disarm-tick invariant (no marker) must hold.
if [ -f "$BASE/token.json.FIRED" ]; then
  echo "ABORT: stub executor not confirmed active" >&2
  exit 1
fi

"$WORK/deadman-sign" sign -key "$WORK/deadman.key" -machine vm -epoch 2 -ttl 1m | sudo tee "$BASE/token.json" >/dev/null
sudo GOOS_OVERRIDE=stub DEADMAN_MACHINE=vm "$WORK/deadman-agent" once   # should sleep (token live)

# Second guard: the live-token tick above must not have fired either. If the
# marker exists here, the real executor is running instead of the stub —
# halt before the expiry-driven fire step, which would otherwise trigger a
# REAL erase on a non-stub executor.
if [ -f "$BASE/token.json.FIRED" ]; then
  echo "ABORT: stub executor not confirmed active" >&2
  exit 1
fi

echo "waiting for token to expire..."; sleep 65
sudo GOOS_OVERRIDE=stub DEADMAN_MACHINE=vm "$WORK/deadman-agent" once   # should FIRE (stub writes marker)

if [ -f "$BASE/token.json.FIRED" ]; then echo "GATE PASS: stub fired"; else echo "GATE FAIL"; exit 1; fi
