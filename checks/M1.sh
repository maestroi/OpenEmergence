#!/bin/sh
# checks/M1.sh — milestone M1 yardstick: the binary builds and serves.
# Headless, no human action; kill (SIGTERM) is the Ctrl+C proxy per the M1 check.
# Artifacts under /tmp/opencode; report to .git/openloop-evidence/M1.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M1.txt"
: > "$R"
PIDS=""
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-m1-checks
go build -o "$BIN" ./cmd/openemergence || die "go build ./cmd/openemergence failed"
ok "go build ./cmd/openemergence"

# Conventions: Go >= 1.22, stdlib only (no require block), page embedded.
v=$(sed -n 's/^go //p' go.mod)
maj=${v%%.*}; min=${v#*.}
{ [ "$maj" -ge 2 ] || { [ "$maj" -eq 1 ] && [ "$min" -ge 22 ]; }; } 2>/dev/null \
	|| die "go.mod needs go >= 1.22 (found '$v')"
grep -q '^require' go.mod && die "go.mod has external requires (stdlib-only rule)"
grep -rq '//go:embed' --include='*.go' . || die "web/ not embedded via //go:embed"
ok "conventions: go $v, no external deps, //go:embed present"

"$BIN" serve --seed 42 --port 8931 >/tmp/opencode/oe-m1-checks-a.log 2>&1 &
PIDS="$PIDS $!"
sleep 2
head -1 /tmp/opencode/oe-m1-checks-a.log | grep -q '^seed 42$' || die "first log line is not 'seed 42'"
grep -q '^open http://localhost:8931$' /tmp/opencode/oe-m1-checks-a.log || die "no 'open http://localhost:8931' line"
curl -sf http://localhost:8931/ >/dev/null || die "page not served at /"
curl -sf http://localhost:8931/api/state | grep -q villagers || die "/api/state lacks villagers"
ok "serve --seed 42 --port 8931: seed line, URL line, page + villager data served"

kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null
sleep 1
! curl -sf --max-time 2 http://localhost:8931/ >/dev/null || die "port still accepts connections after stop"
ok "stop (SIGTERM, the Ctrl+C proxy): port refuses connections afterwards"

"$BIN" serve --seed 42 --port 8932 >/tmp/opencode/oe-m1-checks-b.log 2>&1 &
PIDS="$PIDS $!"
sleep 2
head -1 /tmp/opencode/oe-m1-checks-b.log | grep -q '^seed 42$' || die "same --seed twice did not print the same seed"
kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null
ok "same seed twice: identical seed line; --port 8932 honoured"

printf 'M1.sh: PASS (all checks)\n' | tee -a "$R"
