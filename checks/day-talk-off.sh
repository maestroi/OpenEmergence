#!/bin/sh
# checks/day-talk-off.sh — GOAL outcome 7: with day_talk 0, seeds 1 to 3
# for 14400 ticks end in the state the current rules produce with it
# off (families' own houses and the couple housing fix changed the
# villages from the version before this goal). The sim test pins the
# three hashes; the live run repeats them through the binary.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/day-talk-off.txt"; : > "$R"
go test ./internal/sim -run '^TestDayTalkOffIsTheOldGame$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestDayTalkOffIsTheOldGame' || exit 1
go build -o /tmp/opencode/oe-day-talk-off ./cmd/openemergence || exit 1
printf '{"rules":[{"name":"day_talk","value":0},{"name":"own_plans","value":0}]}\n' > /tmp/opencode/day-talk-off.json
for pair in "1 f55f4efe6ce22491" "2 f4c7be53e6772391" "3 c16a5e7ada8e5835"; do
	set -- $pair
	state=$(/tmp/opencode/oe-day-talk-off run --seed "$1" --ticks 14400 --llm stub --rules /tmp/opencode/day-talk-off.json 2>/dev/null | grep '^state:') || exit 1
	printf '%s\n' "$state" | tee -a "$R"
	[ "$state" = "state: $2" ] || { printf 'FAIL: seed %s with day_talk 0 ends %s, want state: %s\n' "$1" "$state" "$2" | tee -a "$R"; exit 1; }
done
echo "day-talk-off: PASS"
