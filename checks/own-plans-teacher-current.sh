#!/bin/sh
# checks/own-plans-teacher-current.sh — a teacher plan is not offered
# to somebody who is already teaching. The unit test pins that a
# writer with wasTeacher set (the teacher of yesterday or this
# morning) gets no teacher candidate and that a "teach" answer
# landing then is dropped. The live leg replays the report that
# found it: seed 2, 200 days, --llm stub, and fails if a
# "X wants to become the teacher." line is immediately followed by
# "X is the teacher now, as wanted." — the plan ending on the next
# line after being begun to somebody who was teaching anyway.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-teacher-current.txt"; : > "$R"
go test ./internal/sim -run '^TestTeacherCandidateNotForCurrentTeacher$' -count=1 -v > /tmp/opencode/own-plans-teacher-current.log 2>&1 \
	|| { cat /tmp/opencode/own-plans-teacher-current.log >> "$R"; exit 1; }
grep -q '^--- PASS: TestTeacherCandidateNotForCurrentTeacher' /tmp/opencode/own-plans-teacher-current.log || exit 1
go build -o /tmp/opencode/oe-own-plans-teacher-current ./cmd/openemergence || exit 1
/tmp/opencode/oe-own-plans-teacher-current run --seed 2 --ticks 28800 --llm stub > /tmp/opencode/own-plans-teacher-current-run.txt 2>/dev/null || exit 1
python3 - <<'EOF' >> "$R" || exit 1
import re, sys
lines = open("/tmp/opencode/own-plans-teacher-current-run.txt").read().splitlines()
begun = 0
for a, b in zip(lines, lines[1:]):
    m = re.match(r"^(\S+) wants to become the teacher\.$", a)
    if m:
        begun += 1
        if b == f"{m.group(1)} is the teacher now, as wanted.":
            print(f"FAIL: {a} is immediately followed by {b}")
            sys.exit(1)
if begun == 0:
    print("FAIL: no teacher plan began in 200 days; the live leg would pass vacuously")
    sys.exit(1)
print(f"live seed 2, 200 days: {begun} teacher plans begun, none ended on the next line")
EOF
cat /tmp/opencode/own-plans-teacher-current.log >> "$R"
echo "own-plans-teacher-current: PASS"
