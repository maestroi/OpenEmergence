# Try it: plans of their own, part 1

This guide checks the first part of the plans goal yourself: the rule
`own_plans`, the choice of a plan, and the two kinds that exist so far —
"a trade" (reach the next level in a job it is not the best in yet) and
"get closer" (become friends with somebody it knows a little). It shows
the feed lines when a plan begins and ends, the plan near the top of a
person's panel, the three checks behind GOAL outcomes 5, 8 and 9, and
what a longer run counts. It needs Go 1.22 or newer and a browser;
nothing is downloaded and nothing is fetched from another site.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see the version in the file `VERSION`:

        0.17.0

## Watch plans begin

2. Serve a new village with the built-in brain:

        ./openemergence serve --seed 1 --port 8080

    Open the URL it prints. Wait about a minute and a half (the first
    day's mornings) and the feed shows the first plans, for example:

        Mira wants to get closer to Hugo.
        Tomas wants to get closer to Luna.
        Ana wants to get closer to Nila.

    Measured on this build: at tick 215 (day 1) all 20 grown-ups held a
    plan, every one of them a "get closer" plan — trades need a level
    difference first, so they come later.

3. Select a person. Near the top of its panel, under what it is doing,
    the plan shows with why and how far it is, for example:

        Wants to get closer to Hugo · 8 of 30 · day 1 · wants to get closer to Hugo

    The same line is in `/api/state` as the villager's `own_plan`. A
    trade plan reads like "Wants to become a beginning farmer · level 0
    of 1 · day 2".

4. Keep watching, or play headless for a while and look at the save:

        ./openemergence run --seed 1 --ticks 14400 --llm stub --save /tmp/opencode/plans.json

    In the save's `decisions`, plan answers are `trade:<job>` and
    `closer:<name>`. Measured on seed 1 for 100 days: 133 plans begun
    (27 trades, 106 get-closer), 63 reached and 42 given up — the
    first trade being Rosa's at tick 1046, `trade:toolmaker`. The feed
    says each end once: "… is a beginning farmer now, as wanted.",
    "… and … are friends now, as … wanted.", or "… gave up getting
    better at farmer." / "… gave up getting closer to …".

## Check the three outcomes of this part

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

The reports land in `.git/openloop-evidence/own-plans-ask-cap.txt`,
`own-plans-off-old.txt` and `own-plans-save-replay.txt`.
