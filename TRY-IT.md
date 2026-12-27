# Try it: family names, part 1

This is the guide to check family names yourself — the names, the
feed lines when a family dies out or becomes the biggest, and the
Families list. It needs Go 1.22 or newer and a browser; nothing else
is downloaded. Every step below was run as written, and the lines
quoted are the ones it printed. The village used is seed 1 played for
100 days (14,400 ticks) — the same village the browser check
`checks/families-page.sh` uses.

Part 1 is only the names and the list. The family tree, "My family"
and giving a family a name of your own come in later parts.

## Build

1. Build the binary:

       go build -o openemergence ./cmd/openemergence
       ./openemergence --version

   You should see:

       0.12.0

## Watch the feed tell of families

2. Play seed 1 for 100 days with the built-in brain, saving the
   village:

       ./openemergence run --seed 1 --ticks 14400 --llm stub --save /tmp/families-seed1.json

   The feed says when a family dies out and when one becomes the
   biggest. Among the lines it printed:

       The Aldrics have died out: Ada was the last.
       The Kelds are now the biggest family.
       The Thorns have died out: Oskar was the last.
       The Quades have died out: Eero was the last.

   In 100 days eleven families have died out and nine are still
   alive, the biggest with nine living people. Over 400 days the
   twelve villages (seeds 1–12) end with 5 to 12 families alive.

## Open the list

3. Continue the saved village in the browser:

       ./openemergence serve --load /tmp/families-seed1.json --port 8080 --llm stub

   Open `http://localhost:8080` and pause the village with the
   **Pause** button. Press the **Families** button in the header.
   The list says `9 alive · 11 died out`, the living first and
   biggest on top, then the died-out with the day the last one died
   and who it was:

       Cadel     9 alive · 13 ever, since day 0
       Vellin    9 alive · 11 ever, since day 0
       Fable     8 alive · 13 ever, since day 0
       …
       Died out
       Fennel    0 alive · 4 ever, since day 0 — last was Otto, day 79
       Talon     0 alive · 1 ever, since day 0 — last was Rosa, day 15

   The same list as JSON is at `http://localhost:8080/api/families`
   — the first entry of the answer was:

       {
           "id": 1,
           "name": "Cadel",
           "alive": 9,
           "ever": 13,
           "since_day": 0,
           "died_out": false
       }

## Follow one family from a villager

4. Close the list with the × or the Escape key. Open the Villagers
   tab and choose the first villager. The panel shows the full name,
   with the family name as a button:

       Mpoke Vellin

   Press **Vellin**: the list opens again, and the Vellin row is
   marked `this family`. Press Escape to close it.

   Pictures of both sizes are in the evidence directory
   (`.git/openloop-evidence/`): `families.desktop.list.png`,
   `families.desktop.panel.png`, `families.desktop.from-panel.png`,
   and the same three at phone size.

## Quit

5. Close the browser tab, then stop the server in its terminal with
   **Ctrl+C**. The server stops at once; the saved village in
   `/tmp/families-seed1.json` stays on disk and `--load` continues
   it whenever you like.
