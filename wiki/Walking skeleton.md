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
