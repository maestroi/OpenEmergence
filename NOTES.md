# NOTES

## M1 Walking skeleton (2026-12-19)

- TDD: tests written first (`go test ./...` failed with `undefined: NewWorld` etc. — the only red
  possible in Go before the packages exist); then implemented, all green.
- Learned: two of my first test expectations were wrong, not the code — all 10 villagers cross
  hunger 70 on the same tick (asked 10×, not 1×), and hungry+no food+awake → idle per GOAL L29.
  Also `//go:embed web/*` keeps the `web/` prefix in the FS, so the handler serves `fs.Sub(Web, "web")`.
- Evidence — `./verify.sh` tail: `verify: OK` (gofmt, vet, build, test all pass).
- Evidence — M1 check verbatim from PLAN.md: printed `M1-CHECK-PASS`; serve log first lines:
  `seed 42` / `open http://localhost:8901`; wrong-expectation run (`grep -q "seed 43"`) exited 1.
- Next: [checks] yardstick scripts (checks/M1.sh …), then M2a `run`.
