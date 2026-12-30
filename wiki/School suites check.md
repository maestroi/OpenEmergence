# School suites check

- **our build: verified** (M1b, 2026-12-29): `checks/school-suites.sh` fails
  unless `gofmt -l .` prints nothing, `go vet ./...` passes and
  `.github/workflows/ci.yml` carries `GOFLAGS: -timeout=30m` (the timeout
  that reaches `verify.sh` by environment; `verify.sh` is not edited);
  then it runs `go test -timeout 9m -count=1 ./cmd/... ./internal/llm
  ./internal/tune ./tools/...` and prints the FAIL lines when it fails.
  `internal/sim` is left out: its own checks and `verify.sh` cover it.
  Seen to fail on deliberately wrong inputs (scratch copy under
  `/tmp/opencode`, repo untouched): an unformatted Go file
  (`FAIL: gofmt -l . prints: zz-unformatted.go`, rc 1), the `GOFLAGS`
  line removed from `ci.yml` (`FAIL: .github/workflows/ci.yml does not
  carry 'GOFLAGS: -timeout=30m'`, rc 1), and a deliberately failing
  `internal/llm` test.
- Related: [[Checks yardstick]], [[State of M1]].
