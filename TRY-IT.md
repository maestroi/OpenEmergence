# Try it: learning to write at home (school, part 1)

This is the guide to check part 1 of the school goal yourself: the rule
`school`, the idea of writing coming at latest 40 days after the first
workshop, and older children learning to write at home in 30 days from a
parent or an old grandparent who can write. The school building and the
teacher come in part 2, so this guide does not show them yet. It needs
Go 1.22 or newer and a browser; nothing is downloaded and nothing is
fetched from another site.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see:

        0.15.0

## Watch a child learn at home

2. Play seed 1 for 200 days with the built-in brain, and keep only the
   lines about writing:

        ./openemergence run --seed 1 --ticks 28800 --llm stub 2>/dev/null | grep -E 'thought of writing things down|learned to write|^(survivors|state):'

    You should see:

        Oskar thought of writing things down, 40 days after the first workshop.
        Uana learned to write at school.
        Tsipu learned to write at school.
        Dkapi learned to write at school.
        Krino learned to write at school.
        Sloli learned to write at school.
        Bnimo learned to write at school.
        Mmoro learned to write at school.
        Vpisi learned to write at school.
        Dkezi learned to write at school.
        Lzusu learned to write at school.
        Czutu learned to write at school.
        Ctosa learned to write at school.
        Esaka learned to write at school.
        Ntelu learned to write at school.
        Lezo learned to write at school.
        Ksose learned to write at school.
        Ttota learned to write at school.
        survivors: 60
        state: 2848d953fd4768bf

   The first line is the idea coming forty days after the first workshop
   (day 104) — nobody had lost a craft first. The children then learn
   to write at the school, ten mornings at a time, not because a parent
   could write.

3. Save the same village on day 170 at 10:00 and serve it, so you can
   watch a school morning in full swing:

        ./openemergence run --seed 1 --ticks 24540 --llm stub --save day170.json >/dev/null 2>&1
        ./openemergence serve --load day170.json --port 8949 --llm stub

    Open `http://localhost:8949/` in a browser, then press **Pause**
    first, so the days do not run away while you look.

4. Press **Villagers** under the map, then the row for **Dkezi**. Its
   panel says `can write` — it learned at school, thirteen mornings
   so far by day 170. Press **Nezo** instead: its panel says
   `can write` too, and as the teacher it says
   `teacher: teaching at the school`. Oskar, who thought of writing,
   died on day 165, so his panel says `gone: died on day 165`.

## The old game with `school` off

5. A world saved before the rule, or one played with `school` 0, goes on
   exactly as before. Make a rules file and play seed 1 for 100 days:

        printf '{"rules":[{"name":"school","value":0}]}\n' > /tmp/school-off.json
        ./openemergence run --seed 1 --ticks 14400 --llm stub --rules /tmp/school-off.json 2>/dev/null | grep '^state:'

    You should see:

        state: 0c3681977970e78a

   That is the state of the version before this goal.

## The checks for this part

6. Run the four checks for the outcomes that hold after part 1:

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
        sh checks/school-roof.sh
        sh checks/school-art.sh
        sh checks/school-tryit-day170.sh

   `school-pupil-sleeps` covers a pupil sleeping at home and rising
   at 04:00 for the walk to the school; `school-pupil-focus-hungry`
   covers a hungry pupil at the school saying it is at school, not
   walking to the storehouse; `school-teacher-focus` covers the panel
   line for a teacher; `school-roof` covers the roof joining the
   walls in the picture; `school-tryit-day170` covers step 4 above,
   Nezo teaching at 10:00 on day 170.

## Quit

7. Go back to the terminal running `serve` and press **Ctrl+C**. The
   server stops and the port closes. The files `openemergence` and
   `day170.json` are build and save artifacts — delete them when you
   are done.
