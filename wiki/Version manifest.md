# Version manifest

- The manifest of record is the root `VERSION` file (`0.11.0` since goal-9 M18,
  2026-12-26 — the re-recorded pins went red on the old manifest first
  (`--version output "0.10.0\n", want "0.11.0\n"`); `sh checks/G9release.sh`
  green: VERSION, the fourteen pins, the CHANGELOG `## 0.11.0` section extracted
  with release.yml's own awk (not empty, names the well), release.yml on `v*`
  tags with the linux x86_64 build and the image, fresh
  `CGO_ENABLED=0 GOOS=linux GOARCH=amd64` build prints 0.11.0; negative
  controls on a /tmp copy red on each leg; the suggested tag v0.11.0 rides
  NOTES.md — a person pushes it),
  `0.10.0` since goal-8 M8,
  2026-12-26; `0.9.0` since goal-7 M8b,
  2026-12-25; `0.5.0` since goal-5 M8,
  2026-12-23; `0.4.0` since goal-4 M8,
  2026-12-22; `0.3.0` since goal-3 M8, 2026-12-20; `0.2.0` during goal 2):
  single source for `--version`, the release workflow's tag check and the
  CHANGELOG section. **verified** (PLAN.md Rulings, DIRECTION.md — a lead
  ruling, not our code; the bump is proven by
  `cmd/openemergence/m7_version_test.go`, pin re-recorded 0.5.4→0.6.0 in the
  same increment — the re-recorded pin went red on the old manifest first
  (`--version output "0.5.4\n", want "0.6.0\n"`), and the CHANGELOG `## 0.6.0`
  section landed with it; `sh checks/G6M10.sh` green: `PASS: the local build
  prints 0.6.0 (--version)`; the five pins (`m7_version_test.go`,
  `checks/M7.sh`, G3M8/G4M8/G5M8) re-recorded the same way, all four
  yardsticks re-run fully green rc 0).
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
- Recurred 2026-12-25 (DONE gate): the root binary was a 03:56 goal-6-era build printing `0.6.0` while VERSION said 0.9.0, so the done-gate serve/vendor/--version check failed. Refreshed with `go build -o openemergence ./cmd/openemergence && chmod +x openemergence`; gate `plan fix: refresh the prebuilt ./openemergence in the repo root` passes, `./verify.sh` OK. **verified** (commands in NOTES.md).
- Related: [[Walking skeleton]], [[Checks yardstick]].
- Goal-7 M8b (2026-12-25): VERSION 0.8.0→0.9.0 with all pins re-recorded in the same increment — `m7_version_test.go` literal, checks/M7.sh, G3M8/G4M8/G5M8/G6M10.sh, deploy/stack.yml, TRY-IT.md, README examples; new `m8b_version_bump_test.go` (VERSION says 0.9.0, five pins carry 0.9.0, fresh build prints it) seen red first, then green; verify.sh OK, all five yardsticks PASS, fresh build `--version` → 0.9.0 (no tag, no release). **verified** (commands in NOTES.md).
- Goal-8 M8 (2026-12-26): VERSION 0.9.0→0.10.0, same pattern plus `m8b_version_bump_test.go` and `checks/G7release.sh` re-recorded (their `grep '0\.9\.0'` pin patterns are escaped-dot literals — a plain `s/0\.9\.0/0.10.0/` sed misses them; G6M10/G7release went red until the escaped form was fixed). New `checks/G8release.sh` (VERSION, eleven pins, CHANGELOG `## 0.10.0`, ci.yml G8nature line after the goal-7 step, fresh build `--version`) and `m8_version_0100_test.go` seen red first. Stale rule-count claims in README ("44 rules ship") and TRY-IT ("24 game numbers") re-counted against `oe rules` (55) in the same increment. **verified** (commands in NOTES.md).
