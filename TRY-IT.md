# Try it: families get houses of their own

This is the guide to check part 1 of this goal yourself: houses that
belong to families. A couple, their children, a grown child who has no
partner yet and an old parent who is left alone live together; people
without family share houses of their own instead of being squeezed into
a family's house; a stone house holds 10 people of one family and 6 who
are not one family; and the village builds a house only when a household
has no fitting house. It needs Go 1.22 or newer. Nothing is downloaded
and nothing is fetched from another site.

This part covers outcomes 1 to 4, 9 and 10 of GOAL.md. Growth that
follows homes, food and land, and the page showing whose house it is,
come in later parts and are not in this build. Every step below was run
against a fresh build of this tree; the output quoted is the output
those steps actually gave.

## Build

1. Build the binary and check its version:

        go build -o /tmp/opencode/openemergence ./cmd/openemergence
        /tmp/opencode/openemergence --version

    You should see the version in the file `VERSION`:

        0.17.0

## The two house rules

2. Look at the two new admin rules, and at `people_max`, which this
   part still leaves at 60:

        /tmp/opencode/openemergence rules | grep -A5 '"name": "stone_house'

    You should see `stone_house_family` with `"default": 10` and
    `stone_house_shared` with `"default": 6`, each allowed from 1 to
    20. A wooden house still holds 5. In the admin panel of the page
    (step 3) these are ordinary rules: change them while the village
    runs and the change counts from the next tick.

3. Start a village on the page and check the same numbers on the
   server that feeds it:

        /tmp/opencode/openemergence serve --seed 1 --port 8941 --day 1s

    Open http://localhost:8941 in a browser, click **Admin**, and find
    `stone_house_family` (10) and `stone_house_shared` (6) in the
    Rules section. In a second terminal, the same answer comes back as
    JSON:

        curl -s http://localhost:8941/api/admin/rules | python3 -c "import json,sys; d=json.load(sys.stdin); print({r['name']: r['value'] for r in d['rules'] if r['name'] in ('stone_house_family','stone_house_shared','people_max')})"

    You should see:

        {'stone_house_family': 10, 'stone_house_shared': 6, 'people_max': 60}

    Press **Ctrl+C** in the terminal running `serve` to stop it.

## One village for 200 days

4. Play seed 1 for 200 days with the built-in brain, headless:

        /tmp/opencode/openemergence run --seed 1 --ticks 28800 --llm stub | tail -n 2

    You should see:

        survivors: 59
        state: a9d5519f6b0c95bc

    One village is not the proof. Outcomes 1 to 3 are measured over
    twelve villages, seeds 1 to 12, to day 200, in the next step.

## The twelve-village proof and the demand rule

5. Run the checks for outcomes 1 to 4. Each prints its name and PASS:

        sh checks/homes-families-together.sh
        sh checks/homes-one-family.sh
        sh checks/homes-not-packed.sh
        sh checks/homes-demand-builds.sh

    Together they hold, on day 200 over the twelve villages: no couple
    lives apart and no small child lives away from a living parent, 50
    of 50 grown children without a partner who have a living parent
    live with one, 0 of 196 houses hold two families, no house is over
    its capacity, and nobody lived outside for more than 3 days while
    the store held the wood and stone for a house. The demand check
    also holds that a house is wanted only when a household has no
    fitting house, and that an upgrade comes before a new house.

## Save, load and replay

6. Save the day-200 village and go on from the save:

        /tmp/opencode/openemergence run --seed 1 --ticks 28800 --llm stub --save /tmp/opencode/homes-day200.json > /dev/null
        /tmp/opencode/openemergence run --load /tmp/opencode/homes-day200.json --ticks 1440 --llm stub | tail -n 2

    You should see:

        survivors: 59
        state: dd5541a897766316

    And replaying the save, which re-applies its recorded decisions
    from the seed and never calls a model:

        /tmp/opencode/openemergence replay /tmp/opencode/homes-day200.json

    You should see a `state:` line followed by:

        replay ok

    The check that saves on the day a family moves itself:

        sh checks/homes-save-on-move.sh

    It prints `homes-save-on-move: PASS`.

## Speed

7. Time 300 days of a village that reaches 60 people:

        sh checks/homes-stay-fast.sh

    It prints `homes-stay-fast: PASS` (measured at 17.8 seconds of
    processor time on this machine).

## Quit

Stop any `serve` you started with **Ctrl+C** in its terminal. The
checks and runs above leave nothing running; the only files they
write are the build in `/tmp/opencode`, the save you made in step 6,
and the check reports under `.git/openloop-evidence/`.
