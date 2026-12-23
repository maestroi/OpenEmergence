# TRY-IT — check this goal yourself

What you need: Go 1.22+ to build from source (or the `openemergence-linux-x86_64`
asset from this repository's Releases page — the `v0.5.0` release appears once a
human pushes the tag) and a browser — desktop or phone. Run every command below
from a fresh clone of this repository (`git clone <repo> && cd <repo>`).

The quoted outputs are real, each from its source: the build/version/startup
lines are the fresh-clone proof in NOTES.md ("[devops] Release prep",
2026-12-22, tree 274cadd — README's install and run steps followed verbatim in
`git clone . $(mktemp -d)`); the yardstick lines are quoted from goal 4's checks
under `.git/openloop-evidence/` (G4M1.txt … G4M8.txt); the `go test` lines below
are my own runs on this tree, 2026-12-22; the page descriptions and screenshots
are from the goal-4 blind plays
`.git/openloop-evidence/ux/M6-1221-1957-A-village-with-a-list/`,
`…/M6-1221-2329-re-check-re-run-the/`,
`…/M8-1222-0103-The-model-steered-village-after/` and
`…/M8-1222-0156-re-check-re-run-the/` (their verdicts are in NOTES.md). Steps
labelled outcome N cover GOAL.md's "Success looks like" item N.

1. Build and version: `go build -o openemergence ./cmd/openemergence` prints
   nothing; `./openemergence --version` prints `0.5.0` (fresh-clone proof).
2. Start the village: `./openemergence serve --seed 42 --port 8080` prints

       seed 42
       open http://localhost:8080

   (fresh-clone proof — 8080 was taken there, so it used 8971; the README says
   any free port works). Open that URL: the 64×64 map with the storehouse
   sprite and its name, 20 named villagers — Mira…Nils, no V-placeholders
   (M6-1221-2329 re-check: rendered DOM 24,646 B, 0 `>V<number><` hits, 20
   rows) — the **village panel** reading `food 20 · wood 10 · stone 0 · fish 0`
   and `population 20 · births 0 · deaths 0 · 20 sleeping outside` (M8-1222-0103
   play, shot 01-start.png; the fresh-clone proof's /api/state: population 20,
   village 20, wood 10), and the **villager list** showing every villager as
   one row — name, job, current action, hunger/energy/health bars (M6-1221-1957
   play, shot 01-start.png). Buildings and sites draw with atlas sprites and
   their name, speech in the `bubble` (G4M3.txt sprite census). Match the
   layout against those shots.
3. Click a villager-list row — it selects that villager like a map tap (rows
   carry `vrow-<id>`; G4M4.txt: "list rows (names+jobs), vrow-<id> click
   selects, phone #tabs Villagers"). The selected panel shows its job, its
   home — `sleeps outside` when it has none — and its family: Mira (job none)
   shows `Job · none` + `sleeps outside` (M8-1222-0156 re-check, shot
   03-first-row-selected.png); a fisher shows `Job · fisher` + `sleeps
   outside` + `Family · Ana, Oskar`, with the proposal's reason on the feed
   (G4M7.txt: "selected panel: job fisher + 'sleeps outside' + family Ana;
   feed: proposal with reason") (outcome 4).
4. Watch the village: Pause freezes the clock (M8-1222-0103: `Day 1 13:30`
   twice), 16× and Rain act (same play, shots 04-paused.png, 05-rain.png), and
   the feed shows the village's life — at 16× the stub feed lines arrive and a
   death shows by day 2 (M6-1221-1957: ~25 s). The same village headless for
   30 game days: `./openemergence run --seed 1 --ticks 4320 --metrics m.json`
   ends with `survivors: 16` and 1 house (M8-1222-0103 play), and `m.json`
   reports per game day the population, births, deaths with their cause, the
   storehouse stock, the buildings and the job counts (G4M1.txt: "metrics day
   rows: population, births, deaths, stock, buildings, jobs" PASS; "sim unit
   gate: TestVillageWorld" PASS) (outcome 1). Honest note: outcome 1's
   nobody-starved / ≥3-houses / population-≥25 legs are ruled arithmetically
   unreachable on GOAL's pinned constants (PLAN §Rulings; G4M1.txt keeps its
   starved line red as the recorded gap — V17/Mira/Nila/V16 starved); the
   milestone closed on the ratchet: survivors 16 ≥ 16 and a house by day 20
   (G4M2.txt: "M1 ratchet guards: survivors 16 >= 16, house by day 20" PASS).
5. Villagers choose their own work (outcome 2): in that same run every job is
   held by someone on some day, and fisher+farmer is the largest job group on
   the run's average day (G4M2.txt: "every job held by someone on some day"
   and "fisher+farmer is the largest job group on the run's average day" —
   both PASS). The stub's need rule — a storehouse under 2 days of food pulls
   villagers to fish and farm — is pinned:
   `go test ./internal/sim -run 'TestJobsByNeed$' -count=1 -v | grep '^--- PASS'`
   prints `--- PASS: TestJobsByNeed (0.36s)`, and the model's user message
   carries the village state:
   `go test ./internal/llm -run 'TestVillageStateInUserMessage$' -count=1 -v | grep '^--- PASS'`
   prints `--- PASS: TestVillageStateInUserMessage (0.00s)` (my runs today).
   The chosen jobs are visible in the list rows (step 2).
6. Bad proposals can't break it (outcome 3):
   `go test ./cmd/openemergence -run 'TestBadProposals$' -count=1 -v | grep '^--- PASS'`
   prints `--- PASS: TestBadProposals (0.75s)` (my run today; a fake
   OpenAI-compatible server proposes on water, in trees, far from the
   storehouse, without materials and on top of each other), and
   `sh checks/G4M6.sh` → G4M6.txt: "17 refusals in the feed, tick 0 -> 2,
   sites []" — each refusal carries its reason, at most 2 sites are open, and
   the world keeps running ("bad proposals refused with reasons, world keeps
   running, <=2 open sites" PASS; the test's log: 520 events in the 200 ticks
   after the refusals).
7. It stays affordable (outcome 5):
   `go test ./cmd/openemergence -run 'TestVillageAskBudget$' -count=1 -v | grep '^--- PASS'`
   prints `--- PASS: TestVillageAskBudget (7.77s)` (my run today); G4M7.txt:
   "ask budget: 112.5 per game day <= 10 x population" — 5.6 asks per villager
   per game day, under outcome 5's 10, so 50 villagers fit a goal-3 model
   server.
8. Births and the lifecycle (M5's surface): the run's feed prints the death
   line (`Tomas: died (starved)`), no old-age death exists, and the population
   cap 60 holds (G4M5.txt: "feed starvation death line, no old-age death, cap
   60 held (max 20, survivors 16)" PASS); a child is marked in the villager
   list (G4M5.txt: "child rows: Bea marked in #villager-list" PASS), and the
   birth rules are pinned —
   `go test ./internal/sim -run 'TestBirths$' -count=1 -v | grep '^--- PASS'`
   prints `--- PASS: TestBirths (2.02s)` and
   `go test ./internal/llm -run 'TestStubChildNeverWork$' -count=1 -v | grep '^--- PASS'`
   prints `--- PASS: TestStubChildNeverWork (0.00s)` (my runs today; G4M5.txt
   "TestBirths + TestStubChildNeverWork gate green"). Honest note: births > 0
   inside the 30-day run is ruled unreachable on this tree (best pair score 25
   < 50, stock ceiling 27 < the 32 birth gate; PLAN §Rulings) — retired
   pending a GOAL amendment.
9. Goal 3's outcomes still hold (outcome 6): `sh checks/G4M8.sh` → G4M8.txt:
   "replay exact on the serve save, tampered save exits 1, save rides
   buildings/job, map 64x64" PASS. Autosave and resume, auto pace and the
   routine rules pass in CI (NOTES.md M8 record: TestAutosaveResume/
   TestAutoPace/TestRoutineRules PASS). Save confirms: the Save click writes
   `world-save.json` and `#saved` shows `saved: <path>` in the always-visible
   top nav (M8-1222-0156 re-check, shot 02-after-save-click.png).
10. On a phone (a window narrower than 700 CSS pixels): the map fills the page
    width, the controls sit in one row under it, then the selected villager,
    then the feed — and the villager list is a tab under the map beside Feed
    (M8-1222-0103 shots 11-phone-start.png, 12-phone-list.png,
    13-phone-selected.png; M6-1221-1957: phone #tabs Feed+Villagers with row
    tap ok; G4M4.txt phone leg).
11. Quit: Ctrl+C in the serve terminal stops the server — the port stops
    accepting connections (fresh-clone proof: "port closed after stop").
    Headless `run` exits by itself after its ticks.

Optional, same world in a container: `docker build -t openemergence . && docker run --rm -p 8080:8080 openemergence`.