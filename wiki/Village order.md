# Village order — M3b

Goal-6 M3b (GOAL "What comes first for the stub", lines 2-5 — the village
order below survival): what an idle daytime hand does when the M3a hunger
errand ([[Stub survival order]]) does not own it. Lives in the **routine
layer** — no model, scripted-brain tests (sim cannot import the llm stub).
Read [[State of M3]] and [[M3-pre combination]] first; this page is the
order half of their combination.

## The module (mined from the saved attempts, not re-invented)

- **`internal/sim/village_order.go`** (patch
  `.git/openloop-attempt-20261224-102149.804091627.patch`, applies clean via
  `git apply --3way` on the M3-pre baseline): `villageOrder(i)` down GOAL's
  order — rung 2 keep-fed (`stockDays < 2` sends a hand to gather/farm/fish,
  `forageErrand`, gather/farm local within 24 of the storehouse, a carrier
  banks its carry at the storehouse first; half the living forage,
  `i < (living+1)/2`), rung 3 homes (`siteErrand` finishes `sites[0]` before
  another opens), rung 4 family (walk home, stay at the door), rung 5 more
  (the routine never proposes). Wired in `engine.go` as the else-if after
  M3a's errand/walker branches: day, awake, h≤70, empty-handed, no plan/walk/
  work, not a child, not model-backed. The patch also carries the M6 replay
  parity plumbing (save.go `Arrivals`/`EndTick`, replay.go drain, engine.go
  sync-replay plan rebuild) and inert-world golden re-records (Food=200 etc.).
- **tests** `g6m3b_test.go`: `TestG6M3bStoreUnderTwoDays` +
  `TestG6M3bFinishOpenSiteFirst` — red on the baseline ("0 of 20 foraging",
  `action "idle"`), green with the module (our build, verified 2026-12-24).

## The keeper fix (new this session, our build)

- **verified (our build, feed probe)**: the mined tree starves Oskar at
  t1219 with 60 food in store — the errand's source flip-flops every tick
  ("hungry, walking to the berry bush" / "hungry, walking to the water to
  fish" alternating, t1194-1219): M3-pre's walker re-decide drops the walk
  each tick and `soonestFood`'s claim/distance state alternates the source,
  so the walker never arrives.
- **fix**: gate the walker re-decide with `!w.walkEndsAtFood(i)` — a walk
  that already ends at a food source stands (the walk IS the errand's move).
  `TestG6M3bWalkerKeepFoodWalk` (g6m3b_test.go) red without the gate, green
  with it; M3-pre's `TestG6M3PreWalkersReDecide` (non-food walk) unaffected.
- **verified (our build)**: the keeper moves Oskar's death t1219 → t7483 and
  stops the thrash (single errand walk in the feed) — but does NOT clear the
  M4 golden: `TestM4FullMilestone` dead [Kiran Oskar] (Kiran t6224 starved
  with stock 20 — errand fired t6216 "walking to the storehouse", died 8
  ticks later, health spent before the walk could finish; Oskar t7483
  exhausted, h=67).

## M4 golden: measured dead ends (our build, seed 1, 10000 ticks)

- forage-local distance D sweep (nearVillage bound): D=8/12 → Mira, D=16 →
  Kiran, D=20 → Ana, D=24 → Kiran+Oskar, D=32 → Kiran+Oskar — deaths shuffle,
  never 0. The page's chaos, replicated.
- `walkEndsAtFood` field check made ripe-only (an unripe field is not food):
  no effect on the M4 outcome.
- ~~Removing the order entirely still fails M4 on this tree (Mira) — the
  patch's stargate/walk-drop/parity changes are not neutral alone~~
  **ruled out (our build, 2026-12-24, patch 145832)**: order wiring off
  (`else if false`, engine.go's villageOrder branch) → TestM4FullMilestone
  GREEN; rung-2 off (village_order.go:56) → GREEN. The parity/stargate hunks
  are live-neutral for M4; the order's rung 2 is the binder.
- Prior measurement (patch NOTES, pre-M3-pre tree): even the survivors-green
  shape had **give 0/10000** (4146 carrier ticks × 19 adjacent-hungry-friend
  ticks, overlap 0) — rung 2 suppresses the hunger-spike dynamics the
  GOAL-pinned give thresholds (carry≥3, friend h>70) need. **ruled out as
  the M4 binder (our build)**: order off → M4 green, give golden included;
  the deaths, not the gives, killed the golden.

## The two fixes (investigation 2026-12-24, our build, scratch /tmp/opencode/m3b)

- **verified (our build): rung-2 contention is the M4 binder; the claim-aware
  source pick clears it.** Mira's death trace: stock 62@d10 → 0@d43 (baseline
  ~0@d69, all survive); she dies exhausted at t7426 after 30 stock-0 days.
  Wiring the dead-code `sourceIdle(x,y)` (village_order.go:161) into all three
  forageErrand candidates (gather/farm/fish — forage only where no villager
  stands within 1 tile) turns M4 green, keeps both item tests and the full sim
  suite green, and moves the G6M3 column 10 → 6 (baseline 20; failing seeds
  1,5,8,10 with starved_food 1,2,2,1 — margin cases, M3's work). The order
  also opens the birth gate on the 20-villager world (births 88, pop 274
  @4320 — GOAL outcome 4 direction; no births in the 10-villager M4 world).
- **verified (our build): the order's `!w.modelBacked()` gate is replay-unsafe
  and breaks M7's golden.** `TestM7RunLLMFlag`: "replay of the model run
  exited 1: tick 37 differs" — the replay brain has no ModelBacked method, so
  modelBacked=false in replay and villageOrder fires on a model run's replay
  (live: HTTPClient.ModelBacked=true, order inert). HTTPClient is not an
  AsyncBrain, so doc.Arrivals is not a proxy (a scratch proof using it stayed
  red). Fix: save records `ModelBacked` (save.go, omitempty, set from
  w.modelBacked()), replayBrain reports it — M7 green; stub saves omit the
  field, stub replays unchanged.
- **re-records the increment owes (premise changed, not bugs; fail identically
  with and without sourceIdle):** `TestDeathsListedInStateAndFeed` (no death
  in 4320 brainless ticks — re-record to a scarcity shape, candidate
  NewWorldScaled(1,10,0.5), unverified), `TestLoadKnobsSurvive` and
  `TestLoadTestSpeeds` leg 1 (survivors 26 not 25 — the birth gate opened);
  drop the patch's scratch `zz_m4probe_test.go` (unformatted).
- **caveat (our build):** the 10-villager 10000-tick shape on seeds 1-6
  (dead of 10): baseline 0,0,5,0,0,0 vs patch+sourceIdle 0,0,5,2,4 — seed 3
  pre-existing, seeds 5-6 regressions the check does not pin (M4 pins seed 1);
  the page's chaos holds off the pinned seed.

## Status

Increment reverted 2026-12-24 (M4 golden red under every measured
configuration; verify.sh must be green to commit). The module, plumbing,
tests and the keeper fix are sound and re-appliable from the saved patch
(145832 applies clean on HEAD). The landing path is now concrete: patch +
the two fixes above + the three re-records, one increment, no red step.