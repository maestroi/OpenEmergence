#!/bin/sh
# checks/school-suites.sh — the non-sim suites in one run: gofmt clean,
# go vet clean, and the 30-minute GOFLAGS timeout that CI passes to
# verify.sh by environment (verify.sh itself is not edited). Then every
# Go package except internal/sim — whose own checks and verify.sh
# cover it — with a 9-minute test timeout, printing the FAIL lines
# when it fails.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
log=/tmp/opencode/school-suites.log

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	echo "FAIL: gofmt -l . prints:"
	printf '%s\n' "$unformatted"
	exit 1
fi

go vet ./... >"$log" 2>&1 || {
	echo "FAIL: go vet ./... failed:"
	cat "$log"
	exit 1
}

grep -qF 'GOFLAGS: -timeout=30m' .github/workflows/ci.yml || {
	echo "FAIL: .github/workflows/ci.yml does not carry 'GOFLAGS: -timeout=30m'"
	exit 1
}

go test -timeout 9m -count=1 ./cmd/... ./internal/llm ./internal/tune ./tools/... >"$log" 2>&1 || {
	echo "FAIL: go test failed; FAIL lines from $log:"
	grep -E -- '--- FAIL|^FAIL|panic: test timed out' "$log" || tail -n 40 "$log"
	exit 1
}
echo "school-suites: PASS"
