#!/bin/sh
# checks/G9ci.sh — goal-9 M17: the CI guard for "fire and the well" (GOAL
# "Done means": CI runs outcomes 3, 5, 7, 8 and 10, and outcomes 1 and 2 on a
# few seeds). Parses .github/workflows/ci.yml with python3 yaml, takes the
# commands of the two "Fire and the well" steps out of it by their names,
# fails when one is missing or stands before the verify step, fails when one
# of the six tests named in the second step does not exist (go test
# ./internal/sim -list), and then runs only what is new here: the first step
# as it is, and TestFireQuestions with the PASS guard. (check: sh
# checks/G9ci.sh) Report to $(git rev-parse --git-dir)/openloop-evidence/G9ci.txt.
set -u
cd "$(dirname "$0")/.." || exit 1

command -v python3 >/dev/null 2>&1 || { echo "FAIL: python3 missing" >&2; exit 1; }
python3 -c "import yaml" 2>/dev/null || { echo "FAIL: python3 yaml missing" >&2; exit 1; }

GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/G9ci.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

# the two steps' run commands out of the workflow, by their names
PARSED=$(python3 - <<'EOF'
import sys
import yaml

steps = yaml.safe_load(open(".github/workflows/ci.yml"))["jobs"]["verify"]["steps"]
names = [s.get("name", "") for s in steps]
verify = "verify (gofmt, go vet, go build, go test)"
want1 = "Fire and the well (outcomes 1, 2 on three seeds)"
want2 = "Fire and the well (outcomes 3, 5, 7, 8, 10)"
if verify not in names:
    print("ERR: the workflow has no verify step", file=sys.stderr)
    sys.exit(1)
missing = [w for w in (want1, want2) if w not in names]
if missing:
    print("ERR: the workflow is missing the step %s" % " and ".join(missing), file=sys.stderr)
    sys.exit(1)
iv, i1, i2 = names.index(verify), names.index(want1), names.index(want2)
if i1 < iv or i2 < iv:
    print("ERR: a Fire and the well step stands before the verify step", file=sys.stderr)
    sys.exit(1)
print(steps[i1].get("run", ""))
print(steps[i2].get("run", ""))
EOF
) || die "ci.yml does not carry the two Fire and the well steps after the verify step"
CI1=$(printf '%s\n' "$PARSED" | sed -n 1p)
CI2=$(printf '%s\n' "$PARSED" | sed -n 2p)
[ -n "$CI1" ] && [ -n "$CI2" ] || die "a Fire and the well step has no run command"
ok "both steps stand in ci.yml after the verify step: $CI1"

# every test the second step names must exist
TESTS=$(printf '%s\n' "$CI2" | grep -o 'Test[A-Za-z0-9_]*' | sed 's/\$$//' | sort -u)
[ -n "$TESTS" ] || die "the second step names no test"
LIST=$(go test ./internal/sim -list '.*' 2>/dev/null) || die "go test -list failed"
for t in $TESTS; do
	printf '%s\n' "$LIST" | grep -qx "$t" || die "the step names $t, which does not exist in ./internal/sim"
done
ok "all $(printf '%s\n' "$TESTS" | wc -l | tr -d ' ') named tests exist"

# the first step, as it is
sh -c "$CI1" >/dev/null 2>&1 || die "the first step failed: sh -c '$CI1'"
ok "the first step runs as it stands: $CI1"

# and the new test with the PASS guard
go test ./internal/sim -run '^TestFireQuestions$' -count=1 -v 2>&1 | grep -q '^--- PASS' \
	|| die "TestFireQuestions did not pass"
ok "TestFireQuestions passes"
exit 0