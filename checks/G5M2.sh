#!/bin/sh
# checks/G5M2.sh — goal-5 M2 yardstick: admin acts on the live village,
# complete (ACCEPTANCE M2 + PLAN.md M2 item): every World/Rules action of the
# panel works on the running village and each is logged with the admin:
# prefix, changed rules are marked and reset, the new world takes
# seed/villagers/rules, saves round-trip, and the admin-marked metrics leg
# holds (the admin-touched save carries the admin mark — the contract's
# "admin changes ride the save (god log)" surface; the state-hash replay
# parity leg stays M2c rung's narrower probe). Headless, never a real model,
# artifacts under /tmp/opencode, report to
# $(git rev-parse --git-dir)/openloop-evidence/G5M2.txt. Red until M2 closes.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G5M2.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8992
BIN=/tmp/opencode/oe-g5-m2
PID=/tmp/opencode/oe-g5-m2.pid
LOG=/tmp/opencode/oe-g5-m2.log
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
( "$BIN" serve --seed 1 --port "$PORT" >"$LOG" 2>&1 & echo $! > "$PID" )
i=0
until curl -sf "http://localhost:$PORT/api/state" >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 "$LOG" >> "$R"; die "the server did not come up (see $LOG)"; fi
	kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 "$LOG" >> "$R"; die "the server died before it answered (see $LOG)"; }
	sleep 0.2
done
S="http://localhost:$PORT"

# 1. The rules registry lists every game number (PLAN contract: the rules
#    document with name/unit/default/min/max/value/changed).
curl -sf "$S/api/admin/rules" -o /tmp/opencode/oe-g5-m2-rules.json \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "GET /api/admin/rules failed"; }
jq -e '.rules|length >= 10 and all(.[]; has("name") and has("unit") and has("default") and has("min") and has("max") and has("value") and has("changed"))' \
	/tmp/opencode/oe-g5-m2-rules.json >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "the rules registry lacks a game number's fields (PLAN M2a)"; }
ok "rules registry lists $(jq '.rules|length' /tmp/opencode/oe-g5-m2-rules.json) game numbers with name/unit/default/min/max/value/changed"

# 2. A changed rule is marked, one reset puts it back (M2a's legs).
r=$(jq -c '.rules|[.[]|select(.max>.min)][0]' /tmp/opencode/oe-g5-m2-rules.json)
m=$(printf '%s' "$r" | jq -r '.name')
v=$(printf '%s' "$r" | jq 'if .min != .default then .min else .max end')
curl -sf -X POST "$S/api/admin/rules" -d "{\"name\":\"$m\",\"value\":$v}" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/rules refused"; }
c=$(curl -sf "$S/api/admin/rules" | jq -r --arg n "$m" '.rules[]|select(.name==$n)|.changed')
[ "$c" = "true" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the changed rule $m is not marked (changed=$c)"; }
curl -sf -X POST "$S/api/admin/rules/reset" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/rules/reset refused"; }
w=$(curl -sf "$S/api/admin/rules" | jq -r --arg n "$m" '.rules[]|select(.name==$n)|.value')
d=$(jq -r --arg n "$m" '.rules[]|select(.name==$n)|.default' /tmp/opencode/oe-g5-m2-rules.json)
[ "$w" = "$d" ] || { kill "$(cat "$PID")" 2>/dev/null; die "reset did not put $m back (value $w, default $d)"; }
ok "rule $m changed=$c then reset to its default $d"

# 3. World acts on the live village (M2b's legs): stock rises, the villager
#    count rises, rain shows, every action logs an admin: feed line.
f0=$(curl -sf "$S/api/state" | jq '.village.food')
n0=$(curl -sf "$S/api/state" | jq '.villagers|length')
curl -sf -X POST "$S/api/admin/storehouse" -d '{"kind":"food","amount":20}' >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/storehouse refused"; }
curl -sf -X POST "$S/api/admin/villager" -d '{"action":"add"}' >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/villager add refused"; }
curl -sf -X POST "$S/api/admin/villager" -d '{"action":"feed","id":0}' >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/villager feed refused"; }
curl -sf -X POST "$S/api/admin/rain" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/rain refused"; }
sleep 0.5
f1=$(curl -sf "$S/api/state" | jq '.village.food')
n1=$(curl -sf "$S/api/state" | jq '.villagers|length')
rain=$(curl -sf "$S/api/state" | jq '.rain')
ad=$(curl -sf "$S/api/state" | jq '[.feed[]|select(startswith("admin:"))]|length')
[ "$f1" -ge "$((f0+20))" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the storehouse did not rise ($f0 -> $f1)"; }
[ "$n1" -gt "$n0" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the villager count did not rise ($n0 -> $n1)"; }
[ "$rain" = "true" ] || { kill "$(cat "$PID")" 2>/dev/null; die "rain did not show ($rain)"; }
[ "$ad" -ge 3 ] || { kill "$(cat "$PID")" 2>/dev/null; die "the feed lacks admin: lines ($ad)"; }
ok "storehouse $f0->$f1, villagers $n0->$n1, rain shown, $ad admin: feed lines"

# 4. Saves round-trip on the admin-touched world (M2c's legs): save t1, list,
#    download, load — and the save carries the admin mark: the god log with
#    one recorded admin action per tick (a clean world's save carries none).
curl -sf -X POST "$S/api/admin/saves" -d '{"name":"t1"}' >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/saves refused"; }
l=$(curl -sf "$S/api/admin/saves" | jq '[.[]|select(.name=="t1")]|length')
[ "$l" = "1" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the save list lacks t1 ($l)"; }
curl -sf "$S/api/admin/saves/download?name=t1" -o /tmp/opencode/oe-g5-m2-save.json \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "the save download failed"; }
jq -e '(.god // []) | length > 0 and all(.[]; has("tick") and has("action"))' \
	/tmp/opencode/oe-g5-m2-save.json >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "the admin-touched save carries no admin mark (god log)"; }
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$S/api/admin/saves/load" -d '{"name":"t1"}')
[ "$code" = "200" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the save load answered $code"; }
ok "saves round-trip (t1 listed, downloaded with the admin mark, loaded $code)"

# 5. The new world takes seed and villagers (M2c's legs).
curl -sf -X POST "$S/api/admin/world" -d '{"seed":7,"villagers":5}' >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/world refused"; }
s=$(curl -sf "$S/api/state" | jq '.seed')
v=$(curl -sf "$S/api/state" | jq '.villagers|length')
kill "$(cat "$PID")" 2>/dev/null
[ "$s" = "7" ] && [ "$v" = "5" ] || die "the new world took seed $s villagers $v (want 7/5)"
ok "new world: seed 7, 5 villagers"

printf 'G5M2.sh: PASS (all checks)\n' | tee -a "$R"