# School TRY-IT check

- **our build**: at tick 25980 (day 180, 10:00, seed 1, `--llm stub`) the villager with `action` "teach" is Mmoro and Dkezi is a child with `can_write`, `focus.short` "school" and hunger 54 — verified by serving the save paused through `tools/oe-probe` and reading `/api/state`.
- **our build**: `checks/school-tryit-day180.sh` reads the ticks, the `--save` file and both names from TRY-IT.md itself (sed), so a wrong guide fails; on a deliberately wrong pupil name it fails and prints who really teaches.
- Step 2's printed lines are M4b's leg; the check covers step 4 only.
Related: [[School teacher sleeps]], [[School breakfast]]
