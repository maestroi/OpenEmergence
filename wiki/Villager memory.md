# Villager memory (goal 2 M4a)

Not to be confused with goal 1's [[Event feed and selection]] (its "M4a").
GOAL.md "Memory" is the reference: each villager remembers up to 20 events,
the oldest dropped first — what it ate, which villager it met and what they
said, a bush it found empty (with the tile), rain starting, someone giving it
food, someone taking the last berries of a bush it was walking to, a death it
saw. The model gets the 8 newest memories plus every memory about the
villagers next to it. The stub's "skip a bush found empty in the last 36
ticks" and `--no-memory` landed in M4c — [[Give and stub memory]].

- **verified (our build, 2026-12-19):** `internal/sim/memory.go` —
  `Memory{Tick, Kind, Text, Other, BushX, BushY}`; `Villager.memories` capped
  at `MemoryCap` 20, oldest dropped; recorded by the engine at: applied eat,
  new adjacency (met, both sides), applied talk (told/heard, both sides),
  gather finding an empty adjacent bush and walkers arriving next to one
  (empty-bush, with tile), `Rain()` (every living villager),
  `noteFoodReceived` (hook — the `give` action wires it in M4c), gather
  taking a bush's last berries (berries-taken for villagers whose path's last
  step is adjacent to it), death (death for orthogonally adjacent living
  villagers). `World.Memories(i)` lists newest-first; `VillagerView.Memories`
  = 8 newest + every memory whose `Other` names an adjacent villager;
  `llm.userPrompt` lists them; `/api/state` `villagers[].memories[]`
  `{tick, kind, text}` newest-first ≤20; `web/app.js` `renderSel` shows them
  newest-first. Item check green:
  `go test ./internal/sim -run 'Memory' -count=1 -v | grep -q '^--- PASS' &&
  go test ./cmd/openemergence -run 'Memory' -count=1 -v | grep -q '^--- PASS'`
  → rc 0; `./verify.sh` → `verify: OK`.
- **verified (our build):** red-before seen — sim `undefined: Memory` build
  failure and cmd "after 60 ticks at least one villager must carry memories"
  before the implementation; `go test -run 'Memory'` alone exits 0 on "no
  tests to run" ([[Checks yardstick]] trap), hence the `grep '^--- PASS'`
  guard.
- **theory:** save/hash coverage of memories (GOAL Conventions) is M6's
  yardstick work ("save does not cover memories/relations/source/hashes");
  M4a leaves `StateHash`/`SaveDoc` untouched so replay stays exact.
- **ruled out:** memories in `StateHash` for M4a — would change every
  recorded state hash for a coverage M6 owns (DIRECTION: parked until the
  milestone closes).