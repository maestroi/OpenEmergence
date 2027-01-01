# Try it: the school and the teacher, talking by day, and reacting — and plans of their own

This is the guide to check the school goal, the day-talk goal and
the reactions goal yourself: the idea of writing
coming at latest 40 days after the first workshop, children learning
to write at school in ten mornings or at home in 30 days from a
parent or an old grandparent who can write, the teacher, the school
on the map, grown-ups who work side by side or meet at the
storehouse chatting between 08:00 and the evening choice, with the
small sign `…` above them, and the people close to a birth, a death
or a burned building who are asked to go there or carry on. It also
shows what the reactions look like on the page — a heart, a tear or a
flame above people who react, and what is on a person's mind in its
panel. The last part checks the plans goal yourself: grown-ups
holding a plan of their own — a trade, to become the teacher, to live
near family, or to get closer to somebody — the twelve-village proof
of it, and the checks that keep it working. It needs Go 1.22 or newer
and a browser; nothing is downloaded and nothing is fetched from
another site. The browser checks also need `chrome-headless-shell`.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see the version in the file `VERSION`:

        0.17.0

## Watch a child learn

2. Play seed 1 for 200 days with the built-in brain, and keep only the
   lines about writing:

        ./openemergence run --seed 1 --ticks 28800 --llm stub 2>/dev/null | grep -E 'thought of writing things down|learned to write|^(survivors|state):'

    You should see:

        Jesper thought of writing things down.
        Gun learned to write at school.
        Lucas learned to write at school.
        Josefin learned to write at school.
        Lena learned to write at school.
        Axel learned to write at school.
        Saga learned to write at school.
        Peter learned to write at school.
        Albin learned to write at school.
        Eero learned to write at school.
        Emelie learned to write at school.
        Sven learned to write at school.
        Freja learned to write at school.
        Filip learned to write at school.
        Maria learned to write at school.
        Molly learned to write at school.
        Katarina learned to write at school.
        survivors: 60
        state: 785f051656c0af8a

   The first line is the idea. Children learn to write at school
   in this run, and at home in others, and by day 240 a teacher
   teaches and children who can write are at school, as in step 4.

3. Save the same village on day 240 at 10:00 and serve it, so you can
   watch a school morning in full swing:

        ./openemergence run --seed 1 --ticks 34610 --llm stub --save day240.json >/dev/null 2>&1
        ./openemergence serve --load day240.json --port 8949 --llm stub

    Open `http://localhost:8949/` in a browser, then press **Pause**
    first, so the days do not run away while you look.

4. Press **Villagers** under the map, then the row for the pupil.
   It is at school. Open **What they know** in its panel: it says
   `Can write`.

   The pupil to press is **Torsten**.
   The teacher this morning is **Jesper**.

   Press **Jesper** instead: **What they know** says `Can write` too,
   and **Recent activity** starts with `teacher: teaching at the
   school`.

5. Look at the pupil's line. Press **Torsten** again: near the top its
   panel says `At school · learns …`, the job it is learning now. A
   pupil still learning to write says `At school ·
   N of 10 days, learns to write` instead.

6. Look at the teacher's pupils. Press **Jesper** again: its panel
   says `teacher` behind the age, and `Teaches · …` with the names of
   the pupils it teaches this morning.

7. Find the school on the map. It is a building of its own, different
   from every other building. Click it: it says `School.` and how many
   pupils learn there in the morning.

8. Open **Discoveries** in the header. It lists `School`, with the day
   the first school stood.

9. Check the list of jobs. Press **Villagers** under the map: the list
   shows the jobs in one `At work:` line, with `teachers 1 of 1` last.

## Watch a day conversation

10. Play seed 1 to just before noon on day 10 and serve it:

        printf '{"rules":[{"name":"own_plans","value":0}]}\n' > /tmp/own-plans-off.json
        ./openemergence run --seed 1 --ticks 1490 --llm stub --rules /tmp/own-plans-off.json --save day10.json >/dev/null 2>&1
        ./openemergence serve --load day10.json --port 8949 --llm stub --day 12s

    Open `http://localhost:8949/` in a browser. A game day takes 12
    seconds here. A conversation is not kept in a save, so let the
    village run for a few ticks after the load: in the middle of the
    day small signs `…` appear above people who are talking, not only
    in the evening. On this village **Bea** and **Remy** talk at noon,
    at tick 1494. Press **Pause** once you see a sign.

11. Tap the sign. Their conversation opens, one line after another —
    six lines on this village. It says nothing about the evening, and
    nothing about the work being done: they go on with what they were
    doing when they part.

12. Let the village run on past the conversation, then ask the page
    for the same pair again:

        curl "http://localhost:8949/api/talk?a=4&b=7"

    The same six lines come back, even after they have parted. A
    conversation somebody opened stays readable to its last line.
    `checks/react-page.sh` drives exactly this in a real browser at
    1280×800 and 390×844 and compares the lines read before parting
    with the lines the page still serves after.

## Watch a village react

13. Play seed 1 for 30 days with the built-in brain, and keep only
    the lines about people setting out:

        printf '{"rules":[{"name":"own_plans","value":0}]}\n' > /tmp/own-plans-off.json
        ./openemergence run --seed 1 --ticks 4320 --llm stub --rules /tmp/own-plans-off.json 2>/dev/null | grep -E 'goes to|^(survivors|state):'

    You should see 32 such lines, all of them visitors going to the
    parents of a new child — in the first 30 days nobody has died
    and nothing has burned — and then:

        survivors: 37
        state: e1c2ff8ba7e6d633

    Each line is one visitor's answer of `go there`, as in `Mira
    goes to Remy and Hugo, who had a child.` The other answers are
    `carry on`: it is a choice, not a duty. Play on and the lines
    change to graves and burned buildings, as in `Dina goes to the
    grave of Nila.` and `Ana goes to the burned house.`

14. Run 100 days and save the world, to count the choices:

        printf '{"rules":[{"name":"own_plans","value":0}]}\n' > /tmp/own-plans-off.json
        ./openemergence run --seed 1 --ticks 14400 --llm stub --rules /tmp/own-plans-off.json --save day100.json >/dev/null 2>&1
        grep -o '"go there"\|"carry on"' day100.json | sort | uniq -c

    Measured on this build:

         85 "go there"
         32 "carry on"

    and the run ends with 43 survivors. The save also carries the
    events still on people's minds (`"mind"` entries), which is what
    day conversations come back to first for three days.

15. Serve seed 1 and open the page:

        ./openemergence serve --llm stub --port 8949

    Open `http://localhost:8949/` in a browser, then press **Pause**
    first, so the days do not run away while you look. In the feed
    watch for a line like `Mira goes to Remy and Hugo, who had a
    child.` — later `Dina goes to the grave of Nila.` and `Ana goes
    to the burned house.` The visitor walks to the home, the grave
    or the burned building, stands with the others for an hour (six
    ticks) and then goes back to its job — its job is never changed
    by going. Very hungry people, those minding small children,
    teachers and pupils that morning, water carriers, and anybody
    while a building still burns, are not asked while it lasts;
    when the village is short of food, the ask waits until there is
    food enough.

## Watch the reactions shown

16. Play seed 1 to a new child's home and serve it paused:

        printf '{"rules":[{"name":"own_plans","value":0}]}\n' > /tmp/own-plans-off.json
        ./openemergence run --seed 1 --ticks 1389 --llm stub --rules /tmp/own-plans-off.json --save birth.json >/dev/null 2>&1
        ./openemergence serve --load birth.json --port 8949 --llm stub

    Open `http://localhost:8949/`, press **Pause** first, then look
    for the small hearts above people: five villagers are reacting to
    a birth. Two of them stand together at the home of a new child.
    Press one of them — **Dina** or **Mira** — and near the top of its
    panel the line says what is on its mind:

        Happy · Oskar and Nila had a child yesterday

    (Mira's line names Eero and Nils, whose child was born today.)
    The picture and the line move and hide with the person.

17. Play on to a grave, and to a burned house, the same way:

        printf '{"rules":[{"name":"own_plans","value":0}]}\n' > /tmp/own-plans-off.json
        ./openemergence run --seed 1 --ticks 14828 --llm stub --rules /tmp/own-plans-off.json --save death.json >/dev/null 2>&1
        ./openemergence serve --load death.json --port 8949 --llm stub
        ./openemergence run --seed 1 --ticks 10535 --llm stub --rules /tmp/own-plans-off.json --save fire.json >/dev/null 2>&1
        ./openemergence serve --load fire.json --port 8949 --llm stub

    At the grave six villagers carry tears, two of them standing
    together there; press **Oskar** and its panel says `Sad · its
    relative Nila died today`. At the fire five villagers carry a
    flame; press **Ana** and its panel says `Sad · the house at
    (27, 36) burned down today`. The lines are measured on this
    build, and `checks/react-page.sh` checks every one of them, with
    the pictures, in a real browser at both window sizes.

18. The same line is what the AI hears. When a person chooses a job
    or how to spend the evening, the prompt carries one short line
    about it, as in `On your mind: Per died.` — the panel line's
    words without the mood. `checks/react-show.sh` pins the panel
    line, the `react` and `mind` fields in `/api/state`, and that
    AI line.

## The village without day talk

19. A world played with `day_talk` 0 goes on exactly as before day
    talk. Make a rules file and play seed 1 for 100 days:

        printf '{"rules":[{"name":"day_talk","value":0},{"name":"own_plans","value":0}]}\n' > /tmp/day-talk-off.json
        ./openemergence run --seed 1 --ticks 14400 --llm stub --rules /tmp/day-talk-off.json 2>/dev/null | grep -E '^(survivors|state):'

    You should see:

        survivors: 42
        state: f55f4efe6ce22491

    Seeds 2 and 3 give `9933aa4c66f4be6e` and `0b6f67f38c2fee09`.

## Families on day 400

20. Play seed 1 for 400 days and serve it, with the rules that
    keep it the short-lived day-400 village — `life_days` 120,
    `child_days` 12, `spread_day` 0 and `own_plans` 0, the pins
    `checks/day400-families.sh` and `checks/families-wa-fixes.sh`
    play with:

        printf '{"rules":[{"name":"life_days","value":120},{"name":"child_days","value":12},{"name":"spread_day","value":0},{"name":"own_plans","value":0}]}\n' > /tmp/day400-families.json
        ./openemergence run --seed 1 --ticks 57600 --llm stub --rules /tmp/day400-families.json --save day400.json >/dev/null 2>&1
        ./openemergence serve --load day400.json --port 8949 --llm stub

    Open the page, press **Pause**, then **Families**: the list holds
    20 families — `7 alive · 13 died out`.

## Plans of their own

21. Play seed 1 headless for 100 days, with plans on (the default):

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

        survivors: 43
        state: 23d12878e7e21b6b

22. Serve a village and look at the plan near the top of the panel:

        ./openemergence serve --seed 1 --port 8080

    Open the URL it prints, wait a day or two, and select a person.
    Near the top of its panel the plan shows with why and how far
    it is — on the seed-1 village at tick 2880 the browser check
    reads, exactly as in `/api/state`'s `own_plan`:

        Wants to become the teacher · learning to write first · step 1 of 2 · day 21 · the children need a teacher who can write

    The screenshot is `.git/openloop-evidence/own-plans-page.desktop.panel.panel.png`
    (and `.git/openloop-evidence/own-plans-page.phone.panel.panel.png`
    at 390x844). The feed's begin and end lines are in
    `.git/openloop-evidence/own-plans-page.desktop.feed.begin.png`
    and `.git/openloop-evidence/own-plans-page.desktop.feed.end.png`,
    and an ended plan in the life story in
    `.git/openloop-evidence/own-plans-page.desktop.life.life.png`.

23. Outcomes 1 to 4 — people have plans, plans work out, plans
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

        totals: begun map[closer:1954 near:398 teacher:372 trade:594] reached map[closer:1299 near:158 teacher:32 trade:95] reachedSeeds map[closer:12 near:12 teacher:8 trade:12] pop 645/650 popSum 105553/105299 foodSum 3089488/3146626 starved 3/2 tradeDays 2583/1341

    That is: 53% to 60% of grown-ups holding a plan on an average
    day in every village, each kind at least 10% of the plans begun,
    53.5% of the ended plans reached (each kind reached in at least
    8 villages), trade-plan holders doing the plan's job on 2583
    plan days against 1341 with the rule off, and with the rule on
    645 of 650 people at the end, 98.2% of the food in store summed
    over the days, and 3 starved deaths against 2 without it.

24. Outcome 10 — it stays fast:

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

25. The checks for the earlier parts of the plans goal:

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

## The checks

26. Run the checks for the school, day-talk and reaction goals:

        sh checks/school-home.sh
        sh checks/school-day200.sh
        sh checks/school-save.sh
        sh checks/school-teaches.sh
        sh checks/school-pupil-sleeps.sh
        sh checks/school-pupil-focus-hungry.sh
        sh checks/school-teacher-focus.sh
        sh checks/school-discovery.sh
        sh checks/school-child-panel.sh
        sh checks/school-teacher-panel.sh
        sh checks/school-page.sh
        sh checks/school-roof.sh
        sh checks/school-art.sh
        sh checks/school-tryit-day180.sh
        sh checks/day-talk-twelve.sh
        sh checks/day-talk-off.sh
        sh checks/day-talk-lines.sh
        sh checks/day-talk-save.sh
        sh checks/day-talk-last.sh
        sh checks/react-mind.sh
        sh checks/react-outcomes.sh
        sh checks/react-asks.sh
        sh checks/react-save.sh
        sh checks/react-speed.sh
        sh checks/react-prompt.sh
        sh checks/react-page.sh
        sh checks/react-icons.sh
        sh checks/react-above-head.sh
        sh checks/react-clear.sh
        sh checks/react-heart-fit.sh
        sh checks/react-show.sh

    Each should end with its `PASS` line, for example:

        school-home: PASS

   `school-home` covers a child learning at home in 30 days, the
   teacher being a parent or an old grandparent, and the panel lines;
   `school-day200` covers somebody who can write by day 200 in all 12
   villages;
   `school-save` covers a child partly taught at home surviving a save
   and a load exactly. `school-tryit-day180` covers steps 2 and 4
   above: every line the 28800-tick run prints, and Jesper teaching
   and Torsten at school at 10:00 on day 240. `day-talk-twelve` runs
   the twelve villages (seeds 1 to 12, built-in brain, default rules,
   map 64) for 200 days side by side: every one averages at least 20
   day conversations between 08:00 and 17:00 and more than half of its
   grown-ups talk by day on an average day (measured 28.9–43.2 a day,
   91–97%). `day-talk-off` covers the state above. `day-talk-lines`
   covers day lines never saying it is evening or the work is done,
   and fitting the work, weather and hour. `day-talk-save` covers a
   save taken while day talks have begun loading to the same state
   and going on the same way. `day-talk-last` covers a day talk
   lasting `day_talk_ticks` ticks in `/api/state` and no longer.
   `react-mind` covers what stays on a
   person's mind for three days and leads day talks;
   `react-outcomes` runs the twelve villages for 300 days side by
   side for the reactions (at least 90% of births, deaths and fires
   with somebody close and free get a visitor, 30–80% of those asked
   go, and the village keeps at least 95% of its people and food);
   `react-asks` covers the five-a-tick cap and job choices first;
   `react-save` covers save, load and replay mid-walk and mid-stand;
   `react-speed` covers 300 days within 5% of the rule off;
   `react-prompt` covers a reaction ask telling the AI the age, the
   stock food and the season, like every other question;
   `react-page` is the real-browser proof of outcome 6 — the noon
   sign and its lines after parting, the heart, tear and flame
   pictures, people together at a home and a grave, and the panel
   line, at 1280×800 and 390×844 (about 1½ minutes; its pictures
   and report land in `.git/openloop-evidence/`); `react-icons`
   checks from the scene graph that those pictures sit over their
   own head and are covered by no work badge, fitted, selected and
   zoomed, at both sizes; `react-above-head` measures the rendered
   bounds of every heart, tear and flame against its owner's own
   head and every other body in the same three phases;
   `react-clear` checks on the fire tick that no picture covers
   another villager or a house's sleepers sign, and that a
   selected person's name pill sits on her flame or head;
   `react-heart-fit` checks on the
   screenshot itself that a birth picture at Fit zoom is a
   recognisable heart (at least 12px across, with a notch and a
   point); `react-show`
   covers the panel line, the `react`/`mind` state fields and the
   AI's `On your mind:` line. Together with `day-talk-twelve` and
   `react-outcomes` they cover every "Success looks like" outcome:
   1 day talk, 2 day lines and the mind leading them, 3–4 people
   react and the village affords it, 5 the AI is not flooded,
   6 the page shows it, 7 `day-talk-off`, 8 save/load/replay, and
   9 speed.

## Families get houses of their own

28. Look at the two house rules, and at `people_max`:

        ./openemergence rules | grep -A5 '"name": "stone_house'

    You should see `stone_house_family` with `"default": 10` and
    `stone_house_shared` with `"default": 6`, each allowed from 1 to
    20. A wooden house still holds 5. Start a village on the page
    and check the same numbers on the server that feeds it:

        ./openemergence serve --seed 1 --port 8941 --day 1s

    Open http://localhost:8941 in a browser, click **Admin**, and find
    `stone_house_family` (10) and `stone_house_shared` (6) in the
    Rules section. In a second terminal, the same answer comes back as
    JSON:

        curl -s http://localhost:8941/api/admin/rules | python3 -c "import json,sys; d=json.load(sys.stdin); print({r['name']: r['value'] for r in d['rules'] if r['name'] in ('stone_house_family','stone_house_shared','people_max')})"

    You should see:

        {'stone_house_family': 10, 'stone_house_shared': 6, 'people_max': 60}

    Press **Ctrl+C** in the terminal running `serve` to stop it. A
    couple, their children, a grown child who has no partner yet and
    an old parent who is left alone live together; people without
    family share houses of their own instead of being squeezed into
    a family's house; and the village builds a house only when a
    household has no fitting house.

29. Play seed 1 for 200 days with the built-in brain, headless:

        ./openemergence run --seed 1 --ticks 28800 --llm stub | tail -n 2

    You should see:

        survivors: 60
        state: 785f051656c0af8a

    One village is not the proof. Outcomes 1 to 3 are measured over
    twelve villages, seeds 1 to 12, to day 200, in the next step.

30. Run the checks for the houses. Each prints its name and PASS:

        sh checks/homes-families-together.sh
        sh checks/homes-one-family.sh
        sh checks/homes-not-packed.sh
        sh checks/homes-demand-builds.sh

    Together they hold, on day 200 over the twelve villages: no couple
    lives apart and no small child lives away from a living parent, 55
    of 55 grown children without a partner who have a living parent
    live with one, 0 of 186 houses hold two families, no house is over
    its capacity, and nobody lived outside for more than 5 days while
    the store held the wood and stone for a house. The demand check
    also holds that a house is wanted only when a household has no
    fitting house, and that an upgrade comes before a new house.

31. Save the day-200 village and go on from the save:

        ./openemergence run --seed 1 --ticks 28800 --llm stub --save homes-day200.json > /dev/null
        ./openemergence run --load homes-day200.json --ticks 1440 --llm stub | tail -n 2

    You should see:

        survivors: 59
        state: 7addc600620f9986

    And replaying the save, which re-applies its recorded decisions
    from the seed and never calls a model:

        ./openemergence replay homes-day200.json

    You should see a `state:` line followed by:

        replay ok

    The check that saves on the day a family moves itself:

        sh checks/homes-save-on-move.sh

    It prints `homes-save-on-move: PASS`.

32. Time 300 days of a village that reaches 60 people:

        sh checks/homes-stay-fast.sh

    It prints `homes-stay-fast: PASS`.

## Quit

33. Go back to the terminal running `serve` and press **Ctrl+C**. The
    server stops and the port closes. The files `openemergence`,
    `day240.json`, `day10.json`, `day100.json`, `day400.json`,
    `birth.json`, `death.json`, `fire.json` and `homes-day200.json`
    (and the `/tmp/*.json` rules files) are build and save artifacts —
    delete them when you are done.
