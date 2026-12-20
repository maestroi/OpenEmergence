# Model panel (M4a)

Topic: the model panel's live numbers and the honest share rule (GOAL
"The model panel is honest", ACCEPTANCE M4). Related: [[Plans on the page]],
[[Model server slots]], [[Model client and fallback]].

- **verified (spec, GOAL "The model panel is honest"):** the panel shows
  requests open and waiting, the average reply time, and the share of the
  last game day's decisions from the model (`model 82% · routine 12% ·
  fallback 6%`); it updates with the rest of the page and works in the
  phone layout.
- **verified (our build, `TestModelPanel`, 2026-12-20):** with one slot and
  ten morning plan asks, while the fake holds its one request
  `/api/state` reports `model.open = 1`, `model.waiting = 9`; after the
  replies land `open = 0`, `waiting = 0`, `avg_reply_ms > 0`, and all ten
  model-sourced plans apply. `llm.Reporter` callbacks (`Waiting`, `Open`,
  `Replied`) feed `askTracker`: waiting counts requests blocked in the
  slot gate, open counts requests sent and awaiting a reply, and reply time
  is measured from send to reply. A synchronous brain with no HTTP gate
  reports its in-flight asks as open and nothing waiting.
- **verified (our build, real `web/app.js` via `tools/oe-mapshot` and live
  Chrome):** `/api/state`'s model shares 82/12/6, open 3, waiting 2,
  avg 250 renders exactly `model 82% · routine 12% · fallback 6% · open 3 ·
  waiting 2 · 250 ms`; on a live `serve` the panel text changes on the
  next poll when the tracker's waiting count changes, at 390×844 with no
  horizontal scroll.
- **verified (our build, M4 closed 2026-12-20):** `checks/G3M4.sh` → "PASS
  (all checks)": unit gate TestModelPanel; 0.5 s fake at 1× model share 72%
  >70 with open/waiting/avg_reply_ms; phone layout 390×844 readable; 5 s fake
  model share drops (72% → 20%) and fallback rises. The slow half needed the
  `--llm-timeout` default 30 s → 10 s (`llmTimeoutDefault`, cmd main.go): the
  gate queue caps at 10 one-per-villager asks (max wait ~22.5 s at 2 slots),
  so a 30 s deadline could never fire against the 5 s fake and the fallback
  share could never rise (measured: 32 requests/day, max gate wait < 25 s,
  fallback 0%). Red-first `TestSlowFakeShare` (cmd): at 30 s `fallback share
  0% ... (model 26%, tick 150)`, at 10 s PASS with ` (fallback: timeout)`
  feed marks.
- **verified (our build, QA-FAIL fix 2026-12-20):** the slow leg was flaky —
  a single tick-150 sample read `fallback 0 -> 0` once because shares are per
  completed day and timeouts land in real time. G3M4's slow assert and
  TestSlowFakeShare now poll at each day boundary up to four days until the
  condition holds: two consecutive `sh checks/G3M4.sh` runs PASS (model 72% →
  18% and → 19%, fallback rises), and the same assert fails (rc 1) against
  the 0.5s fake, so it is not vacuous.
