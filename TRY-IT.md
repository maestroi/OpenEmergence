# TRY-IT — check this goal yourself

What you need: Go 1.22+ to build from source (or the
`openemergence-linux-x86_64` asset from this repository's Releases page — the
`v0.10.0` release appears once a human pushes the tag) and a browser (desktop
or phone). Run every command below from a fresh clone of this repository
(`git clone <repo> && cd <repo>`). No model server is needed — every step
below runs on the built-in stub.

The quoted outputs are real, each from its source: the build/version/rules/
run/replay/serve/sweep/death-report lines are the fresh-clone proof in
NOTES.md ("[devops] Release prep", 2026-12-25, tree 2a66757 — the README's
install and run steps followed verbatim in `git clone . $(mktemp -d)`); the
village play is `.git/openloop-evidence/ux/M9-1225-0117-Village-play-a-
tester-blind/` (day-30 shots, the tap lines) and the sweep play is
`…/M3-1225-0023-Sweep-play-a-tester-blind/` (the no-args refusal, the
out-of-range refusal, the rows==run cross-check, the real-terminal render),
both verdicts in NOTES.md 2026-12-25; the yardstick lines are quoted from
`.git/openloop-evidence/` (G6M1.txt, G6M5.txt, G6M9.txt, G4M5.txt,
G6T4ReplayExact.txt). Steps labelled outcome N cover GOAL.md's "Success
looks like" item N (T5 dropped 5/6/7 from this goal; its retained death-report
line is step 6).

1. Build and version (the README's install): `go build -o openemergence
   ./cmd/openemergence` prints nothing; `./openemergence --version` prints
   `0.10.0` (fresh-clone proof).

2. The rules file every command shares (GOAL "How a person uses it"):
   `./openemergence rules > rules.json` writes the 55 game numbers with
   name/unit/default/min/max (re-counted 2026-12-26: `openemergence rules`
   prints 55). An out-of-range
   value is refused naming the rule and its bound, exit 2: set `carry_cap`
   to 999 in the file and run `./openemergence run --seed 1 --ticks 5
   --rules rules.json` → `rule carry_cap: value 999 outside 1..50` (the
   sweep play saw the same refusal through sweep, evidence
   05-broken-rule-sweep.txt).

3. A village that grows (GOAL "How a person uses it", the play):
   `./openemergence serve --seed 42 --port 8080` prints (fresh-clone proof —
   8080 was taken there, so it used 8971; any free port works with `--port`):

       seed 42
       open http://localhost:8080

   Open the URL: day 1, 20 villagers, food 20 (fresh-clone proof's
   /api/state: `day 0 villagers 20 village 20 10 0 0`). Set the speed to 16×
   and let it run about three minutes to day 30: population 46, births 26,
   deaths 0, and the feed carries `Nila and Otto have a child: Ptero` and
   `house finished` (play shots `01-start.png` vs `04-day30.png` — 246,866 px
   changed, the map full of labelled houses and farm plots; verdict in
   NOTES.md 2026-12-25). Tap a villager: the panel shows what comes first
   for it now and why — the play's Mira reads `fisher: fishing for food,
   food for 3 days in store` (`05-villager-tap.png`), and the villager list
   shows the same priority in short (e.g. `fisher`). The admin panel is
   goal 5's, unchanged (README "The admin panel").

4. Outcome 1 — many runs at once: `./openemergence sweep` with no args
   prints `sweep: --vary FILE is required`, exit 2 (play evidence
   06-sweep-no-args.txt). Write a vary file with two settings:

       [{"name": "default", "target": {"alive": 20}},
        {"name": "fast hunger", "rules": {"hunger_per_tick": 5}, "target": {"alive": 20}}]

   then `./openemergence sweep --vary vary.json --seeds 1-20 --ticks 4320
   --out sweep.csv` — 40 runs at the same time on half of the cores
   (`--jobs N` changes that), stub only, about three seconds — and it prints
   one row per setting, best first (fresh-clone proof):

       setting met_target starved starved_food_in_store houses births final_pop failed_seeds
       default 20 0 0 256 490 890
       fast hunger 0 278 16 0 0 106 1;2;3;4;5;6;7;8;9;10;11;12;13;14;15;16;17;18;19;20

   Every row is the same as a single `run` with that seed and those rules
   (play cross-checks: default seed 1 alive=47 == `run --seed 1 --ticks 4320`
   `survivors: 47`; evidence 10-single-run-h2-seed16.txt — h2 seed 16
   alive=15 == run survivors 15); the play's own two-setting table renders in
   a real terminal (evidence 11-table-in-real-terminal.txt). 200 runs of 30
   game days finish in one command at least 3x as fast as `--jobs 1`
   (yardstick G6M1.txt: `PASS: 200 runs side by side: 5748ms vs 1665ms
   serial (>=3x)`), and the failed-seeds column names every seed that missed
   the target (G6M1.txt: `PASS: … failed_seeds names every seed that missed
   the target, CSV + table agree` — the table above lists all 20 for the
   starving setting).

5. Outcomes 2, 3 and 4 — needs come first, the village lasts, the village
   grows (the default rules over seeds 1-10, 30 game days):

       printf '[{"name":"default"}]\n' > vary-default.json
       ./openemergence sweep --vary vary-default.json --seeds 1-10 --ticks 4320 --llm stub

   prints (fresh-clone proof, about a second):

       setting met_target starved starved_food_in_store houses births final_pop failed_seeds
       default 10 0 0 128 247 447

   — outcome 2: nobody starved while the village had food it could have
   walked to (the starved-with-food-in-store column is 0, and so is every
   per-seed count behind it); outcome 3: 10 of 10 seeds end with nobody
   starving (seed 1 ends 47 alive, from 20); outcome 4: 10 of 10 seeds grow
   (≥3 houses, ≥1 birth, ≥25 villagers alive on day 30). The yardstick
   asserts all three from this one run: G6M5.txt —
   `G6M5.sh: PASS (all three column sets: M3 starved-with-food 0, M4
   nobody-starved >=8/10, M5 growth >=8/10)`. The README's "Trying many
   settings at once" table is this row, with its scope sentence: the default
   rules were measured on seeds 1-10 for 30 game days — not longer, and not
   on other maps.

6. The day-by-day report says why a villager died (the line T5 retained,
   GOAL "How a person uses it"): the thriving default world records no
   deaths, so make a hungry one — take step 2's rules.json, set
   `hunger_per_tick`'s `value` to 4, save it as hungry.json, and run
   `./openemergence run --seed 1 --ticks 2880 --rules hungry.json | grep
   "died ("` (fresh-clone proof):

       Dina: died (starved: was sleep 1 tiles from food, 0 food in store)
       Eero: died (starved: was move_to 12 tiles from food, 0 food in store)
       Ada: died (starved: was move_to 5 tiles from food, 0 food in store)

   14 deaths, every line naming the doing, the tiles from food and the food
   in store (the same form M9's QA record quotes verbatim).

7. Outcome 8 — goal 5's and goal 4's outcomes still hold, exact replay
   first, self-contained (fresh-clone proof):

       ./openemergence run --seed 1 --ticks 1440 --save s.json > /dev/null
       ./openemergence replay s.json

   prints `state: e126864b6090b233` and `replay ok`, exit 0 (a tampered or
   shifted world answers `tick N differs`, exit 1). Then the goal's own
   suites — `sh checks/G6M9.sh && sh checks/G4M5.sh` (a few minutes;
   G6M9.sh runs ./verify.sh inside) — answer (yardstick evidence):
   G6M9.txt `PASS: verify.sh green (goal-4/5 outcome suites: refusals,
   choices, ask budget, autosave, exact replay, settings in
   save/metrics/hash)` and `PASS: the goal-5 save saves/qa1.json loads and
   replays`; G4M5.txt `PASS: death-free thriving world (survivors 47), no
   old-age death, cap 60 held (max 47)`. And every recorded world replays
   exactly under its own rules: `sh checks/G6T4ReplayExact.sh` →
   `G6T4ReplayExact.sh: PASS (all 45 worlds replay ok)`.

8. Quit: Ctrl+C in the serve terminal stops the server — the port stops
   accepting connections (fresh-clone proof: `port closed after stop`).
   Headless `run`, `sweep` and `replay` exit by themselves.
