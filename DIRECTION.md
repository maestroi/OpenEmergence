# DIRECTION — goal 8, "living nature"

**Focus:** none — the goal is met and `DONE` stands; the next step is the DONE gate (all 80 checks, ~27m), whose only open record (T1) was re-run green on f6c3658 (`rc=0`, `survivors: 34` + TestLoadKnobs PASS).
**Parked:** nothing to park — no unchecked items remain; the recorded play gaps (fit-zoom label collisions, phone status-bar clip, feed-ring scroll-away, `--help` wording) stay as NOTES because M9's blind play judged them non-blocking and no user-runnable failing check exists without inventing one.
**Watch:** the loop re-flagged the same stale T1 record a 5th time (00:08 record predates the tree_days fix and every green run since); the DONE gate's re-run is what settles it for good.

**Rulings:**

- **The plan stands.** Do not split items, do not add `[checks]` or `[devops]` items: every item brings its own quick test, M6 and M8 bring the scripts. Add an item only for a check that fails or a fault a tester saw.
- **Numbers are first guesses.** Every number is a rule. A number is changed only when an outcome of GOAL.md fails with it. Exact balance is a later goal.
- **`nature` 0 means nothing changes**: the same state hash as before this goal.
- **Release, tag and merge are done by a person.** The release is proven locally.
- **T1 record stale, no re-verify item (2026-12-26).** The loop's "T1 load-test knobs failing" record predates the tree_days 8→4 fix (2a7d62d); the verbatim CHECKS.md command was run once on HEAD and passes (rc=0, `survivors: 34` + TestLoadKnobs green). The retired `plan T1 ...` entry holds while T1 passes — it does. No fix or re-verify item; the DONE gate re-runs it.
- **Speed flags third pass, no item (2026-12-26).** `grep -c "sh checks" checks/donegate.sh` = 0 (it runs `test -f`/`sh -n` only); G6M8's red is the recorded T5 retirement (CHECKS.md: retired with its milestones, script stays for history), not a live gate. Rulings stand; no speed item, no tool item (`oe-g3` is the T1 check's own build path, `gofmt` is verify.sh's job).
- **T1 re-flagged a 4th time, record still stale (2026-12-26).** The failure record sits at ~00:08 UTC while the fix 2a7d62d landed 00:25:22 — the record predates the fix it describes; only notes/version-bump commits (M8) touched the tree since the green 01:15 run, and none touches sim code. Ruling stands; no re-run (it would repeat a ruled command), no item.
- **Speed flags 4th pass, no item (2026-12-26).** Re-read: `G8release.sh` 28–32 is a pin list for `grep -q '0\.10\.0'`, `donegate.sh` runs `test -f`/`sh -n` only, `G7release.sh`/`G6M10.sh` list pin filenames — none executes another check; the loop's static match hits filenames inside pin lists. Ruling stands; no speed item.
- **No tool item (2026-12-26).** The counted hand-runs (`python3`/`sleep`/`curl` in the play sessions) are the serve-probe job `tools/oe-probe` already does ("replaces the hand-rolled start-serve/sleep/curl/parse job"); a goal-6 ruling already covers them. Sessions use oe-probe; no new tool.
- **T1 re-flagged a 5th time; re-run green, DONE created (2026-12-26).** The loop's failure record again predates the fix; ran the verbatim CHECKS.md command once on f6c3658 → rc=0. Every GOAL.md outcome and ACCEPTANCE M1–M8 is met by recorded-green checks, so DONE stands with the evidence and the DONE gate re-runs all 80. (The ux-deferral ruling is dropped: M9's play ran and filed no fix item — the deferral is spent.)
