# Try it: plans of their own, part 4

This guide checks the fourth part of the plans goal yourself: the
twelve-village proof and the tuning. Parts 1 to 3 made the four kinds
of plan, made them work out, and made them said truly and shown on
the page. This part plays twelve villages with the built-in brain,
each once with `own_plans` on and once with it off, and tunes the
plan numbers and the built-in brain until the limits in the goal
hold. It needs Go 1.22 or newer and a browser; nothing is downloaded
and nothing is fetched from another site. The browser check also
needs `chrome-headless-shell`.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see the version in the file `VERSION`:

        0.17.0

## Watch plans begin and end

2. Play seed 1 headless for 100 days:

        ./openemergence run --seed 1 --ticks 14400 --llm stub

    Early in the output the first plans begin — everyone starts
    without being able to write, so the first wishes are the
    teacher's, with learning to write first:

        Eero wants to become the teacher, and first to learn to write.
        Kiran wants to become the teacher, and first to learn to write.
        Bea wants to become the teacher, and first to learn to write.

    Twenty days later plans end, each said once — in this same
    100-day run, for example:

        Kiran gave up becoming the teacher.
        Bea gave up becoming the teacher.

    The run ends:

        survivors: 46
        state: af7dd8b4c6f09d99

3. Serve a village and look at the plan near the top of the panel:

        ./openemergence serve --seed 1 --port 8080

    Open the URL it prints, wait a day or two, and select a person.
    Near the top of its panel the plan shows with why and how far
    it is — on the seed-1 village at tick 2880 the browser check
    reads, exactly as in `/api/state`'s `own_plan`:

        Wants to become the teacher · learning to write first · step 1 of 2 · day 21 · wants to learn to write, then become the teacher

    The screenshot is `.git/openloop-evidence/own-plans-page.desktop.panel.panel.png`
    (and `.git/openloop-evidence/own-plans-page.phone.panel.panel.png`
    at 390x844). The feed's begin and end lines are in
    `.git/openloop-evidence/own-plans-page.desktop.feed.begin.png`
    and `.git/openloop-evidence/own-plans-page.desktop.feed.end.png`,
    and an ended plan in the life story in
    `.git/openloop-evidence/own-plans-page.desktop.life.life.png`.

## Check the twelve-village outcomes

4. Outcomes 1 to 4 — people have plans, plans work out, plans
   matter, and the village can afford it:

        sh checks/own-plans-people.sh
        sh checks/own-plans-work-out.sh
        sh checks/own-plans-matter.sh
        sh checks/own-plans-afford.sh

    Each check runs one subtest of `TestOwnPlansOutcomes12`, which
    plays seeds 1 to 12 for 200 days (map 64, built-in brain,
    default rules) with the rule on and off, side by side — about
    40 seconds per check on this machine. The measured totals are
    in the report, for example from
    `.git/openloop-evidence/own-plans-matter.txt`:

        totals: begun map[closer:1963 near:388 teacher:384 trade:585] reached map[closer:1314 near:159 teacher:34 trade:96] reachedSeeds map[closer:12 near:12 teacher:8 trade:12] pop 646/650 popSum 105547/105299 foodSum 3089446/3146626 starved 3/2 tradeDays 2561/1314

    That is: 54% to 60% of grown-ups holding a plan on an average
    day in every village, each kind at least 10% of the plans begun,
    53.8% of the ended plans reached (each kind reached in at least
    8 villages), trade-plan holders doing the plan's job on 2561
    plan days against 1314 with the rule off, and with the rule on
    646 of 650 people at the end, 98.1% of the food in store summed
    over the days, and 3 starved deaths against 2 without it.

5. Outcome 10 — it stays fast:

        sh checks/own-plans-speed.sh

    `TestOwnPlansStaysFast` times seeds 1 to 3 over 300 days, each
    setting twice interleaved (best of two), and sums them. The
    report (`.git/openloop-evidence/own-plans-speed.txt`) reads,
    for example:

        seed 1: 300 days 16.77s with own_plans, 15.93s without (best of two each)
        seed 2: 300 days 20.04s with own_plans, 19.62s without (best of two each)
        seed 3: 300 days 15.39s with own_plans, 15.93s without (best of two each)

    The three together take about the same time either way. This
    check takes about three and a half minutes.

## Check that the earlier outcomes still hold

6. The checks for parts 1 to 3:

        sh checks/own-plans-ask-cap.sh
        sh checks/own-plans-off-old.sh
        sh checks/own-plans-save-replay.sh
        sh checks/own-plans-teacher-near.sh
        sh checks/own-plans-said-truly.sh
        sh checks/own-plans-page.sh

    Outcome 5: no tick has more questions with `own_plans` than
    without it, and nobody is asked about a plan more than once in
    three days. Outcome 8: with `own_plans` 0, seeds 1 to 3 for
    14400 ticks end in the version 0.17.0 states. Outcome 9: a save
    in the middle of plans loads and continues exactly, and replays
    exactly. Outcomes 6 and 7: the panel, feed, life story and talk
    all say the same as the plan, and the page shows it at 1280x800
    and 390x844. The teacher-near check covers the teacher and
    live-near kinds, including a save on the day of a move.

The reports land in `.git/openloop-evidence/own-plans-*.txt`.

## Quit

7. Stop the server from its terminal with `Ctrl+C`, or, if you
   started it in the background, kill the process you started by
   its PID. A headless `run` ends by itself.
