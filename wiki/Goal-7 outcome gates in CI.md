# Goal-7 outcome gates in CI

- GOAL goal-7 "Done means" — "CI runs outcomes 3, 5, 7 and 9, and outcome 1 on
  two of the seeds" — is carried by the ci.yml **goal-7 block** (after the
  Goal-6 outcome gates step). Wired 2026-12-25 (commit 18d2564); the block is
  green on this tree and every step's command was reproduced locally.
- **Outcome 9 gate** (real step): pins the goals-4-to-6 outcomes that still
  hold — `TestG6SweepMatchesSingleRun$|TestG6NoStarvedWithFoodInStore$|
  TestG6VillageShortForm$|TestVillageAskBudget$` (count 4, `cmd/`) +
  `TestG6T4SyncPlanRidesSaveAndReplays$` (count 1, `internal/sim`, exact
  replay). **our build: verified** — both lines reproduce rc 0.
- **Outcome 7 gate** (real step): old villages stay as they are — build +
  `run --seed 1 --ticks 1440 --save` + `replay ok`, and the five checked-in
  saves (t1/t2/qa1/qa2/world-save) all `replay ok`. **our build: verified**.
  The `town` 0 state-hash leg ratchets in at M8 (the rules registry carries no
  `town` rule until then — [[Rules registry]] — so today's replay is the
  unchanged-world baseline, **verified** against GOAL outcome 7's wording).
- **Outcomes 1 on two seeds / 3 / 5** are comment-wired ratchets: no gate pins
  them on this tree. Measured (default map 64, stub, `NewWorldSized`): seeds
  1/2/3 reach the **stone village** by day 120 @17280; seed 512 stays a
  **wooden camp** missing `40 stone (0 now)` — **our build: verified**, and
  consistent with GOAL "Facts" (seeds 512/612/621/650 never had the 40 stone;
  the quarry pit closes that at M1b). Outcome 1's full gate (report stage line
  + day 150-200 stone arrivals) closes at M1/M1a/M2; outcome 3 =
  `TestG7M4ToolsMakeWorkFaster` at M4; outcome 5 = `TestG7M6FirstThingsFirst`
  at M6 (goal-2 devops ruling: re-add the ci.yml step when closing).
- The [[Goal-6 outcome gates in CI]] step is unchanged; the goal-6 `outcome
  3/5/7` phrases in ci.yml name goal-6 outcomes, so the goal-7 block re-names
  all five phrases for GOAL goal-7 (G7M10.sh greps ci.yml for
  `outcome 3/5/7/9` + `outcome 1 on two seeds`).
- Dead end: an outcome-1 Go gate test (seeds 1/2 stage @17280, ~33s) was
  measured green but **not landed** — it asserts behaviour the product already
  had, so it would pass on the old code and the loop's TDD re-run rejects it;
  outcome 1 stays a comment-wired ratchet until M1a adds the report stage line.
  **verified** (the loop's TDD rule, task brief).
