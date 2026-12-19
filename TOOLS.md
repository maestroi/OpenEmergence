<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Toolchain (detected 2026-12-19, bootstrap state: no code yet)

- Language: Go. GOAL.md requires Go 1.22+, server standard-library only (no web framework, no database).
  Installed: `go version go1.27.0 linux/amd64` at `/usr/local/go/bin/go`; `gofmt` ships with it.
  `go env`: GOPROXY=https://proxy.golang.org,direct, GOPATH=/home/openloop/go, GOCACHE=~/.cache/go-build.
- Intended layout (GOAL.md conventions): `cmd/openemergence` (binary, subcommands serve/run/replay),
  `internal/` (simulation, no network or file I/O), `web/` (plain JS modules + PixiJS v8 vendored under
  `web/vendor/` — no Node toolchain, no bundler, no CDN at runtime). Saves/metrics are JSON.
- Build: `go build ./...`. No go.mod exists yet — the first code commit adds it (module path TBD, e.g. `openemergence`).
- Lint/format: `go vet ./...` and `gofmt -l .` (GOAL.md "Done means" requires gofmt + go vet + go test in CI).
- Tests: `go test ./...` (includes the fake OpenAI-compatible HTTP server; never a real model).
- Gate: `./verify.sh` (sh, set -e) runs gofmt → go vet → go build → go test, exits non-zero on any failure.
  With no Go sources it prints a notice and exits 0 (bootstrap state). Acceptance checks (headless runs,
  `replay ok`, browser checks) belong to the plan items / `openloop gate`, NOT in verify.sh.
- Gotchas:
  - `go vet`/`go build`/`go test ./...` fail with "no Go files"/"go.mod not found" on an empty tree —
    verify.sh guards on the presence of .go files for exactly this reason.
  - Determinism is a hard goal: same seed → identical world. Tests must not use wall-clock/real entropy;
    use seeded RNG and localhost fakes only.
  - Never commit build output, binaries, saves or metrics files (.gitignore already lists common patterns;
    add Go-specific ignores like `/openemergence` and `*.json` saves when they appear).
  - GOFLAGS is empty; stdlib-only code needs no downloads, but a stray dependency would hit the proxy.

## Project tools

- `tools/oe-probe BIN [args...] -- ASSERTIONS.sh` — replaces the hand-rolled
  start-serve/sleep/curl/parse job: starts BIN (stdout+stderr → a log under
  `/tmp/opencode`), polls `--port P` (default 8080) via `/dev/tcp` until it accepts
  connections (no guessed sleeps; fails fast if BIN dies, 10s cap), exports
  `OE_PROBE_URL` (`http://localhost:P`), `OE_PROBE_LOG` (log path), `OE_PROBE_PID`,
  runs ASSERTIONS.sh with `sh`, kills BIN with SIGTERM (Ctrl+C proxy), waits for the
  port to close, and exits 0 only when the assertions exit 0 (usage errors exit 2).
  Example: `tools/oe-probe ./openemergence serve --seed 1 --port 8940 -- my-check.sh`
  where `my-check.sh` may `curl -sf "$OE_PROBE_URL/api/state"` and read `"$OE_PROBE_LOG"`.
- `tools/oe-mapshot <app.js> <state.json> [--click <id>] [--clickat <id> <x> <y>] [--select <id> <value>] [--reply <url> <json>]` — runs a page
  script headlessly (node `vm` + recording DOM shim, fixed `/api/state`, 3 pumped rAF frames) and
  prints a JSON draw-op summary `{rects, arcs, fillTexts, drawImages, clears}` plus `texts`
  (id→textContent) and `posts` (every non-`/api/state` fetch); the driver args fire the page's
  recorded click/change handlers (`--clickat` passes `offsetX/offsetY` — used to click-select a
  villager on the canvas). The headless proxy LESSONS.md demands for render claims
  ("greps can't see rendering"). Used by `TestM3BAppJSDrawsMapHeadless`, `TestM3PanelHeadless` and
  `TestM4aPanelFeedAndSelectHeadless`.
