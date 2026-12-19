# DIRECTION — OpenEmergence

**Focus:** the yardstick before the work: write `checks/M1.sh` … `checks/M8.sh` (one headless
script per ACCEPTANCE milestone) and prove the first one against the known-good M1 build.
Proven by: `for m in 1 2 3 4 5 6 7 8; do test -f checks/M$m.sh && sh -n checks/M$m.sh || exit 1; done && sh checks/M1.sh`
(exits 0 only when all eight scripts exist, parse, and M1.sh passes). Then `[devops]` plumbing,
then M2a wires headless `run` (`run --seed 1 --ticks 600 | grep -q "^survivors: 10$"`).

**Parked:** M4+ page details, M7 model work, M8 docs/CI polish and release prep — they sit behind
the MVP (M3: map and villagers render, a person can use it) and the M2 engine ladder that MVP
depends on (a page with dead villagers is not the MVP). No real model is ever used; fake HTTP
servers only. No tag/release/merge asks — local proofs only (see Rulings).

**Watch:** no failure pattern yet — M1 went green on its first pass and `verify: OK` holds.
Two soft spots to keep honest: (a) checks that only assert existence/parse prove little — the
`[checks]` item had this and was strengthened in place this run; (b) page-rendering milestones
cannot be proven without a browser (none exists here), so they lean on headless proxies plus the
`[ux]` play items — do not let a grep-only check pass for "renders".

**Rulings:**

- **Tags, releases, merges are human acts** and wait for this goal to be met. Every such ask is
  rewritten to a local proof: the release workflow exists and parses, a local build prints the
  manifest's version, the CHANGELOG has the section. No check pushes a tag, merges a PR or publishes
  a release. ACCEPTANCE M8 already says "checked locally only (no push)"; CHECKS.md does not exist
  yet, so there is no old check to retire.
- **"The manifest's version" is the root `VERSION` file** (0.1.0), the single source for
  `--version`, the release workflow, the Dockerfile and the CHANGELOG section.
- **No GUI/headless browser exists on this machine.** Page milestones are proven by headless proxies
  (served assets, state API, tick pacing, control endpoints); the `[ux]` items after them are the
  real play: the tester uses the closest real-user path available (a real browser if one ever
  exists, otherwise driving the page exactly as a browser would — every asset it loads, its polling
  and controls — against the live server) and reports.
- **No separate wiring increment added (2026-12-19):** the CLI wires `serve` end to end and the only
  unwired GOAL entry point, headless `run`, is exactly what unchecked item M2a builds and wires
  (file `cmd/openemergence`, command named in its check); a top wiring item would duplicate M2a.
- **`[checks]` item strengthened in place, not by a new item (2026-12-19):** its old check proved
  only existence + `sh -n`; it now also requires `sh checks/M1.sh` to pass against the green M1
  build (known-good reference). A separate strengthening item would duplicate the same work.
- **Evidence naming (2026-12-19):** M1 produced only /tmp logs whose verbatim result lives in
  MILESTONE-MET/NOTES, so no rename increment was added (it would be a second fix-kind item while
  unchecked `[ux]` items exist); instead the `[checks]` item now requires each script's report at
  `.git/openloop-evidence/M<m>.txt` per LESSONS.md.
