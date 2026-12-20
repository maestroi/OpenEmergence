# Plan archive (finished increments moved out of PLAN.md)

## The ladder

- [x] [devops] Delivery plumbing for goal 3 — CI on push + pull_request keeps running `./verify.sh`
  (gofmt/vet/build/test) plus goal 2's terrain and slow-model steps and will carry M8's outcome
  gates; release.yml publishes the linux x86_64 binary on a `v*` tag matching `VERSION` with that
  version's CHANGELOG section as notes — proved locally, never by a tag push (Rulings): both
  workflows parse, a `GOOS=linux` build prints the manifest version, and a fresh clone builds and
  prints it; `VERSION` stays the manifest of record (0.2.0 until M8 bumps it to 0.3.0) (check:
  python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml && v=$(cat VERSION) && GOOS=linux GOARCH=amd64 go build -trimpath -o /tmp/opencode/oe-g3-rel ./cmd/openemergence && /tmp/opencode/oe-g3-rel --version | grep -qxF "$v" && rm -f /tmp/opencode/oe-g3-rel && rm -rf /tmp/opencode/oe-g3-clone && git clone -q . /tmp/opencode/oe-g3-clone && go build -C /tmp/opencode/oe-g3-clone -o oe ./cmd/openemergence && /tmp/opencode/oe-g3-clone/oe --version | grep -qxF "$v" && grep -q pull_request .github/workflows/ci.yml && grep -q verify.sh .github/workflows/ci.yml && grep -q "tags:" .github/workflows/release.yml && grep -q action-gh-release .github/workflows/release.yml)

## The ladder

- [x] [checks] The yardstick before the work: write `checks/G3M1.sh`…`checks/G3M8.sh`, one small
  script per goal-3 ACCEPTANCE milestone, each encoding that milestone's acceptance headlessly
  (fake OpenAI-compatible servers — never a real model; `tools/oe-probe` for serve jobs; playwright
  for page geometry; no human action; artifacts under `/tmp/opencode`; reports to
  `$(git rev-parse --git-dir)/openloop-evidence/G3M<m>.txt`); all 8 are red on the current tree
  (goal 3's features do not exist yet) — record the seen failures in NOTES.md; document them in
  CHECKS.md beside goal 2's yardsticks, which stay green (ACCEPTANCE: "goal 3 must keep passing
  them"); nothing tests PLAN.md or the loop's own files (check: for i in 1 2 3 4 5 6 7 8; do test -f checks/G3M$i.sh && sh -n checks/G3M$i.sh || exit 1; done)
- [x] M1a Walking skeleton — stub day plans and the engine's plan loop (thinnest path through every
  ARCHITECTURE.md module from input to what the user sees): the stub makes day plans from the rules
  it already follows (gather when food is low, farm when the field is ready, visit a friend); the
  engine holds each villager's plan (goal + 3–6 steps), runs its steps in order, skips a refused
  step and notes it in the feed, and asks again when a step fails or the plan is done; metrics gain
  `classes` and `asks` (Contract); `run --seed 1 --ticks 1440 --metrics m.json` exits 0 with
  plan-step actions counted (check: go build -o /tmp/opencode/oe-g3 ./cmd/openemergence && /tmp/opencode/oe-g3 run --seed 1 --ticks 1440 --metrics /tmp/opencode/g3-m1a.json | grep -q "^survivors:" && jq -e '.classes.plan_step > 0 and .asks.total > 0' /tmp/opencode/g3-m1a.json >/dev/null && go test ./internal/sim -run TestPlanSteps -count=1 -v | grep -q '^--- PASS')
- [x] regression [ci]: GitHub CI fails on the pushed branch: workflow "CI" failure (https://github.com/maestroi/OpenEmergence/actions/runs/50550064785): failed job "verify" step "verify (gofmt, go vet, go build, go test)". The failed steps' log is in .git/openloop-ci-failed.log (if present): read it first. Read the workflow file, then reproduce the failing step locally the way the runner runs it (a fresh clone in a temp dir, no terminal: stdin from /dev/null, `setsid`, no TERM; only the tools the workflow installs) and fix the cause in the code or tests; never weaken or skip the check in the workflow. (check: `/home/openloop/.local/bin/openloop ci`)
- [x] M1b-1 Walking skeleton, rung 2a — routine actions without the model: rebuild the engine
  pieces the dropped attempt-1 handoff proved (spawn-event tick-1 restore, askMany/planPending,
  stranded-villager loop; redo from the last green commit, no zz_probe files left behind) and add
  the routine rules: eat when hunger > 70 and food is carried; sleep 22:00–06:00 or energy < 15;
  then back to the current plan step — each marked `(routine)` in the feed and counted as `routine`
  in metrics, so a stub run shows routine actions with no model anywhere — scope guard: the
  handoff's gather-failure/survival fix (carry stays 0, 7/10 at 1440) is M1's rung (its check is
  `sh checks/G3M1.sh`), not this one — the single M1b item died on 3 context compactions doing
  engine+routine+ask+gather at once; stop at the routine rules (check: go build -o
  /tmp/opencode/oe-g3 ./cmd/openemergence && /tmp/opencode/oe-g3 run --seed 1 --ticks 1440
  --metrics /tmp/opencode/g3-m1b1.json | grep -q "^survivors:" && jq -e '.classes.routine > 0'
  /tmp/opencode/g3-m1b1.json >/dev/null && go test ./internal/sim -run TestRoutineRules -count=1
  -v | grep -q '^--- PASS')
- [x] M1 Headless stub planning — completes M1: `run --seed 1 --ticks 10000` ends with all 10 alive,
  most daytime actions are plan steps or routines, the ask rules and routine rules are pinned by sim
  unit tests that pass with no model anywhere (check: sh checks/G3M1.sh)
- [x] M2a MVP, rung 1 — plans reach the page: `/api/state` carries each villager's plan
  (`goal`/`steps`/`current`), the feed shows `Mira plans: stock up berries for Ana (model)` each
  morning and marks routine actions `(routine)`, the selected villager's panel shows today's plan
  with the current step marked, and with no model the model panel says `stub` (check: go build -o /tmp/opencode/oe-g3 ./cmd/openemergence && go test ./cmd/openemergence -run TestPlanSurface -count=1 -v | grep -q '^--- PASS')
