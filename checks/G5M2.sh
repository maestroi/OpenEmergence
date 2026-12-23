#!/bin/sh
# checks/G5M2.sh — goal-5 M2 yardstick: admin acts on the live village,
# complete (ACCEPTANCE M2 + PLAN.md M2 item): every World/Rules action of the
# panel works on the running village and each is logged with the admin:
# prefix (rule set, reset, food/wood/stone/fish, villager add, feed, wake,
# rain), changed rules are marked and reset, the new world takes
# seed/villagers/rules, saves round-trip, and the admin-marked metrics leg
# holds (`run --load` of the admin-touched save writes admin_touched:true —
# the metrics surface of GOAL "a world touched by an admin is marked"; the
# state-hash replay parity leg stays M2c rung's narrower probe). Headless,
# never a real model, artifacts under /tmp/opencode, report to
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

# 2. A changed rule is marked, one reset puts it back, and both ride the feed
#    as admin: lines (M2a's legs + the admin: prefix of every panel action).
r=$(jq -c '.rules|[.[]|select(.max>.min)][0]' /tmp/opencode/oe-g5-m2-rules.json)
m=$(printf '%s' "$r" | jq -r '.name')
v=$(printf '%s' "$r" | jq 'if .min != .default then .min else .max end')
curl -sf -X POST "$S/api/admin/rules" -d "{\"name\":\"$m\",\"value\":$v}" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/rules refused"; }
c=$(curl -sf "$S/api/admin/rules" | jq -r --arg n "$m" '.rules[]|select(.name==$n)|.changed')
[ "$c" = "true" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the changed rule $m is not marked (changed=$c)"; }
rs=$(curl -sf "$S/api/state" | jq --arg n "$m" '[.feed[]|select(startswith("admin:") and contains($n))]|length')
[ "$rs" -ge 1 ] || { kill "$(cat "$PID")" 2>/dev/null; die "the rule change logged no admin: line naming $m ($rs)"; }
curl -sf -X POST "$S/api/admin/rules/reset" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/rules/reset refused"; }
w=$(curl -sf "$S/api/admin/rules" | jq -r --arg n "$m" '.rules[]|select(.name==$n)|.value')
d=$(jq -r --arg n "$m" '.rules[]|select(.name==$n)|.default' /tmp/opencode/oe-g5-m2-rules.json)
[ "$w" = "$d" ] || { kill "$(cat "$PID")" 2>/dev/null; die "reset did not put $m back (value $w, default $d)"; }
rr=$(curl -sf "$S/api/state" | jq '[.feed[]|select(startswith("admin:") and contains("rules reset"))]|length')
[ "$rr" -ge 1 ] || { kill "$(cat "$PID")" 2>/dev/null; die "the reset logged no admin: rules reset line ($rr)"; }
ok "rule $m changed=$c then reset to its default $d; both logged (set $rs, reset $rr admin: lines)"

# 3. World acts on the live village (M2b's legs + wake): stock rises on every
#    kind, the villager count rises, a sleeping villager wakes, rain shows,
#    and every action logs an admin: feed line. The world is paused for the
#    leg so the panel's actions are the only changes it measures; the
#    sleeping villager is found while the village still runs (the world
#    starts at 00:00, inside the night).
sid=""
i=0
until sid=$(curl -sf "$S/api/state" | jq -r '[.villagers[]|select(.action=="sleep")][0].id // empty') && [ -n "$sid" ]; do
	i=$((i+1))
	if [ "$i" -ge 100 ]; then kill "$(cat "$PID")" 2>/dev/null; die "no villager fell asleep within 20s (see $LOG)"; fi
	sleep 0.2
done
curl -sf -X POST "$S/api/pause" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/pause refused"; }
f0=$(curl -sf "$S/api/state" | jq '.village.food')
wd0=$(curl -sf "$S/api/state" | jq '.village.wood')
st0=$(curl -sf "$S/api/state" | jq '.village.stone')
fi0=$(curl -sf "$S/api/state" | jq '.village.fish')
n0=$(curl -sf "$S/api/state" | jq '.villagers|length')
for kind in food wood stone fish; do
	curl -sf -X POST "$S/api/admin/storehouse" -d "{\"kind\":\"$kind\",\"amount\":7}" >/dev/null \
		|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/storehouse $kind refused"; }
done
curl -sf -X POST "$S/api/admin/storehouse" -d '{"kind":"food","amount":20}' >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/storehouse food refused"; }
curl -sf -X POST "$S/api/admin/villager" -d '{"action":"add"}' >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/villager add refused"; }
curl -sf -X POST "$S/api/admin/villager" -d '{"action":"feed","id":0}' >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/villager feed refused"; }
curl -sf -X POST "$S/api/admin/villager" -d "{\"action\":\"wake\",\"id\":$sid}" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/villager wake refused"; }
curl -sf -X POST "$S/api/admin/rain" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/rain refused"; }
f1=$(curl -sf "$S/api/state" | jq '.village.food')
wd1=$(curl -sf "$S/api/state" | jq '.village.wood')
st1=$(curl -sf "$S/api/state" | jq '.village.stone')
fi1=$(curl -sf "$S/api/state" | jq '.village.fish')
n1=$(curl -sf "$S/api/state" | jq '.villagers|length')
rain=$(curl -sf "$S/api/state" | jq '.rain')
aw=$(curl -sf "$S/api/state" | jq --argjson i "$sid" '[.villagers[]|select(.id==$i)|.action][0]')
ad=$(curl -sf "$S/api/state" | jq '[.feed[]|select(startswith("admin:"))]|length')
wk=$(curl -sf "$S/api/state" | jq '[.feed[]|select(startswith("admin:") and contains("woken"))]|length')
curl -sf -X POST "$S/api/play" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/play refused"; }
[ "$f1" -ge "$((f0+20))" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the storehouse food did not rise ($f0 -> $f1)"; }
[ "$wd1" -ge "$((wd0+7))" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the storehouse wood did not rise ($wd0 -> $wd1)"; }
[ "$st1" -ge "$((st0+7))" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the storehouse stone did not rise ($st0 -> $st1)"; }
[ "$fi1" -ge "$((fi0+7))" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the storehouse fish did not rise ($fi0 -> $fi1)"; }
[ "$n1" -gt "$n0" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the villager count did not rise ($n0 -> $n1)"; }
[ "$aw" != "sleep" ] || { kill "$(cat "$PID")" 2>/dev/null; die "wake did not wake villager $sid (action $aw)"; }
[ "$wk" -ge 1 ] || { kill "$(cat "$PID")" 2>/dev/null; die "the wake logged no admin: woken line ($wk)"; }
[ "$rain" = "true" ] || { kill "$(cat "$PID")" 2>/dev/null; die "rain did not show ($rain)"; }
[ "$ad" -ge 10 ] || { kill "$(cat "$PID")" 2>/dev/null; die "the feed lacks admin: lines ($ad, want >= 10: 2 rules + 8 world)"; }
ok "stock food $f0->$f1 wood $wd0->$wd1 stone $st0->$st1 fish $fi0->$fi1, villagers $n0->$n1, villager $sid woken ($aw), rain shown, $ad admin: feed lines"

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

# 5. The new world takes seed, villagers and a rules set (M2c's legs): the
#    override shows in the rules list, marked changed at its value.
rv=$(printf '%s' "$r" | jq 'if .min != .default then .min else .max end')
rm2=$(printf '%s' "$r" | jq -r '.name')
curl -sf -X POST "$S/api/admin/world" -d "{\"seed\":7,\"villagers\":5,\"rules\":[{\"name\":\"$rm2\",\"value\":$rv}]}" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/world refused"; }
s=$(curl -sf "$S/api/state" | jq '.seed')
v=$(curl -sf "$S/api/state" | jq '.villagers|length')
ov=$(curl -sf "$S/api/admin/rules" | jq -r --arg n "$rm2" '.rules[]|select(.name==$n)|"\(.value) \(.changed)"')
[ "$s" = "7" ] && [ "$v" = "5" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the new world took seed $s villagers $v (want 7/5)"; }
[ "$ov" = "$rv true" ] || { kill "$(cat "$PID")" 2>/dev/null; die "the new world's rule $rm2 shows '$ov' (want '$rv true')"; }
ok "new world: seed 7, 5 villagers, rule $rm2 overridden to $rv and marked changed"

# 6. The admin-marked metrics leg (GOAL "Facts about the target"): a save of
#    the admin-touched world, continued with `run --load`, writes metrics
#    with admin_touched:true — and a clean world's metrics say false, so the
#    leg can fail.
curl -sf -X POST "$S/api/admin/saves" -d '{"name":"t2"}' >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/admin/saves t2 refused"; }
curl -sf "$S/api/admin/saves/download?name=t2" -o /tmp/opencode/oe-g5-m2-save2.json \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "the t2 download failed"; }
kill "$(cat "$PID")" 2>/dev/null
"$BIN" run --load /tmp/opencode/oe-g5-m2-save2.json --ticks 1 --metrics /tmp/opencode/oe-g5-m2-m.json >/dev/null 2>&1 \
	|| die "run --load of the admin-touched save failed"
at=$(jq -r '.admin_touched' /tmp/opencode/oe-g5-m2-m.json)
[ "$at" = "true" ] || die "the admin-touched world's metrics say admin_touched $at (want true)"
"$BIN" run --seed 1 --ticks 1 --metrics /tmp/opencode/oe-g5-m2-clean.json >/dev/null 2>&1 \
	|| die "the clean run failed"
ct=$(jq -r '.admin_touched' /tmp/opencode/oe-g5-m2-clean.json)
[ "$ct" = "false" ] || die "a clean world's metrics say admin_touched $ct (want false)"
ok "metrics: admin_touched true on the admin-touched save, false on the clean run"

printf 'G5M2.sh: PASS (all checks)\n' | tee -a "$R"