# Villager relationships (goal 2 M4b)

Not to be confused with [[Villager memory]] (M4a). GOAL.md "Relationships"
is the reference: every pair has a one-sided score −100..100 starting at 0
(one side can differ from the reverse); talking +5 both; receiving food with
`give` +15 for the receiver's score of the giver; another villager taking the
last berries of a bush one walked to −10 for the walker's score of the taker;
≥30 a friend, ≤−30 a rival; the panel lists friends and rivals with scores
and the model gets the scores of the villagers next to it. The `give` action
itself landed in M4c — [[Give and stub memory]] (M4b wired its score hook
`noteFoodReceived`; the action now calls it).

- **verified (our build, 2026-12-19):** `internal/sim/relation.go` —
  `World.relations[i][j]` one-sided matrix (0 at spawn, `NewWorld` and
  `LoadSave`), `Relation(i,j)`, `Friends(i)`/`Rivals(i)` (living villagers,
  with the reverse side), `noteTalk` (+5 both), `adjustRelation` (clamped
  −100..100); wired in the engine at applied talk (`noteTalk(i, ai)`), at
  `noteFoodReceived` (+15 receiver→giver, one-sided) and `noteBerriesTaken`
  (−10 walker→taker, one-sided); `VillagerView.AdjacentRelations` + llm
  user prompt list both sides of each adjacent pair; `/api/state` carries
  per-villager `relations[]` `{name, score, kind}` (friend/rival) and
  `web/app.js` `renderSel` lists them. Item check green:
  `go test ./internal/sim -run 'Relation' -count=1 -v | grep -q '^--- PASS'`
  → rc 0; `./verify.sh` → `verify: OK`.
- **verified (our build):** red-before seen — `w.Relation undefined` build
  failure in sim/llm/cmd before the implementation; a first clamp test of my
  own was arithmetically wrong (talk is +5 both ways, so −98 → −93, not
  −100) and was fixed in the test, not the code.
- **theory:** save/hash coverage of relation scores (GOAL Conventions) is
  M6's yardstick work; M4b leaves `StateHash`/`SaveDoc` untouched so replay
  stays exact (same ruling as [[Villager memory]]).
- **ruled out:** symmetric-only scores — GOAL.md explicitly allows the two
  sides to differ, and `give` moves only the receiver's side (the
  one-sided tests pin that).
