# Try it: plans of their own, part 3

This guide checks the third part of the plans goal yourself: watching
the plans. The first two parts made the four kinds of plan and made
them work out; this part makes sure they are said truly — the panel,
the feed, the life story and what people say about a plan all match
the plan the person has — and that the page shows it, on a desktop
and on a phone. It needs Go 1.22 or newer, a browser, and
`chrome-headless-shell` for the browser check; nothing is downloaded
and nothing is fetched from another site.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see the version in the file `VERSION`:

        0.17.0

## Watch the plan near the top of the panel

2. Serve a new village with the built-in brain:

        ./openemergence serve --seed 1 --port 8080

    Open the URL it prints. Within the first day the feed shows plans
    beginning, for example (measured on this build):

        Mira wants to become the teacher, and first to learn to write.

    Select a person. Near the top of its panel the plan shows with
    why and how far it is. On the seed-1 village at tick 2880 the
    browser check reads, exactly as in `/api/state`'s `own_plan`:

        Wants to become the teacher · learning to write first · step 1 of 2 · day 21 · wants to learn to write, then become the teacher

    The teacher line says which of the two steps it is on: "step 1 of
    2" while learning to write, "step 2 of 2" when teaching at the
    school. Other kinds say their own how far — "level 1 of 2" for a
    trade, "25 squares from its home · looking for a place" for live
    near, "score of 30" for get closer.

## Hear them talk about it, and read the life story

3. Keep watching into the evenings. People talk about their plans:
    the holder states the wish — "I want to live near you.", "My plan
    is to become a good builder. I am at level 1 of 2." — and the
    friend asks how it is going. The words use the plan's own
    numbers, the same as the panel line.

    Plans end reached or given up, each end said once in the feed:

        Hugo gave up becoming the teacher.
        Mira is a good builder now, as wanted.

    The person's life story keeps the ended plans, in the same words
    as the feed. On the seed-1 village at tick 14400 the browser
    check reads, in the life story of the person who made it:

        Day 28, autumn — Got closer to Ada and became friends, as wanted.

    Play headless for 100 days to see the counts:

        ./openemergence run --seed 1 --ticks 14400 --llm stub --save /tmp/opencode/plans.json

    You should see:

        survivors: 47
        state: 25c228274daa3f68

    Measured on seed 1 for 100 days: 131 plans begun, 51 reached and
    53 given up.

## Check the outcomes of this part

4. Outcome 6 — it is said truly:

        sh checks/own-plans-said-truly.sh

    The tests pin that the talk view carries the plan's own numbers
    (so a conversation says the same as the panel line), that plan
    subjects come up in talk for all four kinds, that the built-in
    plan lines pass the truth check in played villages, that a line
    claiming a level the plan does not have is refused, and that the
    life story words every kind, reached and given up.

5. Outcome 7 — the page shows it:

        sh checks/own-plans-page.sh

    In a real browser, at 1280x800 and at 390x844, the check reads
    the plan near the top of the panel with why and how far, the
    feed's begin and end lines, and an ended plan in the life story
    — nothing cut off or covering something else, and no page
    errors. It takes about a minute. The pictures land in
    `.git/openloop-evidence/own-plans-page.*.png`.

6. The outcomes that must still hold — 5, 8 and 9:

        sh checks/own-plans-ask-cap.sh
        sh checks/own-plans-off-old.sh
        sh checks/own-plans-save-replay.sh
        sh checks/own-plans-teacher-near.sh

    Outcome 5: no tick has more questions with `own_plans` than
    without it, and nobody is asked about a plan more than once in
    three days. Outcome 8: with `own_plans` 0, seeds 1 to 3 for
    14400 ticks end in the version 0.17.0 states. Outcome 9: a save
    in the middle of plans loads and continues exactly, and replays
    exactly. The teacher-near check covers outcomes 1, 3 and 9 for
    the teacher and live-near kinds.

The reports land in `.git/openloop-evidence/own-plans-said-truly.txt`,
`own-plans-page.txt`, `own-plans-ask-cap.txt`, `own-plans-off-old.txt`,
`own-plans-save-replay.txt` and `own-plans-teacher-near.txt`.

## Quit

7. Stop the server from its terminal with `Ctrl+C`, or, if you
   started it in the background, kill the process you started by
   its PID. A headless `run` ends by itself.
