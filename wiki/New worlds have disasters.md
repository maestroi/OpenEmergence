# New worlds have disasters

goal-9 M14: the rule `disasters` defaults to **2** in a new world (GOAL "The
rules": "`disasters` is 2 in a new world, does nothing while `evolve` is 0, and
is not in `rules/thriving.json`").

## What changed (our build: verified by `TestFireOldVillages`)

- `internal/sim/rules.go`: `disasters` Default 0 → 2. It stays 0 in
  `preChangeRuleDefaults` (save.go) and `laterRules`/`beforeRules` (layout.go)
  still give an old document 0, and `rules/thriving.json` names no `disasters`.
- `TestFireOffIsTheOldGame` and the other hash pins set `disasters` 0
  explicitly (the worlds they pin predate fires): `sized` (mapsize_test.go,
  shared with the evolve/years proofs), `village` (layout_proof_test.go),
  `TestPeopleOffIsTheOldGame`, `internal/llm` `TestTickHashesUnchanged`,
  cmd `oldWorldRules`/`pinOldWorld`, `TestG7PageState`.
- `checks/G8nature.sh`: both sides of the nature 0-against-1 comparison run
  with `disasters` 0 (a rules file each). `checks/G8page.sh`: the prepared
  village's rules file carries `disasters` 0.
- `checks/G7town.sh` runs with the new default (fires included) and stayed
  green on seeds 512 and 650 — no fire-rule tuning was needed for it.

## Verified facts

- **verified (our build)**: a snapshot with the goal-9 rules removed, and the
  0.8.0/0.9.0 release saves, load with `disasters` 0 and after 1440 more ticks
  carry the old-game hashes of `TestPeopleOldReleases`; with
  `rules/thriving.json` applied the hash equals the same world with `fire` 0;
  switched on with `fire_chance` 1000 a fire comes within 15 days; switched
  off with flames, buckets and a trapped person, all is whole on the next tick
  and 10 days run on. (`TestFireOldVillages`, `go test ./internal/sim
  -run '^TestFireOldVillages$' -count=1 -v` → PASS, 21.6s.)
- **verified (our build)**: seeds 1-3 at `disasters` 3 replay exactly after
  100 days; five on/off toggles in one fire season replay exactly.
- **theory**: worlds that pin hashes but keep `evolve` 0 (the layout/evolve/
  years proofs) were already fire-free through `disastersOn()`; the explicit
  `disasters` 0 only documents that.

## Traps

- A prepared village has no finished house at tick 0 — play ~30 days first
  before `AdminFire` on a house.
- Helpers pour fast: a fire started at night can be out within ~2 ticks, so
  read `Fire.Trapped` right after the start tick, not after waiting for a
  bucket.
- `rollDeadly` needs an adult **asleep inside** the building (within 2 of the
  door); at hour 22 many residents are still awake — wait for a sleeper of the
  target house before starting the fire.