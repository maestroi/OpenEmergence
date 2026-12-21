# DIRECTION

**Focus:** M1c Buildings — `propose` placement rules (grass, not touching water/trees/rock/buildings, ≤12 from a storehouse, ≤2 sites, refusal reasons), `deliver`/`build`, the four buildings at GOAL costs (wiki [[Village world]] for the verified M1a/M1b ground); proof: `go build -o /tmp/opencode/oe-g4 ./cmd/openemergence && /tmp/opencode/oe-g4 run --seed 1 --ticks 2880 --metrics /tmp/opencode/g4-m1c.json > /tmp/opencode/g4-m1c.log 2>&1 && grep -q finished /tmp/opencode/g4-m1c.log && jq -e '[.days[].buildings.house] | max >= 1' /tmp/opencode/g4-m1c.json >/dev/null && go test ./internal/sim -run TestBuildings -count=1 -v | grep -q '^--- PASS'`

**Parked:** M3–M7 page/fake-model work until M1 (the MVP) lands; no `tool:` item — `tools/oe-probe`/`oe-mapshot` and `openloop play` already do the serve/page/drive jobs sessions repeat by hand (use oe-probe, not hand sleep+curl).

**Watch:** the 10→20 default keeps breaking goldens measured at 10 (M1b re-recorded several; expect more as M1c/M1d change stub behaviour — align goldens, never chase thresholds); M1b burned 55 min on plan-side fishing that never fired (pin stub rules with sim unit tests first, then run-level asserts); the recorded M7 FAIL (03:27) predates its gate fix (03:57, fdac887) — stale, do not re-run.

**Rulings:**
- The recorded `M7 yardstick script` FAIL (2026-12-21 03:27, "a binary/save/metrics file is committed") is stale: the gate fix landed 03:57 (fdac887; QA's post-fix whole-surface run recorded verify: OK + 17/17 yardsticks rc 0) and `git ls-files` shows tracked PNGs only under `web/art/` + `docs/`, no tracked binary/save/metrics; no fix item, do not re-run.
- No `tool:` item this run: the top manual commands (`oe-g4` build+run, `jq` metrics decode, 43/21 calls) are the item-check workflow itself, and `sleep`+curl serve-waiting belongs to `tools/oe-probe` (TOOLS.md) — sessions should use it; a new tool would save little.
- Standing project rulings live in PLAN.md §Rulings and all still hold (tags/releases/merges are human acts → local proof only; G4M1–G4M8 yardstick names; M1a skeleton / M1 MVP; M7 gate aligned to the merged atlas; births split M1d/M5; root VERSION the manifest of record; headless-browser page proofs) — unchanged, not re-decided.
