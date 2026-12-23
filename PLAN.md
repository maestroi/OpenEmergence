# PLAN — goal 5, "a village you can play with"

The product: one Go process (`openemergence serve`) that runs the village and serves an in-browser
**admin panel** (rules, world, brain, saves) beside the map; a `rules` command that writes the game
numbers; a `compare` command that plays the same worlds with the stub and a model side by side; and
a container that fits a swarm. The walking skeleton is the thinnest path through every module in
ARCHITECTURE.md — `serve` (cmd) → sim world → stub brain (llm) → embedded `web/` page in the
browser, version from `version.go` — and the MVP is the owner really playing with the village from
the panel (ACCEPTANCE M1–M2). After that the ladder deepens correctness and completeness
(M3–M6), then container/swarm (M7), then release proof (M8), polish last.

## Conventions for every check

- Checks are `/bin/sh`, pass `sh -n`, and are recorded byte-identically in CHECKS.md.
- Each check builds its own binary under `/tmp/opencode`, starts what it needs on its own port,
  polls instead of sleeping blindly, kills what it started by the PID it saved, and exits 0 exactly
  when the milestone is met. Artifacts in `/tmp/opencode`, evidence in
  `$(git rev-parse --git-dir)/openloop-evidence/`.
- Never a real model: the fake OpenAI-compatible server `checks/g5fake.py` (built by the scaffold
  item from `checks/fixtures/g5m*.json`) is the only model any check talks to.
- No check may need a person's action. No check re-runs another item's recorded check command or an
  earlier goal's yardstick: the `checks/G5M*.sh` scripts are the scaffold item's deliverable and
  each milestone's own yardstick (run only by that milestone's completing item); rung checks are
  narrower probes of what the rung adds. The DONE gate re-runs everything at the end.
- `[ux]` items carry no shell check: a tester's blind play in the real frontend is the check.
- Rebuild the gitignored root binary before any `./openemergence ...` use; checks above build their
  own `/tmp/opencode` binaries so a stale root binary can never fake a pass.

## Contract additions the checks grep (pinned here, built by the items below)

- Admin API (cmd, under the world mutex): `POST /api/admin/login` `{"password"}` → 200 +
  `Set-Cookie: oe_admin=<token>; HttpOnly; SameSite=Strict; Path=/` (wrong → 401, and 429 once 3
  failures in 60 s from one IP); `POST /api/admin/logout`; `GET /api/admin/rules` →
  `{"rules":[{"name","unit","default","min","max","value","changed"}]}`; `POST /api/admin/rules`
  `{"name","value"}` (400 `rule <name>: value <v> outside <min>..<max>` / unknown name → 400 naming
  it); `POST /api/admin/rules/reset`; `POST /api/admin/storehouse` `{"kind","amount"}`;
  `POST /api/admin/villager` `{"action":"add|feed|wake","id"}`; `POST /api/admin/rain`;
  `POST /api/admin/world` `{"seed","villagers","rules"}`; `POST /api/admin/brain` `{"mode","id"}`;
  `GET/POST /api/admin/saves` (list, `{"name"}` save), `POST /api/admin/saves/load`,
  `GET /api/admin/saves/download?name=`. Every panel action appends a feed line `admin: …`
  (`admin: added 20 food`).
- Auth: `--admin-password-file FILE` / `OPENEMERGENCE_ADMIN_PASSWORD`; with a password set every
  mutating request (pause/play/speed/rain/save and all `/api/admin/*`) is 401 without the session
  cookie; serve binds 127.0.0.1 by default (`--addr HOST` to bind elsewhere); no password on a
  non-loopback address → watch-only (mutating 403) and a startup log line containing `watch-only`.
- Rules: `openemergence rules` prints `{"rules":[{name,unit,default,min,max}]}`; `--rules FILE`
  (run, serve, panel new world) takes the same document with `value` per entry; unknown name or
  out-of-range value refused with a clear message naming the rule and bound; rules changed in the
  panel count from the next tick; admin changes ride the save (god log) and the state hash, a world
  touched by an admin is marked in its metrics, and `compare` never uses such a world.
- `openemergence compare --llm URL --model NAME --seeds 1-5 --ticks 1440 [--safety-net on|off]`
  prints a header and one row per seed starting `seed N:` carrying both `stub` and `model` columns:
  alive, starved, starved-while-food-in-store, houses, births, questions asked, answers failed, and
  a line saying which safety-net setting ran. `--safety-net off` also on run/serve; default on.
- `/api/state` gains `brain:{mode,model,avg_reply_ms,failures,last_prompt,last_answer,per_villager}`.
  The model prompt carries the words hunger, energy, health, carry (carried food), nearest food +
  distance, village stock + days it lasts, and the allowed actions.
- `GET /healthz` → 200 `ok`. `deploy/stack.yml`: 1 replica, named volume, password as secret,
  healthcheck, mem/CPU limits, Traefik labels on an external network, host/network/image-version/
  model-address variables with `example.com` examples, single-village note.

## Rulings (recorded)

- **Release is proven locally, never by a human act.** GOAL's "release on tag v0.5.0" and the
  image publish are human acts (a person merges/tags); a check that needed a pushed tag could never
  pass. The devops pipeline item and M8 therefore prove: workflow files exist and parse, the
  release workflow carries the GitHub Release + `ghcr.io` steps, a fresh-clone build prints the
  manifest version, and CHANGELOG/README carry the 0.5.0 content. ACCEPTANCE M8's CHANGELOG leg is
  proven by the release-prep item's mandated check (no two items share a check), so `G5M8.sh`
  omits it; `G5M3.sh` carries the identity leg only, the refusal leg being M3b's check.
- **No Docker daemon on this box** (`docker info` rc 1): M7 proves the container headlessly —
  `docker stack config -c deploy/stack.yml` (works daemon-less, verified rc 0), `/healthz`,
  autosave→resume continuity, and a non-root `USER` in the Dockerfile (built with
  `CGO_ENABLED=0 go build` on a copy per LESSONS). No check claims a `docker run` it did not make.
- **[ux] play is the check**: the owner/password/AI plays have no shell command; the tester's blind
  session in the real browser is what passes or fails them.
- **The checks scaffold is not `[devops]` work** (2026-12-22, after attempt 1 was rejected:
  "DevOps may not change source, tests or verify.sh, but changed checks/g5fake.py"): the fake model
  is source and the yardsticks are tests, and the goal-1 precedent applies (goals/01 PLAN: a
  `[code]` item wires the source before the plumbing item), so the scaffold splits into a `[code]`
  fake-model item and a `[checks]` yardstick item; no `[devops]` item may touch `checks/`.
- **Ladder items are plain `- [ ]` lines** (2026-12-22, lead): the bootstrap wrote every item as a
  numbered, backtick-wrapped line (`1. `- [ ] …``), which the loop's item parser does not see — three
  lead runs reported "plan exhausted" with all 27 milestones still open and no session could ever
  start the work. Converted to the canonical `- [ ]` format: same 27 items, same order, same checks,
  nothing added, merged or dropped. New items must use the plain format.
- **The scaffold check's red control is point-in-time; re-recorded without it**
  (2026-12-23, lead run): the `[checks]` yardsticks item's check ended
  `! sh checks/G5M1.sh` (the 2026-12-22 strengthening ruling), true only while
  M1 was open; M1 closed green and the check fails on this tree (observed:
  `G5M1.sh: PASS (all checks)` → rc 1), so the DONE gate would fail on it. Same
  shape as goal-2's retired `plan [checks] The yardstick before the work` bullet
  (CHECKS.md: "its check demands `! sh checks/M2.sh` … can never hold on the
  correct product"). The re-verify item above M2b re-records the check as
  existence + parse + CHECKS.md recording; the red→green proof lives in the
  ladder (each G5M yardstick red until its milestone, green at close), never in
  a re-checkable `!` leg. The strengthening ruling is superseded; no red control
  may be baked into a closed item's check again.

## Ladder

- [x] M3b run and serve take a rules file: --rules FILE on run and serve applies the set; an unknown name is refused naming it, a value out of range is refused naming the rule and its bound, both exit non-zero; a valid file runs (check: `go build -o /tmp/opencode/oe-g5m3b ./cmd/openemergence && /tmp/opencode/oe-g5m3b rules >/tmp/opencode/oe-g5m3b-good.json && printf '{"rules":[{"name":"__nope__","value":1}]}' >/tmp/opencode/oe-g5m3b-unknown.json && jq '{rules:[{name:.rules[0].name,value:(.rules[0].max+1)}]}' /tmp/opencode/oe-g5m3b-good.json >/tmp/opencode/oe-g5m3b-range.json && ! /tmp/opencode/oe-g5m3b run --seed 1 --ticks 5 --rules /tmp/opencode/oe-g5m3b-unknown.json 2>/tmp/opencode/oe-g5m3b-u.log && grep -q "__nope__" /tmp/opencode/oe-g5m3b-u.log && ! /tmp/opencode/oe-g5m3b run --seed 1 --ticks 5 --rules /tmp/opencode/oe-g5m3b-range.json 2>/tmp/opencode/oe-g5m3b-r.log && grep -q "outside" /tmp/opencode/oe-g5m3b-r.log && grep -q "$(jq -r '.rules[0].name' /tmp/opencode/oe-g5m3b-good.json)" /tmp/opencode/oe-g5m3b-r.log && /tmp/opencode/oe-g5m3b run --seed 1 --ticks 5 --rules /tmp/opencode/oe-g5m3b-good.json | grep -q "^survivors:"`)
- [x] M3 Rules file round-trips, complete: a valid file (the printed defaults) replays identically — the world it produces has the same state hash as the plain run — and serve --rules serves it (check: `sh checks/G5M3.sh`)
- [x] M4a Watchers can't touch it — login and session: with --admin-password-file every mutating request (pause included) is refused 401 without the login, a wrong password is refused, the right one sets a session cookie that is HttpOnly and SameSite (scripts can't read it, other sites can't use it), and the request works after login with the cookie (check: `go build -o /tmp/opencode/oe-g5m4a ./cmd/openemergence && printf 'hunter2' >/tmp/opencode/oe-g5m4a.pw && ( /tmp/opencode/oe-g5m4a serve --seed 1 --port 8969 --admin-password-file /tmp/opencode/oe-g5m4a.pw >/tmp/opencode/oe-g5m4a.log 2>&1 & echo $! >/tmp/opencode/oe-g5m4a.pid ); i=0; until curl -sf http://localhost:8969/api/state >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m4a.pid)" 2>/dev/null; exit 1; fi; sleep 0.2; done; p=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8969/api/pause); w=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8969/api/admin/login -d '{"password":"wrong"}'); h=$(curl -si -X POST http://localhost:8969/api/admin/login -d '{"password":"hunter2"}' | tr -d '\r'); ck=$(printf '%s' "$h" | grep -i '^set-cookie:' | sed 's/^[^:]*: //; s/;.*//'); g=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8969/api/pause -H "Cookie: $ck"); rc=$?; kill "$(cat /tmp/opencode/oe-g5m4a.pid)" 2>/dev/null; [ "$p" = "401" ] && [ "$w" = "401" ] && printf '%s' "$h" | grep -qi 'httponly' && printf '%s' "$h" | grep -qi 'samesite' && [ -n "$ck" ] && [ "$g" = "200" ] && [ "$rc" -eq 0 ]`)
- [x] M4b Wrong passwords slowed and watch-only fallback: after repeated wrong passwords the login answers 429; started on a non-loopback address without a password it serves the watching page only, refuses every mutating request (403) and says watch-only in the log; the default loopback serve without a password stays fully usable (check: `go build -o /tmp/opencode/oe-g5m4b ./cmd/openemergence && printf 'hunter2' >/tmp/opencode/oe-g5m4b.pw && ( /tmp/opencode/oe-g5m4b serve --seed 1 --port 8970 --addr 0.0.0.0 >/tmp/opencode/oe-g5m4b-a.log 2>&1 & echo $! >/tmp/opencode/oe-g5m4b-a.pid ); ( /tmp/opencode/oe-g5m4b serve --seed 1 --port 8971 >/tmp/opencode/oe-g5m4b-b.log 2>&1 & echo $! >/tmp/opencode/oe-g5m4b-b.pid ); ( /tmp/opencode/oe-g5m4b serve --seed 1 --port 8972 --admin-password-file /tmp/opencode/oe-g5m4b.pw >/tmp/opencode/oe-g5m4b-c.log 2>&1 & echo $! >/tmp/opencode/oe-g5m4b-c.pid ); i=0; until curl -sf http://localhost:8970/api/state >/dev/null 2>&1 && curl -sf http://localhost:8971/api/state >/dev/null 2>&1 && curl -sf http://localhost:8972/api/state >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m4b-a.pid)" "$(cat /tmp/opencode/oe-g5m4b-b.pid)" "$(cat /tmp/opencode/oe-g5m4b-c.pid)" 2>/dev/null; exit 1; fi; sleep 0.2; done; a=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8970/api/pause); b=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8971/api/pause); c4=$(for k in 1 2 3 4 5; do curl -s -o /dev/null -w '%{http_code} ' -X POST http://localhost:8972/api/admin/login -d '{"password":"wrong"}'; done); kill "$(cat /tmp/opencode/oe-g5m4b-a.pid)" "$(cat /tmp/opencode/oe-g5m4b-b.pid)" "$(cat /tmp/opencode/oe-g5m4b-c.pid)" 2>/dev/null; grep -qi "watch-only" /tmp/opencode/oe-g5m4b-a.log && [ "$a" = "403" ] && [ "$b" = "200" ] && printf '%s' "$c4" | grep -q "429"`)
- [x] M4 Watchers can't touch it, complete: with a password every mutating request — pause, speed, rain and save too — is refused without the login, works after it, wrong passwords are slowed, and the watch-only fallback says so (check: `sh checks/G5M4.sh`)
- [ ] [ux] Password play: a tester sets an admin password, watches from one browser and admin-logs-in from another (and tries a wrong password by hand), and judges whether watching and changing feel right — watchers refused, admin works, slowdown noticeable, watch-only page honest; the play is the check
- [ ] M5a The compare command: openemergence compare --llm URL --model NAME --seeds 1-5 --ticks 1440 plays the same worlds with the stub and with the model and prints both columns per seed — alive, starved, starved-while-food-in-store, houses, births, questions asked, answers failed (check: `go build -o /tmp/opencode/oe-g5m5a ./cmd/openemergence && ( python3 checks/g5fake.py 8982 checks/fixtures/g5m5.json >/tmp/opencode/oe-g5m5a-fake.log 2>&1 & echo $! >/tmp/opencode/oe-g5m5a-fake.pid ); i=0; until curl -sf http://localhost:8982/ >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m5a-fake.pid)" 2>/dev/null; exit 1; fi; sleep 0.2; done; /tmp/opencode/oe-g5m5a compare --llm http://localhost:8982/v1 --model fake --seeds 1-5 --ticks 1440 >/tmp/opencode/oe-g5m5a.out 2>&1; rc=$?; kill "$(cat /tmp/opencode/oe-g5m5a-fake.pid)" 2>/dev/null; test "$rc" -eq 0 && test "$(grep -c '^seed ' /tmp/opencode/oe-g5m5a.out)" -eq 5 && grep -q 'stub' /tmp/opencode/oe-g5m5a.out && grep -q 'model' /tmp/opencode/oe-g5m5a.out && grep -Eq 'alive=.*starved=.*houses=.*births=' /tmp/opencode/oe-g5m5a.out`)
- [ ] M5b Brain panel: switch the whole village between stub and model while running, or give one selected villager the model while the others keep the stub; the panel shows the model, how long answers take, how many failed, and what the selected villager was told and answered (/api/state brain fields) (check: `go build -o /tmp/opencode/oe-g5m5b ./cmd/openemergence && ( python3 checks/g5fake.py 8984 checks/fixtures/g5m5.json >/tmp/opencode/oe-g5m5b-fake.log 2>&1 & echo $! >/tmp/opencode/oe-g5m5b-fake.pid ); ( /tmp/opencode/oe-g5m5b serve --seed 1 --port 8973 --llm http://localhost:8984/v1 --model fake >/tmp/opencode/oe-g5m5b.log 2>&1 & echo $! >/tmp/opencode/oe-g5m5b.pid ); i=0; until curl -sf http://localhost:8973/api/state >/dev/null 2>&1 && curl -sf http://localhost:8984/ >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m5b.pid)" "$(cat /tmp/opencode/oe-g5m5b-fake.pid)" 2>/dev/null; exit 1; fi; sleep 0.2; done; curl -sf -X POST http://localhost:8973/api/admin/brain -d '{"mode":"model"}' >/dev/null && m1=$(curl -sf http://localhost:8973/api/state | jq -r '.brain.mode') && curl -sf -X POST http://localhost:8973/api/admin/brain -d '{"mode":"stub","id":2}' >/dev/null && pv=$(curl -sf http://localhost:8973/api/state | jq -r '.brain.per_villager["2"]') && curl -sf -X POST http://localhost:8973/api/admin/brain -d '{"mode":"stub"}' >/dev/null && m2=$(curl -sf http://localhost:8973/api/state | jq -r '.brain.mode') && st=$(curl -sf http://localhost:8973/api/state | jq -e 'has("model") and has("avg_reply_ms") and has("failures") and has("last_prompt") and has("last_answer")' >/dev/null && echo ok); rc=$?; kill "$(cat /tmp/opencode/oe-g5m5b.pid)" "$(cat /tmp/opencode/oe-g5m5b-fake.pid)" 2>/dev/null; [ "$m1" = "model" ] && [ "$pv" = "stub" ] && [ "$m2" = "stub" ] && [ "$st" = "ok" ] && [ "$rc" -eq 0 ]`)
- [ ] M5 Stub and model side by side, complete: the Brain panel switches the village and a single villager while the village runs and shows the live numbers, and compare prints both columns for every seed against the fixture fake (check: `sh checks/G5M5.sh`)
- [ ] M6a The AI is told its world: the prompt carries the villager's hunger, energy and health, the food it carries, the nearest food it knows of with the distance, the village's stock and how many days it lasts, and what it may do — no rule corrects the choice (check: `go build -o /tmp/opencode/oe-g5m6a ./cmd/openemergence && ( python3 checks/g5fake.py 8983 checks/fixtures/g5m5.json --capture /tmp/opencode/oe-g5m6a-prompt.json >/tmp/opencode/oe-g5m6a-fake.log 2>&1 & echo $! >/tmp/opencode/oe-g5m6a-fake.pid ); i=0; until curl -sf http://localhost:8983/ >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m6a-fake.pid)" 2>/dev/null; exit 1; fi; sleep 0.2; done; /tmp/opencode/oe-g5m6a run --seed 1 --ticks 200 --llm http://localhost:8983/v1 --model fake >/tmp/opencode/oe-g5m6a-run.log 2>&1; rc=$?; kill "$(cat /tmp/opencode/oe-g5m6a-fake.pid)" 2>/dev/null; test "$rc" -eq 0 && test -s /tmp/opencode/oe-g5m6a-prompt.json && grep -qi hunger /tmp/opencode/oe-g5m6a-prompt.json && grep -qi energy /tmp/opencode/oe-g5m6a-prompt.json && grep -qi health /tmp/opencode/oe-g5m6a-prompt.json && grep -qi carry /tmp/opencode/oe-g5m6a-prompt.json && grep -qi distance /tmp/opencode/oe-g5m6a-prompt.json && grep -qi stock /tmp/opencode/oe-g5m6a-prompt.json && grep -qi days /tmp/opencode/oe-g5m6a-prompt.json && grep -qi actions /tmp/opencode/oe-g5m6a-prompt.json`)
- [ ] M6b The safety net is optional: on by default a starving villager is sent to food it can reach; with --safety-net off a villager can starve through its own choices (the fixture model steers such a choice the stub would not make), and the stub village still holds the T2 floor (check: `go build -o /tmp/opencode/oe-g5m6b ./cmd/openemergence && ( python3 checks/g5fake.py 8987 checks/fixtures/g5m6.json >/tmp/opencode/oe-g5m6b-fake.log 2>&1 & echo $! >/tmp/opencode/oe-g5m6b-fake.pid ); i=0; until curl -sf http://localhost:8987/ >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m6b-fake.pid)" 2>/dev/null; exit 1; fi; sleep 0.2; done; /tmp/opencode/oe-g5m6b run --seed 1 --ticks 1440 --llm http://localhost:8987/v1 --model fake --safety-net off >/tmp/opencode/oe-g5m6b-off.log 2>&1; /tmp/opencode/oe-g5m6b run --seed 1 --ticks 1440 --llm http://localhost:8987/v1 --model fake >/tmp/opencode/oe-g5m6b-on.log 2>&1; /tmp/opencode/oe-g5m6b run --seed 1 --ticks 1440 >/tmp/opencode/oe-g5m6b-stub.log 2>&1; kill "$(cat /tmp/opencode/oe-g5m6b-fake.pid)" 2>/dev/null; grep -qi starved /tmp/opencode/oe-g5m6b-off.log && ! grep -qi starved /tmp/opencode/oe-g5m6b-on.log && sv=$(sed -n 's/^survivors: //p' /tmp/opencode/oe-g5m6b-stub.log) && [ "$sv" -ge 15 ]`)
- [ ] M6 AI decides, net optional, complete: the fixture model run with the net off reproduces a self-inflicted starvation the stub would not, the log shows the prompt fields, and compare reports the setting (check: `sh checks/G5M6.sh`)
- [ ] [ux] AI play: a tester runs compare against the fixture fake and flips the village and a single villager between stub and model in the running panel, and judges whether the AI-versus-stub story is legible and the switch feels safe; the play is the check
- [ ] M7a The container runs headless-proof: GET /healthz answers 200 ok, the Dockerfile carries a non-root USER (built with CGO_ENABLED=0 go build on a copy per LESSONS — no daemon here), and the village goes on from its last autosave on the mounted volume (proved as serve --autosave then serve --resume: the tick continues past the autosave, measured against the autosave file's tick) (check: `go build -o /tmp/opencode/oe-g5m7a ./cmd/openemergence && grep -qE '^USER ' Dockerfile && rm -rf /tmp/opencode/oe-g5m7a-auto && ( /tmp/opencode/oe-g5m7a serve --seed 1 --port 8978 --day 4s --autosave /tmp/opencode/oe-g5m7a-auto >/tmp/opencode/oe-g5m7a.log 2>&1 & echo $! >/tmp/opencode/oe-g5m7a.pid ); i=0; until curl -sf http://localhost:8978/api/state >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; tail -3 /tmp/opencode/oe-g5m7a.log; exit 1; fi; sleep 0.2; done; curl -sf http://localhost:8978/healthz | grep -qi ok; i=0; until ls /tmp/opencode/oe-g5m7a-auto/*.json >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 120 ]; then kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; exit 1; fi; sleep 0.5; done; AT=$(basename "$(ls /tmp/opencode/oe-g5m7a-auto/*.json | head -1)" .json | sed 's/.*-//; s/^0*//'); kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; sleep 1; ( /tmp/opencode/oe-g5m7a serve --seed 1 --port 8978 --resume /tmp/opencode/oe-g5m7a-auto >/tmp/opencode/oe-g5m7a2.log 2>&1 & echo $! >/tmp/opencode/oe-g5m7a.pid ); i=0; until curl -sf http://localhost:8978/api/state >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; tail -3 /tmp/opencode/oe-g5m7a2.log; exit 1; fi; sleep 0.2; done; sleep 2; t=$(curl -sf http://localhost:8978/api/state | jq '.tick'); kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; [ "$t" -ge "$AT" ] && [ "$t" -gt 0 ]`)
- [ ] M7 It fits a swarm: deploy/stack.yml — one replica, a named volume for the saves, the password as a Docker secret, a health check, memory and CPU limits, Traefik labels on an external network, host name/network/image version/model address as variables with example.com examples, and the single-village note (check: `sh checks/G5M7.sh`)
- [ ] [devops] CI and release pipeline for 0.5.0: ci.yml runs verify.sh plus the named goal-5 gates (no yardstick paths); release.yml on a v* tag publishes the linux x86_64 binary as a GitHub Release with the CHANGELOG section as notes and the image ghcr.io/<owner>/<repository> tagged with the version; build works from a fresh clone; versioning stays the root VERSION manifest (release proven locally per the ruling — no tag is pushed here) (check: `python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml && grep -q 'action-gh-release' .github/workflows/release.yml && grep -q 'ghcr.io' .github/workflows/release.yml && rm -rf /tmp/opencode/oe-fresh-g5 && git clone -q . /tmp/opencode/oe-fresh-g5 && (cd /tmp/opencode/oe-fresh-g5 && go build -o oe ./cmd/openemergence && ./oe --version | grep -qxF "$(cat VERSION)")`)
- [ ] M8 Release artifacts proven locally: VERSION bumped to 0.5.0 with the pins re-recorded in the same increment (m7_version_test.go, checks/M7.sh, checks/G3M8.sh), the local build prints 0.5.0, the README carries chapters on the admin panel, on compare and on running it in a swarm (making the secret, setting the variables, deploying, updating, going back a version), and no real hostnames/secrets in the repo (examples only) (check: `sh checks/G5M8.sh`)
- [ ] [devops] Release prep: README covers every user-facing feature of GOAL.md, CHANGELOG.md has this goal's section for a version newer than the last release, ARCHITECTURE.md and TRY-IT.md match the code (check: `grep -q "^## $(cat VERSION)" CHANGELOG.md`)
- [ ] M9 [ux] Release play: a fresh tester, blind to the author's notes, installs the product the way the README says and uses it like a first-time person (for a game: plays it), and judges whether it is what such a person expects
