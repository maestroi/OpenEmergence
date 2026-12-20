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
- **our build (open, M4 completion):** `checks/G3M4.sh` now fails at the
  fast-fake share (`model 27 <= 70`, `routine 72`) because its fake
  answers every request with a decision (day plans are invalid → decisions
  → `idle`), so model decisions are only ~3 per villager a day while
  routine sleep/eat repeats. Shares semantics / the 5 s slow-fake drop
  belong to the M4 item, not this rung.
