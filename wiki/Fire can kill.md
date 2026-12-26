# Fire can kill (goal-9 M8b)

The second half of "fire can kill" (see [[Fire can be deadly]] for M8a's
`Deadly`/`Trapped`): a building that collapses in a deadly fire kills.

- **Where** (`verified`, our build: TestFireDeaths): at the end of `ruin()`
  in `fire.go`, after the collapse state is set, `fireDeaths(i)` runs. It
  needs `w.fire != nil && w.fire.Deadly` and
  `len(f.Died) < fireMaxDead[min(w.Rule("disasters"), 3)]` with
  `fireMaxDead = {0,0,1,2}` — read **live** at the roll, so lowering
  `disasters` to 1 or 0 mid-fire saves everybody (the level the fire began
  at does not hold the cap).
- **Who dies** (`verified`, our build: TestFireDeaths): `Trapped` if it was
  inside the flames (its footprint or the door row `y == b.Y+fh`); else one
  helper within 1 square (`fights` and `fireDistance <= 1`) picked by
  `dice(len(cands), "fire death", tick, i)`; nobody there means nobody dies.
  The name appends to `w.fire.Died` (already hashed by `hashFire`).
- **How** (`verified`, our build): the victim goes into the transient
  `w.burned map[int]string` (text `killed by the fire in the <b.name()>`,
  which after the collapse state is set reads "ruin"), cleared at the top of
  `Tick` (`w.burned = nil`), never saved; the death block in `Tick`
  (`engine.go`) reads it in villager order on the same tick and treats it
  like health 0, with cause `fire` and the feed line
  `<name> died: killed by the fire in the <building>` (server.go renders
  `%s died: %s`); `bequeath`, `farewell`, `lost` and the graves run as for
  every death.
- **Tally** (`verified`, our build): `farewell`'s switch has a no-op
  `case "fire":` (a fire death counts in no `SeasonStat` column — the struct
  is printed into old hashes, so no new field); `Decline()` counts fire
  deaths from `w.fires` records with `End >= seasons[best].Day*DayTicks` and
  appends ", %d of fire".
- **Test trap found** (`verified`): a helper set `fights` beside a burning
  house pours once, then walks off to fetch more water and `fightStep`
  clears `fights` when no water is reachable — the helper branch needs a
  water tile adjacent to the helper's square (`w.tiles[...] = Water`) so it
  draws and pours in place until the collapse.
- **ruled out**: killing at the `wouldDeadEnd` save (the building stays
  whole; M8a's `wakeTrapped` runs instead) — deaths are only for a real
  collapse, per GOAL "People".