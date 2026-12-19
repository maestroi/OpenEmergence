# Terrain generation

- goal-2 M3 (closed 2026-12-19): `internal/sim/terrain.go` grows the
  GOAL.md "Terrain" landscape from the seed — one river 1–2 tiles wide edge
  to opposite edge (straight when 1-wide, meandering ±1/row when 2-wide,
  bands overlapping so the water stays 4-connected) with exactly 2 grass
  fords; 2–4 lake blobs of 12–40 water tiles; 3–6 forest blobs of 15–60
  tree tiles; the 20 bushes on grass orthogonally adjacent to a forest;
  villager starts on grass within Chebyshev 8 of (32,32) ("near the
  middle", GOAL). **verified** against GOAL.md's numbers by
  `internal/sim/terrain_test.go` (TestTerrainLakes/River/NoLoneWater/
  Forests/Bushes/Reachable, seeds 1–20) — our build: all six pass and
  `sh checks/M3.sh` is green (census water 28080 / tree 31968 px).
- Grass connectivity is preserved tile by tile in `keepsGrassConnected`:
  with ≥2 grass neighbours, flood-fill the tile blocked and require every
  grass neighbour reached; with exactly 1, flood the whole map (the
  neighbour's other edge may lead to a dead-end island — a first rule that
  only asked "has another grass edge" let one form, seeds 1 and 3 failed;
  fixed in the same increment). Off-map counts as impassable. **verified**
  (our build: seeds 1–20 green after the fix, red before it).
- Features stay clear of the field margin (tiles 28..35 on both axes), of
  the fords, and of each other's patches; the river band never enters the
  field's x-range, so the field carve never cuts it. **theory** (by
  construction; the Reachable test covers seeds 1–20 only).
- `run --metrics` now reports `terrain:{grass,tree,water}` (PLAN contract;
  `World.TerrainCounts`, works fresh and loaded alike). **verified** (our
  build: seed 1 → grass 3679 / tree 222 / water 195).
- The M3a/M3b checkboxes had been ticked by commits touching only PLAN.md
  (a27bc38, 23ded29); `go test -run 'Terrain…'` exits 0 on "no tests to
  run", so the named-test gate greps `--- PASS: Test…` per test (LESSONS).
  **verified** (git show; empty test run).
- Related: [[Checks yardstick]], [[Headless run]], [[Map render]].
