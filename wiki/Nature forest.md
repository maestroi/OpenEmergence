# Nature forest

Goal-8 M1 — the forest grows back slowly, and only near trees. Related: [[Rules registry]], [[Town saves and old worlds]].

## What landed (our build, verified 2026-12-25)
- `internal/sim/nature.go`: `natureOn()` = `nature` rule > 0 && `evolveOn()`; `treeNear(i)` = a tile `Tree` that is not a stump within Chebyshev distance 2, read-only so it can be called for every due stump before any change. **verified (our build)**: `go test ./internal/sim -run '^TestNatureForest$'` PASS.
- Rules added at the end of `defaultRuleTable`: `nature` (Default 0 until M5, Max 1) and `tree_days` (Default 8, Min 1 Max 60). No test or check pins the rule list, so adding rules broke nothing. **verified**: ./verify.sh green on the commit.
- `chop` (engine.go): stump due at `tick + tree_days*DayTicks` with nature on, else `stump_regrow_days`. Due-stump loop in `Tick()`: with nature on, collect due stumps, decide each with `treeNear` on the pre-tick forest, then delete (grows back) or re-due at `tick + DayTicks`; without the rule the loop is the old one. **verified (our build)**: TestNatureForest legs (chop both ways, distance 1/2 grow and 3 does not, lonely stump after 30 days, lonely pair stays, nature-0 regrow, 5 plays one hash).

## Lessons measured here
- Deciding each due stump *while* mutating the map is order-dependent: a stump that grows back leaves a standing tree its neighbours can see. The 5-play hash leg alone catches this only ~50% per run (Go's small-map iteration starts near slot order; one pair of keys gives the bad order ~7/8 of runs but all-5-same-order ~51%). The reliable control is four independent tree/regrow/lonely pairs asserting the lonely stumps survive — the wrong variant failed 3/3 runs with `pair 0: the lonely stump was pulled in by the stump that grew back`. **verified (our build)**.
- Test isolation tricks that worked: `fullHands` (CarryWood = carry_cap on every villager) makes every chop refused, so stumps change only through the loop; the seed forest near a test stump must be cleared (`clearAround`) — the distance-3 leg was red without it (corner (5,5) sits in forest). Stumps' own tiles must be set `Tree` too, or the neighbour-pull bug is invisible (the pulled stump sees grass). **verified (our build)**.
- The State-of pages are closed-goal history (DIRECTION ruling); nothing in them bears on this item.