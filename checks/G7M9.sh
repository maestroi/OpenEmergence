#!/bin/sh
# checks/G7M9.sh — goal-7 M9 yardstick: the page shows it all (ACCEPTANCE M9).
# serve's top bar shows the stage and the tools beside food/wood/stone, a
# village shows what is missing for the next stage, the quarry pit and the
# workshop are 2x2 buildings with a door and a tap-able what/why, the map text
# says "stone house" and "big storehouse" (the served page's own text), and
# the feed's big moments, the tool yes/no per villager, the readability at
# 1280x800 and 390x844 and the web/art/ style ride the milestone's own
# headless page test, gated on a literal '^--- PASS'. Red until M9 closes.
# Headless, stub only; the serve leg goes through tools/oe-probe on port
# 8981; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G7M9.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M9.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g7m9
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

cat > "$W/oe-g7m9-assert.sh" <<'ASSERT'
#!/bin/sh
set -u
U="$OE_PROBE_URL"
S=$(curl -sf "$U/api/state") || { echo "FAIL: /api/state did not answer"; exit 1; }
# the tools count sits beside food/wood/stone in the village block (top bar)
echo "$S" | jq -e '.village | has("food") and has("wood") and has("stone") and has("tools")' >/dev/null \
	|| { echo "FAIL: the village block carries no tools count beside food/wood/stone (GOAL: the top bar shows the tools)"; exit 1; }
# a village shows what is missing for its next stage, as a camp does
echo "$S" | jq -e '.village.stage | (.name | type == "string") and (.missing | type == "array")' >/dev/null \
	|| { echo "FAIL: /api/state carries no village.stage with a missing list (GOAL: what the village still needs)"; exit 1; }
# the quarry pit and the workshop: 2x2 with a door, a tap-able what and why
echo "$S" | jq -e '[.village.specs[]? | select(.name == "quarry pit")] | length == 1 and .[0].w == 2 and .[0].h == 2 and .[0].door == true and ((.[0].gives | length) > 0) and ((.[0].why | length) > 0)' >/dev/null \
	|| { echo "FAIL: /api/state carries no quarry pit spec (2x2, door, gives, why)"; exit 1; }
echo "$S" | jq -e '[.village.specs[]? | select(.name == "workshop")] | length == 1 and .[0].w == 2 and .[0].h == 2 and .[0].door == true and ((.[0].gives | length) > 0) and ((.[0].why | length) > 0)' >/dev/null \
	|| { echo "FAIL: /api/state carries no workshop spec (2x2, door, gives, why)"; exit 1; }
# the map text says "stone house" and "big storehouse", no longer "house"/"storehouse"
{ printf '%s\n%s\n' "$S" "$(curl -sf "$U/app.js")"; } | grep -q 'stone house' \
	|| { echo "FAIL: the page's map text does not say 'stone house' (GOAL outcome 8)"; exit 1; }
{ printf '%s\n%s\n' "$S" "$(curl -sf "$U/app.js")"; } | grep -q 'big storehouse' \
	|| { echo "FAIL: the page's map text does not say 'big storehouse' (GOAL outcome 8)"; exit 1; }
echo "PASS: state carries tools/stage/missing and the quarry+workshop specs; the page text says stone house and big storehouse"
ASSERT
tools/oe-probe "$BIN" serve --seed 1 --port 8981 -- "$W/oe-g7m9-assert.sh" > "$W/oe-g7m9-probe.log" 2>&1 \
	|| { tail -5 "$W/oe-g7m9-probe.log" | tee -a "$R"; die "the served page does not show the goal-7 state (ACCEPTANCE M9)"; }
ok "serve shows the tools beside food/wood/stone, the stage's missing list and the quarry pit + workshop specs; the page text says stone house and big storehouse"

# The feed's big moments, the tool yes/no per villager, the readability at
# 1280x800 and 390x844 through the real web/app.js and the web/art/ style.
go test ./cmd/openemergence -run 'TestG7M9FullPage$' -count=1 -v > "$W/oe-g7m9-test.log" 2>&1
grep -q '^--- PASS' "$W/oe-g7m9-test.log" \
	|| { tail -5 "$W/oe-g7m9-test.log" | tee -a "$R"; die "the feed/tool/readability/art-style page leg does not pass (ACCEPTANCE M9)"; }
ok "the feed announces the big moments, a tap shows the tool, the page reads at 1280x800 and 390x844 and the drawings match web/art/ (TestG7M9FullPage)"

printf 'G7M9.sh: PASS (all checks)\n' | tee -a "$R"