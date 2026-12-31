# Try it: people react to births, deaths and fires

This is the guide to check the reaction goal yourself: when a child
is born, somebody dies or a building burns down, the people close to
it are asked `go there` or `carry on`, walk to the parents' home,
the grave or the burned building, stand with the others for an hour
and go back to work — and it stays on their mind for three days. It
needs Go 1.22 or newer; nothing is downloaded and nothing is fetched
from another site. The map pictures above people who react and the
mind line in the panel are the next part; here the engine, the feed
and the checks are what you can try.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see the version in the file `VERSION`:

        0.15.5

## Watch the village react

2. Play seed 1 for 30 days with the built-in brain, and keep only
   the lines about people setting out:

        ./openemergence run --seed 1 --ticks 4320 --llm stub 2>/dev/null | grep -E 'goes to|^(survivors|state):'

    You should see 59 such lines, all of them visitors going to the
    parents of a new child — in the first 30 days nobody has died
    and nothing has burned — and then:

        survivors: 40
        state: 462a0936509a0396

    Each line is one visitor's answer of `go there`. The other
    answers are `carry on`: it is a choice, not a duty. Play on and
    the lines change to graves and burned buildings, as in
    `Dina goes to the grave of Nila.` and `Ana goes to the burned
    house.`

3. Run 100 days and save the world, to count the choices:

        ./openemergence run --seed 1 --ticks 14400 --llm stub --save day100.json >/dev/null 2>&1
        grep -o '"go there"\|"carry on"' day100.json | sort | uniq -c

    Measured on this build:

        121 "go there"
         50 "carry on"

    and the run ends with 47 survivors. The save also carries the
    events still on people's minds (`"mind"` entries), which is what
    day conversations come back to first for three days.

## Watch it live

4. Serve seed 1 and open the page:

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

## Turn it off

5. With the rule `day_talk` at 0 nothing reacts, and the world is
   exactly the one from before this goal:

        printf '{"rules":[{"name":"day_talk","value":0}]}\n' > day-talk-off.json
        ./openemergence run --seed 1 --ticks 14400 --llm stub --rules day-talk-off.json 2>/dev/null | grep '^state:'

    You should see:

        state: 371b411adda70f08

    Seeds 2 and 3 end in `04d31dbc1d54b15f` and `5ad358555d583bef`
    the same way.

## Check it

6. The checks for this part are one script per outcome, each
   exiting 0 exactly when the outcome holds:

        sh checks/react-mind.sh      # outcome 2: the mind leads day talks
        sh checks/react-outcomes.sh  # outcomes 3 and 4: the twelve villages, 300 days each
        sh checks/react-asks.sh      # outcome 5: the AI is not flooded
        sh checks/react-save.sh      # outcome 8: save, load and replay, mid-walk and mid-stand
        sh checks/react-speed.sh     # outcome 9: 300 days within 5% of the rule off
        sh checks/day-talk-off.sh    # outcome 7: the pins above

    The twelve-village check takes about a minute and a half; the
    others take seconds to under a minute. All of them are listed in
    `CHECKS.md`, and `./verify.sh` runs the whole suite.
