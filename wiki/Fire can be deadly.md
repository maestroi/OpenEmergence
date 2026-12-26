# Fire can be deadly (goal-9 M8a)

The first half of "fire can kill": a fire can be deadly and trap a sleeper,
but nobody dies yet (M8b adds the deaths).

- **Rule `fire_deaths`** 12 (0-100), after `ruin_days` in the registry — 71
  rules (README/TRY-IT re-counted). **verified** (`oe rules` prints it, 71).
- **`rollDeadly(i)`** in `startFire` (fire.go): `dice(10000, "deadly", tick)`
  below `fire_deaths` * `fireDeathsPct[min(Level,3)]` (`{0,0,25,50}`) sets
  `Fire.Deadly`; then `dice(len(cands), "trapped", tick)` picks one adult
  asleep inside — asleep, `Home` the building, within 2 squares (Chebyshev)
  of the door's first square — as `Fire.Trapped` (name). Level 0/1 never
  deadly (pct 0), so a button fire at `disasters` 0 traps nobody.
  **verified** (our build: TestFireTrapped pins the roll rate — fewer than
  one of five of 400 rolls at level 2 with the default — and the pick).
- **The trapped one stays**: `lightUp` does not wake it (M3's exception),
  `callHelpers` skips it, `clearTheWay` does not move it out. **verified**
  (our build: TestFireTrapped; negative controls on /tmp copies each fail
  the right leg).
- **`wakeTrapped(j)`** wakes it when the building is saved: `fightStep` Wet-0
  save, `ruin()`'s `wouldDeadEnd` branch, and `endFireLine` (j<0: any
  standing home). A trapped one whose home burned down keeps `Home` -1 and
  stays asleep — M8b kills it on the collapse. **theory** for the ruin case
  (not exercised); **verified** for the water save and endFireLine (our
  build: TestFireTrapped).
- **A night's wake is taken back**: endFireLine's wake is undone in the same
  tick by the night sleep routine (`shiftTick`'s `night → Sleeping = true`
  at shift.go:320 and engine.go:558) — the villager goes back to bed, which
  is right behaviour. **verified** (our build: a debug run showed `sleeping=true
  action="sleep"` after a full disasters-0 Tick; the test therefore watches
  the endFireLine wake at the end itself, and the fightStep wake persists
  because fightStep runs after that tick's routine).
- **`dice` is name-keyed** (seed, what, k...), so adding the "deadly"/
  "trapped" rolls shifts no other roll: TestFireKeepsOut's deterministic
  outcomes stood unchanged. **verified** (our build: it stays green).
- `Fire.Deadly/Trapped/Died` and `hashFire` already existed (M1's scaffolding);
  Fire is saved wholesale (save.go:244), so `Trapped` rides a save.
  **verified** (our build: the saved-halfway leg of TestFireTrapped).
- M8b still owes: the collapse kill (`fireMaxDead {0,0,1,2}`, `w.burned`
  transient map into the Tick death block, `farewell`/`Decline`/`w.fire.Died`,
  `TestFireDeaths`).