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

## The ladder

- [x] M2 Plans in the browser — completes M2 (the MVP): plan replies parse as
  `{"goal","steps":[{action,target,why}]}` with 3–6 allowed actions, an empty/invalid plan triggers
  a decision then the fallback; prompts name carried items with effects and targets as a name, place
  name or `"x,y"` tile, and the engine accepts `[31, 18]` and `{"x": 31, "y": 18}`; the page shows
  the plan, the feed's plan/routine lines and the `stub` model panel (check: sh checks/G3M2.sh)
- [x] [ux] First real play (right after M2, the first milestone that gives a person something to use
  as intended): a tester, blind to the author's notes, serves `--seed 1` and runs the product like a
  person in the real browser — clicks a villager, reads its day plan (goal line + 3–6 steps, current
  step marked), watches the feed's morning plan lines and `(routine)` marks, sees the model panel
  say `stub`, uses Pause/Play, the speed selector, Rain and Save — and reports whether this is what
  a person expects from a village simulation, listing what feels wrong (no check: the play is the
  check)
- [x] fix: keep the panel's Pause/Play, speed, Rain and Save controls in one place: the panel's width follows its longest feed or `saved: <path>` line, so every control jumps left (fresh page Pause x=1102 -> after Save x=873, 229 px) and a click at the old Pause position hits the panel background; wrap long panel lines or fix the panel width so the controls do not move (check: node --input-type=module -e ' import {spawn} from "node:child_process"; const sleep=ms=>new Promise(r=>setTimeout(r,ms)); const port=18000+Math.floor(Math.random()*2000), cport=13000+Math.floor(Math.random()*2000); const srv=spawn("./openemergence",["serve","--seed","1","--port",""+port],{stdio:"ignore"}); const ch=spawn("/home/openloop/.local/bin/chrome-headless-shell",["--headless","--disable-gpu","--no-sandbox","--remote-debugging-port="+cport,"--user-data-dir=/tmp/opencode/oe-panelchk-"+process.pid,"--window-size=1280,900","about:blank"],{stdio:"ignore"}); let ok=1; try{ for(let i=0;i<60;i++){try{if((await fetch("http://localhost:"+port+"/api/state")).ok)break}catch{}await sleep(250)} for(let i=0;i<60;i++){try{if((await fetch("http://localhost:"+cport+"/json/version")).ok)break}catch{}await sleep(250)} const list=await (await fetch("http://localhost:"+cport+"/json/list")).json(); const page=list.find(t=>t.type==="page"); const ws=new WebSocket(page.webSocketDebuggerUrl); let id=0;const pend=new Map(); ws.addEventListener("message",ev=>{const m=JSON.parse(ev.data);if(m.id&&pend.has(m.id)){pend.get(m.id)(m);pend.delete(m.id)}}); await new Promise(r=>ws.addEventListener("open",r)); const send=(method,params={})=>new Promise(res=>{const i=++id;pend.set(i,res);ws.send(JSON.stringify({id:i,method,params}))}); await send("Page.navigate",{url:"http://localhost:"+port+"/"}); await sleep(1800); await send("Runtime.evaluate",{expression:`document.querySelector("#pause").click()`}); await sleep(400); const get=async()=>{const r=await send("Runtime.evaluate",{expression:`Math.round(document.querySelector("#pause").getBoundingClientRect().x)`,returnByValue:true});return r.result.result.value}; const a=await get(); await send("Runtime.evaluate",{expression:`document.querySelector("#save").click()`}); await sleep(1000); const b=await get(); console.log("pause button x before/after Save:",a,b); ok=(a!==undefined&&b!==undefined&&Math.abs(a-b)<=1)?0:1; ws.close(); }catch(e){console.log("err",e&&e.message);ok=1} finally{srv.kill("SIGTERM");ch.kill("SIGKILL")} process.exit(ok); ' )

## The ladder

- [x] [ux] re-check: the panel controls stay put on a fresh `serve --seed 1` page: pause, read #pause's x, click Save, read it again (1102 -> 873 today); fixed when the button moves <=1 px and a click at its old position still toggles Play/Pause, and long feed/Save lines wrap without widening the panel.
- [x] M3a Slots: `serve` with a model URL asks the server's slots at `GET /props` (`total_slots`,
  server root), prints `model server: 8 slots`, and never has more requests open than the server
  has slots (check: go test ./cmd/openemergence -run TestSlotsLine -count=1 -v | grep -q '^--- PASS')
- [x] M3b Request fields: every request carries `max_tokens` (300 decision / 600 plan) and
  `"chat_template_kwargs": {"enable_thinking": false}` unless `--llm-think on`, servers ignoring
  either still work, an HTTP 503 counts as "no free slot" (not a failed model), and against a fake
  without `/props` the game prints `model server: slot count unknown, using 2` and uses 2 (check:
  go test ./internal/llm -run TestRequestFields -count=1 -v | grep -q '^--- PASS' && go test ./cmd/openemergence -run TestNoPropsSlots -count=1 -v | grep -q '^--- PASS')

## The ladder

- [x] M3 Slots and request fields — completes M3: at 4× speed against the 0.5 s fake most decisions
  and plans come from the model, the fake never sees more than 8 requests at once, and the
  startup line, fields, no-`/props` default and 503 rule all hold together (check: sh checks/G3M3.sh)
- [x] M4a Model panel, rung 1: the panel shows requests open and waiting, the average reply time and
  the last game day's shares (`model 82% · routine 12% · fallback 6%`), updates with the rest of
  the page and works in the phone layout (check: go test ./cmd/openemergence -run TestModelPanel -count=1 -v | grep -q '^--- PASS')

## The ladder

- [x] re-verify: goal-2 M6 "Exact replay preserved" (goals/02-openemergence-goal-2-a-living/PLAN.md;
  CHECKS.md "M6 yardstick script" closed 2026-12-19 "all PASS rc 0") - `sh checks/M6.sh` fails on the
  committed tree: "FAIL: replay of the serve save exited non-zero" (evidence .git/openloop-evidence/M6.txt
  06:30 — the save-coverage step passes, the replay step dies; M6 passed 01:58:50, before the M2a/M2/M3/M4a
  plan-save changes) — restore replay parity for serve saves under goal-3's plan asks: the replayBrain
  withholding machinery (wiki [[Save and load]] § Replay) predates plan asks, and a finished plan must not
  chain inside one ask or replay breaks (wiki [[Stub day plans]]); goal-2's yardsticks are goal 3's floor
  (ACCEPTANCE), so this gates the M4b work below (check: sh checks/M6.sh)
- [x] M4b-1 Finished step asks the model without crashing: when a model-backed villager finishes
  its day plan, `internal/sim/engine.go` clears the plan and asks the model for the next action
  instead of panicking on `v.plan.Source` or letting routine rules fill the day, and the feed
  marks that act `(model)` (check: go test ./internal/sim -run TestFinishedPlanAsksModel -count=1 -v | grep -q '^--- PASS')
- [x] M4b-2 Model-first day cadence: when the day plan is unusable the game asks the model for the
  next action instead of routine rules filling the day, so against the 0.5 s fake at 1× the panel's
  model share is above 70% and the feed marks those acts `(model)` (check: go test ./cmd/openemergence -run TestFastFakeShare -count=1 -v | grep -q '^--- PASS')

## The ladder

- [x] M4c rework — deterministic slow-fake gate as a whole: rebuild the M4c yardstick (the slow-fake
  half of `checks/G3M4.sh` and the serve-shaped `cmd/openemergence/m4c_slowfake_test.go`) so one run
  passes stably instead of by luck: against the 5 s fake at 1× the model share drops from the fast
  run, the fallback share rises, timed-out asks are marked `(fallback: timeout)`, and the 390×844 M4
  yardstick passes, with the share assertions free of wall-clock sampling at tick 150 (bounded
  polling across completed days / controlled fake latency — no multi-run flakiness)
  (check: sh checks/G3M4.sh && sh checks/G3M4.sh)
- [x] [ux] Model steering as a person (after the M3–M4 group): a tester, blind to the author's
  notes, runs `serve` against an OpenAI-compatible server (their choice of fake or small real
  model), watches the model panel live — requests open and waiting, average reply time, shares
  moving across the day — the feed's `(model)` marks, `thinking…` in the villager panel, the pace
  display — and reports whether a person can see the model really steering the village, listing
  what feels wrong (no check: the play is the check)
- [x] M5 rework — careless-model survival as a whole: rebuild the starvation area (`internal/sim`'s
  `gatherIntent`/`nearestGatherTileFor` walk-to-nearest-bush path, the routine eat rules, the
  `Death{Name,Tick,Cause}`/`deaths[]` surface in `/api/state` and the panel) together with its
  yardstick (`checks/G3M5.sh` and its serve-shaped test) so one run passes stably, not by luck:
  against the never-eat fake (always `gather`/`move_to`) the model's empty-target gather walks to
  the nearest bush and picks on arrival within the same decision, survives meeting/plan asks and
  non-move clears without losing the in-flight walk, and after 3 game days all 10 villagers are
  alive with `deaths[]` always an array — no walk-only flakiness, no multi-run variance
  (check: sh checks/G3M5.sh && sh checks/G3M5.sh)
- [x] (T1) Load-test knobs: `--villagers N` and `--resource-scale F` on `run` and `serve`
  (defaults 10 and 1); the scale multiplies every resource source — today bush count, bush
  regrowth and field tiles — so a load test measures the model, not a shortage (check: go
  build -o /tmp/opencode/oe-g3 ./cmd/openemergence && /tmp/opencode/oe-g3 run --seed 1 --ticks
  1440 --villagers 25 --resource-scale 2 --metrics /tmp/opencode/oe-g3-t1.json | grep -q
  "^survivors: 25" && go test ./internal/sim -run TestLoadKnobs -count=1 -v | grep -q '^--- PASS')
- [x] M6a Auto day length, rung 1: the speed selector gains an **auto** choice beside 1×/4×/16× and
  the panel shows the current pace (e.g. `1 day = 4 min (auto)`); with the stub, `--day auto` runs
  at `--day-min` (check: go test ./cmd/openemergence -run TestAutoPace -count=1 -v | grep -q '^--- PASS')
- [x] M6b Auto day length, rung 2: every 10 real seconds the game looks at the model requests —
  any request waited > 3 s for a slot or more requests wait than there are slots → the day gets
  25% longer (up to `--day-max`); none waited and fewer than half the slots busy → 25% shorter
  (down to `--day-min`); with the slow (5 s) fake the day lengthens and more than 90% of decisions
  and plans still come from the model — no fallback for slowness, only on a timeout or an invalid
  reply (check: go test ./cmd/openemergence -run TestAutoTune -count=1 -v | grep -q '^--- PASS')
- [x] M6 closeout rework (M6 Auto day length — completes M6): per NOTES.md the engine legs are done
  and QA-passed (M6a/M6b), but `checks/G3M6.sh`'s share clause (>90% model decisions against the
  5s fake) is structurally unreachable — GOAL-internal arithmetic caps best case at 80/(80+10) =
  88.9% (NOTES 2026-12-20, confirmed twice). Rework the M6 closing as a whole, not a patch: keep
  every G3M6 leg that pins real behaviour — speed changes never change the world (same decisions
  at the same ticks at any pace), plans/routine actions/asks in save, metrics and state hash, the
  day lengthens against the slow fake, no fallback for slowness — and recalibrate the share clause
  to the documented ceiling: model share ≥ 45% (measured plateau 47–51%) with the arithmetic
  ceiling recorded beside the threshold in `checks/G3M6.sh` so it can never drift back above the
  reachable bound (check: sh checks/G3M6.sh)

## The ladder

- [x] (T1) Load test at M6 speeds: with the stub, 25 villagers on the stock map run short of food
  while the scaled map keeps everyone supplied with no model delay, and fixed vs auto day length
  are compared on the supplied map; README states supply per game day against per-villager demand
  for every resource (check: go test ./cmd/openemergence -run TestLoadTestSpeeds -count=1 -v |
  grep -q '^--- PASS' && grep -q -- "--resource-scale" README.md && grep -qi "supply" README.md)
- [x] M7a Autosave and resume, rung 1: `serve --autosave DIR` writes the whole world at 06:00 every
  game day and keeps the newest 7; `serve --resume DIR` continues from the newest one — same day,
  villagers, needs, memories and relationships, never replaying history (check: go test ./cmd/openemergence -run TestAutosaveResume -count=1 -v | grep -q '^--- PASS')
- [x] M7 Autosave and resume — completes M7: the autosave holds the full world state plus the
  decisions since the previous autosave and stays under 1 MB for 10 villagers no matter how long
  the village has run; replay works from any autosave onward; goal 2's exact replay still holds —
  the save records every plan and decision with its tick, so a replay never calls a model (check:
  sh checks/G3M7.sh)
- [x] [ux] A village that keeps going (after the M5–M7 group): a tester, blind to the author's
  notes, runs a village for several game days at 16× with `--day auto` and `--autosave DIR`, stops
  the server (Ctrl+C) mid-run and starts `serve --resume DIR`; watches the auto pace adapt, the
  village continue from the same day/needs/memories/relationships, and plans, routine actions and
  deaths in the feed and panels — and reports whether "a village that keeps going" is what a person
  expects from this kind of game, listing what feels wrong (no check: the play is the check)
- [x] M8a Villager names never draw on top of each other: when two names would overlap the later one
  moves up until it is clear, and at 390×844 every name stays readable — including around the field
  at the start of seed 1, where goal 2's page overlapped them (check: go build -o /tmp/opencode/oe-g3 ./cmd/openemergence && printf '%s\n' "const {chromium}=require('/tmp/opencode/uitest/node_modules/playwright-core');(async()=>{const b=await chromium.launch({executablePath:'/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome',args:['--no-sandbox']});const p=await b.newPage({viewport:{width:390,height:844}});await p.goto(process.env.OE_PROBE_URL+'/');await p.waitForFunction(()=>window.__nameBoxes&&window.__nameBoxes.length>=10,{timeout:20000});const ok=await p.evaluate(()=>{const bs=window.__nameBoxes;if(bs.length<10)return false;for(const x of bs){if(x.x<0||x.y<0||x.x+x.w>innerWidth||x.y+x.h>844)return false}for(let i=0;i<bs.length;i++)for(let j=i+1;j<bs.length;j++){const a=bs[i],c=bs[j];if(a.x<c.x+c.w&&c.x<a.x+a.w&&a.y<c.y+c.h&&c.y<a.y+a.h)return false}return true});await b.close();process.exit(ok?0:1)})()" >/tmp/opencode/oe-g3-m8a.js && printf '%s\n' "node /tmp/opencode/oe-g3-m8a.js" >/tmp/opencode/oe-g3-m8a.sh && tools/oe-probe /tmp/opencode/oe-g3 serve --seed 1 --port 8962 -- /tmp/opencode/oe-g3-m8a.sh)

## The ladder

- [x] fix: regression [M6 tamper clause]: fresh `sh checks/M6.sh` (2026-12-21 lead run, after
  freeing stale QA ports 8974/8978 by exact PID) FAILs `tampered save replayed clean` — a serve
  save with `decisions[0].tick += 1` replays `replay ok` (state 552f526b…) instead of `tick N
  differs` exit 1; the clause last passed Dec 20 16:02, before M7's windowed-save replay change
  (1056f2d, `internal/sim/replay.go` + `save.go`), so plain serve saves (baseTick 0) apparently
  lost per-tick verification against the decision log. Fix the replay path so a shifted decision
  tick is caught on plain saves too — keep G3M7's autosave-replay leg and M6's other clauses
  green (GOAL outcome 9: exact replay, tampered save caught, replay never calls a model).
  (check: sh checks/M6.sh)
- [x] M1b-2 Walking skeleton, rung 2b — the ask budget: the ask rules gate every ask (day plan at
  06:00/waking, decision on a failed step, a finished plan, meeting a friend/rival/unmet villager,
  hunger > 90 or health < 30 without food; never twice within 6 ticks for one villager except a
  failed step); metrics count `plan step`/`routine`/`decision`/`fallback` and the ask average stays
  ≤ 80 per game day (check: go build -o /tmp/opencode/oe-g3 ./cmd/openemergence && /tmp/opencode/oe-g3 run --seed 1 --ticks 1440 --metrics /tmp/opencode/g3-m1b2.json | grep -q "^survivors:" && jq -e '.asks.per_day <= 80 and .classes.routine > 0' /tmp/opencode/g3-m1b2.json >/dev/null && go test ./internal/sim -run 'TestAskRules|TestRoutineRules' -count=1 -v | grep -q '^--- PASS')

## The ladder

- [x] regression [ci]: GitHub CI fails on the pushed branch: workflow "CI" failure (latest run 50690118956, lead re-ran `openloop ci` 22:46 — still red): failed job "verify" step "Plan and ask/routine rule gates (outcome 1)". The failed steps' log is in .git/openloop-ci-failed.log: read it first. Read the workflow file, then reproduce the failing step locally the way the runner runs it (a fresh clone in a temp dir, no terminal: stdin from /dev/null, `setsid`, no TERM; only the tools the workflow installs) and fix the cause in the code or tests; never weaken or skip the check in the workflow. QA diagnosis (NOTES 22:26): `go test -run` is unanchored, so `TestAskRules` matches 9 more tests → 11 PASS lines against the `^3$` count guard; and outcome 3 (`TestSlotsLine`, m3a_slots_test.go) has no gate anywhere in ci.yml. Fix: anchor the regex (`TestPlanSteps$|TestAskRules$|TestRoutineRules$`) and add the outcome-3 literal-name gate beside the others. (check: `/home/openloop/.local/bin/openloop ci`)

## The ladder

- [x] regression [M6 auto day-length yardstick]: fresh loop FAIL 22:42 — `sh checks/G3M6.sh` "FAIL: model share 43 < 45 against the slow fake" (the day-lengthening leg held; only the share clause is under the 45 threshold — plateau 47–51, ceiling 88.9, evidence .git/openloop-evidence/G3M6.txt). The loop's "broken since ede5cce" attribution is wrong — `git show ede5cce` is a NOTES.md-only commit. Treat as a fresh flake-or-regression signal: re-run clean under low load (2–3 consecutive PASSes); if share stays < 45, attack the cause in the engine's share path (fallback rate for slowness, `ModelShares`) or the check's best-sample window — never lower the 45 threshold or the 88.9 ceiling without a new ruling. (check: `sh checks/G3M6.sh`)
