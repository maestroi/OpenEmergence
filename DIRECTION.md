# DIRECTION

**Focus:** the T2 rewrite — `checks/G4M1.sh` to T2's outcome 1 (run completes, ≥15/20 alive, ≥1 house,
deaths-with-cause, metrics columns, `TestVillageWorld`), proving `sh checks/G4M1.sh`; the committed
tree already meets the new bar (surv 17, house 1, deaths Tomas/Rosa/Hugo `starved` — run this review),
so it is a script + CHECKS.md rewrite with no economy work. Then G4M2/G4M5 (prepared-village need-mix
and couple tests), then the README/CHANGELOG honesty line.

**Parked:** food-balance/economy work (T2: out of this goal; wiki [[State of M1]]/[[State of M5]]
carry the measurements to the next goal) — do not restart the M1/M1e/M2b/M5b levers and do not restore
the strict legs; no donegate speed item (script read again this run: 0 `checks/M[0-9]` refs — the
flag is stale); no `tool:` item (the `func` count is the retired M1 Go-test source in NOTES.md;
oe-metrics/oe-probe/m1sweep cover the real jobs).

**Watch:** the REGRESSION detector keeps re-queueing the same false-premise M2/M5 duplicates (third
time; the log's triage agrees "got stricter, nothing broke") — expect re-detection until G4M2/G4M5
pass with the T2 rewrites; do not re-file.

**Rulings:**
- The recorded `M7 yardstick script` FAIL (2026-12-21 03:27, "a binary/save/metrics file is committed") is stale: the gate fix landed 03:57 (fdac887; QA's post-fix whole-surface run recorded verify: OK + 17/17 yardsticks rc 0) and `git ls-files` shows tracked PNGs only under `web/art/` + `docs/`, no tracked binary/save/metrics; no fix item, do not re-run. Re-confirmed 2026-12-21 (lead review): `git ls-files` still 24 PNGs, 0 outside `web/art/`+`docs/`, tree clean at d55c0a9. Re-confirmed again 2026-12-22 (lead review): `git ls-files` PNG scan outside `web/art/`+`docs/` empty. Re-confirmed once more 2026-12-22 (this review): 0 outside `web/art/`+`docs/`.
- The donegate re-run flag is stale (2026-12-22, lead review read the script): `checks/donegate.sh` runs no yardstick (de-duped 2026-12-22, pinned by `cmd/openemergence/donedup_test.go`) — no speed item; M4c's 4m stays proportionate (parked ruling holds). Re-confirmed 2026-12-22 (this review): 0 `checks/M[0-9]` references in the script.
- **The loop's regression duplicates are false-premise; do not re-file** (2026-12-22, lead review): `regression [M2 jobs-shift yardstick]` and `regression [M5 children are born]` invert causation (the "passed" commits carried the withdrawn weakenings; the "broke" commits restored GOAL's numbers) and both legs are now removed by T2's goal change — expect re-detection until G4M2/G4M5 pass with the rewrites. The earlier amendment-escalation rejection is moot: T2 supersedes the numbers by the user's own ticket, no amendment is asked.
- **TICKETS T2 (urgent goal change, 2026-12-22 15:52) supersedes GOAL outcomes 1/2's numbers** (a goal change wins over GOAL.md; GOAL.md is never edited): village-survives = run-completes + ≥15/20 alive + ≥1 house + deaths-with-cause; need-mix and births are proven by prepared-village tests, not the 30-day run. The blocked M1/M1e/M2b/M5b `- [!]` records are retired by the goal change (unedited); food-balance work is out of this goal and the wiki measurements carry to the next goal; the strict legs' red is the retired attempt's record. The MVP is T2 outcome 1, delivered by the (T2) G4M1 rewrite — the committed tree already meets it (surv 17, house 1, deaths with cause; `sh checks/G4M1.sh` + wiki [[State of M1]], this review), so the remaining ladder is three script/doc rewrites, not economy work. Full text in PLAN §Rulings.
- This run's re-confirmations (2026-12-22, lead review): `./verify.sh` rc 0 `verify: OK`; `sh checks/G4M1.sh` rc 1 on the old strict clauses — `FAIL: villagers starved: Tomas/Rosa/Hugo` with TestVillageWorld + metrics-day-rows PASS (every T2 outcome-1 leg holds on the tree); M7 stale and donegate-stale re-confirmed above; no `tool:` item (`func` = retired M1 test source, oe-metrics/oe-probe cover the real jobs); REFERENCES.md and CHECKS.md exist (weak-check note 7 added for the T2 supersession); T2 marked `- [~]` in TICKETS.md.
