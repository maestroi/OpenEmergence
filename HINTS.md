# HINTS — investigation findings for the open increment(s)

## M6

Increment: "M6 AI decides, net optional, complete: rework the M6 fixture/yardstick area as a
whole — `checks/G5M6.sh` plus the safety-net wiring of `run`/`compare`/g5fake — so one green
gate proves the whole behaviour … the G5M6.sh net-on leg uses that T2-floor discriminator
instead of the false `die "the net-on run starved a villager"` line, every other leg stays,
and `./verify.sh` passes with the rewritten gate (check: `sh checks/G5M6.sh`)"

### Measured state of the tree first (this session, HEAD f0c22bc)

- `sh checks/G5M6.sh` → **rc 0, all four legs PASS** (run by me): prompt words; net-off 20
  starved vs net-on survivors 17 ≥ 15; stub 18 ≥ 15; compare on/off. The G5M6.sh rewrite the
  item asks for already landed at 1b19d2c — the check itself is green on this tree.
- What is RED: `python3 checks/test_g5fake.py` → `Ran 5 tests … FAILED (errors=1)`; the error
  is `test_capture_holds_last_request_body`, `json.load` on the capture raises
  `JSONDecodeError: Extra data: line 2 column 1`. That is the guard's "FAILED (errors=1)":
  the loop ran the recorded gates, found this one broken by the increment's own commit, and
  kept the item open (openloop.log 13:10:22 "the item broke 1 thing(s) that passed before
  it; it stays open"). `python3 checks/test_g5fake_capture.py` is green.
- Attempt 2 (13:10–13:23, 0 commits) built the reconciliation; its patch is saved at
  `.git/openloop-attempt-20261223-132301.762384600.patch`. It died at verify: the recorded
  tail is a `go test ./...` FAIL, and the session's last step was re-running
  `TestSaveConfirmationVisible` in isolation — the documented chrome-profile TempDir-cleanup
  flake class (LESSONS.md:13; NOTES 28/40/235/249). The patch itself is sound (below), and
  the tree's Go side is green at HEAD (measured: `go test ./...` → all packages ok, cmd
  256.8s — so verify passes once the Python fix lands).

### (1) Root cause, with file:line

The append-all capture that landed at 1b19d2c — `checks/g5fake.py:51-54` (`do_POST` appends
every request body, one JSON per line) — collides with the recorded scaffold gate
`checks/test_g5fake.py:113-119`: `test_capture_holds_last_request_body` POSTs the **same**
body twice (`chat()` at :76-78 sends the identical `{"model":"fake", …, "content":"probe"}`
both times) and then `json.load`s the **whole** capture file (:117). With append-all the file
is two identical JSON lines → `Extra data: line 2 column 1` → errors=1.

Both readers are recorded ground truth and neither may change (guard: "Do not edit, skip or
loosen any of these … a reference-suite file is outside ground truth, never a wrong golden"):

- `checks/test_g5fake_capture.py:48-61` (CHECKS.md:323, landed with 1b19d2c) demands every
  **distinct** body in order — `checks/G5M6.sh:39-50` greps the capture for eight prompt
  words across a 200-tick run whose asks come from many villagers; a last-request-only
  capture is provably flaky (the last ask can be an adjacent-bush villager whose prompt
  omits `distance` by M6a's design — observed at 1b19d2c, NOTES 271).
- Reverting append-all would undo 1b19d2c's fix and break its own gate ("do not undo another
  item's fix to pass this one").

The two readers reconcile **only** at the intersection: collapse a repeat of the immediately
preceding body. Identical bodies carry identical words, so no prompt-word grep loses one; a
capture of one repeated body stays a single JSON document for the `json.load` reader. That
is attempt 2's fix, and it is the only shape that satisfies all three gates plus the item
check (a JSON-array capture is dead on arrival: test_g5fake.py:118 indexes the doc as a
dict, `captured["model"]` → TypeError on a list).

Cause-removal experiment (run this session): real tree (append-all, no dedup) →
test_g5fake.py errors=1 (measured); scratch clone `/tmp/opencode/m6-dedup` with the saved
patch applied → test_g5fake.py **OK, all 5** (measured). Removing the dedup conflict removes
the failure exactly — the cause is pinned, not just correlated.

### (2) The exact edit

Apply the saved patch, excluding its NOTES.md hunk (NOTES.md moved on; write the entry
fresh): `git apply --exclude=NOTES.md
.git/openloop-attempt-20261223-132301.762384600.patch` — verified `git apply --check` clean
on HEAD. Substance (≤40 lines):

```diff
--- a/checks/g5fake.py            (do_POST, :51-56; and main())
+++ b/checks/g5fake.py
         with self.server.state_lock:
             if self.server.capture_path:
-                with open(self.server.capture_path, "a") as f:
-                    f.write(raw.decode("utf-8", "replace") + "\n")
+                text = raw.decode("utf-8", "replace")
+                if text != self.server.last_capture:
+                    with open(self.server.capture_path, "a") as f:
+                        f.write(text + "\n")
+                    self.server.last_capture = text
             decision = self.server.decisions[...]
 ...
     srv.capture_path = args.capture
+    srv.last_capture = None
```

plus new file `checks/test_g5fake_dedup.py` (pins the contract: same/same → whole file is
one JSON document; other/same → `["same","other","same"]` kept in order — only immediate
exact repeats collapse), a CHECKS.md bullet
("**g5fake capture collapses consecutive repeats**"), and one wiki line in
[[Model client and fallback]]. Nothing else: G5M6.sh, run/compare wiring and the Go tree are
untouched (the item's check is already green there).

Scratch-copy verification (/tmp/opencode/m6-dedup, patch applied — ALL measured this session):
- `python3 checks/test_g5fake.py` → `Ran 5 tests … OK` rc 0
- `python3 checks/test_g5fake_capture.py` → `PASS: capture holds every request body, in order` rc 0
- `python3 checks/test_g5fake_dedup.py` → `PASS: consecutive repeats collapse; every other body kept in order` rc 0
- `sh checks/G5M6.sh` → rc 0, all four legs (`survivors 17 >= 15`, stub `18 >= 15`)
- TDD red control (measured): `git stash` the patch's g5fake.py (back to append-all HEAD) →
  `python3 checks/test_g5fake_dedup.py` → `FAIL: a capture of one repeated body must be a
  single JSON document (json.load reader): Extra data: line 2 column 1 (char 19)
  ('{"marker": "same"}\n{"marker": "same"}\n')` rc 1; restored → PASS rc 0.

### (3) Verify commands and expected output (in commit order)

1. `python3 checks/test_g5fake.py` → `Ran 5 tests in ~0.6s` + `OK`, rc 0 (was errors=1).
2. `python3 checks/test_g5fake_capture.py` → `PASS: capture holds every request body, in order`, rc 0.
3. `python3 checks/test_g5fake_dedup.py` → `PASS: consecutive repeats collapse; every other body kept in order`, rc 0.
4. `sh checks/G5M6.sh` → four `PASS:` lines + `G5M6.sh: PASS (all checks)`, rc 0 (the item
   check; unchanged — if it fails here the dedup broke leg 1, which should be impossible:
   the first occurrence of every body is always written, `last_capture` starts None).
5. Commit, then `./verify.sh` → `verify: OK`. If `TestSaveConfirmationVisible` flakes
   (chrome-profile TempDir cleanup, documented), re-run
   `go test ./cmd/openemergence -run 'TestSaveConfirmationVisible$' -count=1` → ok, then
   re-run verify; do not touch the test.

### (4) Pitfalls and dead ends (from NOTES.md / wiki, all measured)

- **Never re-tune for zero `starved`** on the net-on leg: the lead's ruling (PLAN.md:99-119)
  — the only zero plateau (FARM_CAP 104–118 × PREV_D 6–8, 24/24) corrects a t1 hunger-20
  well-fed choice and is verify-RED on TestPlanSurface/TestFastFakeShare/
  TestSourceMarkFeedLines/TestM7PanelCarriesModelReason; the GOAL-faithful net floors at
  1–2 starved over ~200 swept configs. The T2 floor ≥15 is the recorded discriminator and
  the current G5M6.sh leg states it correctly (lines 69-79).
- **Do not edit** `checks/test_g5fake.py` or `checks/test_g5fake_capture.py` (recorded
  gates), **do not revert append-all** (undoes 1b19d2c; breaks CHECKS.md:323's gate), **do
  not** bake a point-in-time red control into any recorded check (PLAN §Rulings 87-98).
- **No sweep applies**: this increment has no free numbers left — every measured target
  holds (net-on 17 ≥ 15, stub 18 ≥ 15, net-off 20 starved, compare prints the setting). The
  net's knobs were swept at rung 2 (`tools/oe-g5m6b2-sweep.sh`, plateau 16-17); the remaining
  failure is a capture-format contract collision, not a value. Do not invent one.
- Attempt 2's failure was the verify flake, not the patch — confirmed: `go test ./...` on the
  real tree at HEAD f0c22bc → all packages ok (cmd 256.8s, llm 23.3s, sim cached), i.e.
  TestSaveConfirmationVisible passes in this full run; the attempt-2 tail FAIL was the
  transient chrome-profile TempDir race (LESSONS:13). Keep the increment small (LESSONS:37).
- Stale doc to fix in the same increment: `wiki/Fake model server.md:16` still says capture
  "overwrites … last request body" — wrong since 1b19d2c; update it with the dedup landing.
  ([[State of M6]] is the loop's page — never edit it.)