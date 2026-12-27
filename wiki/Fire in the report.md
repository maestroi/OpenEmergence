# Fire in the report

goal-9 M9 — the fire report: `run` prints one line per fire and `--metrics`
carries the same numbers.

## What M9 added (all **verified** — our build, green 2026-12-26, commit 8c54bd5)

- `sim.World.Fires()` returns a copy of `w.fires` (the `FireRecord`s);
  `World.BurningFire() (Fire, bool)` copies the fire burning now — `run`
  needs it because a fire still burning at the end has no record.
  **verified** (our build): both compile and are used by `runTo`.
- `DayStat` gains `Fires []FireRecord` (the records whose `End` falls in the
  day's window `day*DT < End <= (day+1)*DT`, the same window as the day's
  deaths) and `Wells`, `Knowers int` — 0 until M11/M12 fill them. Kept out of
  the hash: the hash covers the world (`w.fires` via `hashFire`), never a
  `DayStat`, so no old hash moves. **verified** (our build): full
  `go test ./internal/sim` green after the change.
- `dayJSON` (cmd/openemergence/metrics.go) writes `fires` (each `{day,
  building, x, y, cause, ticks, lost, goods, died, fought}`, `day` = `(Start-1)/DayTicks`,
  the 0-based day it began on, matching the row's own `day`), `wells` and
  `knowers`; all three `omitempty`, so a row without them keeps its old
  shape. **verified**: `jq '.days[].fires[]?'` on a seed-1 200-day run shows
  records like `{"day":27,"building":"house","x":27,"y":37,"cause":"a hearth","ticks":141,"lost":[...],"goods":177,"fought":36}`.
- `fireLine(r, still)` in cmd/openemergence/fire.go prints
  `fire: day N, <building> at (x, y), <cause>, burned T ticks, <lost>, <died>`
  in the 1-based day it ended (`(End-1)/DayTicks+1`), `lost nothing` /
  `nobody died` when so, names joined by commas; a still-burning fire prints
  last with `still burning` in place of the lost clause and is not in the
  metrics. `runTo` prints each fire after the day chunk it ended in.
  **verified** (our build): real run prints e.g.
  `fire: day 29, house at (27, 37), a hearth, burned 141 ticks, lost 4 house, storehouse, house, house and 177 goods, nobody died`.

## Test

`TestFireReport` (cmd/openemergence/fire_test.go): seed 1, 200 days,
`disasters` 3 + `fire_chance` 200 via `runWith`; >=1 fire; printed lines and
metrics agree in number and every value (the printed day checked against the
range the record's start day + ticks allow — a fire crossing midnight lands
one day later than its start day); every `fire`-cause death rides a record's
`died`; with `disasters` 0 no fire line and no `fires` key. **verified**
(our build): PASS in 3.4s. Red before impl: `no fire in the metrics over 200
days…`. Negative controls on /tmp copies: print loop removed → `0 printed
fire lines, want 53 records plus 0 still burning` FAIL; day offset +1 →
`record 0: the printed day 30 is outside [28, 29]` FAIL.

## Ruled out

- Making the metrics `day` and the printed day the same number: PLAN fixes
  `day` as the one it began on and the print as the day it ended — they differ
  exactly when a fire crosses midnight; the test pins the relationship, not
  equality. **ruled out** (PLAN M9 wording).

Related: [[Fire burns down]], [[Fire comes by themselves]], [[Fire spreads]].