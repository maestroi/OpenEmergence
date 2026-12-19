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
