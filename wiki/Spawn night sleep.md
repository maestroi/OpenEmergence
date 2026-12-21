# Spawn night sleep

The world spawns at tick 0 = 00:00, inside night (22:00–06:00, GOAL.md L23),
and the stub sleeps at night (L30) — so a fresh boot must show the village
asleep, and a villager whose need outlives its action must be asked again
before it dies.

## Facts

- **verified** (GOAL.md is the spec — the game's own rules, no outside spec
  exists): night 22:00–06:00 (L23); energy −1/tick awake, +3/tick asleep
  (L24); the engine asks the Brain only at events — action end/failure,
  hunger passing 70, energy below 20, new adjacency, 06:00/22:00 (L27);
  fallback/stub: eat if hungry+carrying, else sleep if night or energy < 20
  (L29–30); all 10 villagers survive `run --seed 1 --ticks 10000` (success
  #2).
- **our build: verified** (our binary's own traces, not target behaviour):
  before the fix, a fresh `serve --seed 42` showed all 10 idle at 00:40 with
  energy 76 (ux play 2026-12-19 + reproduction); after, 10 sleep with energy
  88 (= 80−1+3×3). The spawn fix alone made seed-1 10000 ticks lose 4
  villagers (dying ones sat at energy 0 / hunger 100, `act=gather|eat`, no
  ask for 40+ ticks); with the need re-arm the same probe shows 0 deaths and
  `checks/M2.sh` passes.
- Design (our build): world start (tick 1) is an ask event for everyone; a
  need state (hunger ≥ 70 or energy < 20) re-asks while the villager is
  awake, has no path and was not asked this tick — GOAL L27's "action ends
  or fails" applied to a persisting need.
- **ruled out**: "carry swallowed one-shot edges to the next tick" as a
  complete fix — Juno still died (her 22:00 edge *was* asked, chose eat, and
  the persistent energy < 20 state had no re-arm); the pending-carry was
  reverted for the re-arm. Also ruled out: a walk-based swallow unit test —
  adjacency queries retarget/eat mid-walk and reset hunger, making the test
  flaky by construction.
- **our build: verified (M1b-1, 2026-12-19)**: the GOAL routine layer now
  also backs the night — a villager no ask reached that tick routine-sleeps
  (feed `(routine)`, engine action, no decision recorded). The spawn ask
  still exists (goal 2) and owns tick 1, so the village sleeps from tick 2;
  06:00 wakes everyone. M4 10/10 @10000 unchanged; a daytime nap (energy
  below 15) ends at the next scheduled event — the dropped patch's
  energy-50 nap-wake was ruled out (it inverted the M5 rain comparison).
