# Bad proposals

M6 (GOAL outcome 3 / ACCEPTANCE M6): a model proposing a building on water, in
trees, >12 tiles from a storehouse, without materials, or on top of another
site is refused with a reason in the feed; the world keeps running and at most
2 sites are open. Related: [[Village world]], [[Plans on the page]].

## The rules

- **verified** (GOAL "Buildings" spec — the reference): a building is 2×2 (farm
  plot 4×2) on grass, not touching water/trees/rock/buildings, nearest tile ≤12
  from a storehouse; `propose` opens a site or is refused with a reason; at most
  2 sites open; the stock must cover the kind's cost.
- **verified** (our build: `internal/sim/village.go` `proposeReason`/
  `clearFootprint`/`buildDist`, engine.go's `propose` case): the engine checks
  in the order cap → footprint → distance → materials, and the refusal rides
  the feed event's reason (`Name: propose (<why>, <refusal reason>) (model)`;
  a refused plan step additionally prints `skipped propose (refused by the
  engine)`). The plan contract's propose target is `<kind>,<x>,<y>`
  (`parsePropose`); the HTTP plan parser passes the string through untouched.

## What the pins show

- **verified** (our build: cmd `TestBadProposals`, httptest fake cycling eight
  scenarios — water/tree/far/no-materials/hut-opens/hut-overlap/hut-opens/cap
  against the stock seed-1 world): every refusal reason arrives with the model
  mark, exactly 2 sites open, the cap refusal fires, no building stands on a
  bad tile, 520 feed events land in the 200 ticks after the refusals.
  `sh checks/G4M6.sh` rc 0 (evidence G4M6.txt; served leg reads targets from
  the live `/api/state`). Negative control: engine refusal stubbed `""` →
  `tick 1: 20 sites open at once, past the cap 2` rc 1 (throwaway, reverted).
- **verified** (our build, measured via two red test runs): tile values alone
  cannot decide buildability — rock outcrops and stumps are *overlays* on grass
  tiles (`World.rockAt`/`stumpAt`, exposed only through the save doc), and a
  building may not overlap another building's footprint (the storehouse's own).
  The tile scan was red on the grass-only predicate, then still red after the
  rock/stump checks — the nearest buildable-looking tile overlapped the
  storehouse's own footprint; adding the footprint check turned it green.
- **ruled out**: picking proposal targets from `tiles[]` values only (grass +
  4-neighbours) — two red runs measured that way before reading the snapshot's
  rocks/stumps and the building footprints.