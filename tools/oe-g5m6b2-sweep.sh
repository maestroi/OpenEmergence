#!/bin/sh
# oe-g5m6b2-sweep.sh — sweep the safety net's free numbers (NetPolicy knobs)
# on the item check's world (seed 1, 1440 ticks, g5m6 always-idle fixture).
# The knobs are read from OE_NET_* env on a SCRATCH copy of the tree whose
# DefaultNetPolicy was patched to read them (the product keeps fixed
# defaults — free numbers never ride the product as env knobs).
#
# Usage: tools/oe-g5m6b2-sweep.sh SRCDIR BINARY PORT_BASE "OE_NET_A=1 OE_NET_B=2" ...
# Each config runs in parallel (at most half the cores), on its own fake
# port; prints one line per config: survivors, starved, rc, config.
set -u
SRC=$1
BIN=$2
PORT_BASE=$3
shift 3
MAXP=$(( ($(nproc)+1)/2 ))
run_one() {
	cfg=$1
	port=$2
	log=/tmp/opencode/oe-g5m6b2-sweep-$port.log
	( cd "$SRC" && env $cfg python3 checks/g5fake.py "$port" checks/fixtures/g5m6.json >/tmp/opencode/oe-g5m6b2-sweep-fake-$port.log 2>&1 & echo $! >/tmp/opencode/oe-g5m6b2-sweep-fake-$port.pid )
	i=0
	until curl -sf "http://localhost:$port/" >/dev/null 2>&1; do
		i=$((i+1))
		if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m6b2-sweep-fake-$port.pid)" 2>/dev/null; echo "FAKE-FAIL $cfg"; return; fi
		sleep 0.2
	done
	env $cfg "$BIN" run --seed 1 --ticks 1440 --llm "http://localhost:$port/v1" --model fake >"$log" 2>&1
	rc=$?
	kill "$(cat /tmp/opencode/oe-g5m6b2-sweep-fake-$port.pid)" 2>/dev/null
	sv=$(sed -n 's/^survivors: //p' "$log")
	st=$(grep -c 'died (starved)' "$log")
	echo "survivors=${sv:-?} starved=${st:-?} rc=$rc $cfg"
}
i=$PORT_BASE
printf '%s\n' "$@" | while read -r cfg; do
	[ -n "$cfg" ] || continue
	run_one "$cfg" "$i" &
	i=$((i+1))
	while [ "$(jobs -r 2>/dev/null | wc -l)" -ge "$MAXP" ]; do sleep 0.5; done
done
wait
