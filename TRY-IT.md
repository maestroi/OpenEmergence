# Try it: talking during the day

This is the guide to check day talk yourself: grown-ups who work side by
side or meet at the storehouse chat between 08:00 and the evening choice,
with the small sign `…` above them. It needs Go 1.22 or newer and a
browser; nothing is downloaded and nothing is fetched from another site.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see the version in the file `VERSION`:

        0.15.5

## Watch a day conversation

2. Play seed 1 to 11:00 on day 10 and serve it:

        ./openemergence run --seed 1 --ticks 1506 --llm stub --save day10.json >/dev/null 2>&1
        ./openemergence serve --load day10.json --port 8949 --llm stub --day 12s

    Open `http://localhost:8949/` in a browser. A game day takes 12
    seconds here, so let it run: in the middle of the day small signs
    `…` appear above people who are talking, not only in the evening.
    At 12:10 on this village, **Mira** and **Oskar** are talking.

3. Tap the sign. Their conversation opens, one line after another:

        Mira: Some days I miss being a forager.
        Oskar: Which days?
        Mira: The ones with work in them.
        Oskar: I'm a parent now. Does it show?
        Mira: Your shirt is on the wrong way round. It shows.

    It says nothing about the evening, and nothing about the work being
    done: they go on with what they were doing when they part.

4. Let the village run on past the conversation, then open the same
    pair again — follow one of them, or ask the page directly:

        curl "http://localhost:8949/api/talk?a=0&b=5"

    The same five lines come back, even after they have parted. A
    conversation somebody opened stays readable to its last line.

## The old game with `day_talk` off

5. A world played with `day_talk` 0 goes on exactly as before this goal.
    Make a rules file and play seed 1 for 100 days:

        printf '{"rules":[{"name":"day_talk","value":0}]}\n' > /tmp/day-talk-off.json
        ./openemergence run --seed 1 --ticks 14400 --llm stub --rules /tmp/day-talk-off.json 2>/dev/null | grep -E '^(survivors|state):'

    You should see:

        survivors: 43
        state: 371b411adda70f08

    That is the state of the version before day talk. Seeds 2 and 3
    give `04d31dbc1d54b15f` and `5ad358555d583bef`.

## The checks

6. Run the checks for day talk:

        sh checks/day-talk-twelve.sh
        sh checks/day-talk-off.sh
        sh checks/day-talk-lines.sh
        sh checks/day-talk-save.sh

    Each should end with its `PASS` line, for example:

        day-talk-twelve: PASS

    `day-talk-twelve` runs the twelve villages (seeds 1 to 12, built-in
    brain, default rules, map 64) for 200 days side by side: every one
    averages at least 20 day conversations between 08:00 and 17:00 and
    more than half of its grown-ups talk by day on an average day
    (measured 28.9–43.2 a day, 91–97%). `day-talk-off` covers the
    states above. `day-talk-lines` covers day lines never saying it is
    evening or the work is done, and fitting the work, weather and hour.
    `day-talk-save` covers a save taken while day talks have begun
    loading to the same state and going on the same way.

## Quit

7. Go back to the terminal running `serve` and press **Ctrl+C**. The
   server stops and the port closes. The files `openemergence` and
   `day10.json` are build and save artifacts — delete them when you
   are done.
