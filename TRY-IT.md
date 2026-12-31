# Try it: the school and the teacher

This is the guide to check the school goal yourself: the rule `school`,
the idea of writing coming at latest 40 days after the first workshop,
children learning to write at school in ten mornings or at home in 30
days from a parent or an old grandparent who can write, the teacher,
and the school on the map. It needs Go 1.22 or newer and a browser;
nothing is downloaded and nothing is fetched from another site.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see the version in the file `VERSION`:

## Watch a child learn at home

2. Play seed 1 for 200 days with the built-in brain, and keep only the
   lines about writing:

        ./openemergence run --seed 1 --ticks 28800 --llm stub 2>/dev/null | grep -E 'thought of writing things down|learned to write|^(survivors|state):'

    You should see:

        Alma thought of writing things down, 40 days after the first workshop.
        Gun learned to write at school.
        Axel learned to write at school.
        Saga learned to write at school.
        Peter learned to write at school.
        Albin learned to write at school.
        Sven learned to write at school.
        Eero learned to write at school.
        Leo learned to write at school.
        Filip learned to write at school.
        Maria learned to write at school.
        Molly learned to write at school.
        survivors: 58
        state: 5fc87a19bb1ba883

   The first line is the idea. The children then learn to write at the
   school, ten mornings at a time, or at home from a parent or an old
   grandparent who can write.

3. Save the same village on day 181 at 10:00 and serve it, so you can
   watch a school morning in full swing:

        ./openemergence run --seed 1 --ticks 26124 --llm stub --save day181.json >/dev/null 2>&1
        ./openemergence serve --load day181.json --port 8949 --llm stub

    Open `http://localhost:8949/` in a browser, then press **Pause**
    first, so the days do not run away while you look.

4. Press **Villagers** under the map, then the row for the pupil.
   It is at school. Open **What they know** in its panel: it says
   `Can write`.

   The pupil to press is **Gun**.
   The teacher this morning is **Kiran**.

   Press **Kiran** instead: **What they know** says `Can write` too, and
   **Recent activity** starts with `teacher: teaching at the school`.

5. Look at the pupil's line. Press **Gun** again: near the top its panel
   says `At school · learns …`, the job it is learning now. A pupil still learning to write says `At school ·
   N of 10 days, learns to write` instead.

6. Look at the teacher's pupils. Press **Kiran** again: its panel says
   `teacher` behind the age, and `Teaches · …` with the names of the
   pupils it teaches this morning.

7. Find the school on the map. It is a building of its own, different
   from every other building. Click it: it says `School.` and how many
   pupils learn there in the morning.

8. Open **Discoveries** in the header. It lists `School`, with the day
   the first school stood.

9. Check the list of jobs. Press **Villagers** under the map: the list
   shows the jobs in one `At work:` line, with `teachers 1 of 1` last.

## An early bird

12. Play seed 1 to 05:00 and serve it, so you can watch the day spread
    out:

        ./openemergence run --seed 1 --ticks 30 --llm stub --save day5am.json >/dev/null 2>&1
        ./openemergence serve --load day5am.json --port 8949 --llm stub

    Open `http://localhost:8949/` in a browser. At 05:00 nobody is up
    yet — the first waking is at 05:20 — so let it run a few ticks
    past 05:00, then press **Pause**. Press **Villagers**: some people
    are already awake and some still sleep. Press **Bea**: it is awake
    and its panel says `an early bird` near the top. Press a late
    riser instead: it still sleeps and its panel says `a late riser`.
    The trait is fixed for the person, from the seed and their name,
    and moves waking, bedtime, meals and the morning choice — never
    how long they sleep.

## The old game with `school` off

10. A world saved before the rule, or one played with `school` 0, goes on
   exactly as before. Make a rules file and play seed 1 for 100 days:

        printf '{"rules":[{"name":"school","value":0},{"name":"spread_day","value":0}]}\n' > /tmp/school-off.json
        ./openemergence run --seed 1 --ticks 14400 --llm stub --rules /tmp/school-off.json 2>/dev/null | grep '^state:'

    You should see:

        state: 15f923006e48f5fb

   That is the state of version 0.15.5, which had no school.

## The checks

11. Run the checks for the school goal:

        sh checks/school-home.sh
        sh checks/school-day200.sh
        sh checks/school-old.sh
        sh checks/school-save.sh

   Each should end with its `PASS` line, for example:

        school-home: PASS

   `school-home` covers a child learning at home in 30 days, the
   teacher being a parent or an old grandparent, and the panel lines;
   `school-day200` covers somebody who can write by day 200 in all 12
   villages; `school-old` covers the state above and old saves;
   `school-save` covers a child partly taught at home surviving a save
   and a load exactly. The school at work has its own checks:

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

   `school-pupil-sleeps` covers a pupil sleeping at home and
   walking home overnight if it fell asleep away from home; `school-pupil-focus-hungry`
   covers a hungry pupil at the school saying it is at school, not
   walking to the storehouse; `school-teacher-focus` covers the panel
   line for a teacher; `school-roof` covers the roof joining the
   walls in the picture; `school-tryit-day180` covers steps 2 and 4
   above: every line the 28800-tick run prints, and Kiran teaching
   and Gun at school at 10:00 on day 181.

13. Families on day 400. Play seed 1 for 400 days with the rules of a
    world from before the school, and serve it paused:

        ./openemergence run --seed 1 --ticks 57600 --llm stub --rules checks/before-land.json --save day400.json >/dev/null 2>&1
        ./openemergence serve --load day400.json --port 8949 --llm stub

    Open the page, press **Pause**, then **Families**: the list holds
    20 families — `7 alive · 13 died out`.

## The stone path

14. From the stone village stage on, any adult whose own work is done paves the
    busiest worn paths with stone, one square at a time. Play seed 1
    for 200 days and keep only the first stone path:

        ./openemergence run --seed 1 --ticks 28800 --llm stub 2>/dev/null | grep 'first stone path'

    You should see:

        The first stone path is laid.

    Serve the same village and look at the map: the paved squares are
    grey, different from the worn paths, and people walk faster over
    them. Open **Discoveries** in the header: `Stone paths` is found,
    with the day the first square was laid.

## The bridge

15. From the stone village stage on, the village builds a bridge over
    water where it saves the most steps on ways people really walk.
    Play seed 1 for 200 days and keep only the first bridge:

        ./openemergence run --seed 1 --ticks 28800 --llm stub 2>/dev/null | grep 'first bridge'

    You should see:

        The first bridge is built.

    Serve the same village and look at the map: the bridge is wood,
    like the ones at natural crossings, and people cross it. Open
    **Discoveries** in the header: `Bridges` is found, with the day
    the first bridge stood.

## Quit

16. Go back to the terminal running `serve` and press **Ctrl+C**. The
    server stops and the port closes. The files `openemergence`,
    `day181.json` and `day400.json` are build and save artifacts —
    delete them when you are done.
