# Quarry pit

Goal-7 M1 (GOAL.md "Quarry pit"). A 2x2 pit with a door that gives stone for
ever, slower than a loose rock; the village wants one when the rocks it can
reach are nearly used up, and uses loose rocks first.

- **verified** (our build, `TestTownPit`, green 2026-12-25): `buildingSpecs`
  `quarry_pit` {12 wood, 0 stone, 16 work, 2x2}; the wooden camp's `builds`
  carries it as a wish with `want` 0 (`lacks()` decides). `lacks()` answers
  `quarry_pit` right after its first `farm_plot` case when `townOn()`, no pit
  stands or opens (open sites count) and the stone in the reachable loose rocks
  (`pitStone()` — rocks on the first storehouse's land per `lands()` in
  `speed.go`; a rockless map counts 0) is below `pit_at` (20). `cut()` sends a
  quarrier to a rock as before and to the pit's door (`visit`) only when
  `findRock` finds none; the `quarry` action works at the door when no rock is
  beside — progress is `Building.Dug` (saved `dug,omitempty`), every `pit_work`
  (10) ticks it gives 1 stone to carry. `rate()` judges a pit like a farm plot
  (near a store); `Gives` "Stone, every 10 ticks.", `Name` "quarry pit";
  `allowed()` refuses it with `town` 0. Rules `town` 0 / `pit_work` 10 /
  `pit_at` 20 sit at the end of the registry; the state hash is untouched with
  `town` 0 (M5's `hashTown` covers `Dug` when the rule turns on).
- **verified** (our build, same test): the pit is built from wood alone (wood
  12 / stone 0 in store: propose → deliver → 16 build ticks → done); the pit
  stone reaches the store (deposit +1); on a world with 5 rock stone left the
  quarrier walks to the rock first and the pit banks 0 digs; with `town` 0
  nobody wants a pit (`wantsPit`, `lacks`, `proposeReason` all refuse).
- **theory** (GOAL's own numbers, not yet measured on this build): a rock holds
  10 stone and is then gone; on a map of 64 most villages use every rock up
  between day 60 and day 80; seeds 512/612/621/650 never reach the 40 stone of
  a stone village — M6 (`checks/G7town.sh`) is where that gets measured.
- Related: [[Village world archive]] (rocks are grass overlays, `World.rockAt`;
  quarry 6 ticks → 1 stone), [[Rules registry]], [[State of M1]].