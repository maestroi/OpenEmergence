# M6 village yardstick

Goal-7 M6 ("Real villages get there"): `checks/G7town.sh` plays the GOAL's
seed sets side by side with `--metrics` and reads outcomes 1, 2 and 6 from
the files; the metrics rows gained `stage` (the stage name) and `stone_in`
(the stone brought into the store that day, counted where carried stone
enters the store — the `deposit` case and the shift `haul`'s stone put).
Our build's measurements, 2026-12-25 (stub, default rules, map 64):

- **our build: every village gets there fast.** Seeds 512/612/621/650 —
  the four that never had the 40 stone before goal 7 — end a **town** by
  day 79 (stone village day 78/47/47/50, town day 79/48/48/51). Seeds 1-5
  are a town by day 43-49. The pit supplies the stone the loose rocks no
  longer hold (outcome 1's premise holds; no rule tuning was needed —
  `pit_at` 20, `pit_work` 10 and the town conditions stayed at their first
  values). **verified** (our build: `sh checks/G7town.sh` full shape, rc 0).
- **our build: stone keeps flowing after the rocks are gone.** Days 100-150
  bring 119-286 stone (seeds 1-5) and 128-239 (the four); tools made 27-59.
  **verified** (our build: same run).
- **theory why it flows:** the stub names a quarrier while the village's
  stone is below a tenth of its store capacity (choose.go `v.Stone <
  v.Cap/10`) or below 10 while building; toolmaking (tool_stone 1) and
  building upgrades keep stone demand alive, and the pit's door gives stone
  with no rock to reach. Not re-measured per day.
- The check fails on a copy whose haul count is removed (`FAIL: seed 1 got
  no stone into the store between day 100 and 150`, rc 1) — the haul path,
  not the deposit decision, carries most stone in a real run. **verified**
  (negative control, worktree copy).

- **our build (2026-12-30): the check pins the goal-7 world.** On the
  current defaults (main-merge `care`/`go_home`/`life_days` 320/
  `child_days` 80, goal-9 `disasters` 2, goal-10 `school` 1) seed 621 ends a
  wooden camp with only 6 stone (peak 35, never 40 while the people
  requirement holds — stone is spent on houses, storehouses and wells as
  the village grows) and seed 512 ends one person short (43 needed, 42
  now). With the goal-7 pins (`care`, `go_home`, `disasters`, `school` 0,
  `life_days` 120, `child_days` 12, `real_names` 0 — the same pins
  `checks/G7page.sh` carries) all four seeds are a town by day 47 and the
  full check passes in ~15s. **verified** (our build: `sh checks/G7town.sh`
  rc 0, 2026-12-30).

Related: [[Quarry pit]], [[Town stage]], [[Town saves and old worlds]].
