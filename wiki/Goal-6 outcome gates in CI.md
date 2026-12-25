# Goal-6 outcome gates in CI

- GOAL "Done means" (CI runs outcomes 1, 2 and 8 and a short form of 3 and 4;
  outcome 8 rides the repo suites `./verify.sh` already runs) is carried by
  the ci.yml step **Goal-6 outcome gates (outcomes 1, 2, short 3/4)**, which
  pins three literal test names in `cmd/openemergence/g6m10_ci_gates_test.go`
  with `^--- PASS` count guards: `TestG6SweepMatchesSingleRun` (outcome 1:
  every sweep row equals a single `sim` run with that seed and the default
  rules — five columns compared), `TestG6NoStarvedWithFoodInStore` (outcome
  2: the starved-with-food-in-store column 0 and every per-seed count 0 on
  seeds 1-10 @4320) and `TestG6VillageShortForm` (short 3/4: ≥8/10 seeds
  nobody starved, ≥8/10 with ≥3 houses, ≥1 birth, ≥25 alive). **our build:
  verified** — all three PASS in 2.7s total (`go test … -run '…$'`), and the
  ci.yml step's exact command lines reproduced locally → rc 0.
- Negative control: a fast-hunger world (`hunger_per_tick: 4`, seeds 1-10
  @4320) gives the sweep row `fast hunger 0 121 8 5 0 72 1;…;10` — the
  starved-with-food-in-store column 8 and per-seed `starved_food>0`, the
  shapes the outcome-2 gate's assertions fail. **our build: verified**
  (real CLI sweep output).
- Note: the three gates assert behaviour the product already had (T3a's jobs
  engine), so they pass on the pre-M10 tree too; the increment's red-first
  evidence is the re-recorded `m7_version_test.go` pin (`--version output
  "0.5.4\n", want "0.6.0\n"` on VERSION 0.5.4), seen red before the bump.
  `checks/G6M10.sh` greps ci.yml for the three names, so a rename or removal
  re-reddens the yardstick. **verified** (G6M10.sh green 2026-12-25).
- Related: [[Version manifest]], [[Checks yardstick]].
