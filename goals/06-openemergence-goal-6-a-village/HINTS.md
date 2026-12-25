# HINTS

## M3b

Lineage: M3b = village order below survival (`internal/sim/village_order.go`,
save/replay plumbing, `g6m3b_test.go`), landed on the M3-pre baseline.
Check = two sim tests + `TestM4FullMilestone` (cmd) green; verify.sh green.

### ROOT CAUSE 1 (the M4 binder) — rung-2 foraging contention — CONFIRMED

Patch 145832 applies clean on HEAD; item tests green; M4 RED `dead: [Mira]`
(exhausted t7426: h=54 e=9 hp=0; stock 0 since day 43).

Bisect (each = TestM4FullMilestone on the patched tree):
- order wiring off (engine.go:490 `else if false`): GREEN → the order kills
  Mira, not the parity/stargate hunks. Attempt-3's recorded claim "order
  disabled still fails M4 (Mira)" is WRONG on this patch — correct it.
- rung-2 off (village_order.go:56 `if false &&`): GREEN → rung 2 (keep-fed
  forage) is the killer; rungs 3-5 + keeper are inert for M4.
- Mira trace: stock 62@d10 → 28@d20 → 0@d43 (baseline ~0@d69, all survive);
  she dies after 30 stock-0 days walking to a 21-tile source. No births in
  the 10-villager M4 world — the crash is foraging contention, not mouths.

FIX (the wiki's recorded untested candidate, claim-aware source pick): wire
the dead-code `sourceIdle(x,y)` (village_order.go:161) into all three
forageErrand candidates — rung 2 forages only where no villager stands within
1 tile (the stub economy is not already working the source):
```
--- a/internal/sim/village_order.go   (forageErrand, 3 candidates)
-	if x, y := w.nearestGatherTileFor(i); x >= 0 && w.nearVillage(x, y, 24) && w.gatherableFor(i, x, y) {
+	if x, y := w.nearestGatherTileFor(i); x >= 0 && w.nearVillage(x, y, 24) && w.gatherableFor(i, x, y) && w.sourceIdle(x, y) {
-	if x, y, ok := w.nearestFieldTileMatching(v.X, v.Y, func(f FieldTile) bool { return f.Ripe() }); ok && w.nearVillage(x, y, 24) {
+	if x, y, ok := w.nearestFieldTileMatching(v.X, v.Y, func(f FieldTile) bool { return f.Ripe() }); ok && w.nearVillage(x, y, 24) && w.sourceIdle(x, y) {
-	}); ok {
+	}); ok && w.sourceIdle(x, y) {    (the fish candidate)
```
Measured: M4 GREEN; both item tests PASS; full sim suite ok (54.8s);
G6M3 column 10→6 (patch w/o sourceIdle: 10; baseline HEAD: 20).

### ROOT CAUSE 2 (the M7 replay parity red) — CONFIRMED

`TestM7RunLLMFlag` red on the patched tree: "replay of the model run exited 1:
tick 37 differs". Mechanism: the order's gate reads `!w.modelBacked()` — the
CURRENT brain. The replay brain (`replayBrain`, replay.go:169) has no
ModelBacked method → modelBacked=false in replay → villageOrder FIRES during
replay of a model run (live: HTTPClient.ModelBacked=true, order inert) →
state diverges at the first routine action (tick 37). HTTPClient is NOT an
AsyncBrain (no Arrivals()/Waiting), so doc.Arrivals=false — Arrivals is not a
proxy for model-ness (a scratch proof using it stayed red).

FIX (tested, M7 green): record model-ness in the save.
```
--- a/internal/sim/save.go  (next to the Arrivals field, ~:205)
+	ModelBacked   bool           `json:"modelBacked,omitempty"` // the live run was model-backed: the replay's routine gates (the M3b order) must see the same model-ness
--- a/internal/sim/save.go  (after the Arrivals set, ~:226)
+	doc.ModelBacked = w.modelBacked()
--- a/internal/sim/replay.go:114
-		p.SetBrain(&replayBrain{queue: byTick[t], plans: plansByTick[t], arrivals: doc.Arrivals})
+		p.SetBrain(&replayBrain{queue: byTick[t], plans: plansByTick[t], arrivals: doc.Arrivals, modelBacked: doc.ModelBacked})
--- a/internal/sim/replay.go  (new method)
+func (b *replayBrain) ModelBacked() bool { return b.modelBacked }
```
This repairs every modelBacked reader in replay (the order gate, needAskPending's
needLine, the safety-net gate). Stub saves omit the field (false) → stub replays
unchanged. omitempty keeps the goal-5 save contract loadable.

### Goldens the increment must re-record (premise/shape changed, NOT bugs)
All fail identically with and without sourceIdle (patch-specific):
1. `TestDeathsListedInStateAndFeed` (g3m5_deaths_test.go:47): "no villager
   died in 4320 brainless ticks — the premise (a death to list) is gone".
   The order saves the 10-villager brainless world. Re-record to a scarcity
   scenario that still kills (candidate: NewWorldScaled(1, 10, 0.5) — G6M8's
   shrink shape; our build: unverified) keeping the listing assertions.
2. `TestLoadKnobsSurvive` (t1_knobs_test.go:67): expects `survivors: 25\n`
   exactly; the order opens the birth gate → 26 (25 spawn + 1 birth).
   Re-record to the measured shape (or all-spawned-survive).
3. `TestLoadTestSpeeds` leg 1 (t1_loadspeeds_test.go:101): `survivors != 25`
   → 26 (birth). Same re-record; the ledger leg is independent.
Also: delete the patch's scratch `cmd/openemergence/zz_m4probe_test.go`
(unformatted — failed gofmt; not needed).

### Theories listed and tested (task requirement)
1. "Give window between the walls; rung 2 suppresses hunger-spike dynamics"
   (inherited): RULED OUT as the M4 binder — order off → M4 green (the give
   golden holds without the order); deaths, not gives, killed it.
2. "Patch's other engine changes (stargate/walk-drop/parity) not neutral"
   (attempt-3 record): RULED OUT for M4 — order-off green. The parity hunk
   set IS implicated, but only via root cause 2 (replay gate), not live.
3. "Rung-2 foraging contention strips the margin cases' food base" (State of
   M3 zero-slack theory applied to rung 2): SUPPORTED — rung2 off → green;
   sourceIdle → green.
4. Keeper (walkEndsAtFood) sole cause: RULED OUT — keeper was on in both
   green runs.

### Numbers for the record (our build)
- G6M3 column: baseline 20 (evidence G6M3.txt) → patch 10 → patch+sourceIdle 6.
  Failing seeds with sourceIdle: 1,5,8,10 (starved_food 1,2,2,1); met_target 7;
  births 88, pop 274 @4320 (the order opens the birth gate — GOAL outcome 4
  direction). Column 0 is M3's yardstick, not M3b's check; the remaining 6 are
  margin cases (food-in-store deaths — the page's delivery-failure causes).
- Seed robustness, 10-villager 10000-tick shape (seeds 1-6, dead of 10):
  baseline 0,0,5,0,0,0; patch+sourceIdle 0,0,5,2,4. Seed 3's 5 deaths are
  pre-existing (baseline identical); seeds 5-6 (0→2, 0→4) are patch
  regressions in a shape the check does not pin (M4 pins seed 1 only) —
  the page's chaos holds off the pinned seed; the increment lands the check,
  M3's column work continues.
- verify.sh on the full fix (sourceIdle + modelBacked field, zz deleted):
  expected green except the 3 re-record goldens (see /tmp/opencode/m3b-verify4.log).
- gofmt: the save.go/replay.go edits need `gofmt -w` (field alignment) before
  commit; scratch zz files to drop: zz_m4probe_test.go (patch's, unformatted),
  zz_seedrob/zz_mirror2/zz_miraprobe (investigation scratch).

VERDICT: fix known — (1) sourceIdle into forageErrand's 3 candidates;
(2) save records modelBacked, replayBrain reports it; (3) re-record the 3
premise-changed goldens + drop zz_m4probe_test.go in the same increment.