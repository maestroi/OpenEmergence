#!/bin/sh
# checks/G9release.sh — goal-9 M18: the release, proven locally.
# PLAN M18 after checks/G8release.sh: VERSION is the manifest of record, the CHANGELOG's `## 0.11.0` section —
# taken out the way .github/workflows/release.yml does it, with the same awk —
# is not empty and names the well, ci.yml and release.yml parse as YAML,
# release.yml runs on `v*` tags and builds the linux x86_64 binary and the
# image, and a fresh `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build` prints
# <version> for `--version`. Nothing here pushes a tag, publishes a release or
# needs the network (the release is a human act, proven locally only; the
# suggested tag v<version> rides NOTES.md). Headless; artifacts under
# /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/G9release.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/G9release.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

# The manifest of record.
V=$(cat VERSION)
grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' VERSION || die "VERSION says $V, not three numbers with dots"
ok "VERSION says $V"

# The release notes: the section the workflow extracts verbatim, with the
# workflow's own awk, must not be empty, and the 0.11.0 one names the well
# (the goal-9 invention those notes announce).
awk -v heading="## $V" '
	index($0, heading) == 1 { found = 1; print; next }
	/^## / { if (found) exit }
	found { print }
' CHANGELOG.md > /tmp/opencode/g9-release-notes.md
[ -s /tmp/opencode/g9-release-notes.md ] \
	|| die "CHANGELOG.md has no '## $V' section (the release notes the workflow extracts)"
awk '/^## /{ on = /^## 0\.11\.0/ } on' CHANGELOG.md | grep -qi 'well' \
	|| die "the '## 0.11.0' release notes do not name the well"
ok "CHANGELOG '## $V' section extracted as the workflow does: not empty; 0.11.0 names the well"

# The workflows parse (actionlint is not installed on this box), and
# release.yml runs on `v*` tags, builds the linux x86_64 binary and pushes the
# image — the steps the local proof reproduces below.
python3 - <<'PY' || die "the workflows do not parse as YAML"
import sys, yaml
ci = yaml.safe_load(open(".github/workflows/ci.yml"))
rel = yaml.safe_load(open(".github/workflows/release.yml"))
# YAML 1.1 parses the bare key `on` as True; accept either spelling.
trig = rel.get("on", rel.get(True))
tags = (trig or {}).get("push", {}).get("tags") or []
if "v*" not in [str(t) for t in tags]:
    sys.exit("release.yml does not run on v* tags: %r" % (tags,))
text = open(".github/workflows/release.yml").read()
if "GOOS=linux" not in text or "GOARCH=amd64" not in text:
    sys.exit("release.yml lacks the linux x86_64 build")
if "build-push-action" not in text or "ghcr.io" not in text:
    sys.exit("release.yml lacks the image build")
PY
ok "ci.yml and release.yml parse; release.yml runs on v* tags, builds the linux x86_64 binary and the image"
# (the python block above dies with its own reason when a workflow stops parsing,
# stops running on v* tags, or loses the linux build or the image step)

# The user-facing surface: a fresh CGO-off linux build prints the manifest.
BIN=/tmp/opencode/oe-g9-release
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$BIN" ./cmd/openemergence \
	|| die "the fresh build fails"
got=$("$BIN" --version)
[ "$got" = "$V" ] || die "openemergence --version prints '$got', want $V"
rm -f "$BIN"
ok "a fresh CGO_ENABLED=0 GOOS=linux GOARCH=amd64 build prints $V (no tag pushed)"

printf 'G9release.sh: PASS (all checks)\n' | tee -a "$R"