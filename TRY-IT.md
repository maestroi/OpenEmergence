# Try it: plans of their own, part 2

This guide checks the second part of the plans goal yourself: the two
kinds that complete the set — "the teacher" (teach at the school,
learning to write first when the person cannot write yet) and "live
near" (a home at most 6 squares from a parent, a grown-up child, a
sibling or a close friend). The first part's two kinds, "a trade" and
"get closer", are still there. It shows the feed lines when a plan
begins, the counts of a 100-day run, and the three checks behind GOAL
outcomes 5, 8 and 9. It needs Go 1.22 or newer and a browser; nothing
is downloaded and nothing is fetched from another site.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see the version in the file `VERSION`:

        0.17.0

## Watch plans begin

2. Serve a new village with the built-in brain:

        ./openemergence serve --seed 1 --port 8080

    Open the URL it prints. Within the first day the feed shows
    teacher plans, for example (measured on this build: by tick 40):

        Eero wants to become the teacher, and first to learn to write.
        Kiran wants to become the teacher, and first to learn to write.
        Bea wants to become the teacher, and first to learn to write.

    A writer offered the plan reads "… wants to become the teacher."
    instead. "Live near" plans come later, once a village has homes
    far apart and grown children, for example:

        Mira wants to live near Ada, its sibling.

    Select a person. Near the top of its panel, under what it is
    doing, the plan shows with why and how far it is, for example:

        Wants to become the teacher · learning to write first · day 1 · wants to learn to write, then become the teacher
        Wants to live near its sibling Ada · 25 squares from its home · looking for a place · day 1 · wants to live near Ada

    The same line is in `/api/state` as the villager's `own_plan`.

3. Keep watching, or play headless for 100 days and look at the save:

        ./openemergence run --seed 1 --ticks 14400 --llm stub --save /tmp/opencode/plans.json

    You should see:

        survivors: 47
        state: 25c228274daa3f68

    In the save's `decisions`, plan answers are `trade:<job>`,
    `teach`, `near:<name>` and `closer:<name>`. Measured on seed 1
    for 100 days: 131 plans begun (87 get-closer, 20 teacher,
    19 trades, 5 live near), 51 reached and 53 given up. A "live
    near" plan is reached only when the two homes are at most 6
    squares apart (`own_plans_near`); the midnight move takes the
    holder, its partner and its small children into a free place
    within reach, and nobody else loses a bed by it.

## Check the outcomes of this part

4. The two new kinds, and the save on the day of a move:

        sh checks/own-plans-teacher-near.sh

    The tests pin that a teacher plan is offered with learning to
    write first, is reached by a counted morning at the school and
    is given up when the school burns down; that a live-near plan is
    reached only within 6 squares and moves as described above;
    that all four kinds begin in real runs (seeds 1 to 3, 100 days);
    and that a save taken on the day of a move loads and continues
    exactly.

5. Outcome 5 — the AI is not flooded:

        sh checks/own-plans-ask-cap.sh

    The test plays seeds 1 to 3 for 100 days with and without the
    rule, from the decision log: no tick has more questions with
    `own_plans` than without it, the five-a-tick cap holds, and
    nobody is asked about a plan more than once in three days.

6. Outcome 8 — nothing changes without it:

        sh checks/own-plans-off-old.sh

    With `own_plans` 0, seeds 1 to 3 for 14400 ticks end in the
    version 0.17.0 states:

        state: 2cc143a27605c263
        state: 6880b197fe48ada2
        state: 6cd9a2e9551facad

7. Outcome 9 — save, load and replay are exact:

        sh checks/own-plans-save-replay.sh

    The test saves a world in the middle of plans, loads it, and
    continues both worlds to the same state hash; then it replays
    the save exactly. The script also saves and replays through the
    binary and expects `replay ok`.

The reports land in `.git/openloop-evidence/own-plans-teacher-near.txt`,
`own-plans-ask-cap.txt`, `own-plans-off-old.txt` and
`own-plans-save-replay.txt`.

## Quit

8. Stop the server from its terminal with `Ctrl+C`, or, if you
   started it in the background, kill the process you started by
   its PID. A headless `run` ends by itself.
