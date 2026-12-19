# Background model requests

Goal-2 M5a/M5b territory: `--llm-parallel N` / `--llm-timeout D` gating
in-flight model requests, villagers that wait their turn keeping their current
action, `thinking…` on the panel, feed source marks, `response_format:
json_object`, `reasoning_content` ignored, prose→fallback, headless `run`
waiting for each reply (GOAL.md "Model requests", PLAN M5a/M5b items).

- **verified (ruled out — false green, M5a; since repaired by M5)**: M5a was
  ticked `[x]` in PLAN.md but **no code implemented it**. `grep -rn
  "llm-parallel\|llm-timeout" --include="*.go" .` → no matches (rc 1);
  `serve --llm-parallel 2` → `flag provided but not defined: -llm-parallel`
  (flag.ExitOnError, exit 2). The tick commit 4e77410 changed only PLAN.md
  (`git show --stat`); `git log --all -S "llm-parallel"` hits only the
  bootstrap lead commit. The M5 item re-opened the work and landed it (below).
- **verified (why the gate missed it)**: M5a's item check
  `go test ./internal/llm -run 'Parallel|Timeout|SlowServer' -v` passes on
  `TestM7ClientTimeoutFallsBack` alone (a goal-1 test matching `Timeout`), and
  the cmd half on `TestPacedHandlerAdvances` alone (goal-1 M3a matching
  `Paced`) — the `-v | grep '^--- PASS'` guard only requires ≥1 PASS, and
  goal-1 tests satisfy it. No test named `*Parallel*`/`*SlowServer*` exists.
  Same class as the recorded false-green trap (LESSONS Mistakes); the M5
  yardstick's literal-name gates (`checks/M5.sh`: TestParallel, TestSlowServer,
  …) would catch it — M5.sh is red by design until M5 closes.
- **verified (no waiting state existed; the live gap — since closed by M5)**:
  `cmd/server.go` `stepWorldPaced` used to call `w.Tick()` synchronously under
  `mu` and `internal/llm` `HTTPClient.complete` blocked in
  `http.DefaultClient.Do` — a 3 s model stalled the clock. M5b added the
  waiting surface (askTracker + `thinking` field + panel); M5 backgrounded the
  asks (below), so `/api/state` is reachable mid-request and `thinking…` is
  live.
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
- **verified (our build — M5b surface, rewired by M5)**: `/api/state`
  villagerJSON carries `thinking`; `renderSel` says `thinking…` while it is
  set (`TestThinkingPanelWhileWaiting`, incl. oe-mapshot panel drive). M5
  replaced serve's `trackedBrain` wrap with `asyncBrain` (cmd/background.go),
  which drives the same `askTracker` from the background goroutines — the
  waiting state is now live, not just surface.
- **verified (our build — M5 landed the background asks)**: `--llm-parallel`
  (default 2) / `--llm-timeout` (default 30s) exist on serve and run
  (grep: `grep -rn "llm-parallel" --include="*.go" cmd/` → hits); the llm
  `HTTPClient.Parallel` semaphore gates open requests (≤N —
  `TestParallelRequestsGate`); serve's `asyncBrain` starts each ask in a
  goroutine and returns pending, so `Tick` never blocks on the model and the
  clock keeps 2 ticks/s (`TestParallelBackgroundedAsks`: exactly 2 open
  against a blocking fake, waiters keep their action, replies apply at the
  tick they land); sim applies landed replies via `AsyncBrain.Arrivals()` at
  the tick boundary and records that tick (`TestAsyncArrivalAppliedAtArrivalTick`);
  `World.SourceCounts()` feeds `run --metrics`'s `sources` key
  (`TestParallelFlagsOnRun`); over 600 ticks most decisions are model
  (`TestParallel600TicksMostFromModel`). Headless `run` stays synchronous
  (GOAL L12). Unit gates: llm Parallel/Timeout/SlowServer/JsonObject/
  Reasoning/Prose/Fallback + cmd Paced/Parallel/Thinking/SourceMark all
  `--- PASS` (literal names, our build).
- **verified (yardstick — M5 closed, our run 2026-12-19)**: `sh checks/M5.sh`
  → rc 0: unit gates PASS (literal names), clock 10 ticks in 5 s at 1× against
  the 3 s fake, `(model)` marks arrive, fake server stats ≤2 open with
  `response_format json_object` on every request, prose server's reply
  triggers `(fallback`. Report: `.git/openloop-evidence/M5.txt`. First run
  died on a stale `oe-m2-head serve` squatting port 8976 (killed by exact
  PID) — the yardstick's port check caught it.

Related: [[Model client and fallback]] (goal-1 M7 client, the vacuous-match
source), [[Checks yardstick]], [[Living world serve]] (the pacing loop).