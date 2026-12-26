# TRY-IT — check this goal yourself

What you need: Go 1.22+ to build from source (or the
`openemergence-linux-x86_64` asset from this repository's Releases page — the
`v0.11.0` release appears once a human pushes the tag) and a browser (desktop
or phone). Run every command below from a fresh clone of this repository
(`git clone <repo> && cd <repo>`). No model server is needed — every step
below runs on the built-in stub.

The quoted outputs are real, each from its source: the build/version/serve
lines are the fresh-clone proof in NOTES.md ("[devops] Release prep",
2026-12-26 — the README's install and run steps followed verbatim in
`git clone . $(mktemp -d)`); the fire report, feed and replay lines are the
plays recorded in NOTES.md the same day (`run --seed 42 --ticks 23040` with
`disasters` 3, `run --seed 1 --ticks 28800` with `disasters` 2, and the
seed-42 save replayed); the level, well, CI and page lines are the goal's own
checks (`.git/openloop-evidence/G9fire.fair.txt`, `G9fire.well.txt`,
`G9ci.txt`, `G9page.txt`, `G9page.well.txt`, all 2026-12-26); the blind play
is `.git/openloop-evidence/ux/M18-1226-2211-A-blind-tester-plays-a/` (the
fires of days 36 and 114-159, the night fire, the admin panel with
`disasters` 3, the tapped knower). Steps labelled outcome N cover GOAL.md's
"Success looks like" item N.

1. Build and version (the README's install): `go build -o openemergence
   ./cmd/openemergence` prints nothing; `./openemergence --version` prints
   `0.11.0` (fresh-clone proof).

2. The rules the goal adds (README "Fire and the well"): `./openemergence
   rules > rules.json` writes the 74 game numbers with name/unit/default/min/
   max; the thirteen new ones stand at their defaults — `disasters` 2,
   `fire` 1, `fire_burn` 72, `fire_buckets` 12, `fire_near` 20,
   `fire_chance` 40, `fire_safe_days` 20, `fire_spread` 40, `ruin_days` 3,
   `fire_deaths` 12, `idea_chance` 10, `well_people` 20, `well_growth` 25.

3. Outcomes 1 and 2 — the four levels and the fair villages:
   `sh checks/G9fire.sh fair` (seeds 1-20, 400 days at `disasters` 0-3,
   ~3 min cold, seconds warm from its cache):

       level 0: 0 fires, 0.000 a year (want 0)
       level 1: 73 fires, 0.365 a year (want 0.2-0.5)
       level 2: 200 fires, 1.000 a year (want 0.7-1.3)
       level 3: 566 fires, 2.830 a year (want 2-4)
       PASS: outcome 1: fires come at the level's rate, never before day 20, none at 0
       PASS: outcome 2: 18 villages reach 20 people at level 2, 14 reach 20 at level 3
       PASS: deaths and losses stay inside the caps at every level

   (evidence G9fire.fair.txt).

4. Outcome 4 — the well comes from trouble: `sh checks/G9fire.sh well` (the
   same level-2 runs):

       L2 seed 1: first fire day 72, first who knew day 72, first well day 73; last day: wells 3, oldest ruin 0 days, ruins standing 0
       PASS: outcome 4: 20 of 20 villages stand a well at level 2 on day 400, none before the first fire, no ruin over 40 days

   (evidence G9fire.well.txt; the other 19 seeds print their own days).

5. Outcomes 3, 5, 7, 8 and 10 — the water, the knowledge, the dead end, the
   old villages and the question budget, as CI's own step:

       go test ./internal/sim -run 'TestWellBuilt$|TestWellKnowledge$|TestFireKeepsOut$|TestFireNoDeadEnd$|TestFireOldVillages$|TestFireQuestions$' -count=1 -v 2>&1 | grep -c '^--- PASS'

   prints `6` (the six tests above — water decides, knowledge lost and found
   again, no dead end, old villages stay, and no villager asked more than 10
   times a day with the replay exact). `sh checks/G9ci.sh` proves the two
   steps stand in `.github/workflows/ci.yml` after the verify step and run
   (evidence G9ci.txt: `PASS: both steps stand in ci.yml after the verify
   step: sh checks/G9fire.sh ci 5 15 20`, `PASS: all 6 named tests exist`,
   `PASS: the first step runs as it stands`, `PASS: TestFireQuestions
   passes`); the short form of outcomes 1 and 2 on three seeds is
   `sh checks/G9fire.sh ci 5 15 20` (~8 s warm).

6. The fire you can read (outcome 6, GOAL "How a person uses it"):
   `disasters` 3 brings the fires by themselves:

       printf '{"rules":[{"name":"disasters","value":3}]}\n' > harsh.json
       ./openemergence run --seed 42 --ticks 23040 --rules harsh.json

   (NOTES.md, this goal's release prep) prints the feed and one report line
   per fire — 13 of them over 160 days:

       Fire: smoke over the house at (31, 35), a hearth set it alight.
       Fire: the fire at (31, 35) is out, 12 people carried water.
       Fire: the storehouse at (29, 44) has burned down with 211 food, 20 wood, 38 stone and 25 fish.
       Ptero learned how to build a well from Fnuso.
       fire: day 32, house at (26, 44), a hearth, burned 221 ticks, lost 5 storehouse, house, house, house, storehouse and 583 goods, nobody died

   Every ruin and every death by fire gets a line that names the building or
   the person and the cause. The same world at `disasters` 2 stays gentler:
   seed 1, 200 days ends `survivors: 53` with `fire: day 75, house at (45,
   23), a hearth, burned 137 ticks, lost 1 house, nobody died` among its
   four fires (NOTES.md).

7. Outcomes 8 and 10 in the hand — an exact replay of a fire world:

       ./openemergence run --seed 42 --ticks 23040 --rules harsh.json --save s.json > /dev/null
       ./openemergence replay s.json

   prints `state: b5b177075be2c320` and `replay ok`, exit 0 (NOTES.md; a
   tampered or shifted world answers `tick N differs`, exit 1). A world
   saved before goal 9 loads with `disasters` 0 and goes on with the same
   state hash — `TestFireOldVillages` (step 5) pins it.

8. Outcome 9 — it reads well at both sizes: `sh checks/G9page.sh well`
   (~70 s; evidence G9page.well.txt, last line `PASS: the well, the ruin,
   the fire and a building site are told apart at both sizes` — a real
   chrome-headless-shell at 1280x800 and 390x844 really starts fires until
   one view holds a well, a ruin and smoke or flames together by day and at
   night, really taps the well (`Well. …Water to put out fires` in `#why`)
   and a knower (`Knows · how to build a well` in `#sel`), and python reads
   the saved pictures back: any two of the five sprites differ in at least a
   quarter of their pixels). `sh checks/G9page.sh fire` is the same for the
   fire alone (evidence G9page.txt: `PASS: the fire is drawn, refused and
   read well at both sizes`); the pictures are in `.git/openloop-evidence/`
   (`G9page.well.desktop.night.png`, `G9page.fire.phone.smoke.png`, …).

9. The whole goal by eye (outcomes 6 and 9 in a village): the blind play of
   2026-12-26 (`ux/M18-1226-2211-A-blind-tester-plays-a/`, 51 shots) played
   seed 42 at 16× for 160 game days at `disasters` 2 then 3 without
   starting a fire by hand: `01-start-fresh.png` and `10-day150-desk.png`
   (the grown village), `03-admin-fresh.png` and `05-admin-disasters3-phone.png`
   (the admin panel and the `disasters` rule), `11-fire-114-desk-20.png`
   (the fire at day 114), `12-night-fire-36-fresh.png` (the fire at night),
   `15-phone-day120.png` and `16-phone-tapped.png` (the phone, the tapped
   villager), `30-smoke-1-21.png` and `31-flames-1-21.png` (smoke and flames
   apart), `20-end-desk.png` (the end). To play it yourself:
   `./openemergence serve --seed 42 --port 8080` prints

       seed 42
       open http://localhost:8080

   (fresh-clone proof), open the URL, set the speed to 16× and watch the
   feed: the smoke line says where and why, the report line sums each fire
   up. The admin panel's Rules list carries the thirteen new rules, and the
   World section has **Start a fire** beside Rain — it works also with
   `disasters` 0.

10. Quit: Ctrl+C in the serve terminal stops the server — the port stops
    accepting connections (fresh-clone proof: `port closed after stop`).
    Headless `run`, `sweep` and `replay` exit by themselves.