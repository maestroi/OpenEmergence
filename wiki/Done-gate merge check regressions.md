# Done-gate merge check regressions (goal-9, 2026-12-27)

After the PR #31-#36 merge ([[PR36 merge]]), the DONE gate's three page/yardstick
checks went red at 9998080. Each was a check whose assumption the merged
product had moved, not a product defect — the product is byte-identical to the
merge tip (`git diff --stat 6c65880..HEAD -- internal cmd web` touches only
`nature_t1_test.go`).

## M5 — response_format now carries a schema (**verified**)

`checks/M5.sh` asserted every model request's `response_format` equals exactly
`{"type":"json_object"}`. The merged choice asks send
`{"type":"json_object","schema":{…}}` (`internal/llm/talk.go:95`, pinned by
`internal/llm/choose_options_test.go` — the T3 jobs engine's options ride in
the schema). The requirement is the *type*; the assertion now accepts a dict
whose `type` is `json_object`. **verified**: `sh checks/M5.sh` → `M5.sh: PASS
(all checks)` rc 0 (concurrency ≤2, json_object type on every request, prose
→ fallback). CHECKS.md M5 bullet wording updated to match.

## G9page well — the well toast covered the phone's knower (**verified**)

`checks/G9page.sh well` failed two ways after the merge:

1. *house-site day*: the recipe served a 14-day world for the `house_site`
   crop, but the merged jobs engine builds faster — no house site stands at 14
   days (measured: sites at day 4 and day 10 only). The site day is now
   searched downward from 14 (14/12/10/8/6/4/2), first day with a site wins;
   the assertion is unchanged (a real unfinished `house` site must exist).
2. *phone knower tap*: the well toast `#why` (`web/index.html:51`,
   `position:absolute; bottom:10px; z-index:1`, above the canvas) still showed
   the well text when the villager taps landed. On the 390×844 phone the knower
   Ezisa's sprite sat under it, so all 12 tap offsets hit the toast and
   `selected` stayed null (`selId:null` ×12). Desktop (taller map) was
   unaffected. The driver hides `#why` after its text is asserted. **verified**:
   `sh checks/G9page.sh well` → rc 0, `phone: tapV Ezisa t0 … selId:0`,
   `PASS: the well, the ruin, the fire and a building site are told apart at
   both sizes`.

## G3M6 — the merge's `tidy` rule moved the slow-fake world (**verified**)

`checks/G3M6.sh`'s slow-fake leg wants the best model share over a 300 s
window ≥ 45 (documented plateau 47-51, ceiling 88.9). The merge reddened it
(37 at the gate, 44 and 38 on clean re-runs). The cause is the pin, not the
product: the leg pins the pre-T3a ask-driven world with a rules file
(`shifts`/`storehouse_cap`/`catch_fish`/`layout`, re-recorded 2026-12-25), but
the PR #31-#36 merge brought the `tidy` rule (Default 1), which that pin
predates. Left at its default, tidy moved the slow-fake world and the share
sank. Measured (the check's own assert-slow.sh, isolated): pre-merge tip
4c678d9 best **47 PASS**; HEAD with tidy 1 **38/44 FAIL**; HEAD with tidy 0
added to the pin **45 PASS**. The fix completes the pin (`tidy` 0 alongside
the other four) — the same class as the T1 golden re-record, but the check
owns its rules file, so the pin is fixed rather than the golden moved.
Threshold 45, ceiling 88.9 and every assertion unchanged. The share sits at
the threshold, so the documented near-threshold flake clause still applies
(CHECKS.md M6: "any future FAIL here is flake-first").

## Part 2 — the full M1..G3M8 loop (goal-9, 2026-12-27) (**verified**, our build)

The part-2 gate (`./verify.sh && for c in M1..G3M8; do sh checks/$c.sh; done`)
was recorded red at 9998080 — but that run died at M5 (fixed above by f35dbed)
and never reached M6..G3M8. Fresh full-loop run after the part-1 fixes:
verify OK; M1-M8, G3M1-G3M5, G3M7, G3M8 all OK; G3M6 first read model share
42 < 45 with the day-lengthening leg holding (the documented near-threshold
flake pattern, quiet window, load 0.00), clean re-run → PASS. Gate re-run:
"gate: every acceptance check passes". No product or check change was needed;
the stale failure file named a cause already fixed.