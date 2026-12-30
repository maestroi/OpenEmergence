#!/bin/sh
# checks/school-child-panel.sh — a child's panel shows how far it is
# at school: SchoolLesson (the larger of the mornings and the home
# days converted back, capped at need-1 while it cannot write, the
# job it learns once it can write, and no line when the school burns,
# the rule goes off, or the child is small or grown up) and the
# panel texts through tools/oe-mapshot. Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go test ./internal/sim -run '^TestSchoolLesson$' -count=1 -v > /tmp/opencode/school-lesson.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-lesson.log; exit 1; }
grep -q '^--- PASS: TestSchoolLesson' /tmp/opencode/school-lesson.log || exit 1
go test ./cmd/openemergence -run '^TestSchoolChildPanel$' -count=1 -v > /tmp/opencode/school-panel.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-panel.log; exit 1; }
grep -q '^--- PASS: TestSchoolChildPanel' /tmp/opencode/school-panel.log || exit 1
echo "school-child-panel: PASS"
