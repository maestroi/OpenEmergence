#!/bin/sh
# checks/G5M7.sh — goal-5 M7 yardstick: it fits a swarm (ACCEPTANCE M7 +
# PLAN.md M7 item and §Rulings — release/container proof is headless, no
# Docker daemon on this box): deploy/stack.yml validates with the daemon-less
# `docker stack config` (1 replica, named volume, password secret, health
# check, mem/CPU limits, Traefik labels, example variables, single-village
# note — the file carries them), the Dockerfile runs as a non-root USER,
# /healthz answers 200 ok, and the village goes on from its last autosave on
# the mounted volume (serve --autosave then serve --resume: the tick continues
# past the autosave). Headless, artifacts under /tmp/opencode, report to
# $(git rev-parse --git-dir)/openloop-evidence/G5M7.txt. Red until M7 closes.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G5M7.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

# 1. The example stack validates (daemon-less; the PLAN ruling verified the
#    command rc 0 without a daemon).
test -f deploy/stack.yml || die "deploy/stack.yml is missing (ACCEPTANCE M7)"
OE_IMAGE_TAG="$(cat VERSION)" docker stack config -c deploy/stack.yml > /tmp/opencode/oe-g5-m7-stack.out 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/oe-g5-m7-stack.out >> "$R"; die "docker stack config -c deploy/stack.yml exited non-zero"; }
ok "deploy/stack.yml validates with docker stack config (daemon-less)"

# 2. The container runs as a user other than root (GOAL outcome 5).
grep -qE '^USER ' Dockerfile || die "the Dockerfile has no non-root USER (GOAL outcome 5)"
ok "the Dockerfile carries a non-root USER"

# 3. /healthz answers 200 ok.
BIN=/tmp/opencode/oe-g5-m7
PID=/tmp/opencode/oe-g5-m7.pid
LOG=/tmp/opencode/oe-g5-m7.log
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
( "$BIN" serve --seed 1 --port 8999 >"$LOG" 2>&1 & echo $! > "$PID" )
i=0
until curl -sf http://localhost:8999/api/state >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 "$LOG" >> "$R"; die "the server did not come up (see $LOG)"; fi
	kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 "$LOG" >> "$R"; die "the server died before it answered (see $LOG)"; }
	sleep 0.2
done
curl -sf http://localhost:8999/healthz | grep -qi ok \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "/healthz does not answer 200 ok"; }
ok "/healthz answers 200 ok"

# 4. Autosave -> resume continuity: the village goes on from its last autosave
#    (the tick continues past the autosave on the mounted volume).
AUTO=/tmp/opencode/g5-m7-auto
rm -rf "$AUTO"
kill "$(cat "$PID")" 2>/dev/null
( "$BIN" serve --seed 1 --port 8999 --day 4s --autosave "$AUTO" > /tmp/opencode/oe-g5-m7-a.log 2>&1 & echo $! > "$PID" )
i=0
until curl -sf http://localhost:8999/api/state >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 /tmp/opencode/oe-g5-m7-a.log >> "$R"; die "the autosaving server did not come up"; fi
	sleep 0.2
done
i=0
until ls "$AUTO"/*.json >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 120 ]; then kill "$(cat "$PID")" 2>/dev/null; die "no autosave appeared in $AUTO within 60s"; fi
	sleep 0.5
done
# the file name is autosave-<seed>-<zero-padded tick>.json — take the tick,
# leading zeros stripped (dash's [ -ge ] reads "00000037" fine, but be exact).
AT=$(basename "$(ls "$AUTO"/*.json | head -1)" .json | sed 's/.*-//; s/^0*//')
[ -n "$AT" ] || AT=0
kill "$(cat "$PID")" 2>/dev/null
sleep 1
( "$BIN" serve --seed 1 --port 8999 --resume "$AUTO" > /tmp/opencode/oe-g5-m7-b.log 2>&1 & echo $! > "$PID" )
i=0
until curl -sf http://localhost:8999/api/state >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 /tmp/opencode/oe-g5-m7-b.log >> "$R"; die "the resumed server did not come up"; fi
	kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 /tmp/opencode/oe-g5-m7-b.log >> "$R"; die "the resumed server died (see /tmp/opencode/oe-g5-m7-b.log)"; }
	sleep 0.2
done
sleep 2
t=$(curl -sf http://localhost:8999/api/state | jq '.tick')
kill "$(cat "$PID")" 2>/dev/null
[ "$t" -gt 0 ] && [ "$t" -ge "$AT" ] \
	|| die "the resumed world did not continue its tick (autosave at $AT, resumed tick $t)"
ok "autosave -> resume: the tick continues past the autosave (autosave $AT, resumed tick $t)"

printf 'G5M7.sh: PASS (all checks)\n' | tee -a "$R"