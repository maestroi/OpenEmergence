# Try it: writing and the archive

This is the guide to check writing and the archive yourself. It needs
Go 1.22 or newer and a browser; nothing else is downloaded. Every step
below was run as written, and the lines quoted are the ones it printed.
The village used is seed 12 played for 140 days — the same village the
browser check `checks/archive-page.sh` uses.

## Build

1. Build the binary:

       go build -o openemergence ./cmd/openemergence
       chmod +x openemergence
       ./openemergence --version

   You should see:

       0.11.0

## Watch writing happen

2. Play seed 12 for 140 days with the built-in brain:

       ./openemergence run --seed 12 --ticks 20160 --llm stub --save /tmp/writing-seed12.json

   You should see, at the end:

       survivors: 57
       state: f2f4bf27a0a05ef4

   Scroll up through the feed. After a loss, the idea comes:

       Wniatu thought of writing things down.
       Eero: build (archive finished) (routine)

   Then books are written, one subject at a time, in the work's own
   wording:

       Wniatu wrote a book about building a well.
       Emuro wrote a book about farming.
       Dzolu wrote a book about foraging.
       Fato wrote a book about fishing.
       Eero wrote a book about quarrying.

   And when nobody living knows a subject any more, a book brings it
   back, naming the book's actual author:

       Psaka learned the work of a quarrier from Eero's book.

## Open the archive

3. Serve that saved village (keep this terminal open):

       ./openemergence serve --load /tmp/writing-seed12.json --port 8942 --llm stub

   You should see:

       seed 12
       open http://localhost:8942

4. Open `http://localhost:8942` in the browser. Pause the village
   (the **Pause** button). The archive stands on the map, drawn like
   the other buildings, with its name above it.

5. Click the archive. A line opens over the map listing its books —
   what each is about, who wrote it and on which day, and whether
   anybody living still knows it. As in the picture
   `archive-page.desktop.tap.png` in `.git/openloop-evidence/` (the
   browser check `checks/archive-page.sh` takes it; run it with
   `sh checks/archive-page.sh` if you want the picture, also at
   390×844 in `archive-page.phone.tap.png`):

       Archive. 5 books kept here. Near a store (7 steps) and work (8 on average).
       A book about building a well, written by Wniatu on day 91, still known.
       A book about farming, written by Emuro on day 91, still known.
       A book about foraging, written by Dzolu on day 91, still known.
       A book about fishing, written by Fato on day 92, still known.
       A book about quarrying, written by Eero on day 93, still known.

   The list does not cover the archive or cut through its name, at
   either window size.

6. Click a villager who can write — Fteta is one in this village.
   Its panel says `can write` beside its job, as in
   `archive-page.desktop.person.png`. In a second terminal, the
   life stories tell the same:

       curl -s 'http://localhost:8942/api/life?villager=25' | python3 -m json.tool

   Psaka's story includes:

       "when": "Day 104, autumn",
       "text": "Learned the work of a quarrier from Eero's book."

   Emuro (villager 35) has "Wrote a book about farming." and Wniatu
   (villager 11) "Had the idea of writing things down."

7. The **Discoveries** button in the header shows `9 of 10`: the
   archive is one of the ten. Without a browser:

       curl -s http://localhost:8942/api/discoveries | python3 -m json.tool

   shows `"found": 9` and `"possible": 10`, with an entry
   `"name": "Archive"`, `"when": "Day 89, spring"`.

## The outcomes, by check

8. It happens by itself, and brings things back, at little cost.
   Each of these plays seeds 1–12 for 400 days and takes about a
   minute:

       sh checks/writing-happens.sh
       sh checks/writing-brings-back.sh
       sh checks/writing-costs-little.sh

   You should see, in order:

       PASS: outcome 1: at least 11 archives, at least 10 with four books or more
       PASS: outcome 2: at least 6 lost subjects learned again from a book within 10 days
       PASS: outcome 3: writing-on survivors at least 95% of writing-off, nobody dies out

9. Fire takes it. This one burns an archive down in a prepared
   village, checks its books are gone and the feed says so, then
   builds a new archive and writes in it again:

       sh checks/writing-fire.sh

       PASS: outcome 4: archive burns with its books, a new one is built and writes again

10. The page shows it, at 1280×800 and 390×844, in a real browser
    (the steps in 4–6, automated):

       sh checks/archive-page.sh

       PASS: archive draws, tap lists books, can-write panel at 1280x800 and 390x844

11. Old villages stay the same. With writing off, seed 1 for 100
    days ends in the old game's state:

        printf '{"rules":[{"name":"writing","value":0}]}' > /tmp/writing-off.json
        ./openemergence run --seed 1 --ticks 14400 --llm stub --rules /tmp/writing-off.json

    You should see, at the end:

        survivors: 60
        state: 541ee5b53c112974

    The check also loads a save from before the rule with writing
    off and switches it on:

        sh checks/writing-old-game.sh

        PASS: outcome 6: writing-off seed 1, 14400 ticks ends in 541ee5b53c112974
        PASS: outcome 6: a save from before the rule loads with writing off and switches on

12. Save, load and replay are exact. Replay the seed-12 save you
    made in step 2:

        ./openemergence replay /tmp/writing-seed12.json

    You should see `replay ok`. The checks also save in the middle
    of writing or reading, and with a burning archive:

        sh checks/writing-save-replay.sh

        PASS: outcome 7: save mid-book, load and replay are exact
        PASS: outcome 7: a burning archive saves, loads and replays exactly

## Quit

13. Go back to the terminal running `serve` and press **Ctrl+C**.
    The server stops, and the saved village stays in
    `/tmp/writing-seed12.json` for the next time.
