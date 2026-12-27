# Goal
OpenEmergence villages discover **writing**: after they have lost something they knew, somebody thinks of writing things
down, the village builds an archive, fills it with books, and can learn back what nobody living knows any more.

## How a person uses it
- Watch a village as always (`openemergence serve`). Some time after it has a workshop, the last one who knows a job well,
  or the last one who can build a well, dies. The feed already says so. Now it goes on: "Mira thought of writing things down."
- The village builds an **archive**. You see it on the map, with its own look, like the other buildings.
- People who know something go there and write it down. The feed says who wrote what: "Tom wrote a book about fishing."
- Tapping the archive opens its **books**: for each one what it is about, who wrote it and on which day, and whether
  anybody living still knows it. A subject only the books still know stands out.
- When nobody living knows something that is in a book, somebody goes and reads it. The feed says "Ada learned how to
  build a well from Tom's book." The village can do it again.
- The archive can burn like other buildings, and its books with it. What living people know can be written again.
- Selecting a villager shows that it can write, beside what else it knows, and its life story tells of the idea, the
  books it wrote and what it learned from one.

## What it is
- **What a book can be about**: each of the eight jobs, and how to build a well. One book for each subject at a time.
- **The idea**: it comes for certain, with the first loss after the workshop stands, to the cleverest adult alive (with
  the rule `people` 0 to any one adult, chosen from the seed). The loss is one of the two the feed names today.
- **Who can write**: whoever had the idea, whoever has worked on the archive beside somebody who can, whoever has read
  or written in it, and a child of a living parent who can, the way the well is passed on. If the last one who can write
  dies before an archive stands, or after it burned, the idea comes again with the next loss.
- **The archive**: one in a village, 20 wood, 6 stone, 30 work, 2x2 squares. Begun only when the village is a town and
  somebody living can write.
- **Writing** takes 72 ticks of work at the archive and 1 wood, by somebody who knows the subject well: a job from the
  level at which the feed calls somebody skilled, or the well. They do it in their working time, one person at a time, and
  never while the village is short of food or fighting a fire.
- **Reading** also takes 72 ticks there, one person for a subject at a time, only for a subject that nobody living knows well.
  It gives the well, or the job up to the level at which somebody counts as skilled, and never more: a master is still
  made by work.

## Success looks like
All with the built-in brain (`--llm stub`), default rules, map 64, seeds 1 to 12, 400 days.
1. **It happens by itself**: at least 11 of the 12 villages stand with an archive on some day, and at least 10 have
   four books or more in it at the end. No archive is begun before the first loss after the workshop.
2. **It brings things back**: over the 12 villages at least 6 lost subjects are learned again from a book, and each time
   somebody living knows it well within 10 days after the loss, when the book was there and the archive stood.
3. **It costs little**: together the 12 villages have at least 95% of the survivors they have with `writing` 0, and no
   village dies out.
4. **Fire takes it**: when the archive burns down its books are gone, the feed says so, and a village where somebody can
   still write builds a new one and writes again.
5. **The page shows it**, at 1280x800 and 390x844: the archive on the map, its books when you tap it, and what a villager
   can. Nothing is cut off or covers something else; it works with the keyboard, and on a watch-only server.
6. **Old villages stay the same**: with `writing` 0 a village plays exactly as before. `openemergence run -seed 1 -ticks
   14400` with that rule off ends in the state `541ee5b53c112974`. A save from before this rule loads with it off, and
   switching it on in the admin panel makes it work from then on.
7. **Save, load and replay are exact**, also in the middle of writing or reading and with a burning archive.

## Facts about the target
The game's own code, measured on `main` (0.11.0), 12 villages of 400 days with the settings above:
- All 12 are a town between day 40 and 54, and have a workshop by day 56.
- All 12 lose something after that. The last one skilled in a job dies 1 to 5 times in 11 of them (mostly woodcutter and
  forager), the last one who can build a well in 4 (seeds 5, 6, 7 and 10).
- 41 to 59 people live at the end, 639 together, and nobody dies out.
- `internal/sim/well.go` holds how knowledge works today: who has the idea, how it passes on, how it is lost.
  `internal/sim/people.go` has the levels, the teaching of children and the line about the last skilled one.
- A rule that is on in new worlds and off in old saves exists already (`tidy`, `fire`); so do buildings that burn, are
  drawn and can be tapped (the workshop and the henhouse), and life stories (`internal/sim/lives.go`).
- A game day is 144 ticks. A village of 400 days takes about 15 seconds on one core.

## Conventions
- One new rule `writing`, 1 in new worlds; the other numbers above are rules too, with ranges, in the README's table.
- The page looks and speaks like the rest of the game: the same colours, pixel art and plain words.
- If the game has a Discoveries page, writing is on it, with a hint that doesn't name it.
- Rules stay in `internal/sim`; no new questions for the model, and it isn't told about books.

## Done means
- Tests for outcomes 1 to 4, 6 and 7, and `checks/archive-page.sh` for outcome 5 in a real browser. The test over 12
  villages runs them side by side and takes no more than two minutes.
- A chapter in the README and a line under "Unreleased" in the CHANGELOG.
- `./verify.sh` passes. One branch, ready for a pull request to `main`. No release.

## Non-goals
Schools; copies of books; trading knowledge; what is written inside a book; new inventions; stories or diaries; changes to fire
or to the well beyond what is written here.

## Constraints
- Go 1.22 or newer with the standard library only; plain JavaScript and the PixiJS that is already there. No new
  dependencies and nothing loaded from another site.
- Tests never call a real model.
- Never commit binaries, saves or pictures from a check.
