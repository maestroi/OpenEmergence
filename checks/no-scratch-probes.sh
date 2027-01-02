#!/bin/sh
# checks/no-scratch-probes.sh — scratch probe tests must not be left in
# the tree. A `zz*_test.go` file that only logs a long run (no assertion)
# slows every `go test` run and, when hand-written, is the usual source
# of a gofmt failure that `verify.sh` then reports. The real proof
# replaces a probe, it does not stay beside it (see TestZZDiverge in
# NOTES.md). This check therefore fails while any zz probe test exists,
# and also while any Go file is not gofmt-clean — the two halves of the
# fault that brought `internal/sim/zzprof_test.go` back.
set -u
cd "$(dirname "$0")/.." || exit 1

unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
	echo "FAIL: these files need gofmt:" >&2
	echo "$unformatted" >&2
	exit 1
fi

probes="$(find . -path ./.git -prune -o -type f -name 'zz*_test.go' -print)"
if [ -n "$probes" ]; then
	echo "FAIL: scratch probe test files left in the tree:" >&2
	echo "$probes" >&2
	exit 1
fi

if grep -rn --include='*.go' -q '^func TestZZ' .; then
	echo "FAIL: TestZZ probe functions left in the tree:" >&2
	grep -rn --include='*.go' '^func TestZZ' . >&2
	exit 1
fi

echo "no-scratch-probes: PASS"
