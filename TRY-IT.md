# Try it: Families on Web Awesome parts, part 2

This is the guide to check part 2 of the panels goal yourself: the
Families panel rebuilt from Web Awesome 3.16.0 parts, with one theme
for the whole page and one way to refresh a list. It needs Go 1.22 or
newer and a browser; nothing is downloaded and nothing is fetched from
another site. The game itself is unchanged — the same village, the
same families, the same names and texts, in the same order.

## Build and play a village

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see:

        0.14.0

2. Play seed 1 for 400 days with the stub brain, then serve it:

        ./openemergence run --seed 1 --ticks 57600 --llm stub --save day400.json
        ./openemergence serve --load day400.json --port 8080 --llm stub

    Open `http://localhost:8080/` in a browser. The Families button is
    in the header, next to Discoveries.

## The panel, wide and narrow

3. Press **Families**. On a wide window the panel stands at the side,
   starting below the header — no header button goes under it. It
   shows `7 alive · 13 died out`, the biggest family first, then a
   `Died out` line and the families that are gone, naming who was
   last. Pressing a family opens its tree: generations from its first
   people down, couples beside each other, children under their
   parents. Pressing a person opens their life story, with
   `← Back to the family tree` at the top.

4. Make the window narrow (or open the page on a phone, 390x844).
   The same panel now comes up as a sheet from below, as tall as the
   window allows, scrolling by itself. It closes with its `×` button,
   with **Escape**, or by pressing beside it. Resize the window
   while the panel is open — from wide to narrow and back — and the
   open panel follows: sheet on the phone, side panel below the
   header on a wide window, with the row you are on still focused.

## Keyboard

5. With the list open, press **Tab** again and again: the close
   button, then every family row in order, then back to the close
   button — never falling back to the page behind it. Open a tree
   and press **Escape**: you go back to the list, with focus on that
   family's row. Press **Escape** again: the panel closes and focus
   returns to the Families button in the header.

## While the village runs

6. Open the list, Tab to a row in the middle, and scroll the list
   halfway down. Leave the page alone for half a minute: the numbers
   change, rows appear and move, and the row you are on and the place
   you have scrolled to stay put. That is the list helper
   (`web/list-helper.js`) keeping the row of the same family and
   changing only what differs.

## The example

7. Open `http://localhost:8080/PANELS-example.html` — one drawer and
   one list, with the same shape as the real panel and sample data.
   The list refreshes every two seconds; try the same Tab, scroll and
   Escape steps there. `web/PANELS.md` says which part to use for
   what, how the theme and the helper work, and how to add a new
   panel to the layout check.

## Check it yourself

8. The outcomes 3, 4 and 5 script for Families (focus and scroll
   through 30 refreshes with the numbers changing, 60 Tabs, Escape
   steps, no request to another site, usable within a second, the
   sheet and the side panel):

        sh checks/wa-families.sh

    It takes about 90 seconds and ends:

        vendor: 495840 bytes (at most 600 KB), LICENSE present
          numbers changed during the 30 refreshes (a new family appeared)
        PASS desktop: 30 refreshes held focus/scroll (30 syncs), 60 Tabs held, Escape steps and focus return, 335 requests all to this server, usable in 365ms at 1280x800
          numbers changed during the 30 refreshes (a new family appeared)
        PASS phone: 30 refreshes held focus/scroll (30 syncs), 60 Tabs held, Escape steps and focus return, 334 requests all to this server, usable in 231ms at 390x844
        PASS: wa-families (outcomes 3, 4 and 5 for Families at 1280x800 and 390x844)

9. The layout check still opens every panel at both sizes — and the
   four Families faults that used to be on its baseline list (the
   panel covering header buttons) are gone:

        sh checks/layout-check.sh

        PASS: layout check at 1280x800 and 390x844 — 57 known faults, all on the baseline list, self-test named every injected fault; report in /home/openloop/openloop-projects/openemergence/.git/openloop-evidence/layout-check.txt
        PASS: layout-check.sh

    The other Families checks — `families-page.sh`,
    `families-keyboard.sh`, `families-tree.sh`,
    `families-tree-escape-phone.sh` — still pass with the new parts;
    they only find their elements a different way now.

## Quit

10. Press **Ctrl-C** in the window running `serve`. (If you started it
    in the background, stop it by its PID: `kill %1` or
    `kill $(cat serve.pid)` if you wrote one down.) Remove the save
    with `rm day400.json` if you do not want to keep the village.
