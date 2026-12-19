#!/bin/sh
# checks/M4.sh — milestone M4 yardstick: feed with reasons, villager panel
# (bars, carry, action, last decisions), needs visibly change over time.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M4.txt"
: > "$R"
PIDS=""
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
tick() { curl -sf "http://localhost:$1/api/state" \
	| python3 -c "import json,sys; print(json.load(sys.stdin)['tick'])"; }
setspeed() { # endpoint fixed by contract, encoding not
	curl -sf -X POST "http://localhost:$1/api/speed" -d "$2" >/dev/null 2>&1 && return 0
	curl -sf -X POST "http://localhost:$1/api/speed" -d "speed=$2" >/dev/null 2>&1 && return 0
	curl -sf -X POST "http://localhost:$1/api/speed" -H 'Content-Type: application/json' \
		-d "{\"speed\": $2}" >/dev/null 2>&1 && return 0
	return 1
}

BIN=/tmp/opencode/oe-m4-checks
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" serve --seed 1 --port 8934 >/tmp/opencode/oe-m4.log 2>&1 &
PIDS="$PIDS $!"
sleep 2
setspeed 8934 16 || die "POST /api/speed 16 failed (needed to reach a game day)"

# Feed: latest decisions as "Name: action (reason)".
n=0; i=0
while [ $i -lt 40 ]; do
	n=$(curl -sf http://localhost:8934/api/state | python3 -c "import json,sys; print(len(json.load(sys.stdin)['feed']))")
	[ "$n" -gt 0 ] && break
	i=$((i + 1)); sleep 0.5
done
[ "$n" -gt 0 ] || die "feed stayed empty"
curl -sf http://localhost:8934/api/state | python3 -c "import json,sys; f=json.load(sys.stdin)['feed']; assert all(isinstance(e,str) and '(' in e and ')' in e for e in f), 'feed entries are not Name: action (reason)'" \
	|| die "feed entries lack (reason)"
ok "feed: latest decisions with their reasons"

# Every villager: last decisions (<=10) carry action + reason.
curl -sf http://localhost:8934/api/state | python3 -c "import json,sys; d=json.load(sys.stdin); assert all(len(v['last'])<=10 and all('action' in x and 'reason' in x for x in v['last']) for v in d['villagers'])" \
	|| die "villagers lack last[] decisions with action+reason"
ok "villagers: last decisions (<=10) with action + reason"

# Panel proxy: click selection + needs bars in the page script.
js=$(curl -sf http://localhost:8934/app.js) || die "app.js not served"
printf '%s' "$js" | grep -q click || die "app.js has no click handling (selection)"
printf '%s' "$js" | grep -qi hunger || die "app.js lacks hunger bar"
printf '%s' "$js" | grep -qi energy || die "app.js lacks energy bar"
printf '%s' "$js" | grep -qi health || die "app.js lacks health bar"
ok "panel: click selection + hunger/energy/health bars in app.js"

# Needs visibly change after >= 1 game day vs the 20/80/100 start.
t=0; i=0
while [ $i -lt 40 ]; do
	t=$(tick 8934)
	[ "$t" -ge 144 ] && break
	i=$((i + 1)); sleep 0.5
done
[ "$t" -ge 144 ] || die "never reached a full game day"
curl -sf http://localhost:8934/api/state | python3 -c "import json,sys; d=json.load(sys.stdin); assert any(v['hunger']!=20 or v['energy']!=80 or v['health']!=100 for v in d['villagers']), 'needs unchanged after a day'" \
	|| die "needs still at 20/80/100 after a day"
ok "needs change over time (after >= 1 game day they differ from 20/80/100)"

kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null
printf 'M4.sh: PASS (all checks)\n' | tee -a "$R"
