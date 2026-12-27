# Fire fought with water

goal-9 M4 (2026-12-26), "people carry water" — the MVP core of the fire goal. What it established:

## The rule and the call
- **verified** (GOAL "Who helps" — "adults who are close and not starving. It needs no question to the model"; PLAN M4): rule `fire_near` 20 (1-64) at the end of `defaultRuleTable` (the registry prints 66 numbers now — the wiki's M1-era "59" was stale; measured `openemergence rules | jq '.rules|length'`); `callHelpers()` runs in `Tick` right after `fireTick` (every tick of a fire, also with shifts off — helpers only act through `shiftStep`); `fightStep(i)` is called first in `shiftStep` and returns true when it used the tick.
- **our build:** a helper is a living adult (`!Dead && !IsChild`) with hunger < 85, energy ≥ 10 and health ≥ 30 within `fire_near` Manhattan squares of a burning building's footprint; `callHelpers` wakes them and clears `path`/`shift.Goal`/`workKind` once, when `fights` is set; a helper stays one until the fire ends or it passes a limit (then `fights`/`bucket` clear, `poured` stays — M10 reads it).

## The fight
- **verified** (PLAN M4): without a bucket — `find`/`walkTo` to the nearest reachable `nextToWater` square, draw there (one tick, `bucket` true); with one — a walkable square beside the nearest burning building, never inside its footprint (nor on its closed door row), then pour: `Wet` −1, `poured` +1, `w.fire.Fought` +1; at `Wet` 0 the building stops burning and is whole (`Burn` 0, `Done` stays — the M1 ruling). No reachable water or no way to the fire: `fights` clears and the villager lives on normally; goods in hands stay.
- **our build:** the path is kept until walked (`fightStep` computes a target only on an empty path — the "up to 60 helpers must not repeat each tick" clause); arrival is re-checked every tick (`nextToWater`/`besideBurning` on the current square first), so a helper that arrives draws/pours the next tick. `Action` is `carry_water` (not in `ActionNames`, so the metrics rows keep their keys); `Focus` says `fighting the fire: fetching water` / `fighting the fire: carrying water to the <name>`; `web/app.js` `describe` maps the action to `carrying water`.

## The end of the fire
- **verified** (PLAN M4, M10): `endFire(byWater)` resets every villager's `fights`/`bucket`/`poured` after the record; byWater is true when the fire ended with nothing burning, `Fought` > 0 and nothing lost (a building only stops burning whole at `Wet` 0; only a ruin adds to `Lost`) — then the line is `Fire: the fire at (x, y) is out, N people carried water.` with N the villagers with `poured` > 0; the rule-off path keeps the plain `is out.` line. M10's `ideas()` must be called before the reset.
- **our build:** `Villager.fights/bucket/poured` saved `omitempty` (`fights`/`bucket`/`poured`) and hashed in `hashFire`'s villager loop (so a world where no fire ever started keeps its old hash — `TestFireOffIsTheOldGame` green through the increment).

## Test traps found (our build)
- A prepared hamlet cannot take a full-history `ReplaySave` (the replay world is `NewWorldSized` from the seed, not the prepared buildings) — the windowed `TrimLogs` shape, as M1's test, is the pattern.
- "All starving" needs the food gone too (`village.Food/Fish` 0, bushes nil): hamlet villagers eat from the store on the first tick and their hunger drops below 85, so they become helpers again and the leg proved nothing.