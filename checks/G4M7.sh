#!/bin/sh
# checks/G4M7.sh — goal-4 M7 yardstick: choices and cost visible. GOAL outcome
# 5 / ACCEPTANCE M7: in the outcome-1 run villagers ask for a plan or decision
# at most 10 times per villager per game day on average (asks.per_day <= 10 x
# population — TestVillageAskBudget pins it, literal name); against the goal-4
# contract the page shows each villager's chosen job, the selected villager's
# panel shows its job, its home (or `sleeps outside`) and its family, and the
# feed carries each proposal with its reason (the GOAL example line). Proved
# headlessly through the real web/app.js (tools/oe-mapshot, fixture jq as
# G4M3). Red until M7 closes. Headless, no human action; artifacts under
# /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/G4M7.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G4M7.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g4-m7

# The ask budget as a cmd unit test (PLAN Contracts literal name; the -v
# ^--- PASS guard fails the empty-test-set false green).
go test ./cmd/openemergence -run 'TestVillageAskBudget$' -count=1 -v \
	>/tmp/opencode/g4-m7-unit.log 2>&1 \
	|| { sed -n '1,8p' /tmp/opencode/g4-m7-unit.log >> "$R"; die "go test cmd: TestVillageAskBudget missing or not passing"; }
grep -q -- '--- PASS: TestVillageAskBudget' /tmp/opencode/g4-m7-unit.log \
	|| die "go test cmd: TestVillageAskBudget did not report PASS"
ok "cmd unit gate: TestVillageAskBudget"

# GOAL outcome 5 on the outcome-1 run: <= 10 asks per villager per game day.
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 4320 --metrics /tmp/opencode/g4-m7.json \
	>/tmp/opencode/g4-m7-run.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g4-m7-run.log >> "$R"; die "run --ticks 4320 exited non-zero"; }
M=/tmp/opencode/g4-m7.json
jq -e '.asks.per_day <= 10 * ([.days[].population] | max)' "$M" >/dev/null \
	|| die "ask budget over 10 per villager per game day: $(jq -c '.asks' "$M")"
ok "ask budget: $(jq -c '.asks.per_day' "$M") per game day <= 10 x population"

# The visible choices: the selected villager's panel shows job, home (or
# `sleeps outside`) and family; the feed carries the proposal with its reason.
PORT=8947
curl -sf --max-time 1 "http://localhost:$PORT/" >/dev/null 2>&1 \
	&& die "port $PORT already in use (stale server?)"
cat >/tmp/opencode/g4-m7-assert.sh <<'SH'
set -u
curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/g4-m7-state0.json || exit 1
jq '.village = {food:34, wood:12, stone:5, fish:3,
                population:(.villagers|length), births:2, deaths:1,
                sleeping_outside:(.villagers|length), sites:[]}
  | .villagers = [.villagers | to_entries[] | .value + {
      job:(if .key==0 then "fisher" else "farmer" end),
      is_child:false,
      home:(if .key==0 then null else 0 end),
      family:(if .key==0 then ["Ana","Oskar"] else [] end)}]
  | .feed = ((.feed // []) + ["Mira proposes a house by the river — the Kiran family sleeps outside (model)"])' \
  /tmp/opencode/g4-m7-state0.json > /tmp/opencode/g4-m7-state.json || exit 1
node tools/oe-mapshot web/app.js /tmp/opencode/g4-m7-state.json --click "vrow-0" \
  > /tmp/opencode/g4-m7-shot.json || { echo "FAIL: no vrow-0 row to click (M4 rows first)"; exit 1; }
S=/tmp/opencode/g4-m7-shot.json
jq -e '(.texts["sel"] // "") | (test("fisher") and test("sleeps outside") and test("Ana"))' "$S" >/dev/null \
  || { echo "FAIL: selected panel lacks job/home/family: $(jq -c '.texts["sel"] // null' "$S" | head -c 300)"; exit 1; }
jq -e '(.texts["feed"] // "") | (test("proposes") and test("sleeps outside"))' "$S" >/dev/null \
  || { echo "FAIL: feed lacks the proposal with its reason"; exit 1; }
exit 0
SH
tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" -- /tmp/opencode/g4-m7-assert.sh >>"$R" 2>&1 \
	|| die "choices/reasons not visible (see report)"
ok "selected panel: job fisher + 'sleeps outside' + family Ana; feed: proposal with reason"

printf 'G4M7.sh: PASS (all checks)\n' | tee -a "$R"