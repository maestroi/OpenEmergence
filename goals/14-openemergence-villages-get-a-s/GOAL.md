# Goal
OpenEmergence villages get a **school** and a **teacher**: a child no longer knows how to write because its mother does, it has
to learn it, at school in ten days or slowly at home, and somebody who watches the village can see it happen.

## How a person uses it
- Start a new village and watch it as always (`openemergence serve`). About a year after the workshop stands, somebody thinks of
  writing and the village builds an archive. Then it wants a school and builds it.
- In the morning the older children walk to the school, a teacher stands there with them, and at noon they go out to help as
  they do today. The feed says when the school opens, who the first teacher is, and when a child has learned to write.
- Selecting a child shows how far it is: "At school · 4 of 10 days, learns to write", later "can write" and "At school · learns
  farming". A child taught at home says "Learns to write from Mira · 7 of 30 days".
- Selecting the teacher shows its job and its pupils by name. The list of villagers says "teachers 1 of 1" with the other jobs.
- The school is a building of its own on the map, and it is in Discoveries.

## What it is
- **A rule `school`**, 1 in a new world and 0 in a world saved before it. It counts only while `writing` and `care` do. All below
  belongs to it.
- **Nobody writes for free**: a child of somebody who can write doesn't know it by itself any more. Grown-ups still learn it by
  building the archive together, as now.
- **The idea of writing doesn't wait for ever**: it still comes when a craft is lost. When that has not happened 40 days after the
  first workshop was finished, the cleverest grown-up thinks of it anyway, with a line in the feed.
- **The school** is 4x3 squares and costs 24 wood, 10 stone and 40 ticks of work. A village wants one when its archive stands,
  somebody can write and it has 4 children or more; food, homes, stores, wells and the archive go first. It wants only one.
  It can burn down like any building, and is then wanted again.
- **The teacher** is a new job with one place, on offer only while a school stands, and only to somebody who can write. An old
  person teaches as well as a young one: what the rule `care` takes from their work does not count here. The teacher
  teaches in the morning, from 8:00 to 12:00, and helps with the harvest or picks berries for the rest of the day.
- **The pupils** are the older children (the second half of childhood). They go to school from 8:00 to 12:00. A morning counts when
  the child and the teacher were both there for two hours or more. Small children stay with whoever looks after them.
- **What they learn**: first to write, which takes 10 mornings. After that the job the child likes best, when the teacher knows it
  well or the archive has a book about it, otherwise the teacher's own best job. A morning at school teaches twice what a
  day beside a parent does, and never more than level 2. What a child learns from parents and grandparents goes on as it is.
- **At home**: an older child that doesn't go to school learns to write from a parent or an old grandparent who can, in 30 days.
  Days at school and at home add up: a morning at school counts for three days at home.
- **When it goes badly there is no school**: with less than two days of food in store, and while a building burns, nobody
  goes; children and teacher help like everybody else. What was learned stays.
- **The village's AI** hears of the job teacher like of every other job, in one short line, and only when it is on offer.
  The built-in brain sends somebody whenever the school has pupils, an old person first.

## Success looks like
All with the built-in brain (`--llm stub`), default rules, map 64, seeds 1 to 12, 400 days, unless it says otherwise.
1. **Every village gets there**: in all 12 somebody can write by day 200, and at least 11 have a school that opened by day 250.
2. **Nobody knows it for free**: no child can write that has not had 10 mornings at school, 30 days with somebody at home who can
   write, or the same in a mix. Nobody is born with it.
3. **School works**: of the children for whom a school stood during the whole second half of their childhood, at least 80% can write
   when they are grown up, over the 12 villages together, and in each village at least half.
4. **There is a teacher**: on at least 80% of the mornings with a school, pupils and food for two days, a teacher teaches. It
   is always somebody who can write.
5. **The village can afford it**: with the rule on, the 12 villages have at least 95% of the people they have with it off, counted
   together over days 200, 300 and 400, and at most 5 more people starve in all 12 together.
6. **The page shows it**, at 1280x800 and 390x844: the school on the map, looking different from every other building; children
   standing at it in the morning; the lines for a child at school, a child taught at home and the teacher; the job in the list;
   the discovery. Nothing is cut off or covers something else.
7. **Nothing changes without it**: with `school` 0, `openemergence run -seed 1 -ticks 14400` ends in the same state as the version before
   this goal, and so do seeds 2 and 3. A save from before this goal loads, goes on exactly as in that version, and has
   `school` 0.
8. **Save, load and replay are exact** with the rule on: also when saved in the middle of a school morning, and with a child that
   has learned partly at home and partly at school.

## Facts about the target
The game's own code, measured on the version this goal starts from, the 12 villages above:
- A game day is 144 ticks, a year 40 days. People live for about 320 days, are children for 80, and old after two thirds of
  a life. From day 100 on a village has 40 to 60 people, up to 13 older children (now and then none)
  and 1 to 13 small ones.
- The first workshop is finished on day 67 to 143. Today somebody thinks of writing on day 127 to 365, and in one of the 12 villages
  not at all. With the idea at the latest 40 days after the workshop, tried out: day 107 to 183 in all 12, and the archive one day later.
- 26 to 46 children per village grew up later than 40 days after the archive in that trial. Of them, 6 to 58% could write (28%
  of all), though a child then still got it for free from a parent.
- On day 300 a village has 35 to 56 grown-ups. On average over half of them fish or pick berries, many because nothing else
  needs hands.
- `internal/sim/writing.go` has the idea (`writingIdea`), the archive, the books and `childWriting`, which gives a child writing for
  free. `internal/sim/care.go` has who looks after whom, older children who help, and what the old do less. `internal/sim/people.go` has
  what children learn (`teacher`, `learnFrom`). `internal/sim/sizes.go` has the size of buildings and the places in a job.
- The jobs are the list `ShiftJobs`. A person's experience (`Person.Work`) has one number for each of the 8 jobs of today, and it is
  in the save and in the state hash.
- A save from before a rule gets it at 0 through `laterRules` in `internal/sim/layout.go` and `preChangeRuleDefaults` in `save.go`.
- The pictures of the buildings are in `web/art/`, described by `atlas.json`; `tools/gen_farm_art.py` drew the farmhouse.
- Discoveries are the list in `internal/sim/discoveries.go`; the page says "2 of 10" today.
- A village of 400 days takes about 20 seconds on one core.

## Conventions
- The page looks and speaks like the rest of the game: the same colours, pixel art and plain words. The villager's panel is
  built as `web/PANELS.md` says.
- Rules stay in `internal/sim`. Numbers a person may want to change (mornings to learn writing, days at home, the school's cost)
  are rules in the admin panel like the others.

## Done means
- Tests for outcomes 1 to 5, 7 and 8, and a script under `checks/` for outcome 6 in a real browser. The test over 12 villages runs
  them side by side, plays each village once per setting and takes no more than two minutes on 4 cores.
- Older tests and checks that play a fixed seed from before this rule set `school` to 0 and keep asking what they asked.
- A chapter in the README, a line in ARCHITECTURE.md and one under "Unreleased" in the CHANGELOG.
- `./verify.sh` passes. One branch, ready for a pull request to `main`. No release.

## Non-goals
Grown-ups at school; more than one school or teacher; marks, classes or subjects a person chooses; how the knowledge of the well
passes on; longer or shorter lives; what `care` costs; a school for villages saved before this goal.

## Constraints
- Go 1.22 or newer with the standard library only; plain JavaScript with what is already in `web/vendor`. No new dependencies and
  nothing loaded from another site.
- Tests never call a real model.
- Never commit binaries, saves or pictures from a check.
