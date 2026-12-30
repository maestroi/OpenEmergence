# Later

Faults found while building a goal that are not that goal's: set aside so that the goal goes on. Each can become a small job of its own.

- [ ] fix: No one exceeds hunger 90 in a live village — extend `checks/school-hunger.sh` to a fresh seed 7 village (Weza 99) as well as day 180 seed 1, asserting no villager above hunger 90 while `food_days >= 2`, and fix the remaining live-serve meal-walk keeping in `shiftStep` / `seekMeal` (`internal/sim/shift.go`) that headless `run` saves do not reproduce: a `meal` walk started while hungry must not be abandoned for an empty-handed `move_to` before eating. Correct the `checks/school-hunger.sh` `CHECKS.md` bullet, and keep the whole `TestSchoolOutcomes12` (including the breakfast subtest) passing. (check: go build -o /tmp/opencode/oe ./cmd/openemergence && BIN=/tmp/opencode/oe sh checks/school-hunger.sh && go test ./internal/sim -run '^TestSchoolOutcomes12$' -count=1)
  Set aside: the version before this goal has it too:
- [ ] fix: Top-level help: `openemergence --help`, `-h` and `help` print `unknown command` and exit 2 (confirmed on the shipped binary and a fresh `go build`, 2026-12-30), while `serve --help` and `run --help` work; make the top-level spellings print the same usage as no arguments and exit 0. (check: go build -o /tmp/opencode/oe ./cmd/openemergence && /tmp/opencode/oe --help >/dev/null && /tmp/opencode/oe -h >/dev/null && /tmp/opencode/oe help >/dev/null)
  Set aside: the version before this goal has it too:
