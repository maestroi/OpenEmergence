# T3a default world thriving

T3a (PLAN 2026-12-24, split out of the timed-out T3 2+3 combo): a new world
started without a rules file lives by the jobs system's default values — the
values in `rules/thriving.json` (shifts 1, storehouse_cap 300, eat_relief 50,
harvest_food 3, catch_fish 2). Related: [[T3 merge jobs system]],
[[Replay parity limit]].

## The change

**verified** (our build, source): the registry defaults became the file's
values — `internal/sim/rules.go` shifts Default 0→1, catch_fish 1→2;
`internal/sim/sim.go` StorehouseCap 100→300; eat_relief 50 and harvest_food 3
already matched. No code loads thriving.json at runtime; the registry defaults
are the file's values, so a rules-less world and a world explicitly given the
file follow the same trajectory. `compare` gained `--rules` (the run/serve
shape) so its columns can be pinned like run/serve's.

`TestG6T3DefaultWorldLivesByThriving` (`internal/sim/g6t3a_test.go`) reads
`rules/thriving.json` itself, asserts the default world declares every value
the file pins, and that rules-less vs explicitly-set worlds share one state
hash over 144 ticks. **verified**: red on the old defaults
(`catch_fish = 1`, `shifts = 0`, `storehouse_cap = 100`), green after.

## Goldens re-recorded in the same increment

- The ask-driven world the goal-3/4/5 goldens measured is the FULL pre-T3a
  default set (shifts 0, storehouse_cap 100, catch_fish 1), not shifts alone —
  catch_fish 2 / cap 300 alone moved trajectories (e.g. seed-1 t1440 lost its
  hungry villager). Two helpers in `m2_metrics_test.go`: `oldWorldRules(t)`
  (a rules file for run/compare subprocesses) and `pinOldWorld(t, w)` (the
  three pins on a sim world); changed rules ride the save, so loaded worlds
  continue under them.
- Pinned: g3m5 deaths, g4_m6 bad proposals, g5_m5b brain panel, g6_m2a focus
  (sim + run), g6_m2b focus panel, m2a plan surface (incl. the w2 fallback
  leg), m4_full give golden, m5_background, m5b save/timeout goldens,
  m6_load brain-wired, m7_run LLM flag + panel reason, m5_m5a compare,
  metrics_g3 classes. **verified** (our build).
- **verified** cause for the deadlock class — `shiftTick` (shift.go:101) puts
  shift decisions in place of the event asks, so with shifts on tick 1 never
  asks the brain: `TestThinkingPanelWhileWaiting` deadlocked at `<-entered`
  (600s suite timeout), and ask-less worlds produced no decisions/events for
  the save/metrics goldens.
- Exact-survivor goldens re-recorded to `>= 25` (births land under thriving):
  `TestLoadTestSpeeds` legs 1+2 (measured 33 stock / 31 scaled, seed 1
  @1440) and `TestLoadKnobsSurvive`; "feeds all 25" meaning kept.
  **verified** (our build).
- `TestG5M2aRulesRegistryListsEveryGameNumber`: the switch-default leg accepts
  Default 0 or 1 (shifts now ships on).
- Yardsticks re-run green on the new defaults: `sh checks/G4M1.sh` → PASS
  (survivors 41 ≥ 15, houses 14 — the village grows); `sh checks/G3M5.sh` →
  PASS (10/10 alive). **verified** (our build).
- The loop guard's two failures, re-recorded in the closing session:
  **verified** (our build) — (1) the T1 knobs entry's `survivors: 25` golden
  was this build's old output (2026-12-20, shifts 0: no births in 1440
  ticks); under thriving it prints 31 (6 births, 0 deaths, all 25 fed), and
  the review §1 (births 0→32 under the jobs engine) is the reference for the
  new number — CHECKS.md re-recorded to `^survivors: 31`. (2) G4M6.sh's
  served leg cannot pass on a rules-less world under shifts: the fake
  model's propose contract rides the event asks, which shiftTick replaces
  (the deadlock cause above) — 0 refusal lines measured; the leg now pins
  the pre-T3a rules via `serve --rules` (shifts 0 / cap 100 / fish 1, the
  `oldWorldRules` shape), the same world its cmd unit gate pins in-test;
  all assertions unchanged, `G4M6.sh: PASS (all checks)`. No product change
  can satisfy both the thriving default and the two old-contract yardsticks
  (suppressing births would contradict the review and GOAL M5; an ask path
  under shifts would contradict the T3 merge ruling).

## README

The Rules-file section names `rules/thriving.json` as the shipped source of
the registry's defaults; the "A village that grows" section no longer claims
`shifts` is 0 by default. (QA 2026-12-24: the old `serve --rules` example line
did not count as naming the default source.)

## Dead ends / notes

- The timed-out attempt's patch (`.git/openloop-attempt-20261224-191820.*`)
  applied clean and carried the whole rework; only gofmt and the two hangs
  above were missing from it.