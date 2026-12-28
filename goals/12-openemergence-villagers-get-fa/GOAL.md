# Goal
OpenEmergence villagers get **family names** that pass on to their children and can die out, and a page of **families** with
a family tree, so that somebody who watches a village can follow one family through the generations.

## How a person uses it
- Watch a village as always (`openemergence serve`). Select a villager: its panel now says "Kaya Ashford", and the name
  Ashford is a button.
- That button, or **Families** in the page's header, opens the families. The list has every family of the village: its
  name, how many are alive, how many there ever were, and since which day. The biggest is on top; families that died out
  stand below the living ones, with the day the last one died and who that was.
- Choosing a family shows its **tree**: the generations from its first people down, with couples beside each other and
  their children under them. The dead look different from the living. Choosing somebody in the tree shows their life story,
  as following a person does today, and there is a way back to the tree.
- **My family**: next to "My person" you can choose a family to keep. The page remembers it in this browser, marks its
  people on the map, and says after a while away what happened to it. When it dies out, the page says so and shows its story.
- The feed tells of it: "The Ashfords have died out: Kaya was the last.", and "The Ashfords are now the biggest family."
- In the admin panel a person can **give a family a name of their own**: choose the family, type the name, done. Everybody
  in it, living or dead, has that name from then on, and so have the children born later.

## What it is
- **A name for everybody**: each of the first villagers, and each one added later in the admin panel, begins a family of
  their own, with a name no other family of the village has or had. The names come from a list in the program and from the
  village's seed, so the same village always has the same names. They are short, easy to say and not names of real,
  well-known people.
- **Couples**: two who become a couple are one family from then on. They both take the name that fewer living people have;
  when that is equal, the one of the older of the two. Their earlier children keep their name.
- **Children** get the name their parents have on the day of the birth. Nobody changes their name when a partner dies.
- **Dying out**: a family has died out when nobody living has its name. The name does not come back by itself.
- **The biggest family** is news only when another family than before has more living people than every other one, and at
  most once in ten days.
- **A name given by a person** is 2 to 20 letters, also with accents, and may have a space, a hyphen or an apostrophe
  between them. A name another family has is refused with a reason the page shows. Typed text is never read as HTML.
- Families change nothing in what villagers do. They are part of the village's book of lives, like the discoveries.

## Success looks like
All with the built-in brain (`--llm stub`), default rules, map 64, seeds 1 to 12, 400 days, unless it says otherwise.
1. **Names pass on and die out**: every villager, living or dead, has a family name; on day 0 there are 20 families; on day
   400 between 5 and 12 are alive in each village; and the biggest has between 6 and 16 living people. Every child has the name
   both its parents had on the day it was born.
2. **The feed tells it**: each family that died out has exactly one line that says so, on the day its last one died, with
   that person's name.
3. **The tree is right**: for every family alive on day 400 it has everybody who ever had the name, each once, each child
   under its parents, also when somebody had children with two partners and when people married in from another family.
4. **The page shows it**, at 1280x800 and 390x844: the list, a tree of at least 4 generations and 25 people, and the way from
   a villager to the family, to a relative and back. A tree wider than the window moves inside its own box, never the whole
   page. Nothing is cut off or covers something else, buttons are at least 44 pixels high on the phone, and all of it works
   with the keyboard and on a watch-only server.
5. **My family** is remembered after a reload, its people stand out on the map, and after a while away the page tells what
   happened to it, six lines at most together with those about "My person".
6. **A name of your own**: given in the admin panel it is everywhere at once: the panel, the list, the tree and new lines
   in the feed. It needs the login where the other admin buttons do. It survives a save, a load and a restart.
7. **Nothing else changes**: `openemergence run -seed 1 -ticks 14400` ends in the same state as the version before this
   goal, and so do seeds 2 and 3.
8. **Old villages get families too**: a save from before this goal loads; its people get names by the same rules as far as
   the book still knows who was whose parent, a couple and its children at home share one, and it goes on from there.
9. **Save, load and replay are exact**, names included. The names of a family and its tree don't get lost when the book
   forgets somebody who died long ago; a tree may then show "somebody" in that place.

## Facts about the target
The game's own code, measured on `main` with writing in it, the 12 villages above:
- 140 to 197 children are born in a village in 400 days, on top of the first 20 people, and all of them have two known
  parents. There are 101 to 149 new couples; 38 to 68 people have more than one partner in their life.
- Counted with the naming rules above, 10 to 13 names are alive on day 100, 8 to 11 on day 200, 6 to 11 on day 300 and 6
  to 11 on day 400, and the biggest family then has 7 to 14 living people.
- `internal/sim/lives.go` is the book of lives: a number for everybody that is never used twice, the parents, the partner
  and what happened, also after death. When there are too many dead it forgets those who died first (`forgetOld`).
- `cmd/openemergence/lives.go` turns it into words (`GET /api/life`), `web/person.js` is the page for "My person" and what
  happened while you were away. `internal/sim/discoveries.go` and its page are the latest example of a list in the book of
  lives that does not touch the state hash.
- First names are in `internal/sim/sim.go` (`names`, `namesFor`). A game day is 144 ticks. A village of 400 days takes about
  17 seconds on one core.

## Conventions
- The page looks and speaks like the rest of the game: the same colours, pixel art and plain words. On the map and in the
  narrow list of villagers people keep only their first name.
- Rules stay in `internal/sim`; no new questions for the model, and it isn't told about family names.

## Done means
- Tests for outcomes 1 to 3 and 6 to 9, and a script under `checks/` for outcomes 4 and 5 in a real browser. The test over 12
  villages runs them side by side, plays each village once and takes no more than a minute and a half on 4 cores.
- A chapter in the README and a line under "Unreleased" in the CHANGELOG.
- `./verify.sh` passes. One branch, ready for a pull request to `main`. No release.

## Non-goals
Ambitions, rivals and reputation; changes to how children take after their parents (they do already); family money, houses that belong to a family or
inheritance; visitors who register a name without the admin login; a family run by the model; changes to who becomes a couple or how many
children there are.

## Constraints
- Go 1.22 or newer with the standard library only; plain JavaScript and the PixiJS that is already there. No new
  dependencies and nothing loaded from another site.
- Tests never call a real model.
- Never commit binaries, saves or pictures from a check.
