# CI guards fire and the well

Goal-9 M17: the two GOAL "Done means" steps live in `.github/workflows/ci.yml`
after the G8nature step, and `checks/G9ci.sh` is the guard that runs today.

- The step `Fire and the well (outcomes 1, 2 on three seeds)` runs
  `sh checks/G9fire.sh ci 5 15 20`: mode `ci` (our build: new in M17) plays the
  given seeds for 200 days at the levels 0, 2 and 3 with the stub and a rules
  file that sets only `disasters`, keeping the metrics under the shared
  `/tmp/opencode/g9fire/<binary-sha>/L<L>-S<S>-D<days>.json` cache (the job now
  takes the days as a third argument, default 400, so `fair`/`well` are
  unchanged). It requires: no fire at 0, no record before day 20, at least one
  fire at 2 and at 3 in every seed, 20 or more people on day 200 in every seed
  at level 2, and the caps (at most 2 lost and 1 died per record at 2, at most
  5 lost and 2 died at 3). **verified** (our build): seeds 5, 15 and 20 hold
  with room — measured over seeds 1-20 at D200: fires 3-4 at L2 (floor 1),
  losses 0-1 (cap 2), 11-16 fires at L3 with losses 3-4 (cap 5), 0 deaths
  everywhere, populations 42-58 (floor 20); the three chosen keep fires 3-4 /
  11-16, losses 0-1 / 3-4, pops 56-58.
- The step `Fire and the well (outcomes 3, 5, 7, 8, 10)` runs the six named
  tests `TestWellBuilt|TestWellKnowledge|TestFireKeepsOut|TestFireNoDeadEnd|
  TestFireOldVillages|TestFireQuestions` with a `grep -c '^--- PASS' | grep -q
  '^6$'` guard. **verified**: 6 PASS lines locally.
- `TestFireQuestions` (our build: new in M17, GOAL outcome 10): 60 days at
  level 3 with `countStub` — the built-in stub with `Decide`, `Choose` and
  `Plan` wrapped to count every ask per villager (the stub answers through all
  three; a Decide-only wrapper counts 0 because the plan flow asks `Plan`) —
  no villager asked more than 10 times a day (measured: 4104 questions, 4 at
  most, 4 fires, replay exact). A one-job fake brain (all "fisher") keeps no
  houses standing and then nothing burns: 0 fires in 60 days, on two seeds —
  **ruled out** as a shape for this test.
- `checks/G9ci.sh` parses ci.yml with python3 yaml, takes the two steps' run
  commands by name, fails when one is missing or stands before the verify
  step, fails when one of the six named tests does not exist (`go test -list`),
  then runs the first step as it is and `TestFireQuestions` with the PASS
  guard. **verified**: green rc 0 in ~21 s; seen red on three tampered ci.yml
  copies (step deleted, step moved before verify, test renamed) and on a
  G9fire seed outside 1-20. ci.yml never carries the text `checks/M` (grep
  count 0).

Related: [[Often but fair]], [[Wells out of trouble]], [[Goal-6 outcome gates in CI]], [[New worlds have disasters]]