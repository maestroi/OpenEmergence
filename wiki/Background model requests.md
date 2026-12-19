# Background model requests

Goal-2 M5a/M5b territory: `--llm-parallel N` / `--llm-timeout D` gating
in-flight model requests, villagers that wait their turn keeping their current
action, `thinking…` on the panel, feed source marks, `response_format:
json_object`, `reasoning_content` ignored, prose→fallback, headless `run`
waiting for each reply (GOAL.md "Model requests", PLAN M5a/M5b items).

- **verified (ruled out — false green, M5a)**: M5a is ticked `[x]` in PLAN.md
  but **no code implements it**. `grep -rn "llm-parallel\|llm-timeout"
  --include="*.go" .` → no matches (rc 1); `serve --llm-parallel 2` →
  `flag provided but not defined: -llm-parallel` (flag.ExitOnError, exit 2).
  The tick commit 4e77410 changed only PLAN.md (`git show --stat`);
  `git log --all -S "llm-parallel"` hits only the bootstrap lead commit.
- **verified (why the gate missed it)**: M5a's item check
  `go test ./internal/llm -run 'Parallel|Timeout|SlowServer' -v` passes on
  `TestM7ClientTimeoutFallsBack` alone (a goal-1 test matching `Timeout`), and
  the cmd half on `TestPacedHandlerAdvances` alone (goal-1 M3a matching
  `Paced`) — the `-v | grep '^--- PASS'` guard only requires ≥1 PASS, and
  goal-1 tests satisfy it. No test named `*Parallel*`/`*SlowServer*` exists.
  Same class as the recorded false-green trap (LESSONS Mistakes); the M5
  yardstick's literal-name gates (`checks/M5.sh`: TestParallel, TestSlowServer,
  …) would catch it — M5.sh is red by design until M5 closes.
- **verified (no waiting state existed; the live gap remains)**: `cmd/server.go` `stepWorldPaced`
  calls `w.Tick()` synchronously under `mu` and `internal/llm` `HTTPClient.
  complete` blocks in `http.DefaultClient.Do` — a 3 s model stalls the clock.
  M5b has since added the waiting surface (askTracker + `thinking` field +
  panel, below), but a live user can only see `thinking…` once M5a
  backgrounds the asks so `/api/state` is reachable mid-request.
- **verified (real M5b defects that existed independent of M5a — now
  fixed, our build)**: requests sent `response_format {"type":"json_schema",…}`
  instead of GOAL L46's `{"type":"json_object"}` (the measured Qwen-35B
  behavior), and feed entries carried no source mark. Both landed:
  `responseFormat()` sends json_object (the goal-1 m7 test's stale
  json_schema expectation corrected to GOAL's measured reference, which
  `checks/M5.sh` also asserts), `sim.Event` carries `Source` from
  `askMany`, and `llm.SourceMark` appends `(model)`/`(stub)`/
  `(fallback: timeout)` in run output and `/api/state` feed (pinned by
  `TestSourceMarkFeedLines`, our build).
- **verified (our build — M5b surface)**: `serve` wraps an `*llm.HTTPClient`
  brain in `trackedBrain`/`askTracker` (cmd/asktrack.go, own mutex — no race
  with the world); `/api/state` villagerJSON carries `thinking`;
  `renderSel` says `thinking…` while it is set (`TestThinkingPanelWhileWaiting`,
  incl. oe-mapshot panel drive, our build). Live boundary: `stepWorldPaced`
  holds `mu` across the synchronous `Tick`→`Decide`, so `/api/state` is
  unreachable mid-request — the waiting state is observable at the surface
  and the mechanism is unit-proven, but a live user sees `thinking…` only
  once M5a backgrounds the asks ("the clock keeps running" is M5a's half;
  checks/M5.sh stays red until M5 closes).
- **theory**: M5a still needs re-opening (lead/loop act on PLAN.md): flag +
  background asks + waiting keep-action are its item; M5b's surface is ready
  for it (tracker + thinking field + panel render).

Related: [[Model client and fallback]] (goal-1 M7 client, the vacuous-match
source), [[Checks yardstick]], [[Living world serve]] (the pacing loop).