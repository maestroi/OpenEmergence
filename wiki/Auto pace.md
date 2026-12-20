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
- Rung 2 (M6b): every 10 real seconds, waits >3s for a slot or more
  waiting than slots (a 503 counts as "no free slot") → +25% to `--day-max`;
  none waited and <half busy → −25% to `--day-min`; auto villagers never
  fall back for slowness. **verified** (our build: `TestAutoTune` pins the
  GOAL L40 values — 72s→90s→…→30m cap and →72s floor, exact-3s/all-busy
  unchanged — and a 300ms server inside a 5s timeout answers every ask
  `(model)`, `TakeWindow` records the slot waits and resets; live probe
  2026-12-20: `serve --day auto` against a 4s fake → `pace.day_seconds`
  72→90 in the first 10s window; the slow-fake share leg stays G3M6's).
  `cmd/autotune.go` `autoTuneLoop`+`tuneDayLen`; `llm.HTTPClient.
  TakeWindow()` measures the longest slot wait, live waiting/open, slots,
  503 count; ci.yml carries the literal `TestAutoTune` gate.

Related: [[M3 MVP panel]], [[Model panel]], [[Serve probe]].