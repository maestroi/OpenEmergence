# Try it: the villager's panel on Web Awesome parts, part 3

This is the guide to check part 3 of the panels goal yourself: the
villager's panel and the life story rebuilt from the same Web Awesome
3.16.0 parts, theme and list helper as the Families panel in part 2.
It needs Go 1.22 or newer and a browser; nothing is downloaded and
nothing is fetched from another site. The game itself is unchanged —
the same village, the same people, the same names and texts, in the
same order.

## Build and play a village

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see:

        0.14.0

2. Play seed 1 for 400 days with the stub brain, then serve it:

        ./openemergence run --seed 1 --ticks 57600 --llm stub --save day400.json
        ./openemergence serve --load day400.json --port 8080 --llm stub

    Open `http://localhost:8080/` in a browser.

## The villager's panel

3. Press **Villagers** under the map, then a row. The panel shows
   **Follow**, **☆ My person** and **☆ My family** at the top, the
   villager's needs and job, and below them the **Life story**: each
   line with its day and season, newest last, then the family under
   it, a button for every relative. Pressing a relative opens their
   story instead, with the same buttons at the top.

4. The family name in the heading is a button too — underlined, like
   text. Press it and the Families panel opens on that family
   (`7 alive · 13 died out` in all, the biggest family first).
   Press **Escape**: the Families panel closes and the focus returns
   to the family-name button.

5. Press **☆ My family** and pick a family from the chooser — by
   keyboard, Tab cycles through the picks (the focus starts on the
   first one) and Enter chooses. The died-out picks wrap onto a
   second line inside their buttons rather than running past the
   box. Press **Escape**: the chooser
   closes and the focus returns to the **My family** button. Choose
   a family and it is remembered; its people get a ring on the map.

## Back one step at a time

6. Open **Families**, press a family, then a person in the tree.
   Their life story opens with `← Back to the family tree` at the
   top. Press **Escape**: you go back to the list of families, with
   the story cleared. Press **Escape** again: the list closes and
   the focus returns to the Families button.

7. In a villager's panel, press **Escape**: the panel goes back
   to the list of villagers, with the focus on the villager's row.
   Press **Escape** again, or close with the `×` button, and the
   focus returns to the Inspector button.

## Keyboard and staying put

8. With the panel open, press **Tab** again and again: Follow, My
   person, My family, the family name, then every relative — no
   button is missed, and the focus never drops to the page behind.
   On a phone (390x844) every one of those buttons is at least
   44x44 pixels.

9. Tab to a relative, scroll the panel halfway down, and mark some
   text in a story line. Leave the page alone: the panel refreshes
   every half second and the story is looked at again every ten
   seconds, and the button you are on, the place you have scrolled
   to and the marked text stay put.

## Check it yourself

10. The outcomes 3, 4 and 5 script for the villager's panel (focus,
    scroll and marked text through 30 refreshes with the village
    changing, 60 Tabs, Escape steps, no request to another site,
    usable within a second):

        sh checks/wa-villager.sh

    It takes about 80 seconds and ends:

        vendor: 495840 bytes (at most 600 KB), LICENSE present
          focus, scroll and marked text held through 30 refreshes and 1 life-story looks
        PASS desktop: stay-put, 60 Tabs, Escape steps and focus return, 275 requests all to this server, usable in 357ms at 1280x800
          focus, scroll and marked text held through 30 refreshes and 1 life-story looks
        PASS phone: stay-put, 60 Tabs, Escape steps and focus return, 275 requests all to this server, usable in 199ms at 390x844
        PASS: wa-villager (outcomes 3, 4 and 5 for the villager panel at 1280x800 and 390x844)

11. The layout check still opens every panel at both sizes, and now
    finds nothing in either of the two panels:

        sh checks/layout-check.sh

        PASS: layout check at 1280x800 and 390x844 — 56 known faults, all on the baseline list, self-test named every injected fault; report in /home/openloop/openloop-projects/openemergence/.git/openloop-evidence/layout-check.txt
        PASS: layout-check.sh

    The other checks about the villager's panel — `person-page.sh`,
    `my-family.sh`, `families-tree-life-heading.sh`,
    `families-tree-back-relative.sh`, `wa-family-picker-keyboard.sh`
    and `wa-family-picker-text.sh` — still pass. `web/PANELS.md` says which
    part to use for what, how the theme and the helper work, and
    how to add a new panel to the layout check.

## Quit

12. Press **Ctrl-C** in the window running `serve`. (If you started it
    in the background, stop it by its PID: `kill %1` or
    `kill $(cat serve.pid)` if you wrote one down.) Remove the save
    with `rm day400.json` if you do not want to keep the village.
