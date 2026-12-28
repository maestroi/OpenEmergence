# Try it: the family tree, part 2

This is the guide to check the family tree yourself — choosing a
family in the Families list, its generations, couples and children,
and the way from a person in the tree to their life story and back.
It needs Go 1.22 or newer and a browser; nothing else is downloaded.
Every step below was run as written, and the lines quoted are the
ones it printed. The village used is seed 1 played for 400 days
(57,600 ticks) — the same village the browser check
`checks/families-tree.sh` uses.

Part 2 is the tree. The family names and the list are part 1, and
"My family" and giving a family a name of your own come in part 3.

## Build

1. Build the binary:

       go build -o openemergence ./cmd/openemergence
       ./openemergence --version

   You should see:

       0.12.0

## Play a village old enough to have generations

2. Play seed 1 for 400 days with the built-in brain, saving the
   village:

       ./openemergence run --seed 1 --ticks 57600 --llm stub --save /tmp/families-seed1-400.json

   It ends with:

       survivors: 57
       state: c7c99a9d05ae8261

## Open the biggest family's tree

3. Continue the saved village in the browser:

       ./openemergence serve --load /tmp/families-seed1-400.json --port 8090 --llm stub

   Open `http://localhost:8090` and pause the village with the
   **Pause** button. Press the **Families** button in the header,
   then choose the first family, **Neryn** — the biggest. The tree
   opens with 10 generations and 43 people, couples beside each
   other and children under their parents, the dead looking
   different from the living. A line from each parent runs down to
   each child, going around the "Generation" heading instead of
   vanishing behind it — follow the lines down from Nezo and Slito
   to Bnimo. If the tree is wider than the window, it scrolls
   inside its own box; the page itself does not scroll sideways.
   Opening Families from a villager's family-name button instead
   of the header gives the same list and tree height, on a phone
   too. Without a mouse, **Tab** moves through every family row
   in the list — the living first, then the died-out — and the
   focus stays on the row while the list refreshes.

       Neryn     43 people · 10 generations
       Generation 1
         Dina (died)   Kaya (died)   Kmupi (died)
       Generation 2
         Qmonia (child of Dina and Kaya)
         Nezo (child of Dina and Kaya)
         Slito (child of Iruu and Rtalo)

   The same tree as JSON is at
   `http://localhost:8090/api/family-tree?family=13` — its first
   entry was:

       {
           "id": 13,
           "name": "Neryn",
           "alive": 13,
           "ever": 43,
           "since_day": 0,
           "died_out": false
       }

   and the generations hold 3, 3, 3, 4, 3, 5, 4, 6, 7, 5 people.
   Pictures of both sizes are in the evidence directory
   (`.git/openloop-evidence/`): `families-tree.desktop.tree.png`
   and `families-tree.phone.tree.png`.

## From a person in the tree to their life story and back

4. Press a person in the tree — say **Dina**, the first one. Their
   life story opens, headed **Dina Neryn** with *Neryn* as a button
   that opens the families list on that family, and a button at the
   top:

       ← Back to the family tree

   Press it and the story panel closes and the tree is there again
   (on a phone the Families box closes to show the story, and this
   button opens the tree again). Follow a relative from the
   **Family** list in the story — say **Kaya**, Dina's partner —
   and the button is there in the relative's story too, on a phone
   as well as on a desktop. You can do the same with
   the keyboard: Tab to a person in the tree and press **Enter**.
   Press **Escape** to go back to the list of families, and
   **Escape** again to close it — straight from the story too,
   not only from the tree. A person the book has forgotten shows
   as **somebody** and answers with a note that the book has
   forgotten them, with the way back to the tree.

   Picture of the life story: `families-tree.desktop.life.png`
   (and `families-tree.phone.life.png`).

## The checks behind it

5. The tree over the twelve villages, and its survival of a save:

       sh checks/families-tree-outcome3.sh
       sh checks/families-tree-save.sh
       sh checks/families-tree.sh
       sh checks/families-phone-panel-height.sh
       sh checks/families-tree-lines.sh
       sh checks/families-tree-couple-lines.sh
       sh checks/families-tree-back.sh
       sh checks/families-tree-back-relative.sh
       sh checks/families-feed-news.sh
       sh checks/families-feed-died-out.sh
       sh checks/families-tree-escape-phone.sh
       sh checks/families-tree-forgotten.sh
       sh checks/families-tree-singular.sh
       sh checks/families-keyboard.sh

   Each ends with a `PASS` line, for example:

       PASS: family tree right over the twelve villages (outcome 3)
       PASS: family tree survives forgetting and save, load and replay (outcome 9)
       PASS: family tree at 1280x800 and 390x844, and on a watch-only server
       PASS: families-phone-panel-height (list and tree height the same from the header and from the panel, and the list stays scrolled to the bottom)
       PASS: families-tree-lines (every child joined to its parents by a line clear of the headings)
       PASS: families-tree-couple-lines (each couple's children hang from a line of their own)
       PASS: families-tree-back (Back from a life story takes you to the tree)
       PASS: families-tree-back-relative (Back to the tree stays after following a relative)
       --- PASS: TestChatFilterFamilyNews
       --- PASS: TestChatLineDiedOutKeepsColon
       PASS: families-tree-escape-phone (Escape from a tree story goes back to the list, then closes)
       PASS: families-tree-forgotten (a forgotten somebody answers when pressed)
       PASS: families-tree-singular (1 person · 1 generation, 43 people · 10 generations)
       PASS: families keyboard at 1280x800 and 390x844

## Quit

6. Close the browser tab, then stop the server in its terminal with
   **Ctrl+C**. The server stops at once; the saved village in
   `/tmp/families-seed1-400.json` stays on disk and `--load`
   continues it whenever you like.
