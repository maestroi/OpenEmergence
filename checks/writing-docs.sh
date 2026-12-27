#!/bin/sh
# checks/writing-docs.sh — writing "Done means": a README chapter and a
# CHANGELOG line under "Unreleased" for writing and the archive. The
# chapter's rule rows must carry the defaults a fresh serve answers.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/writing-docs.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

awk 'f && /^## / { exit } /^## Writing and the archive/ { f = 1 } f' README.md \
	> /tmp/opencode/writing-docs-chapter.md
[ -s /tmp/opencode/writing-docs-chapter.md ] \
	|| die "README.md has no '## Writing and the archive' chapter"
for word in archive books "can write" "build a well" "only the books know it"; do
	grep -qiF "$word" /tmp/opencode/writing-docs-chapter.md \
		|| die "the writing chapter does not mention '$word'"
done
ok "README has a Writing and the archive chapter"

PORT=8961
BIN=/tmp/opencode/oe-writing-docs
PID=/tmp/opencode/oe-writing-docs.pid
LOG=/tmp/opencode/oe-writing-docs.log
JSON=/tmp/opencode/oe-writing-docs-rules.json
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null' EXIT
"$BIN" serve --seed 1 --port "$PORT" >"$LOG" 2>&1 &
echo $! > "$PID"
i=0
until curl -sf "http://localhost:$PORT/api/state" >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then die "the server did not come up (see $LOG)"; fi
	sleep 0.2
done
curl -sf "http://localhost:$PORT/api/admin/rules" -o "$JSON" \
	|| die "GET /api/admin/rules failed"
for name in writing archive_wood archive_stone archive_work writing_work writing_wood; do
	def=$(jq -r --arg n "$name" '.rules[] | select(.name == $n) | .value' "$JSON")
	[ -n "$def" ] && [ "$def" != null ] \
		|| die "the fresh server answers no default for '$name'"
	grep -qF "| \`$name\` | $def |" /tmp/opencode/writing-docs-chapter.md \
		|| die "the chapter does not carry '$name' with the default $def the fresh server answers"
done
kill "$(cat "$PID")" 2>/dev/null; trap - EXIT
ok "all six writing rules stand in the chapter with the defaults a fresh serve answers"

# Before a release that is "## Unreleased", after it the section of 0.13.0 or later: never 0.12.0, released before writing.
awk '/^## 0\.12\.0$/ { old = 1; exit } /^## / { f = 1 } f; END { exit !old }' CHANGELOG.md \
	> /tmp/opencode/writing-docs-unreleased.md || die "CHANGELOG.md has no '## 0.12.0' section"
grep -qi 'writing' /tmp/opencode/writing-docs-unreleased.md \
	&& grep -qi 'archive' /tmp/opencode/writing-docs-unreleased.md \
	|| die "no section above '## 0.12.0' has an entry for writing/archives"
ok "a CHANGELOG section above 0.12.0 carries the writing/archives entry"

printf 'writing-docs.sh: PASS (all checks)\n' | tee -a "$R"
