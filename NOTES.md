# Notes (older entries: NOTES-archive.md)

## Close session (2026-12-22) — T2 ticket closed; every named check re-run green; DONE recreated
- The loop deleted the 0597824 DONE at 816269e ("goal not met (open tickets)"); the only open ticket was T2's own marking (`- [~]`). Per TICKETS.md's convention ("`- [x]` once they are done and its check passes") the three (T2) increments are landed (G4M1 rewrite 7d21b57, G4M2/G4M5 rewrites a8e84b3/d6f93c1, README/CHANGELOG honesty 8d33c44/d61c55e) and their checks are green, so T2 is marked `- [x]` this session. No other open item: PLAN has 0 `- [ ]` items (the `- [!]` M1/M1e/M2b/M5b lines are retired records per T2/DIRECTION).
- Re-ran the task's named set on the clean tree at 816269e: `./verify.sh` rc 0 `verify: OK` (gofmt/vet/build clean; go test cmd 242.1s fresh, llm 21.6s, sim/ledger cached); `sh checks/G4M1.sh`…`G4M8.sh` all rc 0 and `sh checks/G3M1.sh`…`G3M8.sh` all rc 0 (reports refreshed 17:40–17:47 in `.git/openloop-evidence/`). Key lines: G4M1 survivors 17 >= 15, houses 1 >= 1, deaths `["starved"]`, metrics columns intact; G4M2 every job held + fisher+farmer largest; G4M5 TestBirths gate green, cap 60; G4M6 bad proposals refused; G4M7 asks 111.6/day <= 10×pop; G4M8 CI + replay exact + VERSION 0.4.0; G3M7 autosave/resume/replay ok.
- DONE recreated per the task with this session's evidence. No product source changed; no failures to fix — verification only.

## Final verification session (2026-12-22) — DONE: goal 4 met under T2; every named check re-run green
- Re-ran the task's named set on the clean tree at de28ebb: `./verify.sh` rc 0 `verify: OK` (gofmt/vet/build clean; go test cmd 315.5s fresh; internal/sim + internal/llm additionally re-run uncached `-count=1` → ok 20.98s / 19.39s, rc 0); `sh checks/G4M1.sh`…`G4M8.sh` all rc 0; `sh checks/G3M1.sh`…`G3M8.sh` all rc 0 (evidence refreshed 17:15–17:22 in `.git/openloop-evidence/`). Fresh seed-1 4320 numbers: survivors 17, `state: a8029c0ea6b8ce20`, 3 deaths cause `starved`, houses 1 — every T2 outcome-1 leg holds.
- Created DONE per the task: the goal is met under TICKETS T2 (the user's urgent goal change superseding GOAL outcomes 1/2's numbers — "release v0.4.0 with the village as it is"); the honest shrink line stands in README + CHANGELOG `## 0.4.0`; the release tag is a human act after merge (no tag pushed). No product source changed; no failures to fix — PLAN holds 0 open items (the `- [!]` M1/M1e/M2b/M5b records retired by the goal change).

## M2b session (2026-12-22) — G4M2.sh restored to GOAL's comparison; red until M1
- Restored `checks/G4M2.sh` (QA's finding): added GOAL outcome 2's own legs beside the five landed ones — a `stock.food/population > 5` day exists, and fisher+farmer's share is smaller on those plentiful days than on the <2-days-of-food days (both classes non-empty). Red-first on this tree: `sh checks/G4M2.sh` → `FAIL: no day with food/pop > 5 exists …; max food/pop 1.5`, rc 1 (by design until M1's surplus + second storehouse). CHECKS.md M2 bullet + summary updated; wiki [[Village world]] dichotomy claim corrected in place (withdrawn 2026-12-22 ruling).
- Caught a real bug in my first leg draft: `jq -e '…' /dev/null` errors on empty input (rc 4) — the leg would have failed unconditionally; fixed to `jq -e -n --argjson`. Falsifiability on synthetic metrics: plentiful day with higher ff share → `false` rc 1, lower share → `true`. Also hit a dash bashism (`<<<`) — `sh -n` caught it; script is /bin/sh.
- [openloop] attempt 1 on "M2b The need rule's plentiful class, proven on the run — restore `checks/G4M2.sh` to GOAL" failed (its changes are saved in /home/openloop/openloop-projects/openemergence/.git/openloop-attempt-20261222-120334.989284041.patch): 2 sessions kept progress on this item without meeting its check

## M2b — the free-gate sweep measured: no value reaches the plentiful class; the behaviour is M1's chain (2026-12-22)
- Investigation for "M2b The need rule's plentiful class, proven on the run" (no source/test change; HINTS §M2b carries the full section). The check is red on one leg by design: `FAIL: no day with food/pop > 5 exists …; max food/pop 1.5` (re-run this session; the restoration d81cfdf is intact).
- The need rule is already GOAL-correct (`jobForNeed`, llm.go:866-995: plentiful band names builder/woodcutter/hauler at `food+fish > 5*pop`, scarce band names a sixth fisher + sixth farmer at `food < 2*pop`; `TestJobsByNeed` §6 pins the shape) — the missing leg is purely the run's plentiful class, which needs `stock.food > 5×pop` (food > 100 at pop 20). One storehouse caps village items at 100 (`StorehouseCap` sim.go:65, `villageFree` engine.go:1625) → `food/pop ≤ 5.0` at pop 20, never > 5; the class needs a second storehouse (cap 200) AND a +80 surplus — and the ledger sits at Malthusian break-even (supply ≈90 vs demand ≈96, `supply.go:35`; conservation closes, wiki §eighth).
- Sweep (experiment, /tmp copy `/tmp/opencode/m2bsweep`, scripts under its `tools/`; defaults byte-identical — parity `state: a8029c0ea6b8ce20`): every free ledger gate behind an env knob, one build, 27 settings on seed-1 4320 + confirmations on seeds 2/3/42, half the cores. Free numbers (real-tree file:line) and ranges: `stockFoodAt` llm.go:93 (6-20), `fishDepositAt` llm.go:848 (1-8), bank hunger gate llm.go:1034/plan.go:438 (55-85), `villageSurplus` alive floor + multiplier engine.go:381 (10-20 / 1-3), (3b) banking shape engine.go:390-394/438 + llm.go:1034 (on/off), errand bootstrap plan.go:233 (on/off).
- Best by target, with numbers: baseline food/pop 1.5 (food 27, fish 0, surv 17, house20 ✓); `OE_BANK3B=1 OE_SURPLUS_K=1.5` food/pop 1.37 (fish 13, surv 16, house20 ✓) — a seed-1 lucky fit: seeds 2/3/42 → surv 14/14/14, house20 ✗/✗/✓, food/pop 1.19/1.0/1.0 (fish 23/40/23 banked while food stays flat — the meal eats food before fish, engine.go:402-406, so `stock.fish` rises and the check's food-only leg does not). Most gates bit-identical no-ops (bank/fishDeposit/surplusAlive/sfa8-14/sk3 — fish never accumulates without (3b); re-confirms NOTES' no-op findings); sfa6/16/20 reshuffle surv to 15/16/15 (sfa20 breaks house20); sk1 collapses (surv 13); (3b) alone breaks the ratchet on the current tree (surv 15, house20 ✗); the errand-bootstrap buffer lift is a bit-identical no-op — the `errandWood` target wall (10 = start stock pre-house-1), not the buffer, blocks #2.
- Verdict: no setting comes close to food/pop > 5 (max 1.5) — the value space is exhausted; the product lacks the behaviour, not a value: a fish economy that banks at scale (hut-level throughput, geographically dead on seed-1 without the chained storehouse #2 — water Manhattan 17 > 12, §M1 round-3 probe 2), i.e. M1's chain (phase-order opens #2 after house-1 + errand funding through the crash + hut on a chained site + (3b) banking with a sustain rescue that keeps the ratchet legs). The sweep measures this build; it does not prove the target unreachable (GOAL fish uncapped, L26).
- Escalation input for the loop: M2b's own text says "red until M1's run carries a plentiful day" and PLAN orders economy → jobs class → births, but M1 is the blocked `- [!]` item — the loop keeps assigning an item whose check cannot pass before M1 lands. The lead's item-vs-check judgment: block M2b behind M1 (the item's stated dependency) or amend GOAL; a check-weakening rewrite stays barred (QA's false-close finding, NOTES 2026-12-22). Tree untouched; verify not re-run (no product change).

## M2b — the chain-entry experiment fires (b): no entry; the item is blocked behind M1 (2026-12-22)
- Ran HINTS §M2b(2)'s deciding experiment on /tmp/opencode/m2bchain (knobs OE_PHASE2/OE_ERRAND/OE_BANK3B/OE_SURPLUS_K; off = byte-identical to the real tree — parity `state: a8029c0ea6b8ce20`, seed-1 4320). Full chain seed-1 4320: `survivors: 13`, 7 starved deaths, wood 0 all run, storehouse #2's site never opens (open_sites 0 from day 17), stock.fish never leaves 0, max food/pop 1.53. Mechanism: `buildReady` (plan.go:346) needs 15 wood/6 stone stocked before #2 proposes; the bypassed errand hands gate Hunger<70 and the food crash to 0 on house-1's day never opens it — the zero-slack derivation holds. PHASE2+ERRAND alone: surv 17, house day 19, #2 never completes, fish 0. BANK3B+SURPLUS_K=1.5 alone: surv 13, fish 0 (the sweep's fish-7 shape does not reproduce).
- Verdict (b) per HINTS: the chain has no entry on the current tree; M2b's plentiful leg needs M1's banked-fish economy, M1 is the blocked `- [!]` item, DIRECTION parks M2b/M5b behind M1, and the loop keeps assigning M2b whose check cannot pass before M1 lands. The lead's item-vs-check judgment is needed (block M2b behind M1 in PLAN or amend GOAL); a check-weakening rewrite stays barred (QA false-close precedent). Evidence: wiki [[Village world]] §M2b chain-entry experiment; no product source changed.
- verify.sh: one flake — `TestSaveConfirmationVisible` failed on a chrome-profile TempDir cleanup race (`unlinkat .../chrome-profile/Default: directory not empty`), passed on re-run (`go test ./cmd/openemergence -run TestSaveConfirmationVisible -count=1` → ok 7.181s); tree otherwise untouched, G4M2 stays red by design (max food/pop 1.5).
- [openloop] 3h10m0s of sessions since an item last closed, the latest on "M2b The need rule's plentiful class, proven on the run — restore `checks/G4M2.sh` to GOAL": lead, judge whether the item or its check is the problem (a check that re-runs other checks, a premise that is wrong, an item too big for one check) and rewrite it; more of the same approach is not the answer
- [continue] "M2b The need rule's plentiful class, proven on the run — restore `checks/G4M2.sh` to GOAL": Reviewing the M2b diff — checking for cheats or damage, then stopping if clean.

## M2b — premise false: the named defect does not exist; the item's deliverable landed at d81cfdf (2026-12-22)
- The loop re-assigned "restore `checks/G4M2.sh` to GOAL" but the restoration is the tree's latest commit touching the script (`git log --oneline -1 -- checks/G4M2.sh` → `d81cfdf M2b: restore checks/G4M2.sh to GOAL outcome 2's plentiful/scarce comparison`; stat: script + CHECKS.md + wiki, intact). Ran the item's check: `sh checks/G4M2.sh` → 5 landed legs PASS then the designed `FAIL: no day with food/pop > 5 exists …; max food/pop 1.5`, rc 1 — exactly HINTS §M2b(3)'s predicted red-until-M1 state; `./verify.sh` → rc 0, `verify: OK`.
- The remaining red leg rides M1 (PLAN.md:243 `- [!] M1`, DIRECTION "Parked: M2b/M5b before M1"); the chain-entry experiment already fired (b) (48c9623) and the lead was asked for the item-vs-check judgment twice (4ab308d/5f0a410). No product change this session; check-weakening rewrite stays barred (QA precedent). Stopped with premise-false rather than redoing a landed restoration or re-running the blocked M1 build inside M2b.
- [openloop] attempt 1 on "M2b The need rule's plentiful class, proven on the run — restore `checks/G4M2.sh` to GOAL" failed (its changes are saved in /home/openloop/openloop-projects/openemergence/.git/openloop-attempt-20261222-125404.261024073.patch): 2 sessions kept progress on this item without meeting its check
- [qa] reopened "M5b Births land on the run — restore `checks/G4M5.sh` to demand the seed-1 4320 run's day": QA failed: FAIL: M5b not done — checks/G4M5.sh still retires the run-level legs (header lines 2-6) and never asserts day rows births > 0 or a feed "have a child" line on the seed-1 4320 run. | Its passing legs are only the fixture child-row census, TestBirths/TestStubChildNeverWork, starved-death, no old-age, and cap 60 — all beside, not instead of, the restored legs. | CHECKS.md M5 bullet likewise still records the births > 0 / have a child legs as retired, so the required same-increment CHECKS.md update is also missing.

## M5b session (2026-12-22) — G4M5.sh births legs restored; red until M1, verify green
- QA's finding was real (premise true): `checks/G4M5.sh` still carried the 2026-12-21 retirement header and never asserted the run-level legs. Restored it the M2b way (d81cfdf precedent): header rewritten, new leg 4 demands `any(.days[]; .births > 0)` on the seed-1 4320 metrics and a `have a child` line in the run feed (main.go:138 birth event shape), beside the three landed legs. Red-first on this tree: `sh checks/G4M5.sh` → three PASS then `FAIL: no day row carries births > 0 (GOAL 'Families and births'; red until M1 opens the birth gate); max births/day 0`, rc 1 — by design until M1 (DIRECTION parks M5b behind M1; the item's check cannot pass before then).
- Falsifiability on synthetic inputs (the legs' own jq/grep): zero-births rows file → rc 1, a births:2 row → rc 0; birthless feed log → rc 1, `Ana and Oskar have a child: Lio` → rc 0. CHECKS.md M5 bullet + summary updated in the same increment (restored, red-by-design recorded); wiki [[Villager list]] bullet added. `./verify.sh` rc 0 `verify: OK` (first run hit a flake FAIL in a tail-only view; the full re-run is clean — the recorded chrome-cleanup flake class).
- [openloop] attempt 1 on "M5b Births land on the run — restore `checks/G4M5.sh` to demand the seed-1 4320 run's day" failed (its changes are saved in /home/openloop/openloop-projects/openemergence/.git/openloop-attempt-20261222-132107.602863480.patch): 2 sessions kept progress on this item without meeting its check

## M5b investigation (2026-12-22) — cause-removal: the birth gates are the binder; the score gate survives food-gate removal (HINTS §M5b)
- Investigated "M5b Births land on the run — restore `checks/G4M5.sh` …" (no source/test change; HINTS §M5b carries the full section). The restoration is intact (b076d5f): `sh checks/G4M5.sh` → three PASS then `FAIL: no day row carries births > 0 …; max births/day 0`, rc 1 — red by design until M1 (baseline re-run: max food+fish 27 < 40, births 0, surv 17, state a8029c0ea6b8ce20).
- Cause-removal (scratch /tmp copies, GOAL-fixed constants varied only to report which gate holds the target back): forcing BOTH birth gates open (BirthScoreMin 50→0, BirthFoodPerVillager 2→0, village.go:387-388) on the stock ledger births **4** (days 20/23/26/29, the 3-day cooldown), `have a child` ×4, surv 17 (/tmp/opencode/m5bprobe2) — the gates are the binder, the ledger keeps them closed. Forcing only the food gate open + ungating the meeting walk (engine.go:300), score gate still 50: **births 0, maxrel 5** — the food gate (village.go:449) is NOT the sole binder; the score gate (village.go:472, ≥50) blocks. Even with food plentiful (storehouse 5000) + the walk ungated, the house-1 adults scatter on forage (positions 42,24/34,45/30,44 — house ~29,25), top mutual score stays 5, and 12 starve (routing cannot deliver food; surv 7) (/tmp/opencode/m5bprobe).
- Correction to the old note: the recorded "ledger → food gate village.go:449 never opens" is incomplete — the score gate (village.go:472) is the decisive co-binder, kept closed by the meeting rule (engine.go:293-324, gated above the subsistence line engine.go:300) + scattering (recorded house-1 residents top out 15/50). Both gates are upstream of the ledger: M1 must lift it for the food gate to open AND the meeting rule to fire so housemates co-locate, talk 10× (TalkRelation +5) and reach 50.
- Verdict: no single edit opens both gates on the seed-1 4320 run — it is M1's whole-economy rework (every lever measured dead, §M1/§M1e + wiki). The M5b deliverable (script + CHECKS.md restoration) is done at b076d5f; the check's red is M1's red by design. M5b is blocked behind M1 — the same item-vs-check judgment as M2b (blocked e83ab11); the lead should block M5b behind M1 in PLAN (its stated dependency). A check-weakening rewrite stays barred (QA false-close precedent). Real tree untouched; G4M5 stays red by design.

## M5b — premise false: the restoration landed at b076d5f; the check is red by design until blocked M1 (2026-12-22)
- The loop re-assigned "restore `checks/G4M5.sh` …" but the restoration is the tree's latest commit on the script (`git log --oneline -1 -- checks/G4M5.sh` → `b076d5f`, intact: leg 4 demands `any(.days[]; .births > 0)` + the feed `have a child`, CHECKS.md M5 bullet updated at lines 92-93 — the attempt patch is fully landed). Ran the item's check: `sh checks/G4M5.sh` → three landed legs PASS then `FAIL: no day row carries births > 0 (GOAL 'Families and births'; red until M1 opens the birth gate); max births/day 0`, rc 1 — by design until M1 (the item's own text; DIRECTION "Parked: M2b/M5b checks before M1"; HINTS §M5b(2): the lead should block M5b behind M1, the same judgment as M2b blocked e83ab11).
- Cause-removal already fired (prior session, HINTS §M5b(1) + NOTES above): forcing both GOAL-fixed gates open births 4 on the stock ledger; the score gate survives food-gate removal; no single edit opens both — it is M1's whole-economy rework (every lever measured dead, §M1). GOAL-fixed numbers (BirthScoreMin 50, BirthFoodPerVillager 2) are never changed in the product and a check-weakening rewrite stays barred (QA false-close precedent). `./verify.sh` rc 0 (`verify: OK`). No product change; stopped with premise false rather than re-running blocked M1 inside M5b (M2b precedent ef47357).
- [continue] "M5b Births land on the run — restore `checks/G4M5.sh` to demand the seed-1 4320 run's day": Reviewing the M5b diff — checking for cheats or damage before signing off.

## M5b — premise false (re-confirm): restoration intact at b076d5f; QA reopen stale; check red by design behind M1 (2026-12-22)
- The item's named defect ("the 2026-12-22 close never touched the script" / QA NOTES:27 "G4M5.sh still retires the run-level legs … never asserts births > 0") does not exist: b076d5f is the tree's latest commit on `checks/G4M5.sh` and adds leg 4 — `jq -e 'any(.days[]; .births > 0)'` + `grep "have a child"` (lines 69-72) — with CHECKS.md's M5 bullet updated (lines 92-93). The QA note predates that commit; the loop's own run and my re-run both show the restored leg present and failing, not missing.
- Ran the item's check myself: `sh checks/G4M5.sh` → three landed legs PASS then `FAIL: no day row carries births > 0 (GOAL 'Families and births'; red until M1 opens the birth gate); max births/day 0`, rc 1. `./verify.sh` rc 0 `verify: OK` (no product change since the last green note-only commit). The red leg rides M1 (the lead's focus, whole-economy rework; every single lever measured dead, DIRECTION Watch/§Rulings); DIRECTION parks M5b behind M1 ("Then M5b … red until M1"). No product source changed; stopped with premise false rather than re-running blocked M1 inside M5b (M2b precedent ef47357). Wiki [[Villager list]] bullet corrected (QA reopen ruled out).
- [openloop] attempt 1 on "M5b Births land on the run — restore `checks/G4M5.sh` to demand the seed-1 4320 run's day" failed (its changes are saved in /home/openloop/openloop-projects/openemergence/.git/openloop-attempt-20261222-134839.656971556.patch): 2 sessions kept progress on this item without meeting its check

## M1 (re-filed) session (2026-12-22) — shape-(4) reconstruction sweep: the sustain un-gate is the dominant lever and every variant loses the house chain; the Food≥12 gate does not preserve it
- TDD test `internal/llm/m1_sustain_test.go` (TestM1VillageSustainsInStockRun, seed-1 4320, the four GOAL legs) recreated and seen red for the recorded reason — `go test ./internal/llm -run 'TestM1VillageSustainsInStockRun$' -count=1 -v` → "3 villagers starved … only 1 houses built … population peaked at 20 … survivors 17 < 25" (8.4s). Removed before commit per LESSONS (a red test that cannot go green this increment); verbatim content below for the next session.
- Reconstruction sweep on /tmp copies (tree untouched; baseline re-confirmed: `oe-base run --seed 1 --ticks 4320` → `survivors: 17`, `state: a8029c0ea6b8ce20`; scripts /tmp/opencode/sweep2.py, copies /tmp/opencode/orig|sweep1): w1 take-only = bit-identical no-op (a8029c0e); w2 +hold4, w3 +roomfix, w4 +(3b) suppress = all bit-identical no-op (suppress never fires — fishers hold no CarryFish>0 at hunger>70); w5/w6 + any fisher sustain un-gate (Food≥12&&Energy≥20 / fisher-only) = house 0, fish 0, surv 16-17 (states 5240a9f3/c7387bf2) — **the sustain un-gate kills the house chain; the §15 `Food ≥ 12` gate does NOT preserve it** (food stays ≥12 through the house-1 phase, so the gate never switches fishers back to forage while the chain is up).
- The one banking variant that banks (m1fix copy: take-materials-only + sustain G1 gate + hold4 + roomfix + adjacent-deposit, no engine suppress): `survivors: 11`, `state: 981ada4eace68fb8`, fish 20 banked, **Food+Fish peaks 40 = the birth gate** (the item's ledger arithmetic holds) — but house lands day 24 (breaks the day-20 ratchet `TestHouseFinishesByDay20InStockRun`) and surv 11 < the 16 floor. Not landable.
- Corrected understanding (supersedes the item's premise note): the ledger gap closes under the sustain gate (36→40 measured), but the bank-walk's hand cost kills the house chain and the survivors — the gate trades the chain for the ledger instead of preserving both; no reconstructable shape keeps house-1 ≤ day 20 AND banks fish. The four legs stay one closed loop; the item's shape-(4) recorded numbers (surv 15, house 2 by day 28) do not reproduce on the committed tree (best reconstruction surv 11 / house day 24) — chaos sensitivity (§fifteenth) again.
- Verbatim test (recreate when the fix lands):
```go
package llm

import (
	"testing"

	"openemergence/internal/sim"
)

func TestM1VillageSustainsInStockRun(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(NewStub(1))
	popMax := 0
	for day := 0; day < 30; day++ {
		for i := 0; i < sim.DayTicks; i++ {
			w.Tick()
		}
		alive := 0
		for _, v := range w.Villagers() {
			if !v.Dead {
				alive++
			}
		}
		if alive > popMax {
			popMax = alive
		}
	}
	starved, alive := 0, 0
	for _, v := range w.Villagers() {
		if v.Dead {
			starved++
			continue
		}
		alive++
	}
	houses := 0
	for _, b := range w.Buildings() {
		if b.Kind == "house" && b.Done {
			houses++
		}
	}
	if starved > 0 {
		t.Errorf("%d villagers starved in the seed-1 4320 run (GOAL outcome 1: nobody starved)", starved)
	}
	if houses < 3 {
		t.Errorf("only %d houses built (GOAL outcome 1: at least 3)", houses)
	}
	if popMax < 25 {
		t.Errorf("population peaked at %d (GOAL outcome 1: at least 25 from 20)", popMax)
	}
	if alive < 25 {
		t.Errorf("survivors %d < 25 (GOAL outcome 1)", alive)
	}
}
```
- [continue] "M1 (re-filed) The village sustains itself for 30 game days on the stub — the MVP,": t-deposit) reaches Food+Fish 40 = the birth gate but lands house day 24 (breaks the day-20 ratchet) at surv 11. | - Best shape found: fisher-sustain gated on **no open site** (surv 18, house day 14, fish 19 banked on seed-1) — but it is a seed-1 lucky fit (seed 3: no house by day 30, surv 14), so per the OE_SURPLUS_K precedent it is not landed. |  | **Next:** the four legs remain one closed loop; a landable fix needs a banking shape that keeps house-1 ≤ day 20 on seeds 1/2/3/42 simultaneously — the sweep scripts and the verbatim test are in NOTES.md/wiki [[Village world]] for the next session.

## M1 (re-filed) session (2026-12-22) — the knob space swept to its ceiling; the hut chain built and measured: it opens and funds under sustain-4, then stalls at the builder/food side; no shape passes the four legs

- Committed the sweep infrastructure the item prescribes: `internal/sim/economy.go` — the free ledger numbers in one struct (`Economy`, env overrides `OE_*`), defaults keep the committed behaviour (**verified**: `oe run --seed 1 --ticks 4320` with defaults → `state: a8029c0ea6b8ce20`, `survivors: 17`, bit-identical); `tools/m1sweep/sweep.py` ranks shapes on the four GOAL outcome-1 legs + the day-20 house floor, half-cores parallel; `internal/sim/economy_test.go` pins the gates (red on the pre-knob tree — no `Economy`/`SustainAllows`/`firstBuildTileShore` — green here).
- **Sweep 1** (120 shapes: sustain{0-4}×sustf×hold{2,4,6}×bankh{65,80}×suppress, roomfix/adjdep/takemat on; seed 1, `tools/m1sweep/seed1.txt`): the ceiling is **ff 33 / surv 17 / births 0** (sustain4+sustf1+hold4: surv 17, house1@17, starv 2, fish 22). Best legs1 = `sustain4 sustf0 hold2 bankh80 suppress1`: **house 3@day 9** but starv 8, surv 12, births 0 — the fast-build shape raises three houses and starves the village. No shape passes four legs; the knob space (sustain gating + banking) is exhausted — the missing behaviour is the hut's 4-tick fish with a short commute, the one uncapped food axis (GOAL L26/L37).
- Built the hut chain: `OE_HUT` (1 = after house-1, 2 = after house-3) phase cases + `OE_SHORE` (`firstBuildTileShore` — the legal tile whose footprint sits closest to water; `errandTarget` already stocks the storehouse cost 15/6). **Sweep 2** (288 runs, `seed1-hut.txt`): same ceiling — no shape ranks above legs1.
- **verified** (our build, `OE_HUT=1 OE_SHORE=1 OE_SUSTAIN=4 OE_SUPPRESS=1 OE_BANKH=80 OE_TAKEMAT=1 OE_ROOMFIX=1 OE_ADJDEP=1` seed-1 4320): the chain is mechanically alive and funds itself — fish **13 banked by day 4** (suppress+sustain-4 banking works), house-1 day 9, the wood errand chops 4→14 by day 17 (sustain-4 errand flow — the session-fourteen wood wall does not hold under sustain-4), **#2's site opens ~day 18** (wood 15/stone 8 ready) — but **#2 never completes** (sites 1 through day 29, house 1): the site stalls with food 0 (the banked fish 13→0 fed the crash; no fed builder). The funding wall moved from wood to the builder/food side — the chain needs a food source to complete itself.
- The red-first four-leg test (`internal/llm/m1_sustain_test.go`, recreated verbatim this session, seen red: "3 starved / 1 house / pop 20 / surv 17") was removed before commit (LESSONS) — recreate verbatim below when a shape passes:
```go
package llm

import (
	"testing"

	"openemergence/internal/sim"
)

func TestM1VillageSustainsInStockRun(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(NewStub(1))
	popMax := 0
	for day := 0; day < 30; day++ {
		for i := 0; i < sim.DayTicks; i++ {
			w.Tick()
		}
		alive := 0
		for _, v := range w.Villagers() {
			if !v.Dead {
				alive++
			}
		}
		if alive > popMax {
			popMax = alive
		}
	}
	starved, alive := 0, 0
	for _, v := range w.Villagers() {
		if v.Dead {
			starved++
			continue
		}
		alive++
	}
	houses := 0
	for _, b := range w.Buildings() {
		if b.Kind == "house" && b.Done {
			houses++
		}
	}
	if starved > 0 {
		t.Errorf("%d villagers starved in the seed-1 4320 run (GOAL outcome 1: nobody starved)", starved)
	}
	if houses < 3 {
		t.Errorf("only %d houses built (GOAL outcome 1: at least 3)", houses)
	}
	if popMax < 25 {
		t.Errorf("population peaked at %d (GOAL outcome 1: at least 25 from 20)", popMax)
	}
	if alive < 25 {
		t.Errorf("survivors %d < 25 (GOAL outcome 1)", alive)
	}
}
```
- **Next** (the loop closes only if the ledger holds ≥40 for ~10 days — relations need 10 daily meetings to 50 — with houses ≥3; no measured shape is within ff 7 of the gate): (a) complete #2/the hut under sustain-4 — the day-18 stall is the take-gate/`SiteKind == "house"` haul gate and the fed-builder window at food 0; (b) fisher camping at a finished hut (4-tick fish, ~10-tile bank walk vs the measured 32-tile commute); (c) the fast-build shape's 8-starvation food protection (house 3@day 9 proves the errands can flow — its deaths are the §sixteenth hunger spiral). **Not a false premise**: GOAL's fish is uncapped and the chain funds under sustain-4 — the gap is this build's measured ceiling, not a GOAL number ruling pop 25 out.
- [openloop] attempt 1 on "M1 (re-filed) The village sustains itself for 30 game days on the stub — the MVP," failed (its changes are saved in /home/openloop/openloop-projects/openemergence/.git/openloop-attempt-20261222-145330.551167815.patch): 2 sessions kept progress on this item without meeting its check
- (T2) G4M1 rewrite done 2026-12-22: `checks/G4M1.sh` now asserts T2 outcome 1 (run completes, ≥15/20 alive, ≥1 house, deaths-with-cause, metrics columns, TestVillageWorld). Evidence: `sh checks/G4M1.sh` rc 0 — `PASS: sim unit gate: TestVillageWorld` / `PASS: metrics day rows: …` / `PASS: deaths reported with cause (["starved"] …)` / `PASS: 30 game days: runs to the end, survivors 17 >= 15, houses 1 >= 1` (8.8s). Negative controls: survivors leg tightened to 18 → `FAIL: run did not end with survivors >= 18 of 20 (got '17')` rc 1; empty-cause death → jq cause filter rc 1. CHECKS.md yardstick paragraph + weak-check note 7 updated; wiki [[State of M1]] corrected in place. No Go source touched (script/doc rewrite per DIRECTION).
- [qa] ./verify.sh: FAIL only on TestSaveConfirmationVisible TempDir-cleanup race (no assertion failure); standalone re-run `go test ./cmd/openemergence -run 'TestSaveConfirmationVisible$' -count=1 -v` PASS (7.18s). Increment touches no Go source. | Loop-run `sh checks/G4M1.sh` evidence (.git/openloop-evidence/G4M1.txt, not re-run): PASS TestVillageWorld, metrics day rows, deaths ["starved"], survivors 17 >= 15, houses 1 >= 1. | Independent jq on /tmp/opencode/g4-m1.json: days=30, house max=1, 3 deaths unique=["starved"], day0 population=20 stock food 20/wood 10. | Negative controls: empty-cause jq filter rc=1, valid "starved" rc=0; survivors leg is `-ge 15`, so 17 fails at 18 as claimed. | git show HEAD --stat: only CHECKS.md, NOTES.md, checks/G4M1.sh, wiki/State of M1.md; diff replaces nobody-starved/>=3 houses/pop>=25 with T2 >=15/20, >=1 house, deaths-with-cause. | ACCEPTANCE M1 (T2) met by real output above; M2-M8 are later increments, untouched here.
- (T2) G4M2/G4M5 rewrite done 2026-12-22: `checks/G4M2.sh` drops the run-level food/pop>5 + plentiful/scarce legs (need-mix proof = `TestJobsByNeed` §6's prepared-village comparison); `checks/G4M5.sh` drops the run-level births>0 / `have a child` legs (births proof = `TestBirths` prepared-village couple test, feed line already asserted). No Go source touched; CHECKS.md M2/M5 bullets + note 7 rewritten; wiki [[State of M5]] updated. Evidence: `sh checks/G4M2.sh && sh checks/G4M5.sh` rc 0 — G4M2 five PASS (surv 17 ≥ 16, house by day 20, all jobs held, fisher+farmer largest), G4M5 three PASS (Bea child row, TestBirths+TestStubChildNeverWork, death line / no old age / cap 60 max 20). Negative controls: survivors floor 18 → `FAIL: survivors ratchet: below the 16 floor (got '17')` rc 1; cap ≤19 → `FAIL: population passed the 60 cap: 20` rc 1. `./verify.sh` green after commit (no Go change).
- [qa] ./verify.sh -> verify: OK (go test: cmd 318.445s, llm 25.360s, sim cached; gofmt/vet/build clean) | go test ./internal/sim -run '^(TestJobsByNeed|TestBirths)$' -count=1 -v -> PASS TestBirths (2.30s), PASS TestJobsByNeed (0.30s); §6 prepares Food 0 vs Food 100 villages and asserts scarce fisher+farmer > plentiful; TestBirths asserts the 'have a child' feed line (village_births_test.go:78-85) | go test ./internal/llm -run '^(TestJobsByNeedMaterialJobs|TestJobsByNeedMaterialGates|TestVillageStateInUserMessage)$' -count=1 -v -> all PASS (real stub jobForNeed + village-state capture) | Loop-run evidence .git/openloop-evidence/G4M2.txt + G4M5.txt (not re-run per instructions) -> G4M2: 5 PASS (surv 17>=16, house by day 20, every job held, fisher+farmer largest); G4M5: 3 PASS (Bea child row, TestBirths+TestStubChildNeverWork, death/no-old-age/cap 60 max 20); git show HEAD --stat: only checks/G4M2.sh, checks/G4M5.sh, CHECKS.md, NOTES.md, wiki/State of M5.md — no Go source, no user-facing/TUI/CLI/timing change; ACCEPTANCE M2/M5 (T2 wording) met. | Bookkeeping slip only: checks/G4M2.sh:70 still says 'beside the restored GOAL comparison below' though that comparison was removed; negative-control messages were not re-run (they match the scripts' hardcoded die strings).
- (T2) README/CHANGELOG honesty done 2026-12-22: README "The village" + CHANGELOG `## 0.4.0` now state the stock village usually shrinks (seed-1 4320: 17/20 alive, 1 house, deaths with cause; growing village = next goal); Supply-and-load numbers untouched. Docs-only, no source/test touched. Evidence: item check `grep -qi shrink README.md && grep -qi shrink CHANGELOG.md && grep -q "## 0.4.0" CHANGELOG.md` rc 1 before (no mention) → rc 0 after (commit 8d33c44); `./verify.sh` → `verify: OK` (full test run, not cached, on the clean tree at 8d33c44). Wiki [[Docker and docs]] bullet added.
- [qa] Claims: README/CHANGELOG (## 0.4.0) state the stock village usually shrinks — seed-1 4320-tick run ends 17/20 alive, 1 house, deaths with cause (Tomas died: starved); growing village is the next goal; docs-only. | Independent run: go build -o /tmp/opencode/oe-qa ./cmd/openemergence && oe-qa run --seed 1 --ticks 4320 --metrics /tmp/opencode/qa-m.json -> rc 0, "survivors: 17", state a8029c0ea6b8ce20; metrics: 30 days, first pop 20 stock food 20/wood 10, last pop 17, house 1, deaths Tomas/Rosa/Hugo all cause "starved". | ./verify.sh -> verify: OK (gofmt/vet/build clean; go test cmd 252.389s, llm 23.869s, sim cached). | sh checks/G4M1.sh -> PASS TestVillageWorld, metrics day rows, deaths ["starved"], survivors 17>=15, houses 1>=1, rc 0. | Diff d6f93c1..HEAD is docs-only (README.md, CHANGELOG.md, NOTES.md, wiki/Docker and docs.md); no CLI/TUI/timing feature touched. ACCEPTANCE M1 (T2 wording) met by real output above; M2-M8 not claimed or touched by this increment.
- [done-gate regression triage 2026-12-22] `openloop gate` (7 names) rc 1: 6 FAIL. Fixed: `plan fix: refresh the prebuilt ./openemergence` — root binary was stale (0.3.0 vs VERSION 0.4.0); `go build -o openemergence ./cmd/openemergence && chmod +x` → the check's `(./openemergence serve --port 8975 …; curl -sf …/vendor/pixi.min.js …; ./openemergence --version | grep -qx "$(cat VERSION)"; …)` rc 0 (binary prints 0.4.0; gitignored, no commit). Retired 5 goal-1-era gates in CHECKS.md (GOAL.md settles: "A new world starts with **20 villagers**", outcome 5 "10 times per villager per game day"): M2a headless (`survivors: 10`@600 — measured 20), M2b Needs (`-run Needs` = "no tests to run"; `survivors: 10`@3000 — measured 17), M3b map (`len(villagers)==10` — measured 20, tiles 4096, tick advancing), M2a phone (all-buttons ≥44 fails on GOAL-mandated hidden tabs `#personTab/#close/#follow` h=0; scrollWidth 390==innerWidth 390 passes; superseded by M2 yardstick's visible-button reading), M1b-2 ask budget (`asks.per_day` 122.8 total with 20 villagers = 6.1/villager ≤ 10; superseded by G3M1's `--villagers 10` ≤80). Successors verified green: G4M3 rc 0, G4M4 rc 0. Also: stale `oe-m3b` squatted :8904 (bind failure made gate 3's kill report "No such process"); killed by exact PID 2589133.
- [done-gate regression triage, cont.] First retirement attempt failed: `openloop gate`'s parser regex (strings: `\*\*([^*]+)\*\*\s+retired\s*\(superseded by …`) cannot capture an old name containing `*` (the M2b gate names `Needs*`), and `<new>` retires only when it names an active CHECKS.md bullet — "G4M1/G4M3/G3M1 yardstick script" are not bullet names, so 4 of 5 bullets missed while "M2 yardstick script" (an actual bullet) retired the phone gate. Fixed: <new> = "M1 economy ratchet" / "M3 village panels on map" / "M7 choices and cost visible" (all verified green: G4M3 rc 0, G4M7 rc 0 incl. TestVillageAskBudget ≤10/villager) and the M2b name drops the `*`. Gate with the 5 retired names: `gate: every acceptance check passes` rc 0.
- [done-gate regression triage, closed] Full 7-name `openloop gate` on the clean tree at f7bb1c2: `gate: every acceptance check passes` rc 0 (the first background attempt's gate-7 FAIL was this session dirtying the tree mid-run — verify.sh's donegate needs a clean tree; re-run clean: verify rc 0 + all 16 yardsticks rc 0). MILESTONE-MET written (uncommitted, loop-deleted).
- [qa] openloop gate (7 named checks) -> "gate: every acceptance check passes" rc 0; 5 goal-1-era entries retired in CHECKS.md L142-146 with active successors (M1 economy ratchet / M3 village panels / M2 yardstick / M7 choices), binary fix verified below. | ./verify.sh -> verify: OK (cmd 248s, llm 27s, sim cached; gofmt/vet/build clean). | Independent probes: run --seed 1 --ticks 600 -> survivors: 20; --ticks 3000 -> survivors: 17; go test ./internal/sim -run Needs -> "no tests to run"; 1440-tick metrics asks.per_day 122.8 (=6.1/villager <=10); serve --seed 1 -> tiles 4096, villagers 20, tick 3->5, app.js has Graphics + api/state; ./openemergence --version -> 0.4.0 = VERSION; TestAskRules|TestRoutineRules PASS; sh checks/G4M3.sh PASS; sh checks/G4M7.sh PASS (111.6/day <= 10x population). | ACCEPTANCE M1(T2)/M3/M7 successors hold by real output above; this increment was regression triage (retirements + root-binary refresh, gitignored), not a new goal-4 feature, and no behaviour was weakened - retired clauses contradict GOAL.md's 20-villager world / per-villager ask cap, as quoted in the retirement bullets.
- [openloop] attempt 1 on "[devops] Checks scaffold: one yardstick per ACCEPTANCE milestone — checks/G5M1.sh … G5M8.sh (each exits 0 exactly when its milestone's acceptance check passes; red until the milestone closes), the shared fake model checks/g5fake.py (OpenAI-compatible, serves checks/fixtures/g5m5.json and g5m6.json, --capture FILE writes the last request body), and those two fixtures; nothing tests PLAN.md or the loop's own files (check: `for i in 1 2 3 4 5 6 7 8; do test -s \"checks/G5M$i.sh\" && sh -n \"checks/G5M$i.sh\" || exit 1; done; python3 -m py_compile checks/g5fake.py && test -s checks/fixtures/g5m5.json && test -s checks/fixtures/g5m6.json && ! sh checks/G5M1.sh`)" failed (its changes are saved in /home/openloop/openloop-projects/openemergence/.git/openloop-attempt-20261222-225920.363606938.patch): DevOps may not change source, tests or verify.sh, but changed checks/g5fake.py
- [code] g5fake scaffold done 2026-12-22: `checks/g5fake.py` (stdlib ThreadingHTTPServer, 127.0.0.1; GET / readiness, POST /v1/chat/completions cycling the fixture's `{"action","target","say","reason"}` decisions — the shape `internal/llm` `complete()` parses — `--capture FILE` last request body) + fixtures `g5m5.json` (gather/eat/sleep/talk/idle cycle) and `g5m6.json` (always-idle steer); test-first: `checks/test_g5fake.py` red pre-implementation (`can't open file checks/g5fake.py`, 5 failures) → green after (`Ran 5 tests ... OK`); item check verbatim rc 0 (py_compile + fixtures + probe POST + jq content + capture grep); negative control: /tmp copy with non-JSON content → 3 errors `JSONDecodeError`. CHECKS.md bullet + wiki [[Fake model server]] added; no Go source touched.
- [qa] ./verify.sh -> rc 0, verify: OK (gofmt/vet/build clean; go test cmd 247.860s, llm 24.346s, sim cached) | python3 checks/test_g5fake.py -> Ran 5 tests OK (readiness, OpenAI shape, cycle+wrap, capture-last, always-idle) | Independent probe: python3 checks/g5fake.py 8991 checks/fixtures/g5m5.json --capture /tmp/opencode/qa-cap.json -> GET / "g5fake ready", 6 POSTs gather/eat/sleep/talk/idle/gather, capture held last body req6, unknown GET/POST -> 404, bad/non-action fixtures exit 1 | Fixtures/actions match sim.ActionNames and internal/llm complete() decision shape; diff is docs+checks only, no Go source. ACCEPTANCE M5/M6 fake-model leg is scaffolded only — compare/panel themselves are later milestones, not claimed here.
