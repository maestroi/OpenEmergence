# Model server slots (M3a)

Topic: how `serve` finds and uses the model server's slot count (GOAL
outcomes 3 and the "Model server" facts). Related: [[Model client and fallback]], [[Plans on the page]].

- **verified (spec, GOAL "Model server"):** llama-server reports its slot count at `GET /props` (field `total_slots`) on the server root, not under `/v1`; servers without `/props` fall back to 2 slots; `--llm-parallel N` stays as an explicit bound.
- **verified (our build, 2026-12-20):** `llm.ProbeSlots(baseURL, timeout)` GETs `<root>/props` (strips `/v1` and a trailing slash), parses `total_slots`, returns ok=false on non-200/invalid JSON/non-positive count. `cmd`'s `wireModelSlots` sets the HTTP client's `Parallel` from `--llm-parallel` when given (>0), else from `/props` with `model server: N slots`, else 2 with `model server: slot count unknown, using 2`.
- **verified (our build, `TestSlotsLine`):** against an httptest fake with `/props` `{"total_slots": 8}` the startup line is `model server: 8 slots`, `Parallel` is 8, the probe path is `/props`, and 12 concurrent asks peak at exactly 8 open requests, never more.
