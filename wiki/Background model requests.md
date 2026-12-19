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
- **verified (no waiting state exists)**: `cmd/server.go` `stepWorldPaced`
  calls `w.Tick()` synchronously under `mu` and `internal/llm` `HTTPClient.
  complete` blocks in `http.DefaultClient.Do` — a 3 s model stalls the clock;
  `villagerJSON` carries no thinking/waiting field, so "while a villager
  waits" (M5b's premise) can never be observed. M5b's `thinking…` half needs
  M5a's background machinery first.
- **verified (real M5b defects that exist independent of M5a)**: requests send
  `response_format {"type":"json_schema",…}` (`llm.go responseFormat()`), not
  GOAL L46's `{"type":"json_object"}` (the measured Qwen-35B behavior); feed
  entries are `Name: action (reason)` with no source mark (`stateOf`, server.go)
  — GOAL L10 wants `(model)`/`(stub)`/`(fallback: …)`. Already true today:
  only `content` is parsed (no `reasoning_content` field in the reply struct),
  prose reply → invalid JSON → fallback, headless `run` waits for each reply
  (synchronous Decide).
- **theory**: the honest repair is re-opening M5a (lead/loop act on PLAN.md),
  landing flag + background asks + waiting state, then M5b's surface on top —
  not building M5a's machinery silently under M5b's name (LESSONS: report a
  product blocker, never work around silently; one item per increment).

Related: [[Model client and fallback]] (goal-1 M7 client, the vacuous-match
source), [[Checks yardstick]], [[Living world serve]] (the pacing loop).