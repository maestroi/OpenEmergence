# Try it: the layout check, part 1

This is the guide to check part 1 of the panels goal yourself: the
layout check that measures every panel of today's page. It needs Go
1.22 or newer and a browser; nothing else is downloaded. The page
and the game are unchanged by this part — Families and the
villager's panel move to new parts in parts 2 and 3, and their
faults are on the baseline list for now. What this part proves is
outcomes 6 and 7 of the goal, and the rule of outcome 2 that a new
fault — and a baseline line that is no longer true — fails.

## Build

1. Build the binary:

        go build -o openemergence ./cmd/openemergence
        ./openemergence --version

    You should see:

        0.14.0

## Run the layout check

2. Run the check:

        sh checks/layout-check.sh

    It plays seed 1 for 400 days with the stub brain, serves the
    village keeping running, and opens every panel — closed,
    Families, the family tree, Discoveries, Villagers, Villager and
    Admin — at 1280x800 and 390x844. It takes about 35 seconds and
    ends:

        PASS: layout check at 1280x800 and 390x844 — 61 known faults, all on the baseline list, self-test named every injected fault; report in /home/openloop/openloop-projects/openemergence/.git/openloop-evidence/layout-check.txt
        layout-check.sh: 35s
        PASS: layout-check.sh

    (The seconds may differ by a few; the check itself fails if it
    takes over a minute.)

3. Look at what it measured:

        head -13 .git/openloop-evidence/layout-check.txt

    The first twelve lines are the check testing itself — one fault
    of each kind put into the open page on purpose, named at both
    sizes:

        self-test 1280x800: injected cutoff named (clipped-text)
        self-test 1280x800: injected broken named (broken-word)
        self-test 1280x800: injected small named (small-pressable)
        self-test 1280x800: injected covered named (covered-pressable)
        self-test 1280x800: injected wide named (horizontal-scroll)
        self-test 1280x800: injected page-error named
        self-test 390x844: injected cutoff named (clipped-text)
        self-test 390x844: injected broken named (broken-word)
        self-test 390x844: injected small named (small-pressable)
        self-test 390x844: injected covered named (covered-pressable)
        self-test 390x844: injected wide named (horizontal-scroll)
        self-test 390x844: injected page-error named

    Then `faults found (61):` and one line per fault — size, panel,
    element, what is wrong and the text or pixels, for example:

        1280x800 | villagers | clipped-text | #vrow-# strong | scrollWidth 67px x scrollHeight 19px > client 41x19px, text "Brionu"
        390x844 | admin | small-pressable | #admin-login-password | 179x21px < 44x44px on the phone, text "Admin password"

    Every one of those 61 is on `checks/layout-baseline.txt`, the
    list of faults present before this goal. The check compares by
    size, panel, kind and element only, so the sample text of a
    running village does not make it flaky.

## The baseline list can fail both ways

4. Put a line on the list that is not true, and run it again:

        printf '390x844 | closed | small-pressable | #pause | 1x1px fake\n' >> checks/layout-baseline.txt
        sh checks/layout-check.sh

    It fails:

        FAIL: layout check: 0 new fault(s), 1 stale baseline line(s) — see /home/openloop/openloop-projects/openemergence/.git/openloop-evidence/layout-check.txt
        FAIL: the layout check failed

    Take the line back off:

        sed -i '$d' checks/layout-baseline.txt

5. Take a true line off the list, and run it again:

        grep -v '^390x844 | closed | small-pressable | #fit' checks/layout-baseline.txt > /tmp/baseline.txt
        cp /tmp/baseline.txt checks/layout-baseline.txt
        sh checks/layout-check.sh

    The `#fit` button is 42 pixels wide on a phone, so the fault is
    now new and it fails:

        FAIL: layout check: 1 new fault(s), 0 stale baseline line(s) — see /home/openloop/openloop-projects/openemergence/.git/openloop-evidence/layout-check.txt
        FAIL: the layout check failed

    Put the list back as it was, and run the check once more — it
    passes as in step 2. (If you lose track, `git checkout
    checks/layout-baseline.txt` restores the committed list.)

## The game is untouched

6. Part 1 changed no Go code, so the state hashes after 14400
   ticks are the ones from before the goal:

        for s in 1 2 3; do ./openemergence run --seed $s --ticks 14400 --llm stub | grep '^state:'; done

    You should see:

        state: 710478563e860294
        state: d5a5762ad30f4969
        state: 011622a157fd6b0b

7. The ordinary gate still passes:

        ./verify.sh

    It ends:

        verify: OK

## Quit

8. There is nothing to quit: the layout check kills the server it
   started, by the process id it recorded, and removes its
   temporary directory when it finishes — you can see the port is
   free with:

        curl -sf --max-time 2 http://localhost:8963/api/state; echo $?

    which prints `7` (connection refused). If you started a serve
    yourself in step 1's spirit, stop it by its job or its process
    id, never by name:

        kill %1

    (or `kill <pid>` for the pid the shell printed when it started).
