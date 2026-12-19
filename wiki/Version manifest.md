# Version manifest

- The manifest of record is the root `VERSION` file (`0.2.0` since M7,
  2026-12-19): single source for `--version`, the release workflow's tag
  check and the CHANGELOG section. **verified** (PLAN.md Rulings, DIRECTION.md
  — a lead ruling, not our code; bump proven by `cmd/openemergence/
  m7_version_test.go` — red on `0.1.0\n`, green on `0.2.0\n` — and
  `sh checks/M7.sh`'s local-build step).
- `openemergence --version` prints the VERSION file's content alone, byte for
  byte. **our build: verified** —
  `cmd/openemergence/version_test.go` compares the flag output to the file;
  seen red before the wiring (`VERSION manifest missing`).
- Implementation: root `version.go` (package `openemergence`) does
  `//go:embed VERSION`; embed cannot reference files above a package
  directory, so the manifest lives at the root and `cmd/openemergence`
  imports it. **verified** (go build + test green).
- The gitignored prebuilt `./openemergence` at the repo root can go stale:
  the M8 blind play found it printing `0.1.0` and serving the goal-1 page
  while VERSION said 0.2.0. Refresh with
  `go build -o openemergence ./cmd/openemergence`. **verified** (M8 ux
  play, NOTES dd7936f; refresh 2026-12-19: `--version` → `0.2.0`,
  `/vendor/pixi.min.js` → 200, item check rc 0).
- Related: [[Walking skeleton]], [[Checks yardstick]].
