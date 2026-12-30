#!/bin/sh
# checks/school-docs.sh — the school "Done means": a README chapter for
# the school and the teacher, an ARCHITECTURE entry for school.go, and
# a CHANGELOG line under "Unreleased". The chapter's rule rows must
# carry the defaults `openemergence rules` answers.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/school-docs.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

awk 'f && /^## / { exit } /^## The school and the teacher/ { f = 1 } f' README.md \
	> /tmp/opencode/school-docs-chapter.md
[ -s /tmp/opencode/school-docs-chapter.md ] \
	|| die "README.md has no '## The school and the teacher' chapter"
for word in "The school is open." "first teacher" "learned to write at school" \
	"At school" "Learns to write from" "Teaches" "teachers 1 of 1" \
	"School" "breakfast" "sleeps at home" "Learning at home" \
	"When there is no school" "A save from before the rule"; do
	grep -qF "$word" /tmp/opencode/school-docs-chapter.md \
		|| die "the school chapter does not mention '$word'"
done
ok "README has a 'The school and the teacher' chapter"

BIN=/tmp/opencode/oe-school-docs
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" rules > /tmp/opencode/school-docs-rules.json \
	|| die "'$BIN rules' failed"
for name in school school_home_days school_idea_days school_wood \
	school_stone school_work school_mornings school_morning_days school_children; do
	def=$(jq -r --arg n "$name" '.rules[] | select(.name == $n) | .default' \
		/tmp/opencode/school-docs-rules.json)
	[ -n "$def" ] && [ "$def" != null ] \
		|| die "'openemergence rules' answers no default for '$name'"
	grep -qF "| \`$name\` | $def |" /tmp/opencode/school-docs-chapter.md \
		|| die "the chapter does not carry '$name' with the default $def 'openemergence rules' answers"
done
ok "all nine school rules stand in the chapter with the defaults 'openemergence rules' answers"

grep -qF 'internal/sim/school.go' ARCHITECTURE.md \
	|| die "ARCHITECTURE.md has no entry for internal/sim/school.go"
ok "ARCHITECTURE.md has an entry for internal/sim/school.go"

awk '/^## Unreleased$/ { f = 1; next } /^## / && f { exit } f' CHANGELOG.md \
	> /tmp/opencode/school-docs-unreleased.md
[ -s /tmp/opencode/school-docs-unreleased.md ] \
	|| die "CHANGELOG.md has no '## Unreleased' section"
grep -qi 'school' /tmp/opencode/school-docs-unreleased.md \
	|| die "no entry under '## Unreleased' mentions the school"
ok "the Unreleased part of CHANGELOG.md mentions the school"

for file in README.md CHANGELOG.md; do
	grep -qi 'teacher stays at the school overnight' "$file" \
		&& die "$file says the teacher stays at the school overnight"
	grep -qi 'stays at the school overnight' "$file" \
		&& die "$file says somebody stays at the school overnight"
done
ok "neither README.md nor CHANGELOG.md says the teacher stays at the school overnight"

grep -qi 'part 1' TRY-IT.md \
	&& die "TRY-IT.md still talks about 'part 1'"
ok "TRY-IT.md is written for the whole goal, not 'part 1'"

# The jobs are one "At work:" line in ShiftJobs order, with the
# teacher appended last (internal/sim/sizes.go placesOf).
for file in README.md TRY-IT.md; do
	grep -qi 'begins with.*teachers 1 of 1' "$file" \
		&& die "$file says the jobs list begins with teachers"
	grep -qi 'other jobs below it' "$file" \
		&& die "$file says the other jobs are below teachers"
	grep -qF 'teachers 1 of 1' "$file" \
		&& grep -qi 'At work' "$file" \
		|| die "$file does not put teachers 1 of 1 last in the At work line"
done
grep -qi 'with "teachers 1 of 1" last' README.md \
	&& grep -qi 'with `teachers 1 of 1` last' TRY-IT.md \
	|| die "README.md / TRY-IT.md do not say teachers is last in the At work line"
ok "README.md and TRY-IT.md put teachers 1 of 1 last in the At work line"

for check in $(grep -o 'checks/[A-Za-z0-9_.-]*\.sh' TRY-IT.md | sort -u); do
	[ -f "$check" ] || die "TRY-IT.md names $check, which does not exist"
done
ok "every checks/*.sh TRY-IT.md names exists"

printf 'school-docs.sh: PASS (all checks)\n' | tee -a "$R"
