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
- **The M6b rung-2 zero-`starved` leg is a false premise; the item and
  G5M6.sh's matching leg are rewritten to the T2-floor rescue** (2026-12-23,
  lead, ruling on the `[disputed]` note): GOAL outcome 4 bounds the net to
  "sends a starving villager to food it can reach" and the tree's own pinned
  tests enforce that boundary — the only config family that reached zero
  starved (24/24, FARM_CAP 104–118 × PREV_D 6–8) corrects a t1 hunger-20
  choice and is verify-RED on TestPlanSurface/TestFastFakeShare/
  TestSourceMarkFeedLines/TestM7PanelCarriesModelReason (wiki [[State of M6]]
  obs 1); the GOAL-faithful net floors at 1–2 starved (survivors 18–19) across
  ~200 swept configs on both paths (obs 2), the world starves without any
  model (stub seed-1 1440: 18 alive, Tomas/Rosa starved with 23–27 food in
  store — T2 allows deaths-with-cause) and food balance is GOAL.md's goal-6
  non-goal (L45), so zero `starved` in a 1440-tick fixture run cannot pass on
  a GOAL-correct product. ACCEPTANCE M6's own check never asked for zero (its
  legs: the net-off run reproduces a self-inflicted starvation the stub would
  not; the prompt fields) — the zero leg was PLAN-side overreach. The rewritten
  item demands what the goal can mean: the net sends the starving to reachable
  food (unit-gated, boundary kept) and the net-on fixture run holds the T2
  floor ≥15, the same discriminator the M6b rewrite ruling above names. The
  M6-complete item rewrites G5M6.sh's zero leg (lines 66–67) to that
  discriminator in its increment; sessions must not re-tune for zero.

## Ladder

- [!] M6 AI decides, net optional, complete: rework the M6 fixture/yardstick area as a whole — `checks/G5M6.sh` plus the safety-net wiring of `run`/`compare`/g5fake — so one green gate proves the whole behaviour: with `checks/fixtures/g5m6.json`, the net-off fixture model run reproduces a self-inflicted starvation the stub would not (log carries `died (starved)` and M6a's prompt fields), the net-on run holds the T2 floor of ≥15 survivors per the rung-2 ruling (never zero-starved), and `compare` reports the `--safety-net` setting; the G5M6.sh net-on leg uses that T2-floor discriminator instead of the false `die "the net-on run starved a villager"` line, every other leg stays, and `./verify.sh` passes with the rewritten gate (check: `sh checks/G5M6.sh`)
- [x] [ux] re-check: the Brain section of the running panel offers the village and selected-villager stub↔model switches and the live model numbers (shown by: panel Brain section had no controls and the stale "arrives with the brain milestone" note while the feed and /api/state said model — 02-admin-open.png / 03-brain-section.png; served HTML and live DOM agree the section is empty)
- [x] M7a The container runs headless-proof: GET /healthz answers 200 ok, the Dockerfile carries a non-root USER (built with CGO_ENABLED=0 go build on a copy per LESSONS — no daemon here), and the village goes on from its last autosave on the mounted volume (proved as serve --autosave then serve --resume: the tick continues past the autosave, measured against the autosave file's tick) (check: `go build -o /tmp/opencode/oe-g5m7a ./cmd/openemergence && grep -qE '^USER ' Dockerfile && rm -rf /tmp/opencode/oe-g5m7a-auto && ( /tmp/opencode/oe-g5m7a serve --seed 1 --port 8978 --day 4s --autosave /tmp/opencode/oe-g5m7a-auto >/tmp/opencode/oe-g5m7a.log 2>&1 & echo $! >/tmp/opencode/oe-g5m7a.pid ); i=0; until curl -sf http://localhost:8978/api/state >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; tail -3 /tmp/opencode/oe-g5m7a.log; exit 1; fi; sleep 0.2; done; curl -sf http://localhost:8978/healthz | grep -qi ok; i=0; until ls /tmp/opencode/oe-g5m7a-auto/*.json >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 120 ]; then kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; exit 1; fi; sleep 0.5; done; AT=$(basename "$(ls /tmp/opencode/oe-g5m7a-auto/*.json | head -1)" .json | sed 's/.*-//; s/^0*//'); kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; sleep 1; ( /tmp/opencode/oe-g5m7a serve --seed 1 --port 8978 --resume /tmp/opencode/oe-g5m7a-auto >/tmp/opencode/oe-g5m7a2.log 2>&1 & echo $! >/tmp/opencode/oe-g5m7a.pid ); i=0; until curl -sf http://localhost:8978/api/state >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; tail -3 /tmp/opencode/oe-g5m7a2.log; exit 1; fi; sleep 0.2; done; sleep 2; t=$(curl -sf http://localhost:8978/api/state | jq '.tick'); kill "$(cat /tmp/opencode/oe-g5m7a.pid)" 2>/dev/null; [ "$t" -ge "$AT" ] && [ "$t" -gt 0 ]`)
- [x] M7 It fits a swarm: deploy/stack.yml — one replica, a named volume for the saves, the password as a Docker secret, a health check, memory and CPU limits, Traefik labels on an external network, host name/network/image version/model address as variables with example.com examples, and the single-village note (check: `sh checks/G5M7.sh`)
- [x] [devops] CI and release pipeline for 0.5.0: ci.yml runs verify.sh plus the named goal-5 gates (no yardstick paths); release.yml on a v* tag publishes the linux x86_64 binary as a GitHub Release with the CHANGELOG section as notes and the image ghcr.io/<owner>/<repository> tagged with the version; build works from a fresh clone; versioning stays the root VERSION manifest (release proven locally per the ruling — no tag is pushed here) (check: `python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml && grep -q 'action-gh-release' .github/workflows/release.yml && grep -q 'ghcr.io' .github/workflows/release.yml && rm -rf /tmp/opencode/oe-fresh-g5 && git clone -q . /tmp/opencode/oe-fresh-g5 && (cd /tmp/opencode/oe-fresh-g5 && go build -o oe ./cmd/openemergence && ./oe --version | grep -qxF "$(cat VERSION)")`)
- [x] M8 Release artifacts proven locally: VERSION bumped to 0.5.0 with the pins re-recorded in the same increment (m7_version_test.go, checks/M7.sh, checks/G3M8.sh), the local build prints 0.5.0, the README carries chapters on the admin panel, on compare and on running it in a swarm (making the secret, setting the variables, deploying, updating, going back a version), and no real hostnames/secrets in the repo (examples only) (check: `sh checks/G5M8.sh`)
- [x] fix (1/2) model key in the client: internal/llm/llm.go `HTTPClient.chat()` (llm.go:647, request built at :683 where only Content-Type is set) reads `OPENEMERGENCE_LLM_KEY` and, when set, adds `Authorization: Bearer <key>` to every chat request; unset means no header, so every existing fake-model gate runs unchanged. The key never leaks: no HTTPClient error string, world state, feed line or page byte carries the key value (GOAL.md L28). TDD red-first unit test in internal/llm: an httptest server asserts the Authorization header when the env is set and its absence when unset, and the error path asserts the key is absent from the error text. (check: `go build -o /tmp/opencode/oe-llmkey ./cmd/openemergence && go test ./internal/llm/ -run TestLLMKeyHeader -count=1 && go test ./internal/llm/ -count=1`)
- [x] fix (2/2) keyed live proof + docs: checks/g5fake.py gains an opt-in key mode (e.g. `--require-key KEY`, default off so every existing G5M gate is unchanged): when on, a request whose Authorization header is missing or not `Bearer KEY` gets 401 and the fake prints `oe-fake: auth ok` / `oe-fake: auth missing` per request. Live proof: a fresh binary with `OPENEMERGENCE_LLM_KEY` set completes a run against the key-requiring fake (fake log carries `auth ok`), the same run without the env is refused (`auth missing`, model failures counted, run survives), and the secret string appears in no run log; README's model chapter documents `OPENEMERGENCE_LLM_KEY` (key from that env, never in page/log/save/feed) — the docs leg QA found missing. (check: `go build -o /tmp/opencode/oe-keylive ./cmd/openemergence && grep -q OPENEMERGENCE_LLM_KEY README.md && rm -f /tmp/opencode/oe-keylive.log /tmp/opencode/oe-keylive-fake.log; ( python3 checks/g5fake.py 8996 checks/fixtures/g5m5.json --require-key s3cret >/tmp/opencode/oe-keylive-fake.log 2>&1 & echo $! >/tmp/opencode/oe-keylive-fake.pid ); i=0; until curl -sf http://localhost:8996/ >/dev/null 2>&1; do i=$((i+1)); if [ "$i" -ge 50 ]; then kill "$(cat /tmp/opencode/oe-keylive-fake.pid)" 2>/dev/null; exit 1; fi; sleep 0.2; done; OPENEMERGENCE_LLM_KEY=s3cret /tmp/opencode/oe-keylive run --seed 1 --ticks 60 --llm http://localhost:8996/v1 --model fake >/tmp/opencode/oe-keylive.log 2>&1; rc=$?; /tmp/opencode/oe-keylive run --seed 1 --ticks 60 --llm http://localhost:8996/v1 --model fake >/tmp/opencode/oe-keylive-nokey.log 2>&1; kill "$(cat /tmp/opencode/oe-keylive-fake.pid)" 2>/dev/null; [ "$rc" -eq 0 ] && grep -q 'auth ok' /tmp/opencode/oe-keylive-fake.log && grep -q 'auth missing' /tmp/opencode/oe-keylive-fake.log && ! grep -q s3cret /tmp/opencode/oe-keylive.log /tmp/opencode/oe-keylive-nokey.log`)
- [x] [devops] Release prep reworked as a whole (release-docs area took several fix items — QA reopen over OPENEMERGENCE_LLM_KEY, fix (1/2), fix (2/2) — all landed green, so this milestone re-verifies the entire area at once): README.md covers every user-facing feature GOAL.md names (serve/panel/compare/rules/safety-net/swarm and the `OPENEMERGENCE_LLM_KEY` model-key chapter shipped by fix (2/2)); CHANGELOG.md carries a `## 0.5.0` section newer than the last release; ARCHITECTURE.md and TRY-IT.md match the shipped code; and the release is proven locally per the standing ruling — both workflow files parse and a fresh-clone build prints the VERSION manifest's version — no tag is pushed here (a person pushes v0.5.0 after this goal); record that ruling in the increment's evidence (check: `python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml && grep -q "^## $(cat VERSION)" CHANGELOG.md && rm -rf /tmp/opencode/oe-relprep && git clone -q . /tmp/opencode/oe-relprep && (cd /tmp/opencode/oe-relprep && go build -o oe ./cmd/openemergence && ./oe --version | grep -qxF "$(cat VERSION)")`)
- [ ] M9 [ux] Release play: a fresh tester, blind to the author's notes, installs the product the way the README says and uses it like a first-time person (for a game: plays it), and judges whether it is what such a person expects
- [ ] fix: on the password-protected page the logged-out watcher's Pause/Play button must not flip to the paused label when the change is refused — disable the pause, speed, rain and save controls (title "log in to change") until an admin session exists, so a refused change never looks like it happened (check: `( go build -o /tmp/opencode/oe-fixchk ./cmd/openemergence && OPENEMERGENCE_ADMIN_PASSWORD=s3cret /tmp/opencode/oe-fixchk serve --seed 4 --port 8982 >/tmp/opencode/fixchk.log 2>&1 & p=$!; i=0; until curl -sf -o /dev/null http://localhost:8982/api/state 2>/dev/null; do i=$((i+1)); if [ $i -ge 50 ]; then kill $p 2>/dev/null; exit 1; fi; sleep 0.2; done; ~/.local/bin/chrome-headless-shell --headless --no-sandbox --disable-gpu --dump-dom http://localhost:8982/ 2>/dev/null | grep -q 'id="pause"[^>]*disabled'; rc=$?; kill $p 2>/dev/null; exit $rc )`)
- [ ] [ux] re-check: logged-out Pause on the password server — evidence 07/08: with a password set the button flips to "Play" while /api/state keeps ticking and no login-required message appears
