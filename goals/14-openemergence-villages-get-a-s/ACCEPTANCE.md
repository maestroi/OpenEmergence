# Acceptance: a school and a teacher

Built already and kept green by their own checks in CHECKS.md: the rule, the idea of writing after 40 days, learning at
home, the building, the teacher job, the morning, the AI's line, old saves, replay (`checks/school-*.sh`). What is left:

M1: The test suite passes — every Go package except the long `internal/sim` one passes in one run, and `verify.sh` gives slow packages the same 30 minutes as CI (`sh checks/school-suites.sh`)
M2: Pupils eat before school — a hungry pupil or teacher has breakfast first and then goes to school; over the 12 villages at most 2% of the pupils at the door at 10:00 are above hunger 90, and GOAL outcomes 1, 3, 4 and 5 still hold (`sh checks/school-breakfast.sh`)
M3: The teacher sleeps at home — at 02:40 the teacher is at home and not at the school door, walks there in the morning, and still teaches on at least 80% of the mornings (`sh checks/school-teacher-sleeps.sh`)
M4: The guide names real people — TRY-IT's save, teacher, pupil and printed lines are the ones the game really gives (`sh checks/school-tryit-day180.sh`)
M5: A child shows its progress — "At school · 4 of 10 days, learns to write", later "can write" and "At school · learns farming"; a child taught at home keeps "Learns to write from Mira · 7 of 30 days" (`sh checks/school-child-panel.sh`)
M6: The teacher shows its pupils (MVP) — the teacher's panel has the job and "Teaches · Ana, Lio", the list says "teachers 1 of 1", and after noon the line says the teacher helps with the harvest (`sh checks/school-teacher-panel.sh`)
M7: The school is a discovery — Discoveries lists the school with its day once it stands, a hint before that, and nothing for a village without the rule (`sh checks/school-discovery.sh`)
M8: The page shows it — in a real browser at 1280x800 and 390x844: the school on the map, children at its door in the morning, the three panel lines, the job in the list, the discovery; nothing cut off or covered, no page errors (`sh checks/school-page.sh`)
M9: The docs tell it — a README chapter, a line in ARCHITECTURE.md, the CHANGELOG under "Unreleased", and a TRY-IT for the whole goal (`sh checks/school-docs.sh`)
M10: A stranger can follow it — a fresh tester builds the game as the README says, watches a school morning and finds every line named above (play, no check)

The goal is met when M1 to M10 hold, `./verify.sh` passes, and the older checks pass. No release, tag or version bump.
