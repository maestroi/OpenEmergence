#!/bin/sh
# checks/G5M8.sh — goal-5 M8 yardstick: release artifacts proven locally
# (ACCEPTANCE M8 + PLAN.md M8 item and §Rulings): VERSION is the version in VERSION and the
# local build prints it; the README carries chapters on the admin panel, on
# compare and on running it in a swarm (making the secret, setting the
# variables, deploying, updating, going back a version); no real hostnames in
# the repo (examples only). The CHANGELOG leg is the release-prep item's
# check — the ruling keeps no two items sharing a check, so it is omitted
# here. Release is proven locally, never by a human act: no tag is pushed.
# Headless, artifacts under /tmp/opencode, report to
# $(git rev-parse --git-dir)/openloop-evidence/G5M8.txt. Red until M8 closes.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G5M8.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

# 1. The manifest version.
v=$(cat VERSION)
grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' VERSION || die "VERSION says $v, not three numbers with dots"
ok "VERSION says $v"

# 2. The local build prints the manifest version (the release proof stands
#    here; the pushed tag and the image publish are human acts).
BIN=/tmp/opencode/oe-g5-m8
go build -trimpath -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" --version 2>/dev/null | grep -qxF "$v" \
	|| die "the local build does not print $v"
ok "the local build prints $v (--version)"

# 3. The README chapters (M8 item: admin panel, compare, swarm with its five
#    acts — secret, variables, deploy, update, rollback).
grep -qi 'admin panel' README.md || die "README lacks the admin panel chapter (M8)"
grep -qi 'compare' README.md || die "README lacks the compare chapter (M8)"
grep -qi 'swarm' README.md || die "README lacks the swarm chapter (M8)"
for w in secret variable deploy update rollback; do
	grep -qi "$w" README.md || die "the README's swarm coverage lacks '$w' (M8: making the secret, setting the variables, deploying, updating, going back a version)"
done
ok "README carries the admin panel, compare and swarm chapters (secret/variables/deploy/update/rollback)"

# 4. No real hostnames in the repo — examples only (GOAL Constraint). The
#    whitelist accepts the example.com subdomains stack.yml documents (GOAL:
#    "examples use example.com") and ghcr.io, the registry GOAL's own "Done
#    means" names; any other hostname dies.
test -f deploy/stack.yml || die "deploy/stack.yml is missing (the swarm chapter's example stack)"
real=$(grep -oE '[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)*\.(com|net|org|io)\b' deploy/stack.yml | sort -u | grep -vE '^(ghcr\.io|([A-Za-z0-9-]+\.)*example\.(com|net|org))$' || true)
[ -z "$real" ] || die "deploy/stack.yml carries real hostnames: $real (examples use example.com)"
grep -q 'example\.com' deploy/stack.yml || die "deploy/stack.yml lacks example.com examples"
ok "no real hostnames in deploy/stack.yml (example.com examples only)"

printf 'G5M8.sh: PASS (all checks)\n' | tee -a "$R"