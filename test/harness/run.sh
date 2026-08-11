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
sudo "$WORK/deadman-agent" once
"$WORK/deadman-sign" sign -key "$WORK/deadman.key" -machine vm -epoch 2 -ttl 1m | sudo tee "$BASE/token.json" >/dev/null
sudo "$WORK/deadman-agent" once   # should sleep (token live)

echo "waiting for token to expire..."; sleep 65
sudo "$WORK/deadman-agent" once   # should FIRE (stub writes marker)

if [ -f "$BASE/token.json.FIRED" ]; then echo "GATE PASS: stub fired"; else echo "GATE FAIL"; exit 1; fi
