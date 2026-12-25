# Give and stub memory (goal 2 M4c)

Not to be confused with [[Villager memory]] (M4a) or [[Villager relationships]]
(M4b, which wired give's score hook). GOAL.md "Relationships"/"Memory" is the
reference: the new `give` action hands 1 carried food/berry to an adjacent
villager; the stub gives when an adjacent friend has hunger above 70 and it
carries 3 or more; the stub skips a bush it found empty in the last 36 ticks;
`--no-memory` turns memory off.

- **verified (our build, 2026-12-19):** `internal/sim` — `execute` case
  `give` (refuses with nothing carried / no adjacent villager / receiver at
  CarryCap; else 1 item moves, `noteFoodReceived` gives the receiver +15
  one-sided + the "received" memory); `ActionNames` is nine (metrics day rows
  carry `give`); `World.SetMemory(false)` makes `remember` a no-op
  (scores still apply); `noteEmptyBush` now remembers every adjacent empty
  bush (one would strand a refusal loop on the unremembered second);
  `VillagerView.EmptyBushes` (tiles found empty within
  `EmptyBushSkipTicks`=36) + `AdjacentEmptyBush` (an adjacent empty bush not
  in that window) + `AdjacentFriendHunger` (adjacent villager scored ≥30, -1
  when none); a refused gather feeds ", bush empty"/", no bush" (the engine
  explains, the brain's saved reason stays its own). `internal/llm` stub:
  give after the night rule (a sleeping villager stays asleep), empty-bush
  gather gated awake + energy ≥20. Item check green:
  `go test ./internal/sim -run 'Give|StubMemory' … && … run --seed 1 --ticks
  200 --no-memory | grep -q "^survivors:"` → rc 0; `./verify.sh` → OK.
- **verified (our build):** mechanism measured at seed 1, 10000 ticks: 58
  `give` actions, empty-bush feed failures 140 with memory vs 3309 with
  `--no-memory` (outcome 4's comparison shape). Red-before seen: sim/llm
  build failures (`SetMemory`/`EmptyBushes`/`AdjacentFriendHunger`
  undefined) and `run --no-memory` flag-parse exit 2.
- **verified (our build, M4 closed):** outcome 4's "all 10 alive" IS met —
  seed 1, 10000 ticks, stub: 10/10 (`sh checks/M4.sh` PASS 2026-12-19;
  seeds 2–4 also 10/10; seed 5 @10000 is 6/10 — pre-existing, the old
  foraging ended it 5/10, and no check covers other seeds). The two tuning
  rules that fixed the seeking-food spiral: a hungry villager standing on a
  ripe field tile harvests it (2 food) before walking to a distant bush, and
  an awake villager beside a bush holding berries stocks its carry up to
  StockCap=5 while not hungry, so hunger 70 usually finds food in hand.
  Empty-failure comparison after tuning: 71 vs 1508 (--no-memory). Negative
  control seen: old foraging restored → `dead: [Oskar]`.
  Correction 2026-12-25 (done-gate part 3, **verified** on the current tree):
  after T3a's jobs engine the rules-less default world lives by thriving.json
  and ends `run --seed 1 --ticks 10000 --villagers 10` at 60 survivors
  (outcome 4: the village grows), and the empty-bush signal is stripped
  (measured 2 vs 2 even on the old-world pin) — `checks/M4.sh` was
  re-recorded onto the pre-T3a pin (`--rules` shifts 0 / storehouse_cap 100
  / catch_fish 1, the pin `TestM4FullMilestone` rides), where 10/10 + the
  save contract still hold; the empty-bush comparison lives only in the M4c
  unit gate. The 10/10 golden above now reads as the pinned-world result.
- **ruled out:** give before eat (self-preservation first — GOAL's stub core
  eats when hungry and carrying); giving while asleep (wakes the villager,
  drains energy — probe-measured deaths).