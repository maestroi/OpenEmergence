#!/bin/sh
# checks/merge-conflicts.sh — the merge of main (7b7b607) into the
# own-plans branch left conflict markers in the tree and, in places,
# only one side's meaning. This check fails while any marker remains,
# while either side's meaning is missing, or while the tree does not
# build. It pins the union the merge should have kept: main's
# always-on rules and version check, and the own-plans work on top.
set -u
cd "$(dirname "$0")/.." || exit 1
fail() { printf 'FAIL: %s\n' "$1"; exit 1; }

# No conflict markers anywhere in the tracked text files.
if git grep -n -E '^(<<<<<<< |>>>>>>> )' -- . >/tmp/opencode/merge-markers.txt 2>/dev/null; then
	sed 's/^/  /' /tmp/opencode/merge-markers.txt
	fail "conflict markers remain"
fi

# Main's side: the removed old-save rules are gone, the version check
# rejects other versions, and the always-on wording stands.
grep -q 'func (d SaveDoc) checkVersion' internal/sim/save.go || fail "save.go lost checkVersion"
grep -q 'rulePeopleMax' internal/sim/rules.go || fail "rules.go lost people_max"
if grep -nE 'ruleIndex\("(layout|evolve|years|town|nature|people|tidy|writing|land|sizes|care|real_names|go_home|school|stone_paths|bridges)"\)' internal/sim/rules.go; then
	fail "rules.go still indexes a removed old-save rule"
fi
if grep -n 'laterRules\|RulesFromBefore\|func beforeRules' internal/sim/layout.go; then
	fail "layout.go still carries the old-save laterRules machinery"
fi
grep -q 'ownPlanBegunBy:' internal/sim/save.go || fail "save.go lost the own-plan counters on load"
grep -q 'seed 612' checks/G8page.sh || fail "G8page.sh lost main's seed-612 winter village"
[ ! -e checks/before-land.json ] || fail "checks/before-land.json should be gone with the rules it pinned"
[ ! -e checks/school-old.sh ] || fail "checks/school-old.sh should be gone with the school rule"

# The own-plans side: the rule and its save/hash plumbing, the pins in
# the older tests, and both guides.
grep -q 'ruleOwnPlans' internal/sim/rules.go || fail "rules.go lost own_plans"
grep -q 'ownplans.go' ARCHITECTURE.md || fail "ARCHITECTURE.md lost the own-plans entry"
grep -q 'the rule `layout`' ARCHITECTURE.md && fail "ARCHITECTURE.md still calls layout a removable rule"
grep -q 'Plans of their own' CHANGELOG.md || fail "CHANGELOG.md lost the own-plans entries"
grep -q 'More people' CHANGELOG.md || fail "CHANGELOG.md lost main's people_max entry"
grep -q '^## 0.17.0' CHANGELOG.md || fail "CHANGELOG.md lost the released 0.17.0 section"
grep -q '"own_plans": 0' internal/sim/people_test.go || fail "people_test.go lost the own_plans pin"
grep -q '"shifts": 0' internal/sim/people_test.go || fail "people_test.go lost main's shifts pin"
grep -q 'SetRule("own_plans", 0)' internal/sim/school_outcomes_test.go || fail "school_outcomes_test.go lost the own_plans pin"
grep -q 'SetRule("own_plans", 0)' internal/sim/school_off_test.go || fail "school_off_test.go lost the own_plans pin"
grep -q 'The pupil to press is' TRY-IT.md || fail "TRY-IT.md lost the school steps"
grep -q 'own-plans-people' TRY-IT.md || fail "TRY-IT.md lost the own-plans steps"
grep -qE '[0-9]+ alive · [0-9]+ died out' TRY-IT.md || fail "TRY-IT.md lost the day-400 families count"

go build ./... || fail "the tree does not build"
echo "merge-conflicts: PASS"
