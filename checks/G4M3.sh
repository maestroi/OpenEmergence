#!/bin/sh
# checks/G4M3.sh — goal-4 M3 yardstick: village panels on map. GOAL "How a
# person uses it" / ACCEPTANCE M3, proved headlessly through the real web/
# app.js (tools/oe-mapshot) against a live /api/state extended to the goal-4
# contract (PLAN: top-level village:{food,wood,stone,fish,population,births,
# deaths,sleeping_outside,sites}, buildings[{kind,x,y,done}], per villager
# job/is_child/home/family, and the speech line as a talk entry in last[] with
# a say — the page reads v.action==="talk" && v.last[-1].tick===s.tick and
# draws v.last[-1].say, web/app.js speaking(); a top-level villagers[].say is
# not the contract, PLAN §Rulings 2026-12-21): #village-panel reads `food 34 · wood 12 · stone 5
# · fish 3` with population, births/deaths and open sites with progress; the
# feed shows the GOAL's proposal/finished/birth/death lines; buildings draw
# their atlas sprites (house, house_site, storehouse) and speech draws the
# atlas bubble. Red until M3 closes. Headless, no human action; artifacts
# under /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/
# G4M3.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G4M3.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g4-m3
PORT=8943
curl -sf --max-time 1 "http://localhost:$PORT/" >/dev/null 2>&1 \
	&& die "port $PORT already in use (stale server?)"
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# The page leg: capture the served state, extend it to the goal-4 contract,
# run the real app.js through the shim, assert the panel/feed/sprite census.
cat >/tmp/opencode/g4-m3-assert.sh <<'SH'
set -u
curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/g4-m3-state0.json || exit 1
jq '.tick as $t
  | .village = {food:34, wood:12, stone:5, fish:3,
                population:(.villagers|length), births:2, deaths:1,
                sleeping_outside:(.villagers|length),
                sites:[{kind:"house", x:30, y:28, progress:50, need:"wood 5 stone 4"}]}
  | .buildings = [{kind:"house",x:28,y:28,done:true},
                  {kind:"storehouse",x:30,y:30,done:true},
                  {kind:"fishing_hut",x:32,y:30,done:true},
                  {kind:"farm_plot",x:26,y:30,done:true}]
  | .villagers = [.villagers | to_entries[] | .value + {
      job:(if .key==0 then "fisher" else "farmer" end),
      is_child:(.key==1),
      home:(if .key==0 then null else 0 end),
      family:(if .key==0 then ["Ana","Oskar"] else [] end),
      action:(if .key==0 then "talk" else .action end),
      last:(if .key==0 then [{tick:$t, action:"talk", target:"",
                              say:"the river is quiet tonight", reason:""}]
            else .last end)}]
  | .feed = ((.feed // []) + ["Mira proposes a house by the river — the Kiran family sleeps outside (model)",
                              "house finished",
                              "Ana and Oskar have a child: Lio",
                              "Tomas died: starved"])' \
  /tmp/opencode/g4-m3-state0.json > /tmp/opencode/g4-m3-state.json || exit 1
node tools/oe-mapshot web/app.js /tmp/opencode/g4-m3-state.json \
  > /tmp/opencode/g4-m3-shot.json || exit 1
S=/tmp/opencode/g4-m3-shot.json
# The village panel: stock line, births/deaths, open sites with progress.
jq -e '(.texts["village-panel"] // "") | test("food [0-9]+ · wood [0-9]+ · stone [0-9]+ · fish [0-9]+")' "$S" >/dev/null \
  || { echo "FAIL: #village-panel lacks 'food N · wood N · stone N · fish N': $(jq -c '.texts["village-panel"] // null' "$S")"; exit 1; }
jq -e '(.texts["village-panel"] // "") | (test("(?i)birth") and test("(?i)death"))' "$S" >/dev/null \
  || { echo "FAIL: #village-panel lacks births/deaths so far"; exit 1; }
jq -e '(.texts["village-panel"] // "") | test("(?i)site|progress|[0-9]+%")' "$S" >/dev/null \
  || { echo "FAIL: #village-panel lacks open sites with their progress"; exit 1; }
# The feed: the GOAL's proposal/finished/birth/death lines.
for w in "proposes" "finished" "have a child" "died: starved"; do
  jq -e --arg w "$w" '(.texts["feed"] // "") | test($w)' "$S" >/dev/null \
    || { echo "FAIL: feed lacks '$w'"; exit 1; }
done
# The map: building and site sprites from the atlas, speech in the bubble.
jq -e '.sprites.house >= 1 and .sprites.house_site >= 1 and .sprites.storehouse >= 1
       and .sprites.fishing_hut >= 1 and .sprites.farm_plot >= 1 and .sprites.bubble >= 1' "$S" >/dev/null \
  || { echo "FAIL: missing building/site/bubble sprites: $(jq -c '.sprites' "$S")"; exit 1; }
exit 0
SH
tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" -- /tmp/opencode/g4-m3-assert.sh >>"$R" 2>&1 \
	|| die "village panel/feed/sprites absent or wrong (see report)"
ok "panel stock line + births/deaths + sites, feed proposal/finished/birth/death, house/house_site/storehouse/fishing_hut/farm_plot/bubble sprites"

printf 'G4M3.sh: PASS (all checks)\n' | tee -a "$R"