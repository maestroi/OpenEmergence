# Version manifest

- The manifest of record is the root `VERSION` file (`0.1.0`): single source for
  `--version`, the release workflow's tag check and the CHANGELOG section.
  **verified** (PLAN.md Rulings, DIRECTION.md — a lead ruling, not our code).
- `openemergence --version` prints the VERSION file's content alone, byte for
  byte (`od -c` → `0 . 1 . 0 \n`). **our build: verified** —
  `cmd/openemergence/version_test.go` compares the flag output to the file;
  seen red before the wiring (`VERSION manifest missing`) and the
  wrong-expectation control `grep -qxF "0.2.0"` exits 1.
- Implementation: root `version.go` (package `openemergence`) does
  `//go:embed VERSION`; embed cannot reference files above a package
  directory, so the manifest lives at the root and `cmd/openemergence`
  imports it. **verified** (go build + test green).
- Related: [[Walking skeleton]], [[Checks yardstick]].
