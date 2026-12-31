# Try it: the school and the teacher, talking by day, and reacting

This is the guide to check the school goal, the day-talk goal and
the reactions goal yourself: the rule `school`, the idea of writing
coming at latest 40 days after the first workshop, children learning
to write at school in ten mornings or at home in 30 days from a
parent or an old grandparent who can write, the teacher, the school
on the map, grown-ups who work side by side or meet at the
storehouse chatting between 08:00 and the evening choice, with the
small sign `…` above them, and the people close to a birth, a death
or a burned building who are asked to go there or carry on. It needs
Go 1.22 or newer and a browser; nothing is downloaded and nothing is
fetched from another site.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see the version in the file `VERSION`:

        0.15.5

## Watch a child learn

2. Play seed 1 for 200 days with the built-in brain, and keep only the
   lines about writing:

        ./openemergence run --seed 1 --ticks 28800 --llm stub 2>/dev/null | grep -E 'thought of writing things down|learned to write|^(survivors|state):'

    You should see:

        Yvonne thought of writing things down, 40 days after the first workshop.
        survivors: 60
        state: 21c0335f3853c5b9

   The first line is the idea. In this village nobody learns to
   write in these 200 days: the first writer lives too far from the
   school for the built-in brain to send her teaching, so the
   children go to the school and wait. By day 240 a teacher teaches
   and children who can write are at school, as in step 4.

3. Save the same village on day 240 at 10:00 and serve it, so you can
   watch a school morning in full swing:

        ./openemergence run --seed 1 --ticks 34620 --llm stub --save day240.json >/dev/null 2>&1
        ./openemergence serve --load day240.json --port 8949 --llm stub

    Open `http://localhost:8949/` in a browser, then press **Pause**
    first, so the days do not run away while you look.

4. Press **Villagers** under the map, then the row for the pupil.
   It is at school. Open **What they know** in its panel: it says
   `Can write`.

   The pupil to press is **Torsten**.
   The teacher this morning is **Margit**.

   Press **Margit** instead: **What they know** says `Can write` too,
   and **Recent activity** starts with `teacher: teaching at the
   school`.

5. Look at the pupil's line. Press **Torsten** again: near the top its
   panel says `At school · learns …`, the job it is learning now. A
   pupil still learning to write says `At school ·
   N of 10 days, learns to write` instead.

6. Look at the teacher's pupils. Press **Margit** again: its panel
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

10. Play seed 1 to 11:00 on day 10 and serve it:

        ./openemergence run --seed 1 --ticks 1506 --llm stub --save day10.json >/dev/null 2>&1
        ./openemergence serve --load day10.json --port 8949 --llm stub --day 12s

    Open `http://localhost:8949/` in a browser. A game day takes 12
    seconds here, so let it run: in the middle of the day small signs
    `…` appear above people who are talking, not only in the evening.
    At 11:00 on this village, **Isla** and **Tomas** are talking.

11. Tap the sign. Their conversation opens, one line after another:

        Tomas: I still can't believe it.
        Isla: Does the little one let you sleep?
        Tomas: What is sleep?
        Isla: Have you heard? Nila goes to Eero and Nils, who had a child.
        Tomas: I have. You're late with your news.
        Isla: You always make me laugh.

    It says nothing about the evening, and nothing about the work being
    done: they go on with what they were doing when they part.

12. Let the village run on past the conversation, then open the same
    pair again — follow one of them, or ask the page directly:

        curl "http://localhost:8949/api/talk?a=11&b=1"

    The same six lines come back, even after they have parted. A
    conversation somebody opened stays readable to its last line.

## Watch a village react

13. Play seed 1 for 30 days with the built-in brain, and keep only
    the lines about people setting out:

        ./openemergence run --seed 1 --ticks 4320 --llm stub 2>/dev/null | grep -E 'goes to|^(survivors|state):'

    You should see 59 such lines, all of them visitors going to the
    parents of a new child — in the first 30 days nobody has died
    and nothing has burned — and then:

        survivors: 40
        state: 95d4b2531f4da5e5

    Each line is one visitor's answer of `go there`, as in `Mira
    goes to Remy and Hugo, who had a child.` The other answers are
    `carry on`: it is a choice, not a duty. Play on and the lines
    change to graves and burned buildings, as in `Dina goes to the
    grave of Nila.` and `Ana goes to the burned house.`

14. Run 100 days and save the world, to count the choices:

        ./openemergence run --seed 1 --ticks 14400 --llm stub --save day100.json >/dev/null 2>&1
        grep -o '"go there"\|"carry on"' day100.json | sort | uniq -c

    Measured on this build:

        121 "go there"
         50 "carry on"

    and the run ends with 47 survivors. The save also carries the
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

## The old games with a rule off

16. A world played with `day_talk` 0 goes on exactly as before day
    talk. Make a rules file and play seed 1 for 100 days:

        printf '{"rules":[{"name":"day_talk","value":0}]}\n' > /tmp/day-talk-off.json
        ./openemergence run --seed 1 --ticks 14400 --llm stub --rules /tmp/day-talk-off.json 2>/dev/null | grep -E '^(survivors|state):'

    You should see:

        survivors: 43
        state: 371b411adda70f08

    That is the state of the version before day talk. Seeds 2 and 3
    give `04d31dbc1d54b15f` and `5ad358555d583bef`.

17. A world saved before the school rule, or one played with `school`
    0, goes on exactly as before the school. Make a rules file and
    play seed 1 for 100 days:

        printf '{"rules":[{"name":"school","value":0},{"name":"spread_day","value":0},{"name":"day_talk","value":0}]}\n' > /tmp/school-off.json
        ./openemergence run --seed 1 --ticks 14400 --llm stub --rules /tmp/school-off.json 2>/dev/null | grep '^state:'

    You should see:

        state: 15f923006e48f5fb

   That is the state of version 0.15.5, which had no school.

## Families on day 400

18. Play seed 1 for 400 days with the rules of a world from before
    the school, and serve it paused:

        ./openemergence run --seed 1 --ticks 57600 --llm stub --rules checks/before-land.json --save day400.json >/dev/null 2>&1
        ./openemergence serve --load day400.json --port 8949 --llm stub

    Open the page, press **Pause**, then **Families**: the list holds
    20 families — `7 alive · 13 died out`.

## The checks

19. Run the checks for the school, day-talk and reaction goals:

        sh checks/school-home.sh
        sh checks/school-day200.sh
        sh checks/school-old.sh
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
        sh checks/react-mind.sh
        sh checks/react-outcomes.sh
        sh checks/react-asks.sh
        sh checks/react-save.sh
        sh checks/react-speed.sh
        sh checks/react-prompt.sh

    Each should end with its `PASS` line, for example:

        school-home: PASS

   `school-home` covers a child learning at home in 30 days, the
   teacher being a parent or an old grandparent, and the panel lines;
   `school-day200` covers somebody who can write by day 200 in all 12
   villages; `school-old` covers the state above and old saves;
   `school-save` covers a child partly taught at home surviving a save
   and a load exactly. `school-tryit-day180` covers steps 2 and 4
   above: every line the 28800-tick run prints, and Margit teaching
   and Torsten at school at 10:00 on day 240. `day-talk-twelve` runs
   the twelve villages (seeds 1 to 12, built-in brain, default rules,
   map 64) for 200 days side by side: every one averages at least 20
   day conversations between 08:00 and 17:00 and more than half of its
   grown-ups talk by day on an average day (measured 28.9–43.2 a day,
   91–97%). `day-talk-off` covers the states above. `day-talk-lines`
   covers day lines never saying it is evening or the work is done,
   and fitting the work, weather and hour. `day-talk-save` covers a
   save taken while day talks have begun loading to the same state
   and going on the same way. `react-mind` covers what stays on a
   person's mind for three days and leads day talks;
   `react-outcomes` runs the twelve villages for 300 days side by
   side for the reactions (at least 90% of births, deaths and fires
   with somebody close and free get a visitor, 30–80% of those asked
   go, and the village keeps at least 95% of its people and food);
   `react-asks` covers the five-a-tick cap and job choices first;
   `react-save` covers save, load and replay mid-walk and mid-stand;
   `react-speed` covers 300 days within 5% of the rule off;
   `react-prompt` covers a reaction ask telling the AI the age, the
   stock food and the season, like every other question.

## Quit

20. Go back to the terminal running `serve` and press **Ctrl+C**. The
    server stops and the port closes. The files `openemergence`,
    `day240.json`, `day10.json`, `day100.json` and `day400.json` are
    build and save artifacts — delete them when you are done.
