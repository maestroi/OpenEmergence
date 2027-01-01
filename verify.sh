#!/bin/sh
# verify.sh — the gate every increment must pass.
# Runs only what the repo's own code contains: gofmt, go vet, go build, go test.
# Acceptance checks (headless run outcomes, `replay ok`, browser checks) live in
# the plan items and `openloop gate`, never here.
set -e

cd "$(dirname "$0")"

# Bootstrap state: no Go sources yet, so there is nothing to build or test.
if [ -z "$(find . -path ./.git -prune -o -name '*.go' -print -quit)" ]; then
	echo "verify: no Go sources yet; nothing to build or test"
	exit 0
fi

if ! command -v go >/dev/null 2>&1; then
	echo "verify: go toolchain not found in PATH" >&2
	exit 1
fi
echo "verify: $(go version)"

echo "==> gofmt"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
	echo "verify: these files need gofmt:" >&2
	echo "$unformatted" >&2
	exit 1
fi

echo "==> go vet"
go vet ./...

echo "==> go build"
go build ./...

echo "==> go test"
dir="$(mktemp -d)"
out="$dir/all"
trap 'rm -rf "$dir"' EXIT
status=0
# The engine's tests play whole villages, one after the other: a quarter of an hour on one core. So they run side by
# side, in shares by the first letter of their name. The last share is everything the others skip, so every test runs
# exactly once. GitHub makes shares of its own with GOFLAGS, one per machine.
shares="S R F M L DN AW O"
case "${GOFLAGS:-}" in *-run* | *-skip*) shares="" ;; esac
[ "$(nproc 2>/dev/null || echo 1)" -ge 4 ] || shares=""
if [ -z "$shares" ]; then
	go test -v ./... >"$out" 2>&1 || status=$?
else
	pids=""
	trap 'kill $pids 2>/dev/null; rm -rf "$dir"; exit 1' INT TERM
	for s in $shares; do
		go test -v -run "^Test[$s]" ./... >"$dir/$s" 2>&1 &
		pids="$pids $!"
	done
	go test -v -skip "^Test[$(echo "$shares" | tr -d ' ')]" ./... >"$dir/rest" 2>&1 &
	pids="$pids $!"
	for p in $pids; do
		wait "$p" || status=1
	done
	for s in $shares rest; do
		cat "$dir/$s"
	done | grep -v '\[no tests to run\]$' >"$out"
fi
grep -E '^(ok|FAIL|panic:)|^ *--- FAIL' "$out" || true
if [ "$status" -ne 0 ]; then
	echo "verify: go test fails; the end of its output:" >&2
	grep -vE '^=== |^ *--- (PASS|SKIP)' "$out" | tail -n 150 >&2
	exit 1
fi
# A plain `go test` hides skipped tests: one that needs the browser then looks like a pass on a machine without it.
# Left out are the long proofs a person switches on with a variable ("TUNE_PROOF=1 runs it").
awk '
	/^=== (RUN|NAME|CONT) / { test = $3; next }
	/^ +[A-Za-z0-9_]+\.go:[0-9]+: / { why[test] = $0; sub(/^ +/, "", why[test]) }
	/^ *--- SKIP: / && why[$3] !~ /[A-Z_]+(=[0-9]| is not set)/ { print "SKIPPED: " $3 ": " why[$3] }
' "$out"

echo "verify: OK"
