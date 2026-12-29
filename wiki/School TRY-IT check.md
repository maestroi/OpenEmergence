# School TRY-IT check

- **our build**: at tick 25980 (day 180, 10:00, seed 1, `--llm stub`) the villager with `action` "teach" is Mmoro and Dkezi is a child with `can_write`, `focus.short` "school" and hunger 54 — verified by serving the save paused through `tools/oe-probe` and reading `/api/state`.
- **our build**: `checks/school-tryit-day180.sh` reads the ticks, the `--save` file and both names from TRY-IT.md itself (sed), so a wrong guide fails; on a deliberately wrong pupil name it fails and prints who really teaches.
- The check covers both step 2 (M4b leg) and step 4.
- **our build**: M4c corrected the CHANGELOG "The school at work" entry to name the M4a teacher and pupil and removed the overnight claim (pupils and teacher sleep at home, per [[School teacher sleeps]]); the CHECKS.md bullet now describes what the check does without naming any villager and requires re-running it and correcting the guide after any change to the rules of the world.
Related: [[School teacher sleeps]], [[School breakfast]]
- **our build**: step 2 at 28800 ticks, seed 1, `--llm stub` prints 15 filtered lines ending `survivors: 60` / `state: 4452c6db8a1e225d` (Mmoro and Lezo learned at school; Dkezi learned from Nezo at home) — measured with the TRY-IT command itself. `checks/school-tryit-day180.sh` now `grep -qF` each such line against TRY-IT.md and fails on no output or a missing line (negative control: corrupting the state line fails rc 1).
