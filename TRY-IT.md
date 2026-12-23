# TRY-IT — check this goal yourself

What you need: Go 1.22+ to build from source (or the `openemergence-linux-x86_64`
asset from this repository's Releases page — the `v0.5.0` release appears once a
human pushes the tag), a browser (desktop or phone) and Python 3 for the fake
model server in step 6. Run every command below from a fresh clone of this
repository (`git clone <repo> && cd <repo>`).

The quoted outputs are real, each from its source: the build/version/serve/rules
lines are the fresh-clone proof in NOTES.md ("[devops] Release prep", 2026-12-23,
tree 730e470 after the model-key fixes — README's install and run steps
followed verbatim in `git clone . $(mktemp -d)`; the `compare` and
`--rules` refusal lines are my own runs on this tree, 2026-12-23 (compare
re-run from the fresh clone, byte-identical); the yardstick lines are quoted from the goal-5
checks under `.git/openloop-evidence/` (G5M2.txt, G5M2b.txt, G5M3.txt, G5M4.txt,
G5M5.txt, G5M6.txt, G5M7.txt, G5M8.txt) and goal-4's (G4M8.txt); the page
descriptions and screenshots are from the goal-5 plays
`.git/openloop-evidence/ux/M5-1223-0809-re-check-the-password-play/` and
`…/M7-1223-1425-re-check-the-Brain-section/` (their verdicts are in NOTES.md).
Steps labelled outcome N cover GOAL.md's "Success looks like" item N.

1. Build and version (the README's install): `go build -o openemergence
   ./cmd/openemergence` prints nothing; `./openemergence --version` prints
   `0.5.0` (fresh-clone proof).
2. Write the rules: `./openemergence rules > rules.json` writes the 13 game
   numbers with name/unit/default/min/max (fresh-clone proof: 13 rules;
   G5M3.txt: "rules prints 13 game numbers with name/unit/default/min/max").
   Set `carry_cap` to 999 in the file and run
   `./openemergence run --seed 1 --ticks 5 --rules rules.json` — it is
   refused with `rule carry_cap: value 999 outside 1..50`, exit 2 (my run
   today); with an in-range value the same run completes (`survivors: 20`,
   my run today).
3. Start the village (the README's run): `./openemergence serve --seed 42
   --port 8080` prints

       seed 42
       open http://localhost:8080

   (fresh-clone proof — 8080 was taken there, so it used 8976; the README
   says any free port works). Open that URL: the 64×64 map with the
   village's storehouse and field, 20 named villagers, the **village panel**
   (fresh-clone proof's /api/state: `villagers 20`, village `food 20 · wood
   10 · stone 0 · fish 0`) and the **villager list** — one row per villager
   with name, job, action and hunger/energy/health bars (goal-4 play shot
   `M8-1222-0103` 01-start.png; the layout has not changed since). Click a
   villager: the selected panel shows its needs, day plan, last decisions,
   memories and friends/rivals.
4. Play with it (outcome 1): the **admin panel** sits beside the map (a tab
   on a phone). In **World**, add food — the storehouse goes 20→40 and the
   feed shows `admin: added 20 food` (browser-click evidence G5M2b.txt:
   "food 20->40, wood 10->30, stone 0->20, fish 0->20, villagers 20->21,
   rain true, 7 admin: lines"; play shot `M5-1223-0809`
   03-admin-added-food.png). In **Rules**, change `carry_cap` — the row is
   marked changed and one button resets it to the default (G5M2.txt:
   "carry_cap changed=true then reset to its default 10; both logged"). Add
   a villager and make it rain (G5M2b.txt: "villagers 20->21, rain true").
   Start a **new world** with seed 7 and 5 villagers (G5M2.txt: "new world:
   seed 7, 5 villagers, rule carry_cap overridden to 1 and marked changed").
   Each action shows up on the map and as an `admin: …` feed line, so a
   watcher can tell it from the village's own work.
5. Watchers can't touch it (outcome 2): stop the server (step 10) and start
   it with a password:

       OPENEMERGENCE_ADMIN_PASSWORD=hunter2 ./openemergence serve --seed 42 --port 8080

   The page now carries the login form (re-check play `M5-1223-0809`
   01-start.txt: `pw_inputs=1 login_refs=1`), and every request that changes
   something is refused without it: pause/speed/rain/save and all admin
   actions answer 401, wrong passwords are slowed to 429 after three in a
   minute, and the right password sets an HttpOnly, SameSite=Strict cookie
   after which everything works (G5M4.txt: "every mutating request is 401
   without the login (pause/speed/rain/save/admin)", "wrong passwords slowed
   (401 401 401 429 429)", "login sets an HttpOnly+SameSite cookie, pause
   works after it (200)"). On an address other machines can reach without a
   password the server serves the watching page only and logs `watch-only`
   (G5M4.txt: "pause 403 on a non-loopback address without a password, log
   says watch-only").
6. AI and stub side by side (outcomes 3 and 4): start the fake model server
   (never a real model) in one terminal:

       python3 checks/g5fake.py 8123 checks/fixtures/g5m6.json &

   then `./openemergence compare --llm http://127.0.0.1:8123/v1 --model fake
   --seeds 1-2 --ticks 720` prints (my run today):

       compare: seeds 1-2, 720 ticks each, safety-net on
       seed 1: stub alive=20 starved=0 starved_in_store=0 houses=0 births=0 asks=574 failed=0 | model alive=18 starved=2 starved_in_store=1 houses=0 births=0 asks=1611 failed=0
       seed 2: stub alive=18 starved=2 starved_in_store=2 houses=0 births=0 asks=537 failed=0 | model alive=15 starved=5 starved_in_store=4 houses=0 births=0 asks=1524 failed=0

   — both columns per seed, and the header says which `--safety-net` setting
   ran (`--safety-net off` prints `safety-net off`). In the running page's
   **Brain** section, switch the whole village to the model (or one selected
   villager): the feed says `admin: brain: the whole village runs on the
   model (switched from the panel)` and the section shows the model, average
   reply time, failures and the last prompt/answer (re-check play
   `M7-1223-1425` 03-feed.txt; G5M5.txt: "village and villager 2 switch
   (model -> stub, per_villager[2]=stub), fields model/avg_reply_ms/
   failures/last_prompt/last_answer/per_villager present"). The model is
   told its villager's hunger, energy, health, carried food, the nearest food
   with its distance, the village stock and the days it lasts, and the
   allowed actions (G5M6.txt: "the prompt carries
   hunger/energy/health/carry/distance/stock/days/actions"); no rule corrects
   its choice except the **safety net** — on by default, `--safety-net off`
   lets a villager starve through its own choices, and the net on holds the
   same fixture at ≥15 survivors (G5M6.txt: "net off: self-inflicted
   starvation; net on: the same fixture holds the T2 floor (survivors 17 >=
   15)").
7. It runs in a container (outcome 5): `docker build -t openemergence .`
   then `docker run --rm -p 8080:8080 openemergence` — the image runs as a
   non-root user, `curl http://localhost:8080/healthz` answers `ok`, and
   replacing the container continues the village from its last autosave on
   the mounted volume. There is no Docker daemon on the dev box, so these
   legs are proven headlessly (G5M7.txt: "/healthz answers 200 ok", "the
   Dockerfile carries a non-root USER", "autosave -> resume: the tick
   continues past the autosave (autosave 37, resumed tick 41)").
8. It fits a swarm (outcome 6): `docker stack config -c deploy/stack.yml`
   validates the example stack — one replica, a named volume for the saves,
   the password as a Docker secret, a `/healthz` health check, memory and
   CPU limits and Traefik labels on an external network (G5M7.txt: "deploy/
   stack.yml validates with docker stack config (daemon-less)"). The README
   chapter **Running it in a swarm** walks through making the secret, setting
   the `OE_*` variables, deploying, updating and going back a version.
9. Goal 4's outcomes still hold (outcome 7): `sh checks/G4M8.sh` →
   G4M8.txt: "replay exact on the serve save, tampered save exits 1, save
   rides buildings/job, map 64x64" PASS, and "VERSION 0.5.0 + CHANGELOG
   ## 0.5.0 + local release build prints 0.5.0 (no tag pushed)".
10. Quit: Ctrl+C in the serve terminal stops the server — the port stops
    accepting connections (fresh-clone proof: "port closed after stop").
    Headless `run` and `compare` exit by themselves; kill the fake model
    server with the PID you saved when you started it.