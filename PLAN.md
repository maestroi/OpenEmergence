# PLAN — goal 7, "a village becomes a town"

Build from top to bottom. Each item is one piece of the game with one quick test. The design is decided here; when the code disagrees with a line below, follow the code's own way and say so in NOTES.md.

**Where things go**
- New code goes in `internal/sim/town.go`, its tests in `internal/sim/town_test.go`. In other files only the small hooks named below.
- `func (w *World) townOn() bool { return w.Rule("town") > 0 && w.evolveOn() }`. Everything new asks it first.
- Copy the way `years` was added: the rules at the end of `defaultRuleTable` (`rules.go`), the name in `laterRules` (`layout.go`) and in `preChangeRuleDefaults` (`save.go`), and `hashYears` (`years.go`) as the example for a `hashTown` that runs only when the rule is on.
- Don't add fields to `ShiftState`: its hash is written out by hand in `speed.go`. New villager state is a field of `Villager` with its own field in `SaveVillager`.
- Rules and first values: `town` 0 (becomes 1 in M5), `pit_work` 10 ticks for a stone, `pit_at` 20 (loose stone in reach below which a pit is wanted), `tool_wood` 2, `tool_stone` 1, `tool_work` 12 ticks, `tool_uses` 60, `tool_speed` 50 (% faster).

## Ladder

- [x] [ux] Town play: a tester, blind to the author's notes, runs `serve`, watches a village at a high speed until it is a stone village and then a town, taps the quarry pit, the workshop and a villager with a tool, and says whether it is clear what they are for and what the village still needs. Desktop and phone size.
- [x] M8a [devops] Release prep docs for 0.9.0, additive only (no version change yet): CHANGELOG.md gains a `## 0.9.0` section directly above `## 0.8.0` (the release workflow extracts it verbatim); README.md gains a chapter headed "A village that evolves with the pit" covering the stages, the town, the quarry pit and the workshop, the tools and the rules' values; ARCHITECTURE.md updated to match. (check: `grep -q '^## 0.9.0' CHANGELOG.md && grep -qi 'a village that evolves' README.md`)
- [x] M8b [code] Bump VERSION to 0.9.0 and re-record every pin in the same increment so the suite stays green: the literal in `cmd/openemergence/m7_version_test.go` (a test file — this increment is code-role work; the first M8 attempt failed because devops changed it), `checks/M7.sh`, `checks/G3M8.sh`, `checks/G4M8.sh`, `checks/G5M8.sh`, `checks/G6M10.sh`, `deploy/stack.yml`, `TRY-IT.md` and the README's `0.8.0` examples; a fresh local build's `--version` prints 0.9.0 (no tag, no release). (check: `go test ./cmd/openemergence -run '^TestM7VersionFlagPrintsCurrentManifest$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestM7VersionFlagPrintsCurrentManifest'`)
- [x] M8c [devops] Add `checks/G7release.sh` proving the 0.9.0 release locally: VERSION says 0.9.0, the pins above carry 0.9.0, CHANGELOG has the `## 0.9.0` section, and `.github/workflows/ci.yml` runs `sh checks/G7town.sh 512 650` after `./verify.sh` (the step is already there); CHECKS.md bullet, retire nothing. (check: `sh checks/G7release.sh`)
- [x] M9 [ux] Release play: a fresh tester, blind to the author's notes, installs the product the way the README says and uses it like a first-time person, and judges whether it is what such a person expects.
