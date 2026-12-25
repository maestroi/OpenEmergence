# State of M6 (goal 5: AI decides, net optional, complete)

**2026-12-25 update (done-gate part 2):** `sh checks/G5M6.sh` is green again
with its leg 2 re-recorded for the jobs engine — the net-off fixture run no
longer demands a `starved` line (ruled out, [[Choice prompt]]: the model only
picks a job, the body eats and sleeps by itself; measured 0 starved / 27
alive); the leg now asserts the switch is accepted, the fixture's
out-of-options idle reply is dropped and both floors hold (≥15). Legs 1/3/4
unchanged. The goal-5-era "M6 [!] open" state below is history.

M6a [x], M6b both rungs [x] (net landed, T2 floor), M6 [!] open. The miss is no longer the item's check — `sh checks/G5M6.sh` is green at HEAD — it is the recorded gate `python3 checks/test_g5fake.py` (FAILED errors=1); the guard wants both true at once (NOTES 274). Waiting: M7, CI, M8, release prep, M9. HINTS §M6 carries the diagnosis and dedup diff (saved patches gone). NOTES-archive's M6 hits are goal-1/3 ids — excluded.

## Target and today
- Target: one green gate — G5M6.sh's four legs (net-off logs `died (starved)`; net-on survivors ≥15, never zero; stub ≥15; compare prints --safety-net) + `./verify.sh` passes + every recorded gate passes.
- Today (HEAD 93809e1; measured at f0c22bc): G5M6.sh rc 0 all legs (net-on 17, stub 18); Go side green (`go test ./...` ok, cmd 256.8s). RED: test_g5fake.py → Ran 5, FAILED (errors=1) (openloop.log 14:55:42). capture test PASS. Best vs red: OK ×5, only with saved dedup patch, scratch clone.

## What was observed
1. Collision pinned: 1b19d2c's append-all capture (g5fake.py:51-54) vs scaffold `test_capture_holds_last_request_body` (test_g5fake.py:113-119 — POSTs the SAME body twice, `json.load`s the file) → `Extra data: line 2 column 1`. (NOTES 276; HINTS §M6(1).)
2. Cause-removal both ways: scratch clone + attempt-2 patch → test_g5fake OK ×5, capture PASS, dedup PASS, G5M6 rc 0; red control: stash the patch's g5fake.py → dedup gate FAILs rc 1. (NOTES 276; HINTS.)
3. Zero-`starved` premise false: the only zero plateau (24/24, FARM_CAP 104-118 × PREV_D 6-8) came from a net correcting a t1 hunger-20 well-fed choice; that build verify-RED on 4 boundary tests; the faithful net floors 1-2 starved over ~200 configs, both paths agreeing once the scripted brain carries ModelBacked. (NOTES 260-267; wiki Model client and fallback.)
4. World food-short: regrow ≈80 food/day vs ≈96/day demand at pop 20; stragglers remote forayers looping gather→idle on stripped bushes, stock 0; stub seed-1 1440 ends 18 alive, Tomas/Rosa starved with 23/27 food in store. (NOTES 199, 265.)
5. No lever moves the floor: ID%2/ID%6 farmers (5/4), regroup-home (11), slack cap (5/8), thresholds ≥30/≥20 (2), energy gate, fishing (floor 1), camping, deeper farmer cap, auto-deposits ≥22-40 (2-3), fish-first-at-90 (0 survivors). (NOTES 257, 266.)
6. Landed net clears the target: net-on seed 1 → 17 survivors/3 starved, seeds 2-3 → 15/15; net-off 20 starved; stub hashes untouched. (NOTES 269-270.)
7. Both fix attempts died on verify mechanics, not the collision: attempt 2 on the documented TestSaveConfirmationVisible chrome TempDir flake (LESSONS:13; HEAD Go green); the 13:43 attempt's dedup test PASSED on pre-change code per the loop's TDD gate, contradicting the measured red control (fails on append-all) — accepted shape/order unexplained. (NOTES 275, 277; HINTS §M6(2).)

## Causes
- Collision (only red today): for obs 1-2 (removed/restored both ways); against none; untested: real-tree commit, TDD-gate shape (obs 7).
- Zero premise false (old target): for obs 3; against none — ruled, rewritten, check green; nothing untested (PLAN.md:99-119 bars re-tuning).
- Economy shortfall: for obs 4-5; against obs 3 (zero reachable in same economy), obs 6 (net clears floor); goal-6 balance untested (non-goal).
- Net window (corrects only ≥70): for obs 4; against obs 3/5 (≥40/≥30 widening kept floor 1-2); boundary-crossing untested (barred).
- Tuning: tested and removed — ~200 configs, every lever, never broke 1. Not a cause.
- Verify flake (TestSaveConfirmationVisible): for obs 7; against documented class, isolated re-run passes, HEAD green; real-tree verify with patch untested.
- TDD red-first ordering: for obs 7; against same test measured red on append-all; gate-satisfying ordering untested.

## Tried
- M6b a1 tuning (preventive forage, ID%3 farmers, deposits, errand): starved 20→2, surv 15; alone; aborted.
- Rung-1 flag only: off 20 starved green, on==off; alone; 1dea58a.
- Handoff net (zero era): zero 24/24, rc 0; verify RED 4 tests; alone; no commit.
- Faithful net+fish, ~200 configs: floor 1-2; alone; no commit.
- 1b19d2c: T2-floor rewrite + append-all capture: check green, negative control fails on rung-1; broke test_g5fake errors=1; committed/reverted/recovered.
- Attempt 2 dedup+test: scratch all green; verify chrome flake; uncommitted.
- 13:43 dedup re-apply: TDD gate, test passed pre-change; rejected.
- Never tried: dedup on real tree w/ flake-aware verify + red-first; faithful net vs rewritten leg (moot).

## What the failures have in common
Zero era: every run failed only net-on zero — 1-2 stragglers at remote stripped bushes, stock 0, food 0-2 at death; zero only from an out-of-bounds net. Complete era: every run had G5M6.sh green and failed on another layer — scaffold json.load reader, verify chrome flake, TDD ordering. Both: each change cleared the attacked leg while a different pinned constraint still failed; the one change green against every reader (dedup, scratch) was never committed on the real tree.

## Next
Best-supported: the capture-format collision — only red left; dedup is the only shape satisfying all three recorded readers, green in scratch, red control measured. It explains the commonality: the guard's red is the collision; every failed attempt died clearing it, none on the product side. Cheapest disproof: on the real tree add checks/test_g5fake_dedup.py, see it red on append-all, apply the dedup diff (HINTS §M6(2)), run the 5 verify commands (test_g5fake OK ×5, capture PASS, dedup PASS, G5M6 rc 0, commit → ./verify.sh; re-run TestSaveConfirmationVisible isolated if it flakes); fix stale wiki/Fake model server.md:16. Still errors or G5M6 breaks → collision wrong. TDD gate rejects again with the control measured → cause is the gate mechanics (flake + ordering kill sessions before any fix lands): land the test file alone first, seen red.