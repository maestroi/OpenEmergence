# Walking skeleton

Thinnest path through every ARCHITECTURE.md module: cmd serve → sim.NewWorld/Tick → llm.Stub →
feed → /api/state → embedded web page.

- **verified**: Go toolchain `go1.27.0 linux/amd64` (GOAL.md needs ≥1.22).
- **verified**: M1 check passes verbatim (`M1-CHECK-PASS`); with a deliberately wrong expectation
  (`grep "seed 43"` against a `seed 42` run) it exits 1, so the check can fail.
- **verified (our build)**: `go test ./...` green — determinism (same seed → same tiles/villagers),
  tick advance, hunger≥70 asks the Brain once per villager, fallback rule per GOAL.md L29,
  /api/state shape (4096 tiles, 10 villagers, contract fields), index.html served with `<canvas>`.
- **design note**: `//go:embed` keeps the pattern path in the FS root, so the handler serves
  `fs.Sub(Web, "web")`; ARCHITECTURE.md's module boundaries are unchanged (web/ stays at repo root,
  embed var lives in the root package because embed directives must be in the importing package).
- **theory**: hunger "passes 70" implemented as `was < 70 && now >= 70`; GOAL.md L27 is ambiguous
  between > and ≥ — revisit if M2 checks disagree.
- **ruled out (2026-12-19, M1a premise)**: the M1a item check (and M1's, PLAN.md L96/L106)
  conjoins `test -f web/vendor/pixi.min.js` with `! grep -rq getContext web/` — the grep is
  recursive, so it covers `web/vendor/`. GOAL.md Constraints require committing the prebuilt
  `pixi.min.js` from the REFERENCES.md URL, and that file intrinsically contains `getContext`
  (PixiJS creates its WebGL context that way; minification preserves property names).
  Verified with real bytes: downloaded jsdelivr `pixi.js@8/dist/pixi.min.js` (919,821 bytes) →
  `grep -c getContext` = 15 lines / 43 occurrences; in a simulated correct `web/` tree
  `test -f web/vendor/pixi.min.js` passes while `grep -rq getContext web/` exits 0. The two
  conjuncts can never both hold on a correct product; stripping the string would commit a
  tampered, non-prebuilt library (GOAL violation) and break PixiJS at runtime. Needs a lead
  ruling — e.g. scope the grep to hand-written files (`! grep -rq getContext web/index.html
  web/app.js`). No workaround applied.
- **verified (re-check, second dispatch)**: fresh download of the same REFERENCES.md URL →
  byte-identical to the first copy (919,821 bytes, sha256
  `f049bd1ae2a586a7eb5c66ade02636149e02215f8c524d7863cdbbc5a17efbe1`), still 15 lines / 43
  occurrences of `getContext`; simulation on a correct `web/` tree: both `test -f` conjuncts
  PASS while `grep -rq getContext web/` exits 0 (matches `web/vendor/pixi.min.js`). No
  DIRECTION.md / lead ruling has arrived; stopped again per the premise-false rule, no source
  touched, `./verify.sh` → `verify: OK`.
