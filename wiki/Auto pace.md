# Auto pace

Goal-3 M6a (GOAL.md L6, outcome 7): the day length is a pace knob, not a
constant. `serve --day D|auto --day-min D --day-max D` (defaults 72s / 72s /
30m); the page's speed selector carries an **auto** choice beside 1×/4×/16×
and the panel shows the current pace (`1 day = 4 min (auto)`).

- `/api/state` carries `pace:{mode, day_seconds, text}` — `mode` `auto`
  while the game chooses the length, else `fixed`; `day_seconds` is the 1×
  day length; `text` the rendered line. **verified** (checks/G3M6.sh stub
  leg asserts `pace.mode == "auto" and pace.day_seconds == 72`; our build
  serves both forms — live probe 2026-12-20).
- Pacing: `stepWorldPaced` ticks at (dayLen/144)/speed — the 72s default is
  the old 500ms/tick, so speed changes never change the world (GOAL
  convention). **verified** (our build: `--day 4m` → `day_seconds: 240`,
  `--day bogus` → exit 2).
- Rung 1 (M6a): with the stub, auto runs at `--day-min` (72s). **verified**
  (our build: `serve --day auto` → `pace {auto, 72}`; `TestAutoPace`).
- Rung 2 (M6b, open): every 10 real seconds, waits >3s for a slot or more
  waiting than slots → +25% to `--day-max`; none waited and <half busy →
  −25% to `--day-min`; auto villagers never fall back for slowness.
  **theory** (GOAL.md L40 rules; `TestAutoTune` + G3M6 slow leg gate it).

Related: [[M3 MVP panel]], [[Model panel]], [[Serve probe]].