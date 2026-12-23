# Docker and docs

- M8 delivered 2026-12-19: `Dockerfile` — two stages (golang:1.22-alpine builds
  the CGO-off static binary from `go.mod` + `VERSION`/`version.go`/`assets.go` +
  `cmd`/`internal`/`web` — the embed sources; alpine:3.20 runtime with
  `ENTRYPOINT ["openemergence"]` + `CMD ["serve"]`, EXPOSE 8080). README covers
  how to run, the page's controls, pointing at llama-server
  (`--llm http://HOST:PORT/v1 --model NAME`), the headless `run`/`replay`
  commands and the game rules; TRY-IT.md is the quickstart. **verified**
  (`sh checks/M8.sh` → exit 0: workflows parse with gofmt/vet/test/replay
  steps, `--version` == VERSION, Dockerfile runs serve, README carries llama +
  headless, TRY-IT.md exists, tree clean).
- Docker daemon is NOT available on this machine (`timeout 15 docker info` →
  fails), so the image build itself was never run here — only the Dockerfile's
  shape is proven. **verified** (command run; output in NOTES.md).
- ci.yml already ran the headless outcome-2 (`checks/M2.sh`) and outcome-4
  (`checks/M6.sh`) steps before this increment, so GOAL.md L41's CI list needs
  no addition (verify.sh = gofmt/vet/build/test incl. the httptest fake-server
  tests). **verified** (read `.github/workflows/ci.yml`).
- README notes the two bookkeeping gaps the [ux] plays found: `--help` is an
  unknown command (exit 2; usage only on bare no-args) and the root
  `./openemergence` is a gitignored local build that can go stale.
  **verified** (earlier play reports in NOTES.md).
- 2026-12-19 fix: ARCHITECTURE.md L2 claimed "No code exists yet; this is the
  target layout" while the tree shipped 0.1.0 — rewritten to describe the real
  tree; TOOLS.md Toolchain's bootstrap-state lines fixed the same way; its
  module list re-checked against internal/sim exports (all present).
  **verified** (`sed -n 1,5p ARCHITECTURE.md`; grep of the sim exports;
  `./verify.sh` → `verify: OK`).
- T2 docs honesty (2026-12-22): README "The village" section and CHANGELOG
  `## 0.4.0` now state the stock village usually shrinks over 30 game days
  (seed-1 4320: 17/20 alive, 1 house, deaths with cause) and that a growing
  village is the next goal; the Supply-and-load numbers stay untouched.
  **verified** — item check
  `grep -qi shrink README.md && grep -qi shrink CHANGELOG.md && grep -q
  "## 0.4.0" CHANGELOG.md` rc 0 after the edit, rc 1 before (no mention
  then); the 17/20 + 1 house figures are the wiki [[State of M1]]
  measurements of our build's seed-1 run.
- Goal-5 M7a (2026-12-23): the container legs are headless-proof per the
  DIRECTION ruling (no daemon): `serve` gained `GET /healthz` → 200 `ok`
  (server.go, plain text, no world state — reachable under the admin gate
  because it is a GET outside `/api/admin/`), and the Dockerfile runtime
  stage now creates a system account (`addgroup -S oe && adduser -S oe -G oe`)
  and carries `USER oe` (non-root, GOAL outcome 5); `CMD ["serve"]` and
  `ENV OPENEMERGENCE_ADDR=0.0.0.0` untouched (TestG5M4bDockerfileCmdServeEnv
  still passes). The autosave→resume continuity leg was already landed
  (TestAutosaveResume). **our build: verified** — TDD red pre-change
  (`GET /healthz -> 404, want 200`; `Dockerfile carries no USER line`, both
  FAIL rc 1) → green; item check verbatim rc 0 (`serve --day 4s --autosave
  DIR` autosave tick 37 → `serve --resume DIR` /api/state tick 41 ≥ 37 > 0);
  ci.yml **Container headless-proof gate (outcome 5)** step; CHECKS.md
  **M7a container headless-proof gate** bullet. A `docker run` was never
  made and is not claimed.
- Related: [[Checks yardstick]], [[Walking skeleton]], [[Version manifest]],
  [[State of M1]].
  Goal 2 deleted goal 1's `checks/M8.sh` with the rest of goal 1's yardsticks,
  then the done-gate regression (2026-12-19) revived the path as a goal-2
  delivery-plumbing yardstick (same subject matter: CI, Docker, docs) —
  **verified** (`sh checks/M8.sh` → exit 0; NOTES.md).
- 2026-12-19 (done-gate regression): ci.yml no longer mentions the yardstick
  scripts — the delivery-plumbing gate entry asserts `! grep -q "checks/M"`
  there, and that entry cannot be retired (openloop `oracle.go retired()`
  trims the old name while the plan-item name keeps its 60th-rune trailing
  space, so no CHECKS.md bullet matches it). CI now runs GOAL "Done means"'s
  two named tests directly: `go test ./internal/sim -run Terrain` (seeds
  1-20) and `go test ./internal/llm -run SlowServer` (outcome 5), both with
  the `-v | grep '^--- PASS'` empty-set guard. **verified** (the gate entry's
  command → rc 0; `sh checks/M7.sh` still green; NOTES.md).
- Goal-3 M8 (2026-12-20): ci.yml gained the literal-name outcome gates
  TestPlanSteps/TestAskRules/TestRoutineRules (outcome 1), TestRequestFields
  (4), TestModelPanel (5) beside the existing careless/pace/tune/autosave
  gates; VERSION bumped 0.2.0 → 0.3.0 with the CHANGELOG's `## 0.3.0`
  section; release proof is local only (GOOS=linux build prints 0.3.0, no
  tag pushed — DIRECTION ruling); the version goldens in
  `m7_version_test.go` and `checks/M7.sh` were re-recorded in the same
  increment. **our build: verified** — `sh checks/G3M8.sh` → PASS rc 0 and
  `./verify.sh` → verify: OK on the clean tree (NOTES.md).
- Goal-5 M7 (2026-12-23): `deploy/stack.yml` landed — the example swarm
  stack for GOAL outcome 6: 1 replica (single-village note at the top of
  the file, GOAL Conventions), named volume `oe-data` on `/data` with
  `--autosave /data/autosave --saves /data/saves`, the admin password as
  the external Docker secret `oe_admin_password` (`--admin-password-file
  /run/secrets/oe_admin_password`, never env/CLI), wget healthcheck on
  `http://127.0.0.1:8080/healthz`, `deploy.resources` limits (0.50 CPU /
  256M) + reservations, Traefik labels (`traefik.enable`,
  `traefik.docker.network`, router rule `Host(\`${OE_HOST:-village.example.com}\`)`,
  websecure entrypoint, loadbalancer port 8080) on the external network
  `oe-proxy`, and variables `OE_HOST`/`OE_NETWORK`/`OE_IMAGE_TAG`
  (`ghcr.io/example/openemergence:${OE_IMAGE_TAG:-0.5.0}`)/`OE_LLM_URL`
  (`http://llm.example.com:8080/v1`)/`OE_LLM_MODEL` — example.com examples
  only (GOAL Constraint). `docker stack config -c deploy/stack.yml` rc 0
  daemon-less, and the overrides (`OE_HOST=other.example.com …`) resolve
  through — **verified** (commands + output in NOTES.md; `sh checks/G5M7.sh`
  all 4 legs PASS rc 0). ci.yml gained **Swarm stack validates (outcome 7)**
  (`docker stack config -c deploy/stack.yml`; no `checks/` path — the
  delivery-plumbing gate forbids those) — **our build: verified** (YAML
  parses; the step's command run locally rc 0). No `docker run`/`stack
  deploy` claimed (no daemon on this box).

## M8 release docs (2026-12-23)

The README carries the three GOAL-mandated chapters — **The admin panel**
(login/401/watch-only; Rules/World/Brain/Saves; `admin:` feed lines),
**Comparing a model with the stub** (`compare --llm --model --seeds --ticks`,
stub/model columns, the `--safety-net` setting line) and **Running it in a
swarm** (making the secret with `docker secret create oe_admin_password`,
the OE_HOST/OE_NETWORK/OE_IMAGE_TAG/OE_LLM_* variables, `docker stack
deploy`, update via OE_IMAGE_TAG with the village continuing from the
`oe-data` autosave, going back a version = rollback). **verified**
(`sh checks/G5M8.sh` all 4 legs rc 0; chapter words secret/variable/
deploy/update/rollback grepped by the check). `checks/G5M8.sh` leg 4's
hostname whitelist was widened from exact `example.com`/`ghcr.io` to
`*.example.*` subdomains + `ghcr.io` — the old filter could never pass the
committed stack.yml's own `village.example.com`/`llm.example.com` examples;
red control: a fake `village.minefarm.com` survives the new filter (→ die).
