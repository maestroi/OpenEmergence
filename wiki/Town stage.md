# Town stage

Goal-7 M2 (GOAL.md "Town"/"Workshop"). The third `stages` entry in
`internal/sim/village.go`: after the stone village, a town asks 45 people,
food 40 (tenths of a day), 100 wood, 60 stone — plus the home-for-everybody
line every stage after the first carries — and `builds` one `workshop`
(`want: 1`). `buildingSpecs` gets `workshop` {20 wood, 10 stone, 30 work,
2x2}. The last stage a village can reach is `stageLimit()` in `town.go` —
2 without `townOn()`, else `len(stages)` — used in `Stage()` and
`checkEvolve` wherever the code looked at `len(stages)`; `wished()` never
names a workshop without `townOn()`. The feed line for the new stage comes
by itself, as for the stone village (`grow()` says it).

- **verified** (our build, `TestTownStage`, green 2026-12-25): a prepared
  stone village (45 housed people, `town` 1) shows the town as next and names
  exactly the missing food line; with everything there `grow()` takes it to
  stage 2 and the feed tells of it; the town is the last stage (`Stage()`
  shows no next); it wants and builds exactly one workshop (propose → site
  20/10 → deliver → 30 build ticks → `wished()` empty after); with `town` 0
  it stays a stone village (no next, nothing missing, `grow` does not move,
  `wished()` never names a workshop even at an artificial stage 2); a wooden
  camp that has everything becomes a stone village first. Negative controls:
  workshop stone 11 → spec leg FAIL; `stageLimit` ignoring the town rule →
  town-0 leg FAIL. Whole `internal/sim` package green with the change.
- **verified** (our build, `TestEvolveMakesRoom` adapted in the same
  increment): the old test injected a workshop wish on a town-0 world; under
  the new contract its world gets `town` 1 and `pit_at` 0 (so `lacks()`
  reaches the wish, not the pit's case) and its cleanup restores the product
  spec instead of deleting it — the map is shared between tests.
- **theory** (GOAL's own numbers, not measured on this build): a healthy
  stone village can meet the town conditions, and at least 3 of seeds 1-5 are
  a town within 200 days — M6 (`checks/G7town.sh`) measures that.
- Related: [[Quarry pit]], [[Village world]], [[Rules registry]].