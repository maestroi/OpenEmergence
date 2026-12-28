# Try it: My family and renaming a family, part 3

This is the guide to check part 3 yourself — keeping a family
with "My family", seeing its people on the map and hearing what
happened to it while you were away, and giving a family a name of
your own in the admin panel. It needs Go 1.22 or newer and a
browser; nothing else is downloaded. The command steps below were
run as written, and the lines quoted are the ones they printed.
The browser steps are the ones `checks/my-family.sh` and
`checks/family-rename.sh` drive in a real browser (headless
Chrome) at 1280x800 and 390x844, and both checks print `PASS`
when run — see "The checks" below.

Part 3 is outcomes 5 and 6. The family names, list, tree and the
other outcomes are parts 1 and 2; `./verify.sh` still runs all of
their checks.

## Build

1. Build the binary:

       go build -o openemergence ./cmd/openemergence
       ./openemergence --version

   You should see:

       0.14.1

## A village old enough to rename

2. Play seed 1 for 10 days with the built-in brain, saving the
   village:

       ./openemergence run --seed 1 --ticks 1440 --llm stub --save /tmp/day10.json

   It ends:

       survivors: 27

   (the last line before the state hash is the village's own
   work, so yours may differ in the detail, not in the count).

3. Serve that save, paused, on port 8961, from a directory you
   can throw away:

       cd /tmp
       /path/to/openemergence serve --load /tmp/day10.json --port 8961 &
       curl -s -X POST http://localhost:8961/api/pause

   The list of families starts:

       {"village":"ede75425d6afd88b","tick":1444,"day":10,"families":[{"id":1,"name":"Cadel","alive":3,"ever":3,"since_day":0,"died_out":false},{"id":11,"name":"Fable","alive":3,"ever":3,"since_day":0,"died_out":false},...

   Family 1 is the Cadels, with 3 alive and 3 ever.

## Give a family a name of your own

4. Rename family 1 to Willowmere — the same request the admin
   panel's Families section sends:

       curl -s -X POST http://localhost:8961/api/admin/families \
         -H 'Content-Type: application/json' \
         -d '{"id":1,"name":"Willowmere"}'

   It answers:

       {"id":1,"name":"Willowmere","ok":true,"old":"Cadel"}

   and the state now carries it everywhere: the families list,
   every villager of family 1 in `/api/state` (`family_name`:
   "Willowmere"), the tree (`/api/family-tree?family=1`), and a
   new feed line:

       renamed the Cadel family to Willowmere (renamed from the panel)

   A second family may not take the name:

       curl -s -X POST http://localhost:8961/api/admin/families \
         -H 'Content-Type: application/json' \
         -d '{"id":2,"name":"Willowmere"}'

       the name "Willowmere" is already used by another family

   In the browser the same refusal appears in the Families
   section's note, as `refused: the name "Willowmere" is already
   used by another family`, and a name with HTML such as
   `<b>Bo</b>` is refused with "may only use letters" — it is
   drawn as text, never as HTML. The name must be 2 to 20
   letters, accents allowed, with a space, a hyphen or an
   apostrophe only between letters.

5. In the browser, open `http://localhost:8961`, press **Admin**,
   and in the Families section choose a family, type a name and
   press **Rename family**. The note says `renamed — done`, and
   the families list, the tree and the feed show the new name at
   once.

6. It survives a save, a load and a restart:

       curl -s -X POST http://localhost:8961/api/save
       kill %1
       /path/to/openemergence serve --load /tmp/day10.json --port 8961 &
       curl -s http://localhost:8961/api/families | grep Willowmere

   (`/api/save` writes back to the file the serve was loaded
   from.) `checks/family-rename.sh` does exactly this, plus the
   login leg below, in a real browser.

## With a password, the rename needs the login

7. Restart with a password set:

       OPENEMERGENCE_ADMIN_PASSWORD=hunter2 \
         /path/to/openemergence serve --load /tmp/day10.json --port 8961 &

   In the admin panel, try the rename before logging in: the note
   says `needs login — enter the admin password` and nothing
   changes. Enter `hunter2` in the Login section and press
   **Login**; the same rename then works. Watching — the list,
   the tree and the map — stays open without a login.

## Keep a family: My family

8. Open `http://localhost:8961` in a browser. Open the Villager
   tab (pick any villager on the map or in the Villagers list),
   then press **My family** next to **My person** and choose a
   family from the chooser. The button becomes `★ My family`,
   a chip with the family's name hangs over the map and opens its
   tree, and the family's people wear a gold ring on the map.
   Reload the page: the family is still yours, ring and chip
   included — the choice is kept in this browser only.

9. Come back after a while. The card that tells what happened
   to "My person" shares its six lines at most with the
   family's news — births, couples, deaths — and closing it
   marks everything seen. If the family has died out, the card
   says so, names the last one and the day, and offers the
   family tree as the story that is left of it. Choosing a
   family that has already died out in the chooser opens its
   tree straight away.

   `checks/my-family.sh` sets the last visit back 25 days in the
   browser and watches the card appear, alone and together with
   "My person", and sets a family as seen just before it died
   out to watch the died-out card and its tree.

## The checks

10. Run the checks for this part:

        sh checks/my-family.sh
        sh checks/family-rename.sh
        sh checks/my-family-away-died-out.sh
        sh checks/my-family-away-duplicate.sh
        sh checks/families-admin-add.sh
        sh checks/families-panel-row.sh
        sh checks/families-here-badge.sh

    They print, when they pass:

        PASS: my-family.sh, pictures in /home/openloop/openloop-projects/openemergence-families/.git/openloop-evidence
        PASS: family rename in the admin panel, everywhere at once, with login, surviving save, load and restart

    The unit gates for the same outcomes run inside
    `./verify.sh`:

        go test ./internal/sim -run 'TestValidateFamilyName|TestAdminRenameFamily|TestRenameFamilySaveLoadReplay|TestRenameFamilyChangesNothing' -count=1 -v
        go test ./cmd/openemergence -run 'TestAdminRenameFamilyAPI|TestAdminRenameFamilyNeedsLogin|TestFamilyNewsAPI' -count=1 -v

    And the whole product, parts 1 and 2 included:

        ./verify.sh

## Quit

11. Stop the serve you started in step 3 or 7, by its job or by
    its process id:

        kill %1

    (or `kill <pid>` for the pid the shell printed when it
    started). Remove the throwaway save if you like:

        rm -f /tmp/day10.json

    The checks clean up after themselves: each one kills the
    servers it started, by the pid it recorded, and removes its
    temporary directory.
