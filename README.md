# OpenEmergence

A tiny village simulation: a seeded world of 64×64 squares or more with named villagers, served by
a single self-contained Go binary with an embedded web page.

## Install

Building from source needs Go 1.22+; the built binary has no runtime
dependencies (standard library only).

**From Releases** (recommended): download the `openemergence-linux-x86_64`
asset of the release you want from this repository's Releases page and make it
executable:

    chmod +x openemergence-linux-x86_64

**From source** (from a fresh clone of this repository):

    go build -o openemergence ./cmd/openemergence

## Run

    ./openemergence serve --seed 42 --port 8080

The server prints the world seed, then the URL to open:

    seed 42
    open http://localhost:8080

Open that URL in a browser — if 8080 is taken, any free port works:
`--port P`. `--addr HOST` binds another address (the default is the
loopback 127.0.0.1, or `OPENEMERGENCE_ADDR` when set — the container image
uses that env so `CMD ["serve"]` stays reachable); started on a
non-loopback address without an admin
password, the server serves the watching page only and says `watch-only`
in its log. Ctrl+C stops the server, and the same `--seed N` always rebuilds
the same world. `./openemergence --version` prints the version (the root
`VERSION` file).

For a two-minute tour, see [TRY-IT.md](TRY-IT.md).

## The page

On a server that has the 3D models `/` is the game in 3D; on any other it is the 2D
page, which the rest of this section describes. They are always at `/game` and
`/classic` too. The models are not in this repository, the binary or the image:
[docs/GAME-UI.md](docs/GAME-UI.md) says how a server gets them.

The header shows the version of the running program, small and out of the
way. The page shows the map — lakes, a river with fords, forests, berry
bushes and the farm field, all generated from the seed — with the villagers as
coloured circles, their names above them. A thin bar at the top shows food,
wood, stone, fish, how full the storehouses are (`stored 577/900`), the
population and open building sites — and, once the village has a workshop or a
tool, the tools in store (`tools 12`, "A village that evolves with the pit"). The chat box under
the map holds the event feed, newest line at the bottom, with **All**,
**Villagers** and **News** (couples, births, deaths, finished buildings
and family news). One
column on the right shows the villagers, or the one you selected; **Admin**
opens the admin panel in its place and **Inspector** hides it for a wider map.
The page also has:

- the day and the time of day, and under them the season;
- **Pause/Play** — freezes and resumes the world;
- a speed selector — 1×, 4×, 16× or **auto** (1× is 2 ticks a second; one
  tick is 10 game minutes, so 144 ticks make a game day; auto retunes the
  day length from the model's pace, `--day-min`…`--day-max`) — and the
  panel shows the current pace, e.g. `1 day = 4 min (auto)`;
- **Rain** — makes it rain for one game day: rain shows on the map and crops
  on the field grow twice as fast while it lasts;
- **Save** — writes the world to a file and shows the path in the panel;
  `openemergence serve --load FILE` continues that world where it stopped;
- **Autosave** — `serve` writes the whole world at 06:00 every game day into
  `autosave/` next to the start dir (`--autosave DIR` to choose it), keeping
  the newest 7; `serve --resume DIR` continues from the newest one, so a
  village left running survives a restart. A village only goes on in the
  version it was made with: a save from another version is refused in one
  sentence, and `--resume` on the server's own autosaves begins a new village;
- an event feed of the latest decisions: the time, an icon for the action, the
  name (click it to select that villager) and the reason, repeats as `×3`; up
  to 25 news lines stay in it when newer decisions arrive. It stands still
  while you read back, and on a desktop the bar on top sets its height (also
  with the arrow keys);
- two villagers who talk in the evening have a small sign (`…`) above them: tap it,
  or follow one of them, and you hear what they say ("Listening to villagers");
- houses with somebody asleep inside are dark and say how many (`Zzz 2`): a tap
  lists them. Who sleeps outside stays on the map.

Clicking a villager on the map or choosing a row in **Villagers** opens
their panel. It starts with a portrait, full name, age and job. The current
action and its reason appear next, with any urgent needs called out first,
then numbered bars for fullness, energy and health. Open a section to see
family, home and belongings, character and skills, knowledge, recent
activity, memories, relationships or the day plan. Open sections stay
open as the village runs. The villager list shows each person's priority
in short form, and headless `run` prints `focus: <Name>: <full>` for
every villager the feed named. While a villager waits for the model, the
panel says `thinking…` and they keep doing their current action. The tooltip
of a chat line shows whether the decision came from `model`, `stub`,
`routine` or `fallback: timeout`.

The bottom **model panel** (AI status) shows whether the model is working, its average
reply time and its share of decisions in the last game day. Open it for
the request and failure counts and tokens in and out, in total and for
the current game day. The totals are saved beside the autosaves and
survive a restart. With the built-in brain the footer says `stub`.

**On a phone** (a page narrower than 700 CSS pixels, e.g. an iPhone at
390×844): the header is one line with the time, the panels and a menu (☰).
The menu holds what an admin can use: Pause/Play, speed, Rain, Save and Admin;
somebody who only watches finds just Admin there, to log in. Two fingers zoom
the map, and pinched small it shows whole. Under the map come the selected
villager and the event feed — no sideways scrolling, every button at least
44 CSS pixels tall. The speed choice, also on a desktop, shows only with the
built-in brain. Tapping a villager selects it (a tap within one tile
counts, so a finger can hit one on a small map); the selected panel shows the
same **what comes first** line and the villager list its short form (yardstick
`checks/G6M2.sh`: "the phone layout shows the same focus line and short");
tapping empty ground clears the selection. The map is drawn with PixiJS
(`web/vendor/pixi.min.js`, MIT). The Families panel and the villager's panel are built from Web
Awesome 3.16.0 (MIT, `@awesome.me/webawesome`) — only the parts they
use, vendored under `web/vendor/webawesome/` with the licence and a
copy script (`tools/copy-webawesome.mjs`), served by the program
itself; one theme for the whole page (`web/wa-theme.css`) and one way
to refresh a list (`web/list-helper.js`). `web/PANELS.md` is the page
for whoever builds the next panel, with a runnable example beside it.

### Layout check

`sh checks/layout-check.sh` plays seed 1 for 400 days with the stub
brain, serves it, and in a real browser opens every panel — closed,
Families (list and tree), Discoveries, Villagers, Villager and Admin —
at 1280x800 and 390x844, measuring text cut off or sticking out of
its box, words broken over two lines, anything pressable smaller
than 44x44 pixels on the phone, anything pressable covered by
something else, the page scrolling sideways, and page errors. On
every run it first puts one fault of each kind into the open page on
purpose, at both sizes, and must name it. What it finds is compared
with `checks/layout-baseline.txt`, the faults present before the
panels goal: a new fault fails, and so does a baseline line that is
no longer true. It takes about 35 seconds and leaves the page
unchanged.

### Your person

Select a villager and press **My person**. The choice stays in this browser; there are
no accounts. From then on the name stands on the map, and a tap on it takes you there.

- **Life story**: everybody's panel tells their life, the newest last, with the day and
  the season: born to whom, learned a job and got good at it, became a couple,
  children, a new home, lost somebody, died and of what. The family stands under it, and
  a tap on a name goes there.
- **While you were away**: when you come back, a card says what mattered most since
  your last visit, six lines at most: first about your person, then the family, then
  the village (`The village lost its last skilled fisher, Mira.`). Close it, and it stays
  away until there is something new.
- **After a death** the card says how and when, and offers the living children or other
  relatives to follow next. The story stays readable, also when the grave is gone.
- **A village that was started again** has other people, also with the same seed. The
  page says so and offers to pick somebody new.

The server writes the stories down for everybody, also while nobody watches, and keeps
them in the save, so they survive a restart like the village does: from the last
autosave. They come only from what happened, never from a language model, and the village
plays exactly as it would without them.
The last 4000 dead keep their story, those of
some 10,000 days.

`GET /api/life?person=ID` (or `?villager=ID` with an id from `/api/state`) is the story
of one person; with `&since=TICK` also what happened after that tick. `checks/person-page.sh`
tries all of it in a real browser. The panel's buttons are Web Awesome
parts too, and the story and the family list under it refresh through
the same list helper, so focus, scroll and marked text stay put while
the village runs; Escape goes back one step — the family chooser, then
the villager list with the focus on the villager's row, and from a
family tree the story goes back to the families list — and closing
returns the focus to the opener. Opening the family chooser moves
the focus into it, and Tab cycles through its picks and back. `checks/wa-villager.sh` holds those
behaviours to outcomes 3, 4 and 5 of the panels goal,
`checks/wa-person-fixes.sh` holds the four faults found after it:
the panel's scroll staying put while the village runs, Escape from
Families returning to the family-name button, Escape from a
villager's panel returning to the row, and the Follow button reading
clearly, and `checks/wa-family-picker-keyboard.sh` holds the
chooser's keyboard reach (fault 14). The died-out picks in the
chooser wrap inside their buttons instead of running past the
box's edge, and the box never scrolls sideways
(`checks/wa-family-picker-text.sh`, fault 15).

### Discoveries

The **Discoveries** button in the header opens what the village has found
so far, with the count beside it — `3 of 11` on a day-100 seed-1 village.
Each found entry says the name, the day and season, and one line on what
it gives the village: House on day 3, Farm plot on day 9 and Well on
day 90. The school is the last of the thirteen.
What has not been found yet shows as `???` with one hint — what kind of
trouble or growth leads there, never the name. The list updates while
it is open, and a finding that came since your last look is marked
**New** until you close it; the mark is remembered in this browser
only, and a new world starts with an empty list. The storehouse stands
from the first day, so it is not a discovery, and only what the current
rules can bring is listed — with `shifts` 0 the quarry pit, workshop,
town and school leave the list, though what was found before stays. The server writes the findings down with the life
stories, so they survive a save, a restart and a burned-down building.

`GET /api/discoveries` is the list itself — found entries with their
day, unfound ones with a hint only. `checks/discoveries-page.sh` tries
all of it in a real browser.

A **Families** button beside it opens the families list ("Families",
further down): every family name of the village, the living first and
biggest on top, then the ones that died out. Select a villager and its
family name is a button that opens the list on that family.
`checks/families-page.sh` tries all of it in a real browser.

## Listening to villagers

In the evening people who are near each other talk. A small sign above two of them
shows it; tapping it, or following one of them, opens their conversation: 3 to 6
short lines, one after the other, with their names.

The game has decided who talks and how it goes (whether they like each other
better afterwards). The words come after that and change nothing: a village
that is watched lives exactly like one that is not. They are made from what is
so: the two and their characters, jobs, family, memories and feelings for each
other, the season, the food in store, a recent birth or death.

- With a model (`--llm`), it writes the conversation when the first page asks
  for it, and everybody who opens it gets the same one. Decisions go first:
  a conversation waits for a free slot and gives it back when a villager has to
  decide. Only the choice how to spend the evening lets a conversation go first,
  for 8 seconds at most (or a third of `--llm-timeout`), because everybody makes it
  at the moment people begin to talk. At most 2 are written at once and 10 a minute.
- With the stub, over that limit, or when the model fails or needs more than 15
  seconds, built-in lines filled in with the same facts take their place.
- What the model writes is checked for words about things the village doesn't have
  or that nobody told it, and asked for again. That check is a list of words, so now
  and then a villager still exaggerates.

`GET /api/talk?a=ID&b=ID` gives the lines of two villagers who are talking now
(`talks` in `/api/state` names them); for any other two it has none.

## Plans of their own

Grown-ups make plans of their own that last for days. A grown-up without a
plan is asked about one, like a job choice, with at most four plans that are
possible for it now and "no plan". Four kinds: a trade — reach the next
level in a job it is not the best in yet; the teacher — teach at the school,
learning to write first when it cannot write yet; live near — a home at
most `own_plans_near` squares (6 at first) from a parent, a grown-up child,
a brother or sister, or a close friend; and get closer to somebody it knows
a little, to become friends. The feed says when one begins
("Mira wants to become a good builder.", "Mira wants to become the teacher,
and first to learn to write.", "Mira wants to live near Ada, its sibling.")
and when it ends: reached ("Mira is a good builder now, as wanted.",
"Mira lives near Ada now, as wanted.") or given up after `own_plans_days`
days without getting there, or at once when it becomes impossible — the
other person died, or the school burned down. After an end or a "no plan"
the person is not asked again for `own_plans_gap` days.

A plan is a wish, not an order. It is one short line in the job and evening
choices: a trade plan steers the morning toward that job when the village
can spare a hand, a teacher plan steers a writer to the school and a
non-writer to build on the archive site, and a get-closer plan spends the
evening in company, with talking to that person first. A "live near" plan
moves at midnight, with its partner and small children, into a free place
in a house within reach of the other person's home — nobody else loses a
bed by it. Hunger, small children, an empty store and what the village
lacks still come first. The selected person's panel shows the plan near
the top, with why and how far it is: "Wants to become a fair builder · level
1 of 2 · day 3", "Wants to become the teacher · learning to write first ·
step 1 of 2 · day 3 · the children need a teacher who can write",
"Wants to live near its sibling Ada · 25 squares from its home · looking
for a place · day 3 · misses its sibling". The why is a reason, not the
wish repeated, and a writer who taught yesterday or this morning is not
offered a teacher plan at all — it is already the teacher.

People talk about their plans, too: the holder says what it wants — "I want
to live near you.", "My plan is to become a good builder. I am at level 1 of
2." — and the friend asks how it is going. The words use the plan's own
numbers, and what the AI is told is the same line as the panel's. The life
story keeps the plans that worked out and the ones given up, in the same
words as the feed: "became friends with Ada, as wanted", "gave up becoming
the teacher".

It is the rule `own_plans`, 1 in a new world. The numbers are admin rules:

| Rule | Default | Meaning |
| --- | --- | --- |
| `own_plans` | 1 | 0 off, 1 on |
| `own_plans_days` | 20 | game days before a plan is given up |
| `own_plans_gap` | 10 | game days between two plan asks |
| `own_plans_near` | 6 | squares, at most, for two homes to count as near |

The numbers above are tuned on twelve villages (seeds 1 to 12, map 64,
built-in brain, 200 days, each played once with the rule on and once
with it off, side by side — `TestOwnPlansOutcomes12`): on an average
day 53% to 60% of the grown-ups hold a plan, the begun plans split
closer 59%, live near 12%, teacher 11% and trade 18%, 53.5% of the
ended plans were reached (each kind reached in at least 8 villages),
trade-plan holders did the plan's job on 2583 plan days against 1341
with the rule off, and with the rule on the villages together still
have 645 of 650 people at the end, 98.2% of the food in store summed
over the days, and 3 starved deaths against 2 without it. The
built-in brain values a live-near plan (family first), steers a trade
plan only with four days of food in store and never off a farmer,
forager or fisher, and at most an eighth of the adults into one plan
job; the plans' own code takes 1% to 2% of the time of a village of
300 days (`TestOwnPlansStaysFast`: seeds 1 to 3, at most 5%).

## Inventions

Somebody who has done a job for a while may get an idea from it: "Ben has farmed
for 30 days and wonders if beans between the grain would help." They are asked
whether to try it, and may let it go. A trial takes hours and some food, wood or
stone, and stands on the map under a small red flag; tap it to read what it is.
It can fail: "Ben's trial field failed: the beans choked the grain." Then some
try again, and each try is more likely to work, and some give up. What works is
knowledge in people's heads, like the well. It spreads at work, from parents, at
school and in the archive's books, and it is lost when the last one who knows it
dies without a book. Then somebody may think of it anew.

It is the rule `inventions`, **0 in a new world** for now. With 0 a village plays
exactly as before.

| Invention | Who thinks of it | What it gives | What it costs |
| --- | --- | --- | --- |
| Crop rotation | farmers | one food more per harvest of somebody who knows it | more work for each harvest |
| Fish traps | fishers | fish without standing there, in winter half as much | wood; they rot after 20 days, and more than three share the same fish |
| Drying racks | fishers, foragers | dried food takes half the room | wood and work for every batch |
| Grain pits | haulers, quarriers, builders | room for 30 food beside the store | wood and digging every year; a food a day goes bad in each |
| Fruit trees | foragers | fruit every summer and autumn | nothing for the first 40 days |
| Better ovens | builders, toolmakers, haulers, quarriers | at home with somebody who knows how, people eat an eighth less, and hard bread keeps under the roof | stone to build, wood to burn |

The person's panel says what they try and how far it is. **Discoveries** has the
six with a hint, and once found with who found it and when. Every village leans
its own way, so two villages find different things in a different order, and some
never find one of them.

**Measured** with the built-in brain over 400 days, food in store per person
from day 300 on. The numbers were chosen on seeds 1 to 12, and 37 to 72 are the check. Each row below "all
six" leaves one invention out; the last number is its share of the gain.

| | seeds 1–12 | seeds 37–72 | seeds 1–12, `people_max` 150 |
| --- | --- | --- | --- |
| rule off | 40.12 | 39.13 | 28.11 |
| all six | 46.49 (+15.9%) | 43.70 (+11.7%) | 31.69 (+12.7%) |
| without crop rotation | 47.27 (+17.8%), −12% | 44.43 (+13.5%), −16% | 31.84 (+13.3%), −4% |
| without fish traps | 46.44 (+15.8%), 1% | 44.08 (+12.6%), −8% | 33.29 (+18.4%), −45% |
| without drying racks | 43.80 (+9.2%), 42% | 43.05 (+10.0%), 14% | 31.01 (+10.3%), 19% |
| without grain pits | 45.35 (+13.0%), 18% | 42.23 (+7.9%), 32% | 31.05 (+10.5%), 18% |
| without fruit trees | 46.04 (+14.8%), 7% | 43.99 (+12.4%), −6% | 32.37 (+15.1%), −19% |
| without ovens | 44.41 (+10.7%), 33% | 42.73 (+9.2%), 21% | 30.12 (+7.1%), 44% |

Room in the store is what these villages lack, not harvest. So the three that
give room (racks, pits, ovens) bring the gain, each less than half of it. Crop
rotation, fish traps and fruit trees bring nothing measurable while the store is
full, and in villages of 150 the traps even cost some, probably because whoever finds them finds
the others later. Single villages swing by several percent from one change to the
next, so small shares are chance.

The twelve villages, `people_max` 60:

| seed | food each, off / on | trials | failed | worked after failing | found on day |
| --- | --- | --- | --- | --- | --- |
| 1 | 39.9 / 46.8 | 13 | 7 | 3 | orchard 38, rotation 45, ovens 102, drying 176, pits 211, traps 295 |
| 2 | 36.2 / 41.5 | 12 | 8 | 2 | drying 32, ovens 32, orchard 181, traps 302 |
| 3 | 34.7 / 47.3 | 13 | 8 | 3 | orchard 175, rotation 200, drying 206, ovens 294, pits 308 |
| 4 | 35.5 / 43.9 | 9 | 5 | 3 | drying 60, traps 151, ovens 161, pits 201 |
| 5 | 38.6 / 41.7 | 9 | 4 | 2 | rotation 72, orchard 80, pits 192, traps 253, drying 358 |
| 6 | 44.6 / 51.5 | 6 | 2 | 1 | ovens 72, drying 100, orchard 165, traps 262 |
| 7 | 35.0 / 47.3 | 8 | 4 | 2 | drying 194, ovens 230, traps 243, rotation 274 |
| 8 | 49.6 / 54.7 | 5 | 2 | 2 | rotation 54, drying 101, pits 206 |
| 9 | 39.8 / 42.2 | 13 | 8 | 4 | rotation 118, drying 122, traps 199, orchard 249, pits 368 |
| 10 | 52.8 / 59.7 | 12 | 7 | 3 | drying 29, pits 58, rotation 102, traps 161, ovens 351 |
| 11 | 42.8 / 45.9 | 9 | 6 | 2 | rotation 47, pits 80, traps 160 |
| 12 | 38.9 / 43.0 | 6 | 3 | 1 | traps 71, ovens 117, rotation 310 |

64 of 115 trials failed. Hunger killed 1 person with the rule and 4 without
(seeds 37 to 72: 12 and 21; `people_max` 150: 7 and 39). The village gives goods for
a trial only when it has five days of food and no hard winter ahead.

The tables come from `INVENTIONS_PROOF=60,150 INVENTIONS_EACH=1 go test -run
TestInventionsProof -v -timeout 60m ./internal/sim` (`INVENTIONS_FROM=37
INVENTIONS_SEEDS=36` for the others). `docs/INVENTIONS.md` has the why.

## Talking during the day

By day, too, people who work side by side or meet at the storehouse talk.
Two grown-ups who are awake and within three squares of each other between
08:00 and the evening choice may talk for three ticks and then go on with
what they were doing, so it costs no work. Both like each other a little
better or worse for it — by the same rules as in the evening, but half as
much. Nobody begins more than two conversations a day, and the same two
talk by day only once a day. The small sign `…` shows above them as in the
evening, and a conversation somebody opened stays readable to its last line
after the two have parted.

What they say fits the moment: the work they are doing now, the weather
and the hour. It never says it is evening or that the work is done. The
words are made the same way as in the evening, from the same facts, and
checked the same way; a day talk is refused if it mentions the evening or
done work.

It is the rule `day_talk`, 1 in a new world. The limits are admin rules:

| Rule | Default | Meaning |
| --- | --- | --- |
| `day_talk` | 1 | 0 off, 1 on |
| `day_talk_per_day` | 2 | conversations a person begins a day, at most |
| `day_talk_near` | 3 | squares, at most |
| `day_talk_gap` | 6 | ticks between two day talks of one person |
| `day_talk_ticks` | 3 | ticks a day talk lasts |

## Reactions to births, deaths and fires

When a child is born, somebody dies or a building burns down, the
people close to it hear of it: the family and the friends of whom it
happened to — for a building, who lived or worked there and their
friends — at most six people, the closest first. Who sleeps hears it
after waking. Each is asked like a choice of a job: `go there` or
`carry on`, with a reason in a few words. The village's AI decides
from what happened, to whom, how it feels about that person, its
character and its work, its age, how long the stock food lasts, and
the season and how long until winter; the built-in brain goes more
often when the person is close and sociable. The ask goes through the ordinary
choice queue after the job choices, so at most five questions land in
one tick, and a job choice is never delayed for a reaction.

Nobody goes who is very hungry, looking after small children whose
care falls due now, teaching or at school that morning, or carrying
water, and nobody while a building still burns; the ask waits while
it lasts, until the end of the next day, and while the village is
short of food the ask waits until there is food enough. Who goes
walks to the parents' home, to the grave or to the burned building,
stands with the others for an hour, talks about it, and goes back
to work. The one it happened to likes those who came better for it.
The feed says it in one line, as in `Dina goes to the grave of
Nila.`

It stays on the mind for three days: conversations come back to it
first, and the AI hears it in one short line when it chooses a job or
how to spend the evening (`On your mind: Per died.`).

Whoever watches sees it too. While somebody walks to an event or
stands with the others, a small picture floats above their head: a
heart for a birth, a tear for a death, a flame for a fire, on their
head band, dodged sideways past neighbours and house sleepers
signs so it covers nobody else, clear of work badges, and large
enough at Fit zoom to read as a heart, a tear or a flame. A
selected person's name pill stacks directly on their picture, or
just above their head, rather than climbing past the crowd.
Selecting a person shows what is on its mind near the top of its panel, mood
first — `Happy · Ada had a child today`, `Sad · its friend Per died
yesterday`. Reactions belong to the rule `day_talk`:

| Rule | Default | Meaning |
| --- | --- | --- |
| `react_max` | 6 | people who hear of a birth, death or fire, at most |
| `react_days` | 3 | days a birth, death or fire stays on a person's mind |
| `react_ticks` | 6 | ticks a visitor stands with the others (an hour) |

## The admin panel

The page carries an **admin panel**, opened with the **Admin** button: in the
right column on a desktop, over the whole page on a phone. With a password set (`--admin-password-file FILE`
or `OPENEMERGENCE_ADMIN_PASSWORD`) everyone with the address can watch, and
only somebody who logs in can change anything: pause, speed, rain, save and
every admin action answer `401` without the login session (an HttpOnly,
SameSite=Strict cookie scripts can't read and other sites can't use); wrong
passwords are slowed down after three failures in a minute. Started on an
address other machines can reach without a password, the server serves the
watching page only and says `watch-only` in its log.

- **Rules**: every game number with its name, unit, default and allowed
  range, changeable while the village runs; changed ones are marked and one
  button puts them all back. A change counts from the next tick.
- **World**: add food, wood, stone or fish to the storehouse, add a villager,
  feed or wake the selected villager, make it rain, start a fire ("Fire and
  the well"), or start a new world with a chosen seed, number of villagers
  and set of rules.
- **Brain**: switch the whole village between the built-in stub and an AI
  model, or give one selected villager the model while the others keep the
  stub; the section shows the model, the average reply time, the failures and
  what the selected villager was told and answered.
- **Saves**: save under a name, list, load and download.

Everything done in the panel appears in the feed as `admin: …` lines
(`admin: added 20 food`), so a watcher can tell it from the village's own
work.

## Rules file

`openemergence rules > rules.json` writes every game number as JSON — name,
unit, default and allowed min/max (117 rules ship):

    ./openemergence rules > rules.json

`run` and `serve` take the same document, with a `value` per entry, through
`--rules FILE`, and the panel's new world takes a set of rules the same way.
A world started without a rules file lives by the default values in
`rules/thriving.json` — the shipped source of the registry's defaults
(`shifts` 1, `storehouse_cap` 300, `eat_relief` 50, `harvest_food` 3,
`catch_fish` 2).
`starting_stock` is the food a new village begins with; later it changes nothing.
An unknown name or an out-of-range value is refused with a clear message
naming the rule and its bound, and the process exits 2:

    ./openemergence run --seed 1 --ticks 100 --rules rules.json
    # with carry_cap set to 999:
    rule carry_cap: value 999 outside 1..50

## A language model

Villager decisions come from a language model. `--llm stub` (the default) uses
a built-in stand-in that needs no model. To use any OpenAI-compatible chat
completions server — for example llama.cpp's `llama-server` — point `--llm` at
its base URL (ending `/v1`) and name the model:

    llama-server -m model.gguf --port 8081    # serves /v1/chat/completions
    ./openemergence serve --llm http://localhost:8081/v1 --model my-model

If the model server is off, or has another model loaded than `--model` names,
`serve` stands still within about 20 seconds: the page says "Waiting: its AI is
offline" or "Waiting: another AI model is loaded". The village goes on by itself
once its model is back; Pause is not touched. It looks at the server's
`/v1/models` every 10 seconds. A server without that list cannot tell, so the
village plays on. Behind a gateway that lists models it cannot serve at the
moment, `"ready": false` on the model's entry makes the village wait.

If an answer fails, is slow or is nonsense, that villager does a
safe fallback action (eat if hungry and carrying food, else sleep if it's night
or energy is below 20, else idle), the feed says so in plain words — "The AI
did not answer, so Mira went by habit." — with the technical error only in the
server's log, and the world keeps running. A save made before this wording
shows the plain sentence once loaded. A save from a model run replays without calling the model — the save
holds every decision.

If the server needs a key, set `OPENEMERGENCE_LLM_KEY` in the environment:
the client then sends `Authorization: Bearer <key>` with every request, and
unset means no header. The key comes only from that environment variable —
it never appears in the page, the log, a save or the feed. A server that
refuses the request (401) counts as a failed model answer and the villager
takes the safe fallback above, so the run survives without the key.

While the model thinks, the world keeps running: requests go out in the
background, at most `--llm-parallel N` at once, each bounded by
`--llm-timeout D` (default 10s, e.g. `--llm-timeout 20s`). Without
`--llm-parallel` the game asks the server how many slots it has
(`GET /props` on the server root — llama-server's `total_slots`) and uses
that many; a server without `/props` gets 2. Waiting villagers keep their
current action; each reply is applied at the tick it arrives:

    ./openemergence serve --llm http://localhost:8081/v1 --model my-model \
        --llm-parallel 4 --llm-timeout 20s

On a slower card, give requests and the day more time. Everybody chooses at the same
moment in the morning and in the evening, and a server that is busy reading all those
questions writes every answer late. With 56 villagers and Qwen3.5 9B on an RX 7900 XTX
(llama.cpp, ROCm, 48 slots) the defaults failed often; `--llm-timeout 30s
--day-min 2m24s` had no failed decision, and the model wrote most conversations.

Every request carries `max_tokens` (`--llm-max-tokens N`, default 300; a
day plan gets twice that) and `chat_template_kwargs:
{"enable_thinking": false}` unless `--llm-think on` — with thinking on,
some replies run for minutes on a thinking model. Servers that ignore
either still work; a 503 counts as "no free slot", not a failed model.

For a village of 10 villagers, run llama-server with 8 slots and a
matching context — one slot needs about 4096 tokens:

    llama-server -m model.gguf --port 8081 -np 8 -c 32768

Most of the day runs without asking: at 06:00 (or when a villager wakes
after it) the model returns a **day plan** — a goal and 3–6 steps — and
the villager runs its steps on its own between asks. **Routine** actions
(eating when hunger is above 70 and food is carried, sleeping 22:00–06:00
or when energy is below 15) never ask, so a careless model can't starve
the village. `run --metrics m.json` reports the action classes and the
asks per game day; with `--day auto` the day length itself follows the
model's pace.

Headless `run` instead waits for each reply, so a run gives the same result
however fast the model is.

## Comparing a model with the stub

`compare` plays the same worlds twice — once with the built-in stub, once
with the model — and prints them side by side:

    ./openemergence compare --llm http://localhost:8081/v1 --model my-model \
        --seeds 1-5 --ticks 1440

It prints a header and one row per seed with both a `stub` and a `model`
column: alive, starved, starved-while-food-in-store, houses, births,
questions asked and answers failed. A world an admin touched is marked and
never used by `compare`.

The **safety net** — on by default, `--safety-net on|off` (also a `run` and
`serve` flag) — sends a starving villager to food it can reach; with the net
off a villager can starve through its own choices, which is the comparison
the stub column shows. `compare` says which setting ran.

## Headless

    ./openemergence run --seed 1 --ticks 10000 --metrics m.json
    ./openemergence run --seed 1 --ticks 2000 --rain-at 0 --save s.json --metrics r.json
    ./openemergence run --seed 1 --ticks 200 --no-memory   # memory off, for the comparison
    ./openemergence replay s.json

`run` prints the seed, the feed lines, `survivors: N` and `state: <hex>`, then
exits 0. The day-by-day report says for each death what the villager was
doing, how far it was from food and how much food was in store — for
example `Dina: died (starved: was sleep 1 tiles from food, 0 food in store)`
(a hungry world), or `Dina: died (old age, 118 days old; Ben keeps the house)`.
Every day ends with a line such as `day 34: winter, day 4 of
10, year 1. 42 people, food for 7.5 days, born 1, died 0`.
`--rain-at TICK` makes it rain at that tick (the rainy run harvests
more crops than the same run without rain). `run` prints a line for every
fire that ended in the day — `fire: day N, <building> at (x, y), <cause>,
burned N ticks, lost ..., died ...` ("Fire and the well") — and `--metrics`
writes `fires`, `wells`, `knowers` and `ruins` per day. `replay FILE` prints the state hash
and `replay ok`, or the first tick where the state differs.

## Game rules

- **Time**: one tick is 10 game minutes, 144 ticks make a game day; night runs
  22:00–06:00.
- **Needs**: hunger rises 1/tick; energy falls 1/tick while awake, rises 3/tick
  while asleep; above 90 hunger or below 10 energy health falls 1/tick,
  otherwise it recovers 1/tick up to 100; at 0 health the villager dies and
  stays on the map as a grave.
- **Food**: 20 berry bushes (up to 5 berries each, regrowing 1 per 36 ticks)
  and a 16-tile farm field — a planted tile ripens in 288 ticks (144 while it
  rains) and gives 2 food. Eating lowers hunger by 30; a villager carries 10
  items. Villagers start with hunger 20, energy 80, health 100, 3 berries.
- **Actions**: `move_to`, `gather`, `plant`, `harvest`, `eat`, `sleep`, `talk`,
  `give`, `idle` — the engine refuses impossible ones (gathering from an empty
  bush, eating with nothing carried, giving with nothing to give). `give` hands
  one carried item to an adjacent villager.
- **Memory**: each villager remembers up to 20 events — what it ate, whom it
  met, a bush it found empty, rain starting, food given, berries taken from a
  bush it walked to, a death it saw. The stub avoids a bush it remembers as
  empty for 36 ticks; `run --no-memory` switches memory off.
- **Relationships**: every pair of villagers has a score from −100 to 100
  (talking +5 both ways, receiving food +15, losing the last berries of a
  bush you walked to −10). 30 or more makes them friends, −30 or less rivals;
  the panel lists both, and the relational scores go to the model.
- **Asking the model**: only at events — an action ends or fails, hunger passes
  70, energy drops below 20, another villager comes adjacent, and at 06:00 and
  22:00. Between events the engine carries out the chosen action.
- **Determinism**: the same seed, decisions and god actions give an identical
  world; the state hash covers every villager's needs, position and inventory
  and every bush and field.

The full rules are GOAL.md's "Facts about the target".

## The village

A new world starts with 20 villagers, one storehouse beside the field holding
20 food and 10 wood, and no houses.

- **Resources**: wood from `chop`ing a tree (4 ticks → 2 wood; the tree
  becomes a stump that regrows after 2 game days), stone from `quarry`ing a
  rock tile (6 ticks → 1 stone; a tile holds 10, then becomes grass), and
  fish from `fish`ing a grass tile next to water (6 ticks → 1 fish, 4 within
  5 tiles of a fishing hut). Eating a fish lowers hunger by 30, like a berry
  or a crop. A village where people choose jobs (`shifts` 1) never builds a
  hut, so `fish_work_hut` only counts where one stands already.
- **Jobs**: each villager names its job in its day plan — woodcutter,
  quarrier, fisher, farmer, builder, hauler or none — and it can change from
  one day to the next. The stub chooses by need; a model server gets the
  village state (stock, open sites and what they need, population,
  villagers sleeping outside, job counts).
- **Storehouse**: `deposit` puts carried items into an adjacent storehouse
  (100 items each; the village capacity is the sum of its storehouses) and
  `take` takes up to 10; a deposit that doesn't fit is refused. Routine
  eating takes food from a storehouse when a villager is next to it and
  carries none.
- **Buildings**: house (10 wood, 4 stone, 12 work; sleeps 4, a bed restores
  4 energy/tick), storehouse (15/6/20; +100 capacity), fishing hut (8/0/10;
  faster fishing within 5 tiles), farm plot (4/0/6; 8 more field tiles) and
  well (4/10/24; needs a living knower — "Fire and the well").
  Each is 2×2 on grass (farm plot 4×2), not touching water, trees, rock or
  another building, with its nearest tile ≤12 from a storehouse. A villager
  `propose`s a building type and a tile: the site opens if the rules hold
  and is refused with a reason if not (at most 2 sites open at once).
  Builders `deliver` materials from what they carry and `build` 1 work a
  tick; a new house's beds go to villagers sleeping outside, families first.
- **Families and births**: two adults scoring each other ≥50, sharing a
  house with a free bed while the storehouse holds ≥2 food per villager,
  have a child (at most once every 3 game days per house). A child eats but
  never works and becomes an adult with a job after 4 game days; the
  population cap is 60. A child
  gets a common first name like the founders', unique among everybody still
  in the list, living and dead alike (a name frees up when its grave is
  cleared).
- **The page**: the **village panel**, the thin bar at the top, shows the stock
  (`food 34 · wood 12 · stone 5 · fish 3`), the population with births and
  deaths so far, and the open sites with progress; the **villager list**
  shows one row per villager (name, job, current action, hunger/energy/
  health bars) and a row click selects that villager like a map tap (a tab
  under the map on a phone). Buildings draw with atlas sprites (`house`,
  `storehouse`, `fishing_hut`, `farm_plot`) and their name, sites with the
  matching `_site` sprite and a progress bar, children with `child_*`, and
  speech in the `bubble` over the head. `run --metrics m.json` reports the
  per-day population, births, deaths with cause, stock, buildings and job
  counts. Everything new rides the save, the metrics and the state hash.

**What the village usually does**: a new world lives by the thriving
defaults, and the village grows: the seed-1 stub run
(`run --seed 1 --ticks 4320`) ends with 47 villagers alive (from 20) and no
deaths. The goal-4 stock world — the old rules with 20 food in store — still
runs short over 30 game days; the supply-vs-demand numbers in Supply and
load show why the stock map runs short.

## A village that grows

    ./openemergence serve --seed 1 --rules rules/thriving.json

The rule `shifts` changes how villagers live, and a new world already lives
by the `rules/thriving.json` defaults, so it ships on. In a running world, or
in Docker without that file, set the same five rules in the admin panel:
`shifts` 1, `storehouse_cap` 300, `eat_relief` 50, `harvest_food` 3 and
`catch_fish` 2. With `shifts` 1 alone a village survives but hardly grows.

- **A day that is spread out**: with the rule `spread_day` on (1 in a new
  world, while `shifts` is on), each person has a fixed shift from the
  world's seed and their name alone, at most `spread_max` ticks (9, an
  hour and a half) each way, most near the middle. It moves waking, going
  to bed, the clock meals and the morning choice, so nobody sleeps less
  or more and the questions do not all come at once; the panel says
  "an early bird" or "a late riser" for the far-out ones, the same
  words at every hour of the day. School keeps its hours, evening
  company keeps its time, and a child follows a parent it lives with
  — a living parent in its own house; if no parent is at home, a
  grown-up in its house, and with nobody at home its own hours. When
  a child grows up it stops following its house and uses the hours
  its own name draws, so growing up can change its waking, meals and
  bedtime.
- **Work**: each morning a villager chooses a job (farmer, forager, fisher,
  woodcutter, quarrier or builder), and the engine works on it all day. When
  the work runs out, the villager chooses again.
- **Body first**: a hungry villager fetches food, a tired one sleeps, and then
  goes back to work. That needs no choice.
- **Evenings**: at 17:00 a villager chooses company, rest or more work.
  Company makes friends.
- **Families**: two adults who both score 50 or more become a couple and
  get a house of their own. They have children when the village holds
  enough food (2 days, rule `birth_reserve`), at most one every 10 days.
  A child grows up in 80 days (`child_days`). See "Homes of their own"
  below for who lives in a house with whom.
- **Who chooses**: the built-in brain or the model, about 2.3 times a day for
  each adult, instead of about 8 model requests a day. The panel lists each
  villager's partner, children and parents.

Without the rule nothing changes. Old saves load and go on under the rules
they were saved with; a recording made before the default change may need the
release it was made with to replay exactly.

Why it works this way, with the measurements:
[docs/GOAL-6-SIMULATION-REVIEW.md](docs/GOAL-6-SIMULATION-REVIEW.md).

## Where a building stands

The place of a building matters:

- **Doors**: people walk around houses, storehouses and fishing huts, and use
  them from the two squares in front of the south side. Farm plots stay open
  ground. A spot that blocks a door or cuts anybody or anything off is refused,
  and whoever stands on a new site steps aside.
- **Paths**: a square with `path_steps` steps (30) on it becomes a path, where
  walking goes at `path_speed` percent (120). Every day takes `path_fade` steps
  (5) off again, so a path nobody uses goes away. People take the quickest way,
  not the shortest. From the stone village stage on, any adult paves the busiest
  worn paths with stone, square by square: one stone from the store and
  `stone_work` ticks of work, only when food is not short, no home, store,
  well, archive or school is wanted or being built, and the store keeps
  `stone_reserve` stone. A stone path never fades and walks at
  `stone_speed` percent (50); a building placed on one takes the stone
  with it. The map draws stone paths grey, and Discoveries lists
  `Stone paths`.
- **Bridges**: from the stone village stage on, a village builds a bridge where the water makes
  ways long: one straight line of water squares with land at both ends,
  at most `bridge_max` squares, costing `bridge_wood` wood and
  `bridge_stone` stone and `bridge_work` ticks of work per square. Where
  is measured, not guessed: each crossing is judged by the steps it
  saves on ways from house and store doors to fields, bushes, rocks,
  trees and shores, and below `bridge_min_saved` steps there is no
  bridge, never two within `bridge_gap`, and at most `bridge_max_total`
  in all. Bridges are the last thing a village spends wood and stone
  on, before stone paths: only when food is not short, no home, store,
  well, archive or school is wanted or being built, and the store keeps
  `bridge_wood_reserve` wood and `stone_reserve` stone. A finished
  bridge is walked like a path, and the land on the far side joins the
  near side at once. The map draws built bridges with posts, and
  Discoveries lists `Bridges`.
- **The spot**: a new building goes where it asks for the least walking: a house
  near a store and work, a farm plot near a store, a fishing hut near water and
  a store, a storehouse where it shortens the way from work to a store the most.
  Nobody builds over a path if a spot beside it is as good. Because it
  shortens the walks, the village builds a second storehouse at once and, when
  everybody has a home, one for every 12 people, even with room left in the
  others.
- **The map** shows the doors and paths, and a tap on a building says why it
  stands there. `run --metrics m.json` reports the squares walked a day
  (`walked`) and the average for a person (`walked_per_person_day`).

## A village that evolves with the pit

A village goes through stages: a wooden camp, a stone village and a town.
This and what follows needs the rule `shifts`, 1 in a new world. It
starts as a wooden camp. With 50 people, a home for everybody, food for 3 days, 60
wood and 40 stone in store it becomes a stone village; the bar above the map shows
what is still missing. It never falls back. From then on it can:

- **Upgrade** a building on the same squares, while it stays in use. A stone house
  has room for 5 more people, for two families, and better sleep. A big storehouse
  holds half as much again. When beds are missing a house is upgraded rather than
  one more built; otherwise the building most people use is next, every 6 days.
- **Demolish** a building: half the material comes back and the squares are free.
  Never the last storehouse, never one whose goods fit nowhere else or that
  somebody could not do without, never a home whose people have no other place.
- **Move** a building, with the rule `rebuild` on 1 (0 in a new world): when a
  better spot saves three times the work within 30 days, the new one is built first,
  the people go over, and the old one is taken down. One at a time, and a moved
  building stays for at least 30 days. On a map of 128 this saves about 4 of the 80
  squares a person walks a day, on a map of 64 too little to be on by itself.

Nothing of this happens while there is food for less than 2 days. The admin panel
upgrades or demolishes the building last tapped on the map, or says why not.

### The quarry pit, the town and the tools

A village
never runs out of stone for good:

- **Quarry pit**: when the stone in the loose rocks within reach falls below
  `pit_at` (20), the village builds one — a 2x2 building with a door, costing
  only 12 wood, so a village without any stone can still build one. Loose rocks
  are used first; a quarrier with no rock beside it digs at the pit's door, one
  stone every `pit_work` (10) ticks. A rock holds 10 stone and is then gone; on
  the seeds that used to run dry between day 60 and 80, the pit keeps stone
  coming in (seed 512 brings 128 stone between day 100 and 150).
- **Town**: the third stage — with 45 people, food for 4 days, 100 wood and 60
  stone a healthy stone village becomes one. All five of the seeds 1-5 reach it
  within 200 days (the four that used to run dry on day 48 to 79); no village is
  a town before it was a stone village. The top bar shows the stage and what is
  still missing, as for the stone village.
- **Workshop and toolmaker**: a town wants one workshop (20 wood, 10 stone, 30
  work, 2x2 with a door), and a `toolmaker` works in it — one more job in the
  morning choice, offered only when a workshop stands and tools are wanted.
- **Tools**: one tool is made from 2 wood (`tool_wood`) and 1 stone
  (`tool_stone`) with 12 ticks of work (`tool_work`), and is kept in the store
  (tools take no room). A farmer, woodcutter, quarrier or builder without one
  takes a tool standing beside a store — nobody walks extra for it. With a tool
  the same work takes fewer ticks — the work counts two where it counted one in
  `tool_speed` (50) percent of ticks — and a farmer with a tool plants the
  square again in the same tick as the harvest. Every finished tree, stone or
  harvest, and every 4 ticks of building, is one use; a tool is gone after
  `tool_uses` (60) uses and the work goes on without one until there is a new
  one. Fishing and picking berries need no tool.
- **First things first**: making tools never takes wood or stone that an open
  building site, a missing house or storehouse is waiting for, and nobody makes
  tools while there is less than 2 days of food in store.

The numbers are rules — `pit_work`, `pit_at`, `tool_wood`, `tool_stone`,
`tool_work`, `tool_uses`, `tool_speed` — in the admin panel with the others.
The top bar shows the tools in store beside stone once the village has a
workshop or a tool; a villager's panel says `Has a tool`; the feed tells of the
first pit, the town and the first tool; `run` prints the
tools in store each day, and `--metrics` writes `stage`, `stone_in` and `tools`
per day.

## Forest, crops and chickens

The village lives from the land and has to give back what it takes:

- **The forest**: a felled tree gives 2 wood and leaves a stump. The stump is
  a tree again after `tree_days` (4) days — but only near a standing tree
  (within 2 squares), so a thin forest stops spreading. When fewer than
  `plant_below` (70)% of the trees on the map still stand, the woodcutters
  plant: a felled stump beside them gets a sapling after `plant_work` (3)
  ticks of work — no materials, and full hands are fine. A sapling is a tree
  after `sapling_days` (4) days, with or without trees near, and cannot be
  felled. If no tree stands within reach, a woodcutter walks to the nearest
  plantable stump.
- **Winter roots**: in winter, and on the last autumn days when grain planted
  now would not ripen before winter, farmers plant roots instead of grain.
  Roots grow through the whole winter — one step every second tick, rain or
  not — while grain rests. A ripe root tile gives `root_food` (2) food, where
  grain gives 3.
- **Chickens**: the stone village wants henhouses (14 wood, 2 stone, 18 work,
  2x2 with a door), each starting with 2 hens. Once a day, a finished
  henhouse's hens eat `hen_feed` (5) food per 10 hens a day from the store —
  but only while there is at least a day of food in store — then lay
  `hen_eggs` (1) egg per hen (at most 40 lie ready), and every `hen_days`
  (3) days there is one hen more, up to `hen_max` (8). With less than a day
  of food in store nobody is fed and nothing is laid, and one hen a day is
  slaughtered for `hen_meat` (2) food into the store; when there is plenty
  again, new hens come. A forager fetches the eggs like berries.

The numbers are rules — `tree_days`, `sapling_days`, `plant_work`,
`plant_below`, `root_food`, `hen_feed`, `hen_eggs`, `hen_days`, `hen_max`,
`hen_meat` — in the admin panel with the others. `run` prints one line a
day with the stage, quarry pits, workshops, henhouses, hens, standing trees
and tools, and `--metrics` writes the same numbers per day; the page draws
stump, sapling and tree, and grain and roots, apart, a tap on a henhouse says
how many hens live there and how many eggs lie ready, and the feed tells the
first sapling, the first winter roots, the first henhouse and the first hen
slaughtered in a hungry time.

## A village through the years

Time does something. A year has 40
days: spring, summer, autumn and winter, 10 days each. The top bar says
`winter, day 4 of 10, year 2`, and the map turns yellow in autumn and white in winter.

- **Winter**: crops and bushes stand still and lose nothing, and a fish takes 15
  times the work (`winter_fish`). The village lives on what it has in store. From
  summer on people who think with the built-in brain work ahead: more hands for
  food, more fields, storage for a season's food. `winter_days` (0 to 20) is the
  length of winter; 0 is a year without one.
- **Age**: a child is grown up after `child_days` (80, and never more
  than a quarter of a life) and people live for `life_days`
  (320) on average, each a sixth more or less. Nobody has children after two thirds
  of that. `life_days` 0: nobody ages. The founders are young adults.
- **Families**: whoever dies leaves what they carried to the household and the home
  to the partner, else the children, else whoever lives there. An orphan stays, eats
  and grows up. A house without people is free, and nobody builds a new one while one
  is empty. A grave stays for 10 days.
- **What keeps it going**: with fewer than 30 places left (`crowd_places`) under the
  limit of 60 people (`people_max`, up to 150) couples wait longer for the next child, so a village settles
  at about 50 people of all ages (40 to 55) and doesn't fill up and then grow old all at once.
  Who stays alone for more than 5 days (`choosy_days`) asks less of a partner, and
  those who can have children find each other.

A village can still go wrong, most of all by hunger in a long winter. A village
that lost half its people or died out says why in the bar above the map and at the
end of `run`. It never falls back a stage; with fewer than half the people its stage
took, it stops upgrading.

A model is told its age, the season, the days until winter and the days of food in
store, in the same words as the page, and decides by itself.

## No two people alike

People differ, and so do villages. It needs the rule `shifts`.

- **Stats**: everybody has strength, dexterity, intelligence and charisma, from 1 to
  10, drawn from the world's seed. The founders of a village come from one stock, so
  one village is strong and another one clever. Children are about the average of
  their parents, up to 2 more or less.
- **What a stat does**: work goes 2% faster per point (`stat_speed`): strength for
  woodcutters and quarriers, dexterity for foragers, fishers and toolmakers,
  intelligence for farmers and builders, charisma for haulers. A clever child learns
  more from others. Charisma makes friends sooner, and it decides how big a village
  gets: shy people feel crowded early and wait longer for the next child, sociable
  ones wait less long (`quiet_places`). So one village settles at 40 people and
  another one at 55.
- **Levels**: finished work gives experience in that job. There are five levels; the
  first takes 150 ticks of work (`level_work`), the second 4 times that, the third 9
  times. Each makes the work 8% faster (`level_speed`). A level stays when somebody
  takes another job, and it dies with its owner. A child learns the best job of a
  parent, or else of the best worker of the village, up to level 2 (`teach_work`).
  When the last one who knows a job well dies, the feed says so.
- **A favourite job**: what somebody has the stat for, is good at, and saw at home.
  It is a wish and no lock: people follow it while there is food enough. When food is
  short everybody gets food.
- **Full jobs**: a model sees the jobs that miss hands as a list, and the others in one
  line: `Already full, but nobody stops you`. In a grown village that is much of the
  work there is. A born woodcutter whose store takes no more wood fells nothing: it
  plants trees until no stump is left, and then takes other work. A born quarrier
  does go on, and that stone is lost. The people who do so are not needed for food.
  Wood and stone each get at most two thirds of the room for both.

Select a villager to see its stats, levels and favourite job. The Villagers list
begins with what the people of the village are like, and what that does to its size.

## Families

Everybody has a family name, and it is part of the book of lives, like a
life story: it changes nothing in what villagers do, and it does not
enter the state hash, so a village goes exactly as before.

The Families panel itself is a Web Awesome drawer: a sheet that comes
up from below on a phone and stands at the side below the header on a
wide window, where the header buttons stay usable, closing with its
button, with Escape, or — on a phone — by pressing beside it. Resizing
the window while it is open moves it with it: a panel opened on a wide
window becomes the sheet from below on a phone, and one opened on a
phone becomes the side panel when the window is widened. The
list and the tree keep their own scrolling, and while
the list refreshes every second the row you are on and the place you
have scrolled to stay put. `checks/wa-families.sh` holds those
behaviours to outcomes 3, 4 and 5 of the panels goal, and
`checks/families-resize.sh` holds the resize behaviour.

- **A name for everybody**: each of the first villagers, and each one
  added later in the admin panel, begins a family of their own, with a
  name no other family of the village has or had — at once, even while
  the village is paused. The names come from a list in the program and
  from the village's seed, so the same village always has the same
  names. On day 0 there are twenty families, one person each.
  `checks/families-admin-add.sh` tries an admin-added villager on a
  paused village.
- **Couples**: two who become a couple are one family from then on.
  They both take the name that fewer living people have; when that is
  equal, the name of the older of the two. Their earlier children keep
  their name, and nobody changes their name when a partner dies.
- **Children** get the name their parents have on the day of the birth.
- **Dying out**: a family has died out when nobody living has its name,
  by death or because its last carrier took another name in a new
  couple. The name does not come back by itself. The feed says so once,
  on the day it happened: "The Ashfords have died out: Kaya was the
  last."
- **The biggest family** is news only when another family than before
  has more living people than every other one, and at most once in ten
  days: "The Ashfords are now the biggest family." Both family lines
  are in the **News** tab of the feed as well as in **All**, with the
  same wording as in `/api/state` — the died-out line keeps its colon.

Select a villager and the panel says its full name — "Kaya Ashford" —
with the family name as a button. The button, or **Families** in the
page's header, opens the list: every family of the village, the living
first and biggest on top, with how many are alive, how many there ever
were, and since which day; the families that died out stand below,
with the day the last one died and who that was. `GET /api/families`
is the list itself. By keyboard, **Tab** moves through every row in
the list — the living and the died-out alike — and focus stays on
the row (or on a villager's family-name button) while the list is
refreshed. The row of the family opened from a villager carries a
"this family" badge, kept whole on one line.

Choosing a family in the list shows its **tree**: the generations
from its first people down, couples beside each other and children
under their parents, the dead looking different from the living.
Every child is joined to its parents by a line that runs down
through the gaps between generations, going around each
"GENERATION" heading instead of vanishing behind it, and each
couple's children hang from a line of their own, separate from
the other couples' lines. The tree scrolls inside its own box
when it is wider or taller than the window, and choosing
somebody in it shows their life story, headed with their full
name and the family name as a button, with a way back to the
tree that closes the story and puts focus in the tree.
Following a relative from the Family list in that story keeps
the way back with the relative's story too.
Pressing **Escape** from a life story opened in the tree goes
back to the list of families, story cleared, and **Escape**
again closes it — on a phone too, where the story closes the
Families box to show. On a
phone the list and the tree are as tall, and the list stays
scrolled to the bottom, whichever way Families is opened
— the header button, or the family name in a selected villager's
panel. `GET /api/family-tree?family=ID` is the tree itself.
The tree is kept with the family, not only in the book of lives, so
it outlasts the book forgetting somebody who died long ago: the
people and whose child they were stay, and a forgotten person shows
as "somebody". Pressing a forgotten "somebody" says the book of
lives has forgotten them (and whose child the tree still says
they were), with the way back to the tree. People who married in from another family stand
beside their partner, and somebody with children by two partners
has each child under the right couple. `checks/families-tree.sh`
tries the tree in a real browser at 1280x800 and 390x844, by mouse
and by keyboard, and on a watch-only server; `checks/families-phone-panel-height.sh`
tries the same phone list and tree height from the header and from
a villager's panel, `checks/families-tree-lines.sh` tries that
every child is joined to its parents by a line clear of the headings,
`checks/families-tree-couple-lines.sh` tries that each couple's
children hang from a line of their own,
`checks/families-tree-back.sh` tries the way back from a life story
to the tree, `checks/families-tree-back-relative.sh` tries that it
stays after following a relative, `checks/families-tree-escape-phone.sh` tries
**Escape** from a story to the list, `checks/families-tree-forgotten.sh`
tries pressing a forgotten "somebody", and
`checks/families-tree-singular.sh` tries the tree heading of a
one-person family. `checks/families-keyboard.sh` tries **Tab**
moving through every family row, living and died-out, and focus
on a villager's family-name button surviving a refresh.

**My family**: next to "My person", in the Villager tab, a
"My family" button opens a chooser of every family in the village.
Choosing one remembers it in this browser only, across reloads; its
people get a gold ring on the map, and a chip over the map shows its
name and opens its tree. The row of buttons at the top of the
villager's panel keeps each label whole inside its button — Follow,
"☆ My person" and "☆ My family" — wrapping whole buttons to a
second line on a narrow panel instead. After a while away the card
that tells what happened to "My person" shares its six lines with
the family's news — births, couples, deaths — the died-out heading
counting toward the six and each event told once, and when the
family dies out the card says so, names the last one and the day,
and offers the tree as the story that is left of it.
`GET /api/family-news?family=ID&since=TICK` is the news itself; it
is watching only, like the list and the tree. `checks/my-family-away-died-out.sh`
tries a died-out family seen at tick 23000, `checks/my-family-away-duplicate.sh`
tries the same event told by both news sources, `checks/families-here-badge.sh`
tries the "this family" badge stays one whole label on one line, and
`checks/families-panel-row.sh` tries the panel row at both sizes.

**A name of your own**: in the admin panel's Families section,
choose a family and type a name. The name is 2 to 20 letters,
accents allowed, with a space, a hyphen or an apostrophe only
between letters; a name another family has (or had) is refused with
the reason on the page, and typed text is drawn as text, never as
HTML. The rename needs the admin login where the other admin
buttons do, and is everywhere at once: the panel's list, the
families list, the tree and new feed lines — "admin: renamed the
Ashford family to Willowmere" — because a person is numbered by
family, living and dead alike, and children born later take the
family number. The old name is kept so no other family takes it by
itself. Renames ride the save, a load and a replay as a recorded
admin action, and change nothing in what villagers do.
`checks/my-family.sh` tries My family in a real browser at
1280x800 and 390x844 — choosing it, remembering it, the ring on
the map, the away card alone and together with "My person", and a
family that died out; `checks/family-rename.sh` tries renaming in
the panel the same way, with refusals, a login, and a save, a load
and a restart.

Names and trees ride the
save and a replay, so a family is the same after a load as before it.
In 400 days of twelve villages (seeds 1–12, stub brain, default rules)
5 to 12 families are alive on day 400, the biggest with 6 to 16 living
people, and every family alive on day 400 has its whole tree.

## Homes of their own

A house belongs to a family. At each midnight turn the village houses
people by household: a couple with their children, a lone parent with
their children, and a grown child without a partner with a living
parent. A grown child who has a partner starts a household of their
own. People without family — no partner and no living parent they
live with — are housed together in houses of their own, not squeezed
into a family's house while there is another place. A household that
already lives together in a house that fits them, with no other family
in it, stays where it is; a home once had is never lost, only shared
or split by a house that fits better.

How many a house holds depends on who lives there. A wooden house
holds 5, as before. A stone house holds 10 people of one family and
6 who are not one family. The two numbers are admin rules,
`stone_house_family` (10) and `stone_house_shared` (6), each allowed
from 1 to 20, changeable in the admin panel's Rules section like the
others. A house is wanted only when a household has no fitting house
— one that fits it and holds no other family — so an empty house that
fits, or a house with room for the household, is no reason to build.
When a couple becomes a couple they get a house, and if there is none
that fits, the village wants one; an upgrade to a stone house comes
before a new wooden one. There is no fixed number of houses.

Over twelve villages (seeds 1 to 12, built-in brain, `people_max` 60)
played to day 200, nobody lives apart from their partner, no small
child lives away from a living parent, 50 of 50 grown children
without a partner who have a living parent live with one, 0 of 196
houses hold two families, no house is over its capacity, and the
longest anybody lived outside while the store held the wood and
stone for a house was 3 days. The checks are
`sh checks/homes-families-together.sh`, `sh checks/homes-one-family.sh`,
`sh checks/homes-not-packed.sh` and `sh checks/homes-demand-builds.sh`;
a village saved on the day a family moves goes on and replays exactly
(`sh checks/homes-save-on-move.sh`), and 300 days of a village of 60
people stays fast (`sh checks/homes-stay-fast.sh`).

## Fire and the well

With the rule `disasters` on (0 off, 1 calm, 2 normal, 3 harsh — 2 in a new
world), a village can be struck by fire, people put it out with water they
carry, and out of that trouble somebody gets the first invention, the well.
`disasters` counts all disasters together; the rule `fire` switches this one
kind off, and nothing strikes while `shifts` is 0. Switched off in the middle
of a fire, the fire goes out and nothing breaks.

### The four levels

Measured over seeds 1-20 and 400 days (`sh checks/G9fire.sh fair`):

| `disasters` | fires a year | most buildings lost per fire | who can die |
|---|---|---|---|
| 0 — off | 0.000 | — | — |
| 1 — calm | 0.365 | 1 | nobody |
| 2 — normal | 1.000 | 2 | at most one per fire |
| 3 — harsh | 2.830 | 5 | at most two per fire |

A fire never strikes in the first 20 days (`fire_safe_days`), never by itself
while it rains or while a fire burns, and at most one fire strikes a day, at
the hour the world's own dice picks. A fire can kill, but rarely, and only
somebody who fights it or sleeps inside; `fire_deaths` scales how often a fire
is deadly at its level.

### Causes and seasons

In summer the heat strikes any building that can catch fire — the feed says
"the summer heat" set it alight; in the other seasons a hearth in a house
where people live does. Spring and autumn get a quarter of the level's chance. The admin's button strikes
with the cause "an admin".

### What burns and how fast

Every finished building burns except the quarry pit, the farm plot and the
well. A building burns down after `fire_burn` (72) ticks — twice that for a
stone house or a big storehouse, which burn half as fast. The first 6 ticks
show smoke over the roof, then flames. Only buildings with at most one free
square between catch from a burning one (`fire_spread` 40 %), every 12 ticks,
up to the level's most. Rain puts a fire out at once, buildings whole. A
storehouse that burns down takes its share of the goods with it, and a burnt
home's people sleep outside until they have another one.

### How people fight it

Adults close to a burning building (within `fire_near` 20 squares) stop their
work — or wake up — and carry water from the nearest shore, or from a finished
well, until the building has had `fire_buckets` (12) pourings and stops
burning whole. Nobody starving helps (hunger under 85, energy 10 or more,
health 30 or more); children never help; it needs no question to the model.
The feed says where and why the smoke rose, when the fire reaches the next
building, and when it is out and how many people carried water.

### Ruins

A burned-down building stands as a ruin. A fire never takes the last usable
storehouse and never leaves fewer than half of the homes — where it would, the
fire in that building goes out and it stays whole — and nobody walks into
flames to reach work, food or bed. From `ruin_days` (3) days the oldest ruin
is offered to be cleared — no material and little work, like a demolition that
gives nothing back — one at a time and only while the village is not short of
food.

### The idea

After a fire each adult who carried water has a chance to think of the well —
`idea_chance` (10) per 1000 and point of intelligence. When nobody living knows and the
village has fought at least three fires, the cleverest carrier does for
certain: the feed says "Mira fought the fire and thought of a well".

### Knowledge is learned and lost

Whoever builds a well together with somebody who knows learns it, and so does
a child from a parent who knows. The feed says when the last one who knew how
to build a well has died: from then on no new well is begun, the wells that
stand keep working, and a later fire can bring the idea back. Selecting a
villager shows what it knows (`Knows · how to build a well` under its job).

### The well

A well costs 4 wood, 10 stone and 24 work, and takes 2×2 squares. It needs no
stage, only somebody living who knows. A village that knows how wants one for
every `well_people` (20) people, close to buildings that are far from the
shore. Its water is what a helper draws when the shore is far, and field
squares within 5 steps grow `well_growth` (25) % faster outside winter.
Tapping a well says what it is for.

### Watching it

The admin panel has a **Start a fire** button beside the one for rain, also
when `disasters` is 0: an empty ask lets the world's dice pick a building that
can catch fire, and a refused one answers with its reason. Headless `run`
prints a line for every fire that ended in the day — the day, the building,
the cause, how long it burned, what was lost and who died:

    fire: day 73, house at (19, 49), a hearth, burned 36 ticks, lost nothing, nobody died
    fire: day 32, house at (26, 44), a hearth, burned 221 ticks, lost 5 storehouse, house, house, house, storehouse and 583 goods, nobody died

A fire still burning when the run ends says `still burning` in place of what
was lost. `--metrics` writes the same numbers per day: the keys `fires` (the
fires that ended that day), `wells` (standing), `knowers` (the living who
know how to build one) and `ruins` (standing), with `oldest_ruin` beside them.

### The rules

Every one is a number in the admin panel, changed while the village runs:

| rule | default | what it is |
|---|---|---|
| `disasters` | 2 | the four levels above (0 off, 1 calm, 2 normal, 3 harsh) |
| `fire` | 1 | this one kind of disaster on and off |
| `fire_burn` | 72 | ticks until a building burns down (double for a stone house and a big storehouse) |
| `fire_buckets` | 12 | buckets of water a fire needs |
| `fire_near` | 20 | squares a helper answers from a burning building |
| `fire_chance` | 40 | how often fires come, with the level's share |
| `fire_safe_days` | 20 | days a village is safe from its own fires |
| `fire_spread` | 40 | % a near building catches from a burning one |
| `ruin_days` | 3 | days a ruin stands before it is offered to be cleared |
| `fire_deaths` | 12 | how often a fire is deadly, with the level's share |
| `idea_chance` | 10 | shares of 1000 per point of intelligence a carrier thinks of the well |
| `well_people` | 20 | people per well the village wants |
| `well_growth` | 25 | % extra growth a field square near a well gets outside winter |

## Writing and the archive

A village that has lost
something it knew writes it down. Once a workshop stands, the first time
the last person skilled in a job dies, or the last person who can build a
well dies, the cleverest adult alive thinks of writing things down — the
feed says "Mira thought of writing things down." — and can write. The
village then builds an **archive**: one in a village, 2×2 squares, begun
only when the village is a town and somebody living can write.

People who know something go there and write it down, one book for each
subject at a time: each of the eight jobs and how to build a well. Writing
a book takes `writing_work` (72) ticks at the archive and `writing_wood`
(1) wood, by somebody who knows the subject well, in their working time
and never while the village is short of food or fighting a fire. The feed
says who wrote what: "Tom wrote a book about fishing." Tapping the
archive on the page lists its books — what each is about, who wrote it
and on which day, and whether anybody living still knows it (still
known); a subject only the books still know stands out as "only the books know it".

When nobody living knows a subject that is in a book, somebody goes and
reads it, for the same `writing_work` ticks. Reading gives back the
well, or a job up to the level at which somebody counts as skilled —
never more, so a master is still made by work. The feed says "Ada
learned how to build a well from Tom's book." Who can write spreads like
the well: whoever had the idea, whoever has worked on the archive
beside somebody who can, and whoever has read or written in it. If the
last person who can write dies before an archive stands, or after it
has burned, the idea comes again with the next loss. The archive burns
like other buildings, and its books with it; what living people know
can be written again. Selecting a villager shows `Can write` beside
what else it knows, and its life story tells of the idea, the books it
wrote and what it learned from one. The archive is also one of the
discoveries: the **Discoveries** list shows "Archive" with the hint that
after a loss somebody might keep what the village knows, and "Books
keep what nobody living knows any more." once it stands.

### The rules

| rule | default | what it is |
|---|---|---|
| `archive_wood` | 20 | wood for an archive |
| `archive_stone` | 6 | stone for an archive |
| `archive_work` | 30 | ticks to build an archive |
| `writing_work` | 72 | ticks to write or read a book |
| `writing_wood` | 1 | wood for a book |

## The school and the teacher

A child does not know how to write because a parent can. What a person sees: the feed says "The school is open." when
the school is finished, "… is the first teacher." when somebody takes
the job first, and "… learned to write at school." or "… learned to
write from …" when a child can write. A pupil's panel says "At school ·
4 of 10 days, learns to write" while it learns to write, and "At school
· learns farming" (the job's name) once it can write; a child taught at
home says "Learns to write from Mira · 7 of 30 days". The teacher's
panel says "teacher" behind the age and "Teaches · …" with its pupils by
name, and the list of villagers shows the jobs in one "At work:"
line, with "teachers 1 of 1" last. The
school is a building of its own on the map, and it is in Discoveries
as "School", with the hint "Children want to learn more than their
parents can show them." and, once it stands, "Children learn to write
here, and then a job."

When a school is wanted: once the archive stands, somebody living can
write, and at least `school_children` (4) children live. Food, homes,
stores, wells and the archive go first; a village wants only one
school. It is 4×3 squares and costs `school_wood` (24) wood,
`school_stone` (10) stone and `school_work` (40) ticks of work. It
burns like any building, and is then wanted again.

The morning: the teacher teaches from 8:00 to 12:00, and the older
children — the second half of childhood — walk to the school at 06:00
and stand at its door. Who is hungry and rested has breakfast at the
storehouse from 04:00, as everybody sleeps at home, often far from it. A morning counts when child and teacher were
both there for two hours or more. `school_mornings` (10) mornings teach
writing, then the job the child likes best that the teacher knows well
or the archive has a book about, otherwise the teacher's own best job;
a morning teaches twice what a day beside a parent does, never past
level 2. After noon the teacher helps with the harvest or picks
berries, like everybody else. Before school, a pupil or the teacher
who would pass hunger 90 before noon eats a breakfast first, instead
of going straight to the school. Everybody sleeps at home: at nightfall
a pupil or the teacher walks home, and one who fell asleep away from
home rises overnight once rested and walks home first, so the 06:00
walk starts from home; a tired pupil at night sleeps where it stands
instead of walking itself to energy 0, and a morning participant who
is asleep at the door wakes at 08:00 instead of sleeping through the
lesson. A hungry pupil at the school says it is at school, not walking
to the storehouse.

Learning at home: an older child that does not go to school learns to
write from a parent or an old grandparent who can, one day a day,
`school_home_days` (30) days in all. Days at school and at home add
up: a morning at school counts for `school_morning_days` (3) days at
home, and a child that has been at school shows the school line,
never both lines. The idea of writing also stops waiting for ever:
if still nobody can write `school_idea_days` (40) days after the first
workshop was finished, the cleverest grown-up thinks of it anyway —
"…" thought of writing things down, 40 days after the first
workshop." Grown-ups still learn it by building the archive together,
as before. When there is no school — with less than two days of food
in store, while a building burns, or when no school stands — nobody
goes; children and the teacher help like everybody else, and what was
learned stays.

### The rules

| rule | default | what it is |
|---|---|---|
| `school_home_days` | 30 | days at home to learn to write |
| `school_idea_days` | 40 | days after the first workshop before somebody thinks of writing anyway |
| `school_wood` | 24 | wood for a school |
| `school_stone` | 10 | stone for a school |
| `school_work` | 40 | ticks to build a school |
| `school_mornings` | 10 | mornings at school to learn to write |
| `school_morning_days` | 3 | days at home one morning at school counts for |
| `school_children` | 4 | children a village needs before it wants a school |

## A tidy village

The village keeps its dead in one
place and its new fields in one block.

- **Graveyard**: at the first death the village picks a reachable spot just
  outside it, about 4–8 squares from the nearest building, off paths, doors
  and fields, with room to grow. Graves go there in rows and the page draws
  a fence. Nothing else is built on it. When the yard is full, the oldest grave
  is reused or the yard grows. If there is no room, the grave stays where the person died.
- **Fields**: a new farm plot gets its eight squares as one neat block and
  prefers a place beside another plot. If no full block fits, another spot is
  chosen.
- **Walking**: a planted square costs more to walk (`crop_cost`, default 250),
  so people go around unless they work there. Planted squares stay walkable.

## The land

Some ground is better than other ground.

- **Good soil** (dark on the map): a few large patches, one of them always near
  the middle. Outside winter a field square on it grows `soil_growth` % faster
  (default 50).
- **Stony ground** (grey, with pebbles): the squares around the rocks of the
  first day. A quarry pit on it gives `stony_gain` % more stone (default 50),
  also when the loose rocks are gone.
- **One farmland**: a farm and its eight squares are one block of 4×4. A new
  farm goes on good soil within reach of a store and joins the farms that stand;
  farms may touch each other. A second farmland starts only when that is
  the better place. The panel of a farm says why it stands there.
- **On foot**: a new building is at most 36 steps from a store, not only 12
  squares in a straight line, so nothing is started across a river without a
  bridge nearby.

The village does not count on the extra harvest: it builds as many farms as it
would on plain ground.
The ground follows from the seed, so a save does not hold it;
`GET /api/state` has it as `soil` and `stony`, next to `tiles`.

## Building sizes and places in a job

A building is as big as what it is, and a job has as many places as there is work.

| building | squares |
|---|---|
| well | 1×1 |
| house, fishing hut, henhouse, quarry pit | 2×2 |
| workshop, archive | 3×2 |
| storehouse | 3×3, the first one of a village 2×2 |
| farm | 4×4: a farmhouse of 2×2 and 12 field squares |

A farm costs 6 wood and 9 ticks of work. A building remembers its size, so
nothing that stands changes when the rule does.

| job | places |
|---|---|
| farmer | 2 for every farm, and 2 for the field of the first day |
| quarrier | 1 for every loose rock, 4 for a quarry pit |
| toolmaker | 1 for a workshop |
| builder | 3, and one more for every 12 adults |
| hauler | 2, and one more for every 12 adults |
| all others | no limit |

A camp keeps a tenth of its store free of food, so that stone and wood for the
next house always fit.

A villager is not offered a job without a free place. `GET /api/state` has the
list as `village.jobs`: `at` is how many work there, `of` how many places it has.

## Children and the old

People live long, and those who cannot do a full day's work cost the village something.

- **Small children**, for the first half of their childhood, have to be looked
  after. That takes 40% of somebody's work (`care_time`): a grandparent who is old
  does it, else the parents share it, and for an orphan the old people of the
  village. A small child eats half of what an adult eats.
- **Older children** pick berries near by and bring them in, slowly.
- **Old people** do half the work (`old_work`), and teach their grandchildren the
  job they know best. A parent has less time and teaches it less than half of that.
- **Fewer children** are born when nobody has time or food for them. A couple with
  two small children and no old grandparent waits, and the more small children
  there are for every worker, the more food has to be in store (`care_food`).
- **In need**, with less than two days of food in store (`birth_reserve`),
  everybody works as hard as they can.

Choose somebody on the page to see whom they look after.

## The size of the map

A world is 64×64 squares unless you ask for more:

    ./openemergence serve --seed 42 --map-size 128

`--map-size` takes 64, 96 or 128, on `serve`, `run` and `sweep`, and **New
world** in the admin panel has the same choice. The size belongs to the world:
it is in the save, the metrics (`map_size`) and `/api/state` (`size`). `--load` and `--resume` keep the
size of the save.

- The middle 64×64 squares of a bigger map are made like a whole small map, so
  a village starts with food, water, wood and stone as near as ever. Around it
  the land goes on with as many trees, bushes, rocks and as much water a square.
  The same seed gives another map at every size.
- Out there a villager goes to work only as far as its energy lasts, there and
  back. A 64 map has no such outside and plays exactly as before.
- The population limit is the same on every size.

`GET /api/state?map=ID` leaves the tiles out when ID is the `map` of the last
answer, because they never change while a world lives. Without it the answer is
complete. The pages ask `?since=TAG` and get what changed (`docs/GAME-UI.md`).

## What comes first

Every villager without a model looks after its own needs in this order. The
first line that applies wins, and a lower one never holds up a higher one:

1. **Stay alive**: when hungry, get food from whichever source it can reach
   soonest — what it carries, the storehouse, a bush, a ripe field, fish. It
   puts work down for this and leaves early enough to arrive. Very tired
   villagers sleep, but a starving one wakes up, also at night, and goes to
   eat.
2. **Keep the village fed**: when the store holds less than 2 days of food,
   more villagers gather, farm and fish.
3. **Homes**: when the village is fed, gather materials and finish the site
   that is already open before opening another.
4. **Family and friends**: fed villagers with a home spend time with the
   people they live with.
5. **More**: extra storage and fields.

A model decides for itself, survival included — this order is not forced on
it; it is told the village's needs in the same words the panel uses.

## Trying many settings at once

`sweep` runs every combination of settings side by side, with the stub and no
model:

    ./openemergence sweep --rules rules.json --vary settings.json --seeds 1-20 --ticks 4320

Each entry of the vary file is one setting: a name, rule overrides applied
through the rules registry, and a target such as `{"alive": 20}`. Runs happen
at the same time on half of the computer's cores (`--jobs N` changes that);
the table prints one row per setting, best first — how many seeds met the
target, how many starved, how many starved while food was in store, houses,
births, final population and the seeds that failed — and `--out FILE` writes
the full table as CSV. Every row is the same as a single `run` with that seed
and those rules.

With the chosen defaults (`rules/thriving.json`'s values, which a new world
already lives by) over seeds 1-10 at 4320 ticks (30 game days):

| setting | met target | starved | starved with food in store | houses | births | final pop | failed seeds |
|---|---|---|---|---|---|---|---|
| default | 10/10 | 0 | 0 | 128 | 247 | 447 | none |

The default rules were measured on seeds 1-10 for 30 game days — not longer,
and not on other maps. A setting that misses the target on some seeds lists
them in the failed-seeds column, so a person comparing settings can see which
maps fail without parsing the per-run lines.

## Balancing the game

The computer can look for good numbers by itself. First write down what a good
game is; `targets/good-game.json` is a start:

    {"name": "winter is felt", "measure": "food_days", "at": "last day of winter",
     "min": 1, "max": 6, "villages": 0.8, "weight": 2}

This asks that 80% of the villages have food for 1 to 6 days left on the last day of
winter, on average over all winters they play. `days` and `maps` at the top say how
long a village plays and on which maps; a target has to be met on every map.

- **What to measure**: `people`, `food_days`, `jobs` (how many jobs at least one in
  twenty of those at work have), `children`, `old`, `couples`, `walked` (squares a
  person a day), `births`, `deaths`, `starved`, `stage_day.stone village` (the day it
  gets there), and everything the game counts by name: `jobs.fisher`,
  `buildings.house`, `stock.stone`, `actions.eat`. A new job or building is there by
  itself.
- **When**: `"day": 400`, `"from": 100, "to": 400`, `"at": "first day of spring"`, or
  nothing for the whole run. Of several days it is the average; births, deaths and
  starved add up. A village that died out before that is out of range.
- **How many**: `villages` is the share that has to be within `min` and `max` (0.8).
  With `"spread": true` the target is about how far apart the middle 80% of the
  villages are: villages that differ from each other.
- **`rules`** narrows where `tune` may go: `"winter_days": [8, 14]`; the same number
  twice holds a rule. Switches (0 off, 1 on) stay as they are unless they are named
  here.

### How good are the rules?

    ./openemergence balance --targets targets/good-game.json --seeds 1-20

prints for each target how many villages meet it, where that number would be with all
the villages there are, the chance that the target is really met, and the villages that
are furthest off. `--rules FILE` judges other rules than the game's own. `--effects`
also moves every rule alone, to about half and to about double, and shows what that
does to each target; differences that chance could make are left out, and rules that do
nothing at all are named. It takes some 70 times as long.

### Finding better rules

    ./openemergence tune --targets targets/good-game.json --seeds 1-20 --runs 1500 --time 1h --out tuned

- It changes several numbers together, drops hopeless settings after a few villages on
  the smallest map and plays the good ones on all of them. A change costs some score, so
  few small changes win from many big ones. Of the best settings it takes the one that
  still does well when its numbers are moved by 20%.
- At the end today's rules and the result play 20 new villages, once. Every search gets
  other ones, so nobody tunes on them by trying again.
- `tuned/report.md` says what changed and why, each target before and after, what got
  worse, and for each target that isn't met why: it is in conflict with others, no number
  meets it and the game misses a feature, or the search was too short to say.
  `tuned/rules.json` is for `--rules`.
- Ctrl+C or the time limit stops it, and the same command goes on from there, to the
  same result as without the stop. `--runs` decides how much it does; the first lines
  show how fast it goes.
- It uses half of the computer's cores (`--jobs N` for another number).

The proof runs are in `internal/tune/proof_test.go`
(`TUNE_PROOF=1 go test ./internal/tune -run TestProof -v -timeout 3h`).

## Supply and load

`run` and `serve` take `--villagers N` (default 20 — the goal-4 stock world:
20 villagers, one storehouse beside the field with 20 food + 10 wood) and
`--resource-scale F` (default 1) so a load test measures the model, not a
shortage. One game day is
144 ticks and every villager needs 4.8 food per game day (hunger +1/tick, one
food item relieves 30). Per game day the stock map (F = 1) supplies 80 berries
from its 20 bushes (each regrows one berry every 36 ticks) plus 16 food from
its 16-tile field (a ripe tile gives 2 food, ripening in 288 dry ticks) — 96
food in supply against 48 demand for 10 villagers, but the same 96 supply
against the 120 that 25 villagers demand, so the stock map runs short under
load (seed 1, 1440 ticks: 17 of 25 survive). Scaling multiplies the supply
side: bushes 20·F², berry capacity 5·F with regrowth every 36/F ticks, field
tiles ceil(sqrt(16·F)) — at F = 2 the map supplies 640 berries + 36 food = 676
against 120 demand, and all 25 villagers are supplied with no model delay
(the stub needs no server). Fixed and auto day lengths give the same world at
any pace; `--day auto` runs the stub at `--day-min`.

## Docker

    docker build -t openemergence .
    docker run --rm -p 8080:8080 openemergence          # runs `openemergence serve`
    docker run --rm -p 8080:8080 openemergence serve --seed 1

The release workflow also publishes this image as
`ghcr.io/<owner>/<repository>:<version>` (`<version>` is what the
file `VERSION` says at the tag), so you can pull it instead of
building: `docker pull ghcr.io/<owner>/<repository>:<version>`.

**Releasing**: a release changes only the `VERSION` file and adds a
`## <version>` section to `CHANGELOG.md` (the version in `VERSION`); tests
and checks read `VERSION`, so nothing else needs re-recording. Tag the
commit `v<version>` and the release workflow publishes the image.

## Running it in a swarm

`deploy/stack.yml` is the example swarm stack: one replica (one process
serves one village), a named volume `oe-data` for the autosaves, the admin
password as a Docker secret, a `/healthz` health check, CPU and memory
limits and Traefik labels on an external network. Host name, network, image
version and model address are variables with `example.com` examples — no
real host or secret ever lives in the repository.

**Make the secret** (the stack reads it from `/run/secrets/oe_admin_password`;
never pass the password as an environment variable or a CLI flag):

    printf '%s' 'choose-a-long-password' | docker secret create oe_admin_password -

**Set the variables** — every one has an example default, so only the ones
you change are needed:

    export OE_HOST=village.example.com        # the Traefik Host rule
    export OE_NETWORK=oe-proxy                # the external proxy network
    export OE_IMAGE_TAG=1.2.3                 # example: the version in VERSION
    export OE_LLM_URL=http://llm.example.com:8080/v1   # optional model
    export OE_LLM_MODEL=my-model                       # optional model

**Deploy**:

    docker stack deploy -c deploy/stack.yml openemergence

**Update**: set `OE_IMAGE_TAG` to the new version and run the same
`docker stack deploy` — Swarm replaces the container. A new version begins a new village; with the
same version the village goes on from its last autosave on the `oe-data` volume.

**Going back a version** (rollback): set `OE_IMAGE_TAG` back to the previous
version and deploy again. That version goes on with its own last village only if its
autosave is still the newest on the volume; else it begins a new one.

## Notes

- `./openemergence` with no arguments prints the usage; `--help` is not a
  command (it exits 2 with `unknown command`).
- The root `./openemergence` is a local build — rebuild it with
  `go build -o openemergence ./cmd/openemergence` if it looks stale.
- Saves, metrics and build output are never committed (`.gitignore`).

## Development

    ./verify.sh   # gofmt, go vet, go build, go test — the gate every change passes

## Art

After `await art.ready`, use `art.sprite('house')` for a new top-left-anchored
Pixi sprite with a shared nearest-neighbour texture. [atlas.json](web/art/atlas.json)
uses pixel rectangles relative to each sheet in `web/art/`. Tiles are 16 px.

- `house`, `storehouse`, `fishing_hut` (2×2), `farm_plot` (4×2) and each
  name with `_site` appended. Original decorations are `cottage_0` through `cottage_3`.
- `stone_house` and `big_storehouse` (`stone.png`) are what the first two become in a
  stone village: the same drawings with slate roofs and stone walls.
- `rock`, `stump`, `bush_empty`, `field_bare`, `field_planted`, `field_growing`, `field_ripe`.
- `child_{down,left,right,up}_{idle,step1,step2,blink}` (16×20, feet at 8,20).
- `icon_food`, `icon_wood`, `icon_stone`, `icon_fish`, `icon_bed`, `icon_outside`.
- `job_woodcutter`, `job_quarrier`, `job_fisher`, `job_farmer`, `job_builder`, `job_hauler`, `job_none`.
- `bubble` is a 24×24 frame. Use `art.sprite('bubble').texture` with
  `PIXI.NineSliceSprite` and set `leftWidth: 11, rightWidth: 6, topHeight: 6, bottomHeight: 10`
  to keep the tail in the lower left corner.
