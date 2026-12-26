# PR24 tune merge — main's tune feature into the goal-8 branch

Goal-8 DONE-gate regression (2026-12-26): the check
`git merge-base --is-ancestor origin/main HEAD && ./verify.sh` failed rc=1
in 0s — origin/main had advanced to 0c041f1 (**Merge pull request #24 from
maestroi/feat/tune**, human-merged) after the branch point dee2879
(PR #25); 13 commits: `internal/tune/*` (search/proof/lab/targets),
`cmd/openemergence/balance_cmd.go` + `tune_cmd.go`,
`internal/sim/measure.go` (StageNames), `targets/good-game.json`, README/
ARCHITECTURE tune docs. Same class as [[T3 merge jobs system]]: a local
`git merge origin/main` the gate demands, not a PR merge.

## The merge (verified in d251497)

- **verified**: no conflicts — main.go hunks disjoint (main: usage line +
  balance/tune dispatch; branch: the runTo day line), README/ARCHITECTURE
  hunks disjoint; `go build ./...` rc 0 and `./verify.sh` → `verify: OK`
  with the new `internal/tune` package green (0.54s).
- **verified**: gate `plan T3 Merge mains jobs system into the branch T3
  items 1 an` → `gate: every acceptance check passes`; root ./openemergence
  rebuilt (LESSONS L15 stale-binary), prints 0.10.0.
- No rule count changed (measure.go adds no rules), so the goal-8 README
  "55 game numbers" / "the other 44" claims stand.

## The G3M6 half of the same record (verified)

`sh checks/G3M6.sh`'s recorded red at cfb7d01 ("slow fake auto: day did not
lengthen or model share < 45") was the documented near-threshold flake
([[Checks yardstick]] / CHECKS.md M6 entry): the same tree passed at 03:36
(share 47) before any change, and two re-runs on the merged tree passed
(47, then 45 — exactly at the threshold, which CHECKS.md says means any
future FAIL is flake-first). No product or check change; the slow-fake leg's
oldWorldRules pin (2026-12-25 re-record) kept it measuring the ask-driven
world.