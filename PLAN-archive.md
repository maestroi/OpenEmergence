# Plan archive (finished increments moved out of PLAN.md)

## The ladder

- [x] [devops] Delivery plumbing for goal 4 — CI on push + pull_request keeps running `./verify.sh`
  (gofmt/vet/build/test) plus goal 3's yardsticks and will carry goal 4's outcome gates in M8;
  release.yml publishes the linux x86_64 binary on a `v*` tag matching `VERSION` with that version's
  CHANGELOG section as notes — proved locally, never by a tag push (Rulings): both workflows parse,
  a `GOOS=linux` build prints the manifest version, and a fresh clone builds and prints it;
  `VERSION` stays the manifest of record (0.3.0 until M8 bumps it to 0.4.0) (check: python3 -c
  "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml
  .github/workflows/release.yml && v=$(cat VERSION) && GOOS=linux GOARCH=amd64 go build -trimpath
  -o /tmp/opencode/oe-g4-rel ./cmd/openemergence && /tmp/opencode/oe-g4-rel --version | grep -qxF
  "$v" && rm -f /tmp/opencode/oe-g4-rel && rm -rf /tmp/opencode/oe-g4-clone && git clone -q .
  /tmp/opencode/oe-g4-clone && go build -C /tmp/opencode/oe-g4-clone -o oe
  ./cmd/openemergence && /tmp/opencode/oe-g4-clone/oe --version | grep -qxF "$v" && grep -q tags:
  .github/workflows/release.yml && grep -q action-gh-release
  .github/workflows/release.yml && grep -q pull_request .github/workflows/ci.yml && grep -q
  verify.sh .github/workflows/ci.yml)
- [x] [fix] Rework the page-assertion surface against the merged atlas palette as one whole: the
  committed-file gate in `checks/M7.sh` (the `\.png$` scan over `git ls-files`, line 55) now
  contradicts the GOAL-mandated atlas `web/art/*.png` + `web/art/atlas.json` that PR #5 merged and
  `web/app.js` loads at runtime, so the gate is aligned with the product — the atlas stays tracked
  source art while stray binaries, saves and metrics files stay forbidden — with that ruling
  recorded in the Rulings above, and the census/page asserts re-recorded against the merged palette
  in the same increment: the python census blocks of `checks/M1.sh` and `checks/M3.sh`, the color
  asserts of `checks/M2.sh`, `checks/G3M4.sh`, `checks/G3M6.sh`, `checks/G3M8.sh` where they
  shifted, and the page tests `TestM3PanelHeadless` (`cmd/openemergence/m3_test.go`) and
  `cmd/openemergence/m3b_map_test.go` against `web/app.js`; gate change, census re-record and test
  updates land together so the whole yardstick surface is green at HEAD with the atlas committed
  (check: ./verify.sh && for c in M1 M2 M3 M4 M5 M6 M7 M8 G3M1 G3M2 G3M3 G3M4 G3M5 G3M6 G3M7
  G3M8; do sh checks/$c.sh || exit 1; done)

## The ladder

- [x] [checks] The yardstick before the work: write `checks/G4M1.sh`…`checks/G4M8.sh`, one small
  script per goal-4 ACCEPTANCE milestone, each encoding that milestone's acceptance headlessly
  (fake OpenAI-compatible servers — never a real model; `tools/oe-probe` and `tools/oe-mapshot` for
  page jobs; no human action; artifacts under `/tmp/opencode`; reports to
  `$(git rev-parse --git-dir)/openloop-evidence/G4M<m>.txt`); all 8 are red on the current tree
  (goal 4's features do not exist yet) — record the seen failures in NOTES.md; document them in
  CHECKS.md beside goal 3's yardsticks, which stay green (GOAL outcome 6); goal 3's checks and
  ci.yml's gates are untouched; nothing tests PLAN.md or the loop's own files (check: for i in 1 2
  3 4 5 6 7 8; do test -f checks/G4M$i.sh && sh -n checks/G4M$i.sh || exit 1; done)

## The ladder

- [x] M1a-i Walking skeleton, sim leg — the stock world starts with 20 villagers and one
  storehouse beside the field holding 20 food + 10 wood, no houses (`NewWorld` setup via
  `placeStorehouse` in `internal/sim/village.go`), pinned by `TestVillageWorld` in
  `internal/sim/village_test.go` (check: go test ./internal/sim -run TestVillageWorld -count=1)

## The ladder

- [x] M1a-ii Walking skeleton, headless-run leg — `run --seed 1 --ticks 144 --metrics` exits 0
  with a `survivors:` line and a day-0 row of population 20, so a user can see the village world
  run end to end (check: go build -o /tmp/opencode/oe-g4 ./cmd/openemergence &&
  /tmp/opencode/oe-g4 run --seed 1 --ticks 144 --metrics /tmp/opencode/g4-m1a.json | grep -q
  "^survivors:" && jq -e '.days[0].population == 20' /tmp/opencode/g4-m1a.json >/dev/null)
- [x] M1a-iii Walking skeleton, served leg — `serve --seed 1` serves the page whose `/api/state`
  carries the `village` block (food 20 / wood 10) and 20 villagers, so the village panel (M3) has
  its data; the jq filter is the parenthesised assertion CHECKS.md records as intended (the old
  unparenthesised one errors on any product) (check: go build -o /tmp/opencode/oe-g4
  ./cmd/openemergence && printf '%s\n' 'curl -s -X POST "$OE_PROBE_URL/api/pause" >/dev/null;
  curl -s "$OE_PROBE_URL/api/state" | jq -e "(.villagers | length == 20) and (.village.food == 20
  and .village.wood == 10)"' > /tmp/opencode/g4-m1a-assert.sh && tools/oe-probe /tmp/opencode/oe-g4
  serve --seed 1 --port 8961 -- /tmp/opencode/g4-m1a-assert.sh)
- [x] M1b Resources and the storehouse: `chop` (4 ticks → 2 wood, tree → stump regrowing after 2
  game days), `quarry` (6 ticks → 1 stone, rock tile 10 stone → grass), `fish` (6 ticks → 1 fish;
  4 within 5 tiles of a fishing hut), `deposit`/`take` with the 100-per-storehouse village capacity
  and a refused over-full deposit, carry cap 10, routine eating taking food from a storehouse when
  next to it and carrying none — every number pinned by `TestVillageResources`, and a stub run's
  feed and day rows show the new actions and the stock moving (check: go build -o
  /tmp/opencode/oe-g4 ./cmd/openemergence && /tmp/opencode/oe-g4 run --seed 1 --ticks 1440
  --metrics /tmp/opencode/g4-m1b.json > /tmp/opencode/g4-m1b.log 2>&1 && grep -qE ":
  (chop|quarry|fish|deposit)" /tmp/opencode/g4-m1b.log && jq -e '[.days[].actions] | (map(.fish//0)
  | add) > 0 and (map(.deposit//0) | add) > 0' /tmp/opencode/g4-m1b.json >/dev/null && go test
  ./internal/sim -run TestVillageResources -count=1 -v | grep -q '^--- PASS')

## The ladder

- [x] M1c Buildings: `propose` opens a site under the placement rules (grass, not touching
  water/trees/rock/buildings, ≤12 tiles from a storehouse, ≤2 open sites) or is refused with a
  reason; builders `deliver` materials and `build` 1 work/tick; the four buildings with GOAL's
  costs and effects (beds to sleep-outside villagers, families first; storehouse +100; hut fishing
  radius; farm plot 8 more field tiles) — costs, rules and the site cap pinned by `TestBuildings`;
  a stub run proposes, completes a house and prints `house finished` in the feed (check: go build -o
  /tmp/opencode/oe-g4 ./cmd/openemergence && /tmp/opencode/oe-g4 run --seed 1 --ticks 2880
  --metrics /tmp/opencode/g4-m1c.json > /tmp/opencode/g4-m1c.log 2>&1 && grep -q "finished"
  /tmp/opencode/g4-m1c.log && jq -e '[.days[].buildings.house] | max >= 1'
  /tmp/opencode/g4-m1c.json >/dev/null && go test ./internal/sim -run TestBuildings -count=1 -v |
  grep -q '^--- PASS')

## The ladder

- [x] M1 economy rework — the village economy as one whole system (the M1d-pre rung is dropped and
  M1d Births merged into it — see §Rulings). The economy area has already taken several measured
  fix items (NOTES 2026-12-21: M1d-pre ×3, M1 ×3, the ledger+coordination rework, two reworks of
  this item), so it is reworked as a whole, not split: `internal/sim`'s ledger + build chain and
  `internal/llm`'s stub coordination become one economy — one food ledger every surface reads
  (storehouse Food+Fish in routine eating and the birth gate, committed 5bea1f8; the day rows
  carry it), job errands that bank surplus inside GOAL's ask budget and pinned constants (fisher
  banks a 2-fish hold at the storehouse and walks to the shore, farmer harvest-banks via the
  field→storehouse walk, need bands weigh food+fish, six-step valid errands), and the
  house-completion chain the ledger rework regressed repaired (wood/stone hauls complete so a site
  opens and a house finishes — the stale [x] M1c surface is re-verified in the same run). The bar:
  the seed-1 4320-tick stub run never falls below the 16-survivor goal-3 parity, finishes ≥1
  house, and the sim/llm suites stay green (the M4 10-villager all-survive world and the seed-1
  goldens ride verify.sh). GOAL outcome 1's three run thresholds are ruled arithmetically
  unreachable within the constants GOAL pins (§Rulings 2026-12-21); the 2026-12-21 rewrite that
  dropped them from `checks/G4M1.sh` is REJECTED as weakening (NOTES) — no yardstick, golden or
  ratchet is touched here; G4M1.sh stays red until the lead/judge rules it. Read wiki [[Village
  world]] §ruled-out first — the dead ends are the map, not a wall to re-chase. (check: go build
  -o /tmp/opencode/oe-g4 ./cmd/openemergence && /tmp/opencode/oe-g4 run --seed 1 --ticks 4320
  --metrics /tmp/opencode/g4-m1.json > /tmp/opencode/g4-m1.log 2>&1 && grep -qE "^survivors:
  (1[6-9]|[2-9][0-9])" /tmp/opencode/g4-m1.log && jq -e '[.days[].buildings.house] | max >= 1'
  /tmp/opencode/g4-m1.json >/dev/null && go test ./internal/sim ./internal/llm -count=1)
- [x] M2 Jobs shift with need: villagers name their job in the day plan (`woodcutter`, `quarrier`,
  `fisher`, `farmer`, `builder`, `hauler`, `none`), the model's user message carries the village
  state (stock, sites and their needs, population, sleeping-outside count, job counts), and the
  stub chooses by need — `TestJobsByNeed` pins the rule (green). Run-level substance, rewritten
  2026-12-21 (§Rulings — the >5 comparison class is structurally empty: cap 100 ⇒ food/pop ≤ 5.0
  at pop ≥ 20, so the old leg could never pass): in the seed-1 4320 run every job is held by
  someone on some day (the stub must name the material roles on real days, not behind the
  never-firing plentiful band — woodcutter fails today), fisher+farmer is the largest job group on
  the run's average day (outcome 2's need clause reduced to the all-scarce run, measured max
  food/pop 1.28), and a fake-model capture shows the village state in the user message.
  `checks/G4M2.sh` is rewritten in this increment to those legs (check: sh checks/G4M2.sh)

## The ladder

- [x] M3a Village panel and feed — the area as a whole: `web/app.js`'s `renderVillage(s)` (called from `poll`) keeps `#village-panel` reading the M1a `village` block — storehouse stock (`food 34 · wood 12 · stone 5 · fish 3`), population with births and deaths so far, and open sites with their progress — and the feed keeps the proposal/birth/death lines (`Mira proposes a house by the river — the Kiran family sleeps outside (model)`, `house finished`, `Ana and Oskar have a child: Lio`, `Tomas died: starved`); proved headlessly by running the real `web/app.js` against the fixed seed-1 state fixture `checks/fixtures/g4-m3a.json` (deliverable green since d355e33; the prior two failed attempts changed no code — NOTES records the loop's runs dying on this record's wrapped jq string literal, not on the product; the check below is the CHECKS.md bullet on one unwrapped line, verified passing rc 0 on this tree 2026-12-21) (check: node tools/oe-mapshot web/app.js checks/fixtures/g4-m3a.json | jq -e '(.texts["village-panel"] | test("food [0-9]+ · wood [0-9]+ · stone [0-9]+ · fish [0-9]+")) and (.texts["village-panel"] | test("(?i)births")) and (.texts["feed"] | test("proposes"))')
- [x] M3b Map: buildings, sites and speech — buildings draw with their atlas sprites
  (`house`, `storehouse`, `fishing_hut`, `farm_plot`) and their name, a construction site uses the
  matching `_site` sprite with a progress bar, children draw `child_*`, and a villager's line shows
  over its head for 3 s in the atlas `bubble`, pixel-art look untouched — proved by the mapshot
  sprite census against the fixture (check: node tools/oe-mapshot web/app.js
  checks/fixtures/g4-m3b.json | jq -e '.sprites.house >= 1 and .sprites.house_site >= 1 and
  .sprites.bubble >= 1 and (.fillTexts | tostring | test("(?i)house"))')
- [x] M3 Village panels on map — completes M3: panel text, atlas building/site sprites with names
  and progress, speech bubbles and the feed lines all hold together on the served page (check: sh
  checks/G4M3.sh)

## The ladder

- [x] [ux] First real play (right after M3, the first milestone that gives a person something to use
  as intended): a tester, blind to the author's notes, serves `--seed 1` and runs the product like
  a person in the real browser — watches the village panel's stock and sites, buildings appearing
  with their names, proposal and birth lines in the feed with reasons, speech bubbles over
  villagers' heads — and reports whether this is what a person expects from a village simulation,
  listing what feels wrong (no check: the play is the check)
- [x] M4 Villager list rows: every villager one row — name, job, current action, small hunger /
  energy / health bars — with row ids `vrow-<villagerId>`; clicking a row selects that villager
  exactly like a map tap; desktop always visible, phone a tab under the map in `#tabs` beside the
  feed — proved headlessly at desktop and 390×844 widths, including the row click, against the
  real `web/app.js` and the fixture `checks/fixtures/g4-m4.json` (a real seed-1 `/api/state`
  capture per the M3a/M3b pattern — test data, not a golden of this build's output). The check
  is the 2026-12-21 strengthening (§Rulings): the old leg 1 `.texts["villager-list"] != null`
  passed on an empty list, leg 2 never pinned which villager the click selects, and the record
  carried a stray `)` (the M3a record-typo class); the strengthened legs were dry-run red on the
  pre-M4 tree (leg 1 `false` rc 1, leg 2 `no #vrow-2 click handler` rc 4) (check: node
  tools/oe-mapshot web/app.js checks/fixtures/g4-m4.json | jq -e --rawfile fx
  checks/fixtures/g4-m4.json '(.texts["villager-list"]) as $l | ($fx | fromjson | [.villagers[].name]) as $names | ($names | length == 20) and (all($names[]; . as $n | ($l // "") | contains($n))) and (($l // "") | test("none|woodcutter|quarrier|fisher|farmer|builder|hauler")) and (($l // "") | test("[0-9█░]"))' && node tools/oe-mapshot web/app.js checks/fixtures/g4-m4.json --width 390 --height 844 --click vrow-2 | jq -e --rawfile fx checks/fixtures/g4-m4.json '(.texts["tabs"] // "" | test("Villagers")) and (($fx | fromjson | .villagers[] | select(.id == 2) | .name) as $n | ((.texts["sel"]) // "" | test($n)))')

## The ladder

- [x] M5 Children are born: the visible lifecycle on top of M1d — child rows in the villager list
  (the map already draws `child_*`, M3b; the list gets a child marker per NOTES), the feed's
  `died: starved` line, the birth rule pinned by `TestBirths`/`TestStubChildNeverWork` (eats,
  never works, adult with a job after 4 game days, beds families-first, cap 60), and the 4320-run
  with no death cause `old age` and pop ≤ 60 — the run-level `births > 0` + feed `have a child`
  legs are ruled unreachable on this reworked stub (re-measured 2026-12-21: births 0, max food 27
  < 2×pop; the M1 ceiling stands, §Rulings) and retire pending a GOAL amendment like M1's
  outcome-1 legs; G4M5.sh is rewritten in this increment to the ruled legs (the M2 precedent —
  a ruled rewrite, not the REJECT-barred unruled weakening) (check: sh checks/G4M5.sh)
- [x] [ux] A village with a list and children (after the M4–M5 group): a tester, blind to the
  author's notes, serves `--seed 1` at 16×, selects villagers from the list and from the map,
  reads their job and needs bars, watches children arrive and grow and houses fill with beds — and
  reports whether the village reads as a living community a person can follow, listing what feels
  wrong (no check: the play is the check)
- [x] fix: every one of the 20 villagers carries a real name everywhere a person reads it — the
  served villager list, map labels and feed never show `V<number>` (M4 closed promising "list rows
  name everyone"; seeds 1 and 7 both render V11..V20; check: sh -c './openemergence serve --seed 1
  --port 8097 >/dev/null 2>&1 & p=$!; sleep 1; ~/.local/bin/chrome-headless-shell --headless
  --disable-gpu --dump-dom http://localhost:8097/ 2>/dev/null | grep -qE ">V[0-9]+<"; r=$?; kill $p
  2>/dev/null; test $r -ne 0')
- [x] [ux] re-check: re-run the fault step that survives the births-leg retirement — open
  `serve --seed 1` in a real browser and confirm all 20 list rows carry a name (no `V<number>` in
  the rendered DOM); the births/pop ≥25 leg retires with M5's ruling (unreachable on the pinned
  constants pending a human GOAL amendment, §Rulings) (no check: the play is the check)
- [x] M6 Bad proposals refused: against a fake OpenAI server proposing on water, in trees, >12
  tiles from a storehouse, without materials, and on top of another site — each refused with a
  reason in the feed, the world keeps running, and at most 2 sites are open at once (`cmd`
  `TestBadProposals` and the yardstick) (check: sh checks/G4M6.sh)
- [x] M7a Choices and cost visible — feed and panel: against a fake model (the G4M6.sh python
  fake-OpenAI pattern), the feed shows each villager's chosen job and the reason for each
  proposal, and the selected villager's panel shows its job, its home (or `sleeps outside`) and
  its family; prove with a new headless test (red before the wiring, green in the same
  increment) plus `checks/G4M7.sh` (registered in the CHECKS.md yardstick); append the M7a
  record to MILESTONE-MET — never delete or overwrite the existing M1–M6 lines (LESSONS) (check:
  sh checks/G4M7.sh)
- [x] M7b Ask budget holds in the outcome-1 run: villagers ask at most 10 times per villager per
  game day on average; add `TestVillageAskBudget` (red on the unfixed tree, green in the same
  increment as whatever enforcement it needs) and assert the average in the yardstick; append
  the M7b record to MILESTONE-MET without touching the prior records (check: go test
  ./cmd/openemergence -run 'TestVillageAskBudget$' -count=1)

## The ladder

- [x] [ux] The model-steered village (after the M6–M7 group): a tester, blind to the author's
  notes, runs `serve` against an OpenAI-compatible server (their choice of fake or small real
  model), watches the model take jobs and propose buildings with visible reasons, bad proposals
  refused in the feed while the village keeps growing, and the ask budget holding — and reports
  whether the model's steering reads as a person would expect, listing what feels wrong (no check:
  the play is the check)
- [x] fix: the Save button gives no confirmation — clicking Save writes world-save.json but `#saved` stays empty, so a person cannot tell the world was saved (check: node -e 'const{spawn}=require("child_process");const srv=spawn("./openemergence",["serve","--seed","1","--port","8791"],{stdio:"ignore"});const ch=spawn(process.env.HOME+"/.local/bin/chrome-headless-shell",["--no-sandbox","--remote-debugging-port=9411","about:blank"],{stdio:"ignore"});setTimeout(async()=>{const r=await(await fetch("http://127.0.0.1:9411/json")).json();const ws=new WebSocket(r.find(t=>t.type==="page").webSocketDebuggerUrl);await new Promise((ok,no)=>{ws.onopen=ok;ws.onerror=no});let i=0;const p=new Map();const send=(m,q)=>new Promise((ok,no)=>{const k=++i;p.set(k,[ok,no]);ws.send(JSON.stringify({id:k,method:m,params:q||{}}))});ws.onmessage=e=>{const m=JSON.parse(e.data);if(p.has(m.id)){const[a,b]=p.get(m.id);p.delete(m.id);m.error?b(m.error):a(m.result)}};await send("Page.enable");await send("Page.navigate",{url:"http://127.0.0.1:8791/"});await new Promise(x=>setTimeout(x,4000));await send("Runtime.evaluate",{expression:`document.getElementById("save").click()`});await new Promise(x=>setTimeout(x,1500));const v=await send("Runtime.evaluate",{expression:`((document.getElementById("saved")||{}).innerText||"").trim()`,returnByValue:true});console.log("saved:"+JSON.stringify(v.result.value));srv.kill();ch.kill();process.exit(v.result.value?0:1)},1500)')

## The ladder

- [x] fix: shrink `checks/donegate.sh` to its own assertions — the DONE gate runs the
  yardsticks on their own, so take out the five re-runs it makes (steps 1/3/4: M1 three
  times, M8, M2) and keep the M1–M8 and M1–M7 syntax ladders plus every ci.yml assertion
  (YAML parse, push/pull_request/setup-go/verify.sh tokens, no `checks/M` reference);
  rewrite the header comment so no yardstick-call text remains (the check's grep matches
  comment text too — the `ladder()` `checks/M$m.sh` strings with `$m` do not match);
  the script then exits 0 in seconds without running the real gates. Append this
  milestone's records to MILESTONE-MET — never overwrite it (the 2026-12-22 attempt was
  rejected for deleting 55 prior lines; NOTES.md)
  (check: sh checks/donegate.sh && ! grep -qE "checks/M[0-9]" checks/donegate.sh)
- [x] fix: align the reduced done-gate's test and docs with it — `cmd/openemergence/
  donegate_test.go`'s TestDonegateYardstickRunsTheWholeDoneGate comment and CHECKS.md's
  done-gate yardstick bullet still describe the old five-step gate; restate both as the
  reduced gate (syntax ladders + ci.yml only, yardsticks run by the DONE gate itself),
  verify.sh green throughout, no human action
  (check: go test ./cmd/openemergence -run TestDonegateYardstickRunsTheWholeDoneGate -count=1)

## The ladder

- [x] M2b The need rule's plentiful class — GOAL outcome 2 restored: on the seed-1 4320 run a
  day with `food/pop > 5` exists and fisher+farmer is a smaller share there than on the
  <2-days-of-food days; every job held on some day; `checks/G4M2.sh` is restored to those legs
  (rides M1e's food surplus and a second storehouse for the cap) (check: sh checks/G4M2.sh)
- [x] M5b Births land — the seed-1 4320 run's day rows carry `births > 0` and its feed prints
  a `have a child` line; `checks/G4M5.sh` is restored to the births leg beside the visible
  lifecycle (rides M1e's storehouse ≥2 food/villager and the house beds) (check: sh checks/G4M5.sh)

## The ladder

- [x] tool: `tools/oe-metrics METRICS.json` prints the per-day ledger the M1e probes
  hand-jq'd 27 times in 4 sessions — per day: stock food/wood/stone/fish, births, deaths
  with causes, the jobs map, houses; plus the run totals and a supply-vs-demand row at
  hunger +1/tick / EatRelief 30 — the M1 ledger rework probes the same document every
  run; usage in TOOLS.md; it exits non-zero on a missing/malformed file
  (check: go build -o /tmp/opencode/oe-g4t ./cmd/openemergence && /tmp/opencode/oe-g4t run --seed 1 --ticks 1440 --metrics /tmp/opencode/oe-m-t.json >/dev/null 2>&1 && tools/oe-metrics /tmp/opencode/oe-m-t.json | grep -q "food" && tools/oe-metrics /tmp/opencode/oe-m-t.json | grep -q "births" && ! tools/oe-metrics /tmp/opencode/oe-m-t-missing.json)

## The ladder

- [x] (T2) The village-survives yardstick matches the new goal — rewrite `checks/G4M1.sh` to TICKETS
  T2's outcome 1: the seed-1 4320 run runs to the end, ≥15 of 20 villagers alive, ≥1 house built,
  starvation deaths allowed and reported with their cause, the metrics day-row columns unchanged
  (population/births/deaths/stock/buildings/jobs), the `TestVillageWorld` gate stays; today's tree
  already meets every leg (surv 17, house 1, deaths Tomas/Rosa/Hugo `starved` — wiki [[State of M1]],
  `sh checks/G4M1.sh` run this review), so this is a script rewrite with no economy work: drop the
  nobody-starved / ≥3-houses / pop-≥25 legs, assert T2's numbers against the run's own output and the
  metrics rows; update CHECKS.md's M1 bullet + weak-check note in the same increment (the strict legs
  are superseded by the goal change, not withdrawn by a reachability ruling) (check: sh checks/G4M1.sh)
- [x] (T2) Jobs and births shown per the new goal — rewrite `checks/G4M2.sh` (keep every-job-held-on-
  some-day + `TestJobsByNeed` + the village-state capture; drop the run-level `food/pop > 5` leg; the
  need-mix proof is a test on two prepared villages — the <2-days-of-food village has more fisher+
  farmer than the >5 village — `TestJobsByNeed` prepares them or a new test does) and
  `checks/G4M5.sh` (drop the run-level births>0 / `have a child` legs; the births proof is the
  prepared-village couple test — a couple each scoring the other ≥50, a house with a free bed,
  storehouse ≥2 food/villager → a child + the feed line `X and Y have a child: Z`, a feed-line
  assertion added if `TestBirths` does not carry one; keep the lifecycle legs: child rows, the
  `died: starved` line, `TestBirths`/`TestStubChildNeverWork`, no-old-age, cap 60); update CHECKS.md's
  M2/M5 bullets in the same increment; the loop's REGRESSION duplicates of these two checks are
  false-premise (§Rulings) (check: sh checks/G4M2.sh && sh checks/G4M5.sh)
- [x] (T2) README and CHANGELOG say honestly that the village usually shrinks — T2's last clause: the
  README's rules section and the CHANGELOG's `## 0.4.0` section state that the stock village usually
  shrinks over 30 game days (seed-1 4320: 17 of 20 survive, 1 house) and that a growing village is
  the next goal; the existing "Supply and load" supply-vs-demand numbers stay (red today: neither
  file mentions shrinking) (check: grep -qi shrink README.md && grep -qi shrink CHANGELOG.md &&
  grep -q "## 0.4.0" CHANGELOG.md)

## The ladder

- [x] fix: the selected villager's panel shows no job, no home (`sleeps outside`) and no family for job-none villagers — M7's promise holds only for a villager that already has a job (check: node -e 'const{spawn}=require("child_process");const srv=spawn("./openemergence",["serve","--seed","1","--port","8792"],{stdio:"ignore"});const ch=spawn(process.env.HOME+"/.local/bin/chrome-headless-shell",["--no-sandbox","--remote-debugging-port=9412","about:blank"],{stdio:"ignore"});setTimeout(async()=>{const r=await(await fetch("http://127.0.0.1:9412/json")).json();const ws=new WebSocket(r.find(t=>t.type==="page").webSocketDebuggerUrl);await new Promise((ok,no)=>{ws.onopen=ok;ws.onerror=no});let i=0;const p=new Map();const send=(m,q)=>new Promise((ok,no)=>{const k=++i;p.set(k,[ok,no]);ws.send(JSON.stringify({id:k,method:m,params:q||{}}))});ws.onmessage=e=>{const m=JSON.parse(e.data);if(p.has(m.id)){const[a,b]=p.get(m.id);p.delete(m.id);m.error?b(m.error):a(m.result)}};await send("Page.enable");await send("Page.navigate",{url:"http://127.0.0.1:8792/"});await new Promise(x=>setTimeout(x,4000));await send("Runtime.evaluate",{expression:`document.getElementById("vrow-0").click()`});await new Promise(x=>setTimeout(x,800));const v=await send("Runtime.evaluate",{expression:`/sleeps outside|Job ·|Family/.test(((document.getElementById("sel")||{}).innerText||""))`,returnByValue:true});console.log("jobhomefamily:"+v.result.value);srv.kill();ch.kill();process.exit(v.result.value?0:1)},1500)')
