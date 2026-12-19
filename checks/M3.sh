#!/bin/sh
# checks/M3.sh — milestone M3 yardstick (MVP): map + villagers render, panel
# controls, 2 ticks/s at 1x. No browser exists on this machine, so headless
# proxies only: served assets, state API, tick pacing, control endpoints.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M3.txt"
: > "$R"
PIDS=""
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
tick() { curl -sf "http://localhost:$1/api/state" \
	| python3 -c "import json,sys; print(json.load(sys.stdin)['tick'])"; }
setspeed() { # $1=port $2=1|4|16 — endpoint fixed by contract, encoding not
	curl -sf -X POST "http://localhost:$1/api/speed" -d "$2" >/dev/null 2>&1 && return 0
	curl -sf -X POST "http://localhost:$1/api/speed" -d "speed=$2" >/dev/null 2>&1 && return 0
	curl -sf -X POST "http://localhost:$1/api/speed" -H 'Content-Type: application/json' \
		-d "{\"speed\": $2}" >/dev/null 2>&1 && return 0
	return 1
}

BIN=/tmp/opencode/oe-m3-checks
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" serve --seed 1 --port 8933 >/tmp/opencode/oe-m3.log 2>&1 &
PIDS="$PIDS $!"
sleep 2
curl -sf http://localhost:8933/ | grep -qi canvas || die "page has no canvas"
# Ruling (PLAN): the vendored-PixiJS premises are retired — the page is
# hand-written canvas JS; no web/vendor/, no downloaded library, no CDN, no
# "http" anywhere in the served files.
[ -e web/vendor ] && die "web/vendor exists — the no-downloaded-library ruling forbids it"
html=$(curl -sf http://localhost:8933/) || die "index not served"
printf '%s' "$html" | grep -q 'http' && die "served index contains http"
grep -qE '(src|href)="https?://' web/index.html && die "CDN reference in index.html"
js=$(curl -sf http://localhost:8933/app.js) || die "app.js not served"
printf '%s' "$js" | grep -q PIXI && die "app.js uses PIXI — the ruling forbids it"
printf '%s' "$js" | grep -q Graphics || die "app.js has no Graphics"
printf '%s' "$js" | grep -q Text || die "app.js has no Text"
printf '%s' "$js" | grep -q 'api/state' || die "app.js does not poll /api/state"
printf '%s' "$js" | grep -q 'http' && die "served app.js contains http"
ok "page: canvas; hand-written app.js with Graphics/Text polling api/state; no vendor, no http"

curl -sf http://localhost:8933/api/state | python3 -c "import json,sys; d=json.load(sys.stdin); assert len(d['tiles'])==4096 and len(d['villagers'])==10 and 'day' in d and 'time' in d" \
	|| die "state API: need 4096 tiles, 10 villagers, day + time"
ok "api/state: 4096 tiles, 10 villagers, day + time of day"

t1=$(tick 8933); sleep 3; t2=$(tick 8933)
d=$((t2 - t1))
{ [ "$d" -ge 4 ] && [ "$d" -le 9 ]; } || die "1x pacing not ~2 ticks/s ($d ticks in 3s)"
ok "pacing: 1x runs ~2 ticks/s ($d in 3s)"

setspeed 8933 16 || die "POST /api/speed 16 failed"
t3=$(tick 8933); sleep 2; t4=$(tick 8933)
d16=$((t4 - t3))
[ "$d16" -ge 16 ] || die "16x not faster ($d16 ticks in 2s)"
ok "speed: 16x accepted, ticks advance faster ($d16 in 2s)"

# Over one game day (~8s at 16x): villagers move, gather/eat, sleep at night.
firstpos=""; actions=""; lastpos=""; i=0
while [ $i -lt 16 ]; do
	s=$(curl -sf http://localhost:8933/api/state) || break
	a=$(printf '%s' "$s" | python3 -c "import json,sys; print(' '.join(x['action'] for x in json.load(sys.stdin)['villagers']))")
	p=$(printf '%s' "$s" | python3 -c "import json,sys; d=json.load(sys.stdin); v=d['villagers'][0]; print(str(v['x'])+','+str(v['y']))")
	actions="$actions $a"
	[ -z "$firstpos" ] && firstpos="$p"
	lastpos="$p"
	i=$((i + 1)); sleep 0.5
done
case " $actions " in *sleep*) ok "over a day: villagers sleep at night";; *) die "no sleep seen over a game day";; esac
case " $actions " in *gather*|*eat*|*move_to*) ok "over a day: villagers walk/gather/eat";; *) die "no walk/gather/eat seen";; esac
[ -n "$firstpos" ] && [ "$firstpos" != "$lastpos" ] || die "villager never moved"
ok "villager position changed between samples (moved)"

printf 'M3.sh: PASS (all checks)\n' | tee -a "$R"
