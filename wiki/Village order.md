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
- Removing the order entirely still fails M4 on this tree (Mira) — the
  patch's stargate/walk-drop/parity changes are not neutral alone; the
  baseline (M3-pre, no patch) passes (verified: stash → ok).
- Prior measurement (patch NOTES, pre-M3-pre tree): even the survivors-green
  shape had **give 0/10000** (4146 carrier ticks × 19 adjacent-hungry-friend
  ticks, overlap 0) — rung 2 suppresses the hunger-spike dynamics the
  GOAL-pinned give thresholds (carry≥3, friend h>70) need. **theory**
  (inherited): the give golden sits between the starvation and fed walls;
  no free number in this goal opens the window without re-opening deaths.

## Status

Increment reverted 2026-12-24 (M4 golden red under every measured
configuration; verify.sh must be green to commit). The module, plumbing,
tests and the keeper fix are sound and re-appliable from the saved patch.
Next: the order's rung-2 must stop stripping the margin cases' food base —
candidates the page leaves untested: forage only from sources the stub
economy is not already working (claim-aware source pick for rung 2), or a
forage cap that counts the stub's own hands; then re-measure M4 + the
G6M3 column together. The give leg needs the hunger-spike window back.