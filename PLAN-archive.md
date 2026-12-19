# Plan archive (finished increments moved out of PLAN.md)

## The ladder

- [x] M1 Walking skeleton — the thinnest path through every ARCHITECTURE.md module, input to what
  the user sees: go.mod (module `openemergence`, Go ≥1.22, stdlib-only server),
  `cmd/openemergence serve` (--seed/--port), `internal/sim` NewWorld/Tick (seeded 64×64 map, 10
  named villagers, ticks advance), `internal/llm` seeded stub Brain (fallback-rule core), `web/`
  minimal plain-JS page (villager dots from `/api/state`) embedded via `embed` and served as one
  file; `serve` prints the seed on its first line then `open http://localhost:8080`, `--port P`
  changes the port, Ctrl+C stops it, same `--seed N` twice prints the same seed
  (check: go build -o /tmp/opencode/oe-m1 ./cmd/openemergence && (/tmp/opencode/oe-m1 serve --seed 42 --port 8901 >/tmp/opencode/oe-m1.log 2>&1 & echo $! >/tmp/opencode/oe-m1.pid) && sleep 2 && head -1 /tmp/opencode/oe-m1.log | grep -q "seed 42" && grep -q "open http://localhost:8901" /tmp/opencode/oe-m1.log && curl -sf http://localhost:8901/ >/dev/null && kill "$(cat /tmp/opencode/oe-m1.pid)" && sleep 1 && ! curl -sf --max-time 2 http://localhost:8901/ >/dev/null && (/tmp/opencode/oe-m1 serve --seed 42 --port 8902 >/tmp/opencode/oe-m1b.log 2>&1 & echo $! >/tmp/opencode/oe-m1b.pid) && sleep 2 && head -1 /tmp/opencode/oe-m1b.log | grep -q "seed 42" && grep -q "open http://localhost:8902" /tmp/opencode/oe-m1b.log && kill "$(cat /tmp/opencode/oe-m1b.pid)")
- [x] [checks] The yardstick before the work: write `checks/M1.sh` … `checks/M8.sh`, one small
  script per ACCEPTANCE.md milestone, each encoding that milestone's acceptance check headlessly
  (headless proxies for page behaviour, fake HTTP servers for the model — never a real model, no
  human action, artifacts under /tmp/opencode, each script's text report to
  `$(git rev-parse --git-dir)/openloop-evidence/M<m>.txt`, nothing testing PLAN.md or loop files);
  they stay red until their milestone closes and then gate it. M1 is already green, so M1.sh must
  pass against the current build now — the yardstick is proven by the known-good milestone, not
  just by existing
  (check: for m in 1 2 3 4 5 6 7 8; do test -f checks/M$m.sh && sh -n checks/M$m.sh || exit 1; done && sh checks/M1.sh)
- [x] [code] Wire the version manifest before the delivery plumbing needs it (attempt 1 on the item
  below was rejected because DevOps may not change sources, and `--version` was not wired up):
  create the root `VERSION` file containing `0.1.0` and add `--version` handling to `main()` in
  `cmd/openemergence/main.go` so the binary prints the VERSION file's content alone (the manifest of
  record per the ruling above), covered by a new `cmd/openemergence/version_test.go` asserting the
  flag's output equals the file content exactly; commit it so a fresh clone carries it
  (check: go build -o /tmp/opencode/oe-ver ./cmd/openemergence && /tmp/opencode/oe-ver --version | grep -qxF "$(cat VERSION)" && go test ./... -count=1 && ./verify.sh)
- [x] [devops] Delivery plumbing near the start: `VERSION` file (0.1.0) as the manifest of record,
  `openemergence --version` prints it, `.github/workflows/ci.yml` (push + pull_request: gofmt, go
  vet, go build, go test), `.github/workflows/release.yml` (v* tag: builds the linux x86_64 binary
  and publishes a GitHub Release with the CHANGELOG section as notes — a person pushes the tag, so
  this is proven locally only), Go entries in `.gitignore`; commit, then prove the build from a
  fresh clone
  (check: test -f .github/workflows/ci.yml && test -f .github/workflows/release.yml && test -f VERSION && python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml && go build -o /tmp/opencode/oe-dev ./cmd/openemergence && /tmp/opencode/oe-dev --version | grep -qxF "$(cat VERSION)" && rm -rf /tmp/opencode/fresh-oe && git clone -q . /tmp/opencode/fresh-oe && go build -C /tmp/opencode/fresh-oe ./...)

## The ladder

- [x] M2a Headless `run` steps the world: `run --seed/--ticks` drives the stub brain at event ticks
  only, villagers move along paths avoiding water and trees, feed lines carry short reasons; the
  run ends with `survivors: 10` and `state: <hex>`
  (check: go build -o /tmp/opencode/oe-m2a ./cmd/openemergence && /tmp/opencode/oe-m2a run --seed 1 --ticks 600 | grep -q "^survivors: 10$")
- [x] tool: `tools/oe-probe` — the serve-probe job sessions keep doing by hand (start serve, fixed
  `sleep 2`, curl endpoints, python-parse the JSON, kill the pid; loop-counted: curl 11 calls/3
  sessions, sleep 8/5, python3 import 10/4): a small script `tools/oe-probe BIN [args...] --
  ASSERTIONS.sh` that starts BIN, polls the port until it accepts connections (no guessed sleeps),
  exports `OE_PROBE_URL`/`OE_PROBE_LOG`/`OE_PROBE_PID`, runs ASSERTIONS.sh with sh, kills BIN
  (SIGTERM, the Ctrl+C proxy) and exits 0 only when the assertions exit 0; usage recorded in
  TOOLS.md. M3a/M3b/M4a/M5a/M5b and the `[ux]` plays then use it instead of hand-rolled
  serve+sleep+curl. `openloop play` drives terminal UIs only, so it does not do this job.
  (check: printf 'head -1 "$OE_PROBE_LOG" | grep -q "^seed 1$"\ncurl -sf "$OE_PROBE_URL/api/state" | grep -q villagers\n' >/tmp/opencode/oe-probe-ok.sh && printf 'head -1 "$OE_PROBE_LOG" | grep -q "^seed 999$"\n' >/tmp/opencode/oe-probe-bad.sh && go build -o /tmp/opencode/oe-probe-bin ./cmd/openemergence && tools/oe-probe /tmp/opencode/oe-probe-bin serve --seed 1 --port 8940 -- /tmp/opencode/oe-probe-ok.sh && ! tools/oe-probe /tmp/opencode/oe-probe-bin serve --seed 1 --port 8941 -- /tmp/opencode/oe-probe-bad.sh)

## The ladder

- [x] M2b Needs and survival (GOAL.md L24 as `Needs*` unit tests): hunger +1/tick, energy −1 awake /
  +3 asleep, health −1 above hunger 90 or below energy 10 else +1 to 100, death at 0 leaves a
  grave; start 20/80/100; `run --seed 1 --ticks 3000` keeps all 10 alive
  (check: go test ./internal/sim -run Needs -count=1 && go build -o /tmp/opencode/oe-m2b ./cmd/openemergence && /tmp/opencode/oe-m2b run --seed 1 --ticks 3000 | grep -q "^survivors: 10$")

## The ladder

- [x] M2c Food and the land (GOAL.md L25–26 as `Food*` unit tests): 20 bushes holding 5 berries
  regrowing 1/36 ticks, 16-tile field ripening 288 ticks → 2 food, eating −30 hunger, carry cap 10,
  the eight actions, the engine refuses impossible ones, 10 seeded names + personalities;
  `run --seed 1 --ticks 10000` keeps all 10 alive
  (check: go test ./internal/sim -run Food -count=1 && go build -o /tmp/opencode/oe-m2c ./cmd/openemergence && /tmp/opencode/oe-m2c run --seed 1 --ticks 10000 | grep -q "^survivors: 10$")
