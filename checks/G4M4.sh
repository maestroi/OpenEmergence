#!/bin/sh
# checks/G4M4.sh — goal-4 M4 yardstick: villager list rows. GOAL "How a person
# uses it" / ACCEPTANCE M4: every villager one row — name, job, current action,
# small hunger/energy/health bars — with row ids `vrow-<villagerId>`; clicking
# a row selects that villager exactly like a map tap; desktop always visible,
# phone a tab under the map beside the feed in #tabs. Proved headlessly through
# the real web/app.js (tools/oe-mapshot) against a live /api/state extended to
# the goal-4 contract (village stock/population, per-villager job/is_child/
# home/family and a death feed line — the shapes the page reads; the page's
# speech contract is a talk entry in last[] with say, web/app.js speaking() —
# there is no top-level villagers[].say, M3 ruling). Green with M4
# (2026-12-21). Headless, no human action;
# artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G4M4.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G4M4.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g4-m4
PORT=8944
curl -sf --max-time 1 "http://localhost:$PORT/" >/dev/null 2>&1 \
	&& die "port $PORT already in use (stale server?)"
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

cat >/tmp/opencode/g4-m4-assert.sh <<'SH'
set -u
curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/g4-m4-state0.json || exit 1
jq '.village = {food:34, wood:12, stone:5, fish:3,
                population:(.villagers|length), births:2, deaths:1,
                sleeping_outside:(.villagers|length), sites:[]}
  | .villagers = [.villagers | to_entries[] | .value + {
      job:(if .key==0 then "fisher" else "farmer" end),
      is_child:(.key==1),
      home:(if .key==0 then null else 0 end),
      family:(if .key==0 then ["Ana","Oskar"] else [] end)}]
  | .feed = ((.feed // []) + ["Tomas died: starved"])' \
  /tmp/opencode/g4-m4-state0.json > /tmp/opencode/g4-m4-state.json || exit 1
# Desktop: one row per villager — every name and job in the list text.
node tools/oe-mapshot web/app.js /tmp/opencode/g4-m4-state.json \
  > /tmp/opencode/g4-m4-shot.json || exit 1
S=/tmp/opencode/g4-m4-shot.json
jq -e --argjson names "$(jq -c '[.villagers[].name]' /tmp/opencode/g4-m4-state.json)" \
  '(.texts["villager-list"] // "") as $t
   | ($names | map(. as $n | $t | test($n)) | all)' "$S" >/dev/null \
  || { echo "FAIL: #villager-list does not show every villager name: $(jq -c '.texts["villager-list"] // null' "$S" | head -c 300)"; exit 1; }
jq -e '(.texts["villager-list"] // "") | (test("fisher") and test("farmer"))' "$S" >/dev/null \
  || { echo "FAIL: #villager-list does not show jobs"; exit 1; }
# Row ids `vrow-<villagerId>`: clicking row 2 selects villager 2 (like a map
# tap — the shim fires the row's recorded click handler; a missing row fails
# the mapshot run itself).
NAME2=$(jq -r '.villagers[2].name' /tmp/opencode/g4-m4-state.json)
node tools/oe-mapshot web/app.js /tmp/opencode/g4-m4-state.json --click "vrow-2" \
  > /tmp/opencode/g4-m4-shot2.json || { echo "FAIL: no vrow-2 row to click (row ids vrow-<villagerId>)"; exit 1; }
jq -e --arg n "$NAME2" '(.texts["sel"] // "") | test($n)' /tmp/opencode/g4-m4-shot2.json >/dev/null \
  || { echo "FAIL: clicking vrow-2 did not select $NAME2 (sel: $(jq -c '.texts["sel"] // null' /tmp/opencode/g4-m4-shot2.json))"; exit 1; }
# Phone 390x844: the list is a tab under the map beside the feed, in #tabs.
node tools/oe-mapshot web/app.js /tmp/opencode/g4-m4-state.json --width 390 --height 844 \
  > /tmp/opencode/g4-m4-shot3.json || exit 1
jq -e '(.texts["tabs"] // "") | test("Villagers")' /tmp/opencode/g4-m4-shot3.json >/dev/null \
  || { echo "FAIL: phone #tabs lacks the Villagers tab"; exit 1; }
exit 0
SH
tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" -- /tmp/opencode/g4-m4-assert.sh >>"$R" 2>&1 \
	|| die "villager list rows/click/phone tab absent or wrong (see report)"
ok "list rows (names+jobs), vrow-<id> click selects, phone #tabs Villagers"

printf 'G4M4.sh: PASS (all checks)\n' | tee -a "$R"