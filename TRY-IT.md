# Try it: the Discoveries page

This is the guide to check the Discoveries page yourself, on a village
you play first. It needs Go 1.22 or newer and a browser; nothing else
is downloaded. Every step below was run as written, and the numbers
quoted are the ones it printed.

## Build

1. Build the binary:

       go build -o openemergence ./cmd/openemergence
       chmod +x openemergence
       ./openemergence --version

   You should see:

       0.11.0

2. Play a village to day 100 with the built-in brain (this takes a
   few seconds):

       ./openemergence run --seed 1 --ticks 14400 --llm stub --save /tmp/day100.json

   You should see, at the end:

       survivors: 60
       state: 541ee5b53c112974

## Open the village

3. Serve that saved village (keep this terminal open):

       ./openemergence serve --load /tmp/day100.json --port 8942 --llm stub

   You should see:

       seed 1
       open http://localhost:8942

4. Open `http://localhost:8942` in the browser. The map loads, and in
   the header, next to **Admin**, there is a **Discoveries** button
   with a count beside it: `8 of 9`.

## Read the list

5. Click **Discoveries**. A list opens over the map, as in the picture
   `discoveries.desktop.list.png` in `.git/openloop-evidence/` (the
   browser check `checks/discoveries-page.sh` takes it; run it with
   `sh checks/discoveries-page.sh` if you want the picture). The
   entries, top to bottom, are:

   - **House** — Day 3, spring — Room for 4.
   - **Farm plot** — Day 8, spring — Eight more field squares.
   - **???** — Somebody might propose a way to catch more fish by the
     water.
   - **Quarry pit** — Day 39, winter — Stone, every 10 ticks.
   - **Well** — Day 75, winter — Water to put out fires; fields within
     5 steps grow 25% faster outside winter.
   - **Stone village** — Day 38, winter — Stone houses, big storehouses
     and henhouses.
   - **Henhouse** — Day 39, winter — Hens lay eggs for the village.
   - **Town** — Day 39, winter — A workshop, and tools for the village.
   - **Workshop** — Day 40, winter — Makes tools from wood and stone.

   There is no name for the one that is not found yet — only the
   `???` and its hint. The list is in that order even though the
   Stone village came before the Town and the Quarry pit.

6. Close it. Press the **×** in the corner of the list, or press
   **Escape**, or click **Discoveries** again. What was on the map
   before is back, unchanged. (The same works at 390×844 on a phone:
   the header button still reads **Discoveries 8 of 9**, the list
   fits the width, and the buttons are at least 44 pixels high —
   see `discoveries.phone.list.png`.)

## The same list, without a browser

7. In a second terminal, ask for the list directly:

       curl -s http://localhost:8942/api/discoveries | python3 -m json.tool

   You should see `"found": 8` and `"possible": 9`, eight entries with
   a `name` and a `when` such as `"Day 3, spring"`, and one entry with
   only a `hint` — no name at all. Nobody needs an admin login for
   this: it is for watching only.

## A new world starts empty

8. In the **Admin** panel, start a **New world** with seed 1 and 20
   villagers. The **Discoveries** button now says `0 of 9`, and the
   list shows nine `???` entries. The old village's findings and
   "new" marks do not follow you.

## Quit

9. Go back to the terminal running `serve` and press **Ctrl+C**. The
   server stops, and the saved village stays in `/tmp/day100.json`
   for the next time.
