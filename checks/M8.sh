#!/bin/sh
# checks/M8.sh — milestone M8 yardstick: CI, Docker and docs. The release
# workflow is proven locally only (no push/tag — human acts, see PLAN Rulings).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M8.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

for f in .github/workflows/ci.yml .github/workflows/release.yml; do
	[ -f "$f" ] || die "$f missing"
done
python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml .github/workflows/release.yml || die "workflows do not parse as YAML"
grep -q 'gofmt' .github/workflows/ci.yml || die "ci.yml lacks gofmt"
grep -q 'go vet' .github/workflows/ci.yml || die "ci.yml lacks go vet"
grep -q 'go test' .github/workflows/ci.yml || die "ci.yml lacks go test"
grep -q 'replay' .github/workflows/ci.yml || die "ci.yml lacks the outcome-2/4 replay steps"
ok "ci.yml + release.yml exist, parse, and run gofmt/vet/test/replay"

[ -f VERSION ] || die "VERSION missing"
go build -o /tmp/opencode/oe-m8-checks ./cmd/openemergence || die "go build failed"
/tmp/opencode/oe-m8-checks --version | grep -qxF "$(cat VERSION)" \
	|| die "--version does not print the VERSION file"
ok "--version prints the VERSION manifest"

[ -f Dockerfile ] && grep -q 'serve' Dockerfile || die "Dockerfile missing or does not run serve"
[ -f README.md ] || die "README.md missing"
grep -qi 'llama' README.md || die "README does not mention llama-server"
grep -Eq 'run --seed|replay' README.md || die "README lacks the headless commands"
[ -f TRY-IT.md ] || die "TRY-IT.md missing"
grep -q "^## $(cat VERSION)" CHANGELOG.md || die "CHANGELOG lacks this version's section"
ok "Dockerfile, README (llama-server + headless), TRY-IT.md, CHANGELOG section"

git status --porcelain | grep -q . && die "git tree dirty after runs (artifacts must not be committed)"
ok "git tree clean after runs"

printf 'M8.sh: PASS (all checks)\n' | tee -a "$R"
