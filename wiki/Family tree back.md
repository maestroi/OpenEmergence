# Family tree back

- **verified** (our build): `checks/families-tree-back-relative.sh` follows Dina → Kaya (partner, in the Family list) and Sake → a living relative; the "← Back to the family tree" button (`#treeBack`, `web/person.js` `show()`) must stay and return to the tree. The chain keeps its family through `treeFamily` / `fromFamilyList` / `window.familyTreeReturn` (`web/person.js` `open()`).
- **verified** (our build, race): `open()` fetches `/api/life` directly and does not go through `ask()`, so it must invalidate in-flight asks (`asks++` in its `.then`) — otherwise a stale answer for the previous person resolving after the new story is shown used to `clear()` it, and `clear()` dropped `past`, so `lifePanel` never fetched the story again and `#treeBack` stayed gone. `ask()` now drops a stale-person answer instead of clearing. Repro: under `taskset -c 0` with two busy loops the check failed 3/3 with `never: Kaya's life story keeps the way back to the tree` before the fix, and passed 3/3 stressed plus unstressed after; `families-tree-back.sh` also passes. `./verify.sh` → OK.
- **theory**: the GitHub "Older checks" failure (run 52775235261, `families-tree-back-relative`) was this race on a slower runner; it passed 5/5 unstressed locally before the fix, so timing, not the day-400 data, was the trigger.

Related: [[Villager panel]], [[Event feed and selection]]
