# TRY-IT — check this goal yourself

What you need: Go 1.22+ to build from source (or the `openemergence-linux-x86_64`
asset from this repository's Releases page) and a browser — desktop or phone.
Run every command below from a fresh clone of this repository
(`git clone <repo> && cd <repo>`).

The quoted outputs are real, each from its source: the headless lines were
re-run on 2026-12-20 in a fresh clone following this file's step 1 and the
README's install/run instructions — the log is in NOTES.md ("[devops] Release
prep"); the yardstick lines are quoted from the goal's checks under
`.git/openloop-evidence/` (G3M6.txt, G3M7.txt, G3M8.txt) and from
`checks/M6.sh` (M6.txt); the page screenshots are from the blind play test
`.git/openloop-evidence/ux/M8-1220-2052-A-village-that-keeps-going/` (its
verdicts are in NOTES.md). Steps labelled outcome N cover GOAL.md's
"Success looks like" item N.

1. Build and version: `go build -o openemergence ./cmd/openemergence` prints
   nothing; `./openemergence --version` prints `0.3.0`.
2. Start a world: `./openemergence serve --seed 1 --port 8080` prints

       seed 1
       open http://localhost:8080

   (If 8080 is taken, any free port works: `--port P`.) Open that URL: the
   64×64 map is drawn with PixiJS — lakes, a river with fords, forests, berry
   bushes and the 16-tile field — with ten named villagers, and no two names
   draw on top of each other (the 390×844 check quotes
   `.git/openloop-evidence/G3M8.txt`: "10 name boxes, none overlapping, all
   inside the viewport"). Match the layout against `01-start.png` (play test).
3. Click a villager (on a phone, tap within one tile of it). The panel shows
   its hunger/energy/health bars, what it carries, its current action, today's
   **day plan** — the goal plus its steps with the current step marked — its
   last 10 decisions with reasons, its memories and its friends and rivals.
   `02-after-click-villager.png` (play test) shows the feed line
   `Nila plans: rest (stub)`; `09-fresh-selected.png` shows the panel
   `Plan: stock up food` with `>` on step 3. The stub plans too, with no
   model: a fresh serve at 16× prints `Mira plans: rest (stub)` and the panel
   shows the plan `rest` with 3 steps and the current step marked (my run,
   NOTES.md — outcomes 1–2 made visible).
4. The **model panel** says `stub` without a model (`04-after-pause.png`, play
   test). With a model server it shows requests open and waiting, the average
   reply time and the last game day's shares (`model 82% · routine 12% ·
   fallback 6%`), and updates with the rest of the page. Honest under load:
   `sh checks/G3M6.sh` against a fake server answering after 5 s — evidence
   G3M6.txt "auto day lengthened to 90s; model share best 47% (>= 45, ceiling
   88.9)"; the panel gate `go test ./cmd/openemergence -run TestModelPanel$
   -count=1 -v | grep '^--- PASS'` prints one PASS line (my run) (outcome 5).
5. Speed: the selector offers 1×, 4×, 16× and **auto** (`03-speed-16x.png`,
   play test); pick **auto** and the panel shows the current pace, e.g.
   `1 day = 72 s`. With the stub, auto runs at `--day-min` (G3M6.txt: "stub
   --day auto: pace.mode auto, day_seconds 72 (--day-min)").
6. Fewer asks, and the plans drive the day (outcomes 1–2):
   `./openemergence run --seed 1 --ticks 10000 --metrics m.json` ends with

       survivors: 10
       state: 0ceb6241168f123a

   and `m.json` reports `asks.per_day` 52.8 — at most 80 asks per game day,
   against goal 2's ~245 — and `classes` `plan_step 4068, routine 4247,
   decision 2197, fallback 0`: plan steps and routine dominate single
   decisions (my fresh-clone run, NOTES.md). All 10 villagers are alive after
   10000 ticks.
7. Slots are used and the request fields are sent (outcomes 3–4):
   `go test ./cmd/openemergence -run 'TestSlotsLine$|TestNoPropsSlots$'
   -count=1 -v | grep '^--- PASS'` prints 2 PASS lines — the game asks the
   server's `GET /props` for `total_slots` (8 slots, never more than 8
   concurrent) and uses 2 without `/props`;
   `go test ./internal/llm -run TestRequestFields$ -count=1 -v | grep
   '^--- PASS'` prints 1 PASS line — every request carries `max_tokens` and
   `chat_template_kwargs {"enable_thinking": false}` unless `--llm-think on`
   (my runs; the same literal-name gates run in CI,
   `.github/workflows/ci.yml`).
8. A careless model can't starve the village (outcome 6):
   `go test ./internal/sim -run 'TestCarelessModelGatherEmptyTargetWalksToBush$|TestCarelessGatherCompletesOnArrival$|TestStubGatherEmptyTargetStillRefused$'
   -count=1 -v | grep '^--- PASS'` prints 3 PASS lines, and
   `go test ./cmd/openemergence -run TestDeathsListedInStateAndFeed$
   -count=1 -v | grep '^--- PASS'` prints 1 — routine eating needs no model,
   and deaths print `Ana died: starved` in the feed and stay listed (my
   runs).
9. Auto speed trades time for thinking (outcome 7): `sh checks/G3M6.sh` —
   evidence G3M6.txt "auto day lengthened to 90s; model share best 47%": with
   the day lengthened the model share stays above 45% (a slow model never
   triggers fallback for slowness), while the stub stays at `--day-min`.
10. A village that keeps going (outcome 8):
    `./openemergence serve --seed 1 --port 8975 --autosave DIR` — set the
    page to 16×, let two game days pass, Ctrl+C, then
    `./openemergence serve --seed 1 --port 8976 --resume DIR`. My run
    (NOTES.md): DIR holds `autosave-1-00000036.json` and
    `autosave-1-00000180.json` (the whole world at 06:00 each game day, each
    under 1 MB, the newest 7 kept), and the resume continues from tick 180
    with 10 villagers — same day, needs, memories and relationships, never
    replaying history. `07-after-resume.png` and `08-fresh-resumed-start.png`
    show the play test's resume ("Day 23").
11. Exact replay (outcome 9): `./openemergence replay DIR/autosave-1-00000180.json`
    prints

        state: 39f95537d4c91bb7
        replay ok

    (my run; G3M7.txt: "replay of the newest autosave: replay ok (never calls
    a model)"). A tampered save reports its first differing tick and exits 1
    (`checks/M6.sh`, evidence M6.txt). Goal 2's landscape is unchanged:
    `./openemergence run --seed 1 --ticks 0 --metrics m.json` prints
    `state: 50b0e45e40e598e7` with terrain `{"grass": 3679, "tree": 222,
    "water": 195}` (my fresh re-run, NOTES.md).
12. On a phone (a window narrower than 700 CSS pixels): the map fills the page
    width at the top, the controls (Pause/Play, speed, Rain, Save) sit in one
    row under it, then the selected villager, then the feed — no sideways
    scrolling, every button at least 44 px, and every villager name readable
    at 390×844 (step 2's G3M8 evidence). Layout match against goal 2's play
    `.git/openloop-evidence/ux/M4-1219-1632-A-full-session-as-a/08-phone-start.png`
    and `09-phone-select.png` (the layout is unchanged by goal 3 except the
    speed selector's auto choice).
13. Quit: Ctrl+C in the serve terminal stops the server — the port stops
    accepting connections (my fresh-clone run: "port closed after stop").
    Headless `run` exits by itself after its ticks.

Optional, same world in a container: `docker build -t openemergence . && docker run --rm -p 8080:8080 openemergence`.