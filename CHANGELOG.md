# Changelog

Sections are keyed to the root `VERSION` file — the manifest of record. A
release tag `v<version>` must match the manifest, and the GitHub Release notes
are that version's section below (the release workflow extracts it verbatim).

## Unreleased

- **The game page**: the village in 3D over the whole window, with a card for
  whoever or whatever you tap, family trees, a chronicle of what the village
  remembers, and views of its people, stores, buildings and work. It is `/` on a
  server that has the 3D models (`OE_3DASSETS`, `tools/pack-3d-models.py`), and the
  2D page is there as before on one that has not. Both are always at `/game` and
  `/classic`. See `docs/GAME-UI.md`.
- **The village lies on an island**: beyond the edge of the map the 3D page now draws
  a beach and the sea, up to the horizon. The coast follows from the world's seed, the
  river runs into the sea, and the sea follows the hour, the season and the rain. The
  button for the whole land shows the whole island. Only the picture changed: the map
  and the simulation are as they were. See `docs/3D-RENDERER.md`.
- **Less to download**: text goes compressed, and of the village only what
  changed since the last look is sent. In a town of 60 the 3D page took 8.8 MB
  in the first 20 seconds and 8.5 MB a minute after that, and now 4.8 and 0.12;
  the 2D page took 11 and 23, and now 1.2 and 0.21. See `docs/GAME-UI.md`.
- **Inventions** (rule `inventions`, off in a new world): people get ideas
  from their own work, are asked whether to try them, and try them out on a
  square of the map. A trial costs hours and goods and can fail; somebody
  may try again or give up. Six to find: crop rotation, fish traps, drying
  racks, grain pits, fruit trees and better ovens. What works is knowledge,
  like the well: it spreads at work, from parents, at school and in books,
  and dies with the last one who knows it. Discoveries names who found what
  and when. With the rule off every village plays exactly as before.
- **Plans of their own, part 4** (the twelve-village proof and the
  tuning): seeds 1 to 12, map 64, built-in brain, 200 days, each
  village played once with `own_plans` on and once off, side by side.
  On an average day 53% to 60% of the grown-ups hold a plan; the
  begun plans split closer 59%, live near 12%, teacher 11% and
  trade 18%; 53.5% of the ended plans were reached, each kind reached
  in at least 8 villages; trade-plan holders did the plan's job on
  2583 plan days against 1341 with the rule off; and with the rule on
  the villages together have 645 of 650 people at the end, 98.2% of
  the food in store summed over the days, and 3 starved deaths
  against 2 without it. The tuning that got there: `own_plans_gap`
  5 to 10 days; the built-in brain now values a live-near plan
  (family before friends), steers a trade plan only with four days
  of food in store, never off a farmer, forager or fisher, and at
  most an eighth of the adults into one plan job; teacher-plan
  steering mirrors the normal teacher rule. A village of 300 days
  takes about the same time either way.
- **Teacher plans are not offered to current teachers, and plan
  whys are reasons.** A writer who taught yesterday or this
  morning (its `wasTeacher` still set) is no longer offered a plan
  to become the teacher, which ended on the next line after being
  begun; a "teach" answer landing then is dropped. A plan whose
  "why" only repeats the wish now keeps a reason read off the
  world — a job it likes, a close death, the children who need a
  teacher — and the panel line drops a restating why, so the wish
  is stated once. The built-in brain's plan "why" is a reason too.
- **Plans of their own, part 1** (rule `own_plans`, on in a new world):
  grown-ups without a plan are asked about one — at most four that are
  possible for them now and "no plan" — of two kinds so far: a trade
  (reach the next level in a job they are not the best in yet) and get
  closer (become friends with somebody they know a little). The plan is
  a wish, not an order: it steers the morning job and the evening when
  the village can spare it, and hunger, small children and what the
  village lacks still come first. Plans end reached or given up after
  `own_plans_days` days (20 at first), each end said once in the feed,
  and the selected person's panel shows the plan with why and how far
  it is. `own_plans_gap` (5 days) spaces two plan asks.
- **Plans of their own, part 2** (the other two kinds): the teacher —
  teach at the school, learning to write first when the person cannot
  write yet — and live near a parent, a grown-up child, a sibling or a
  close friend, moving at midnight with a partner and small children
  into a free place within `own_plans_near` squares (6 at first) of
  the other person's home, so nobody else loses a bed. Both kinds end
  reached, given up after `own_plans_days`, or given up at once when
  impossible (the other person died, the school burned down), each end
  said once in the feed and shown as a simple line in the panel.
- **Plans of their own, part 3** (saying them truly and showing them):
  the talk view carries the plan's own numbers, so conversations say
  the same as the panel line — the holder states the wish ("I want to
  live near you.", "I want to get closer to Ada.") and friends ask how
  it is going, with the built-in lines passing the same truth check
  the model's lines have to pass. Ended plans are kept in the life
  story, reached and given up alike. Teacher panel lines now say which
  of the two steps the person is on ("step 1 of 2", "step 2 of 2").
- **More people**: the rule `people_max` in the admin panel sets how many people
  a village may have, up to 150. It is 60 in a new village, as it always was.
- **A village only goes on in the version that made it.** After an update the
  server starts a new village; loading a save from another version says so and
  changes nothing. The 16 rules that were only there for older saves (`layout`,
  `evolve`, `years`, `town`, `nature`, `people`, `tidy`, `writing`, `land`,
  `sizes`, `care`, `real_names`, `go_home`, `school`, `stone_paths`, `bridges`)
  are gone from the admin panel: what they did is always on.
- **A village saved while a bridge is being built** goes on exactly the same
  after loading.

## 0.17.0

- **People talk during the day** (rule `day_talk`, on in a new world): two
  grown-ups who meet between 08:00 and the evening have a short word and go
  on with their work, at most two talks begun a day each. The lines fit the
  work, the weather and the hour, and stay readable after they have parted.
  `day_talk_per_day`, `day_talk_near`, `day_talk_gap` and `day_talk_ticks`
  tune it.
- **People react to a birth, a death and a fire.** Up to six of the closest
  family and friends are asked to go there or carry on. Who goes stands with
  the others for an hour, and is liked better for it. It stays on their minds
  for three days: in their panel, in their talks and in what the AI is told.
  Rules `react_max`, `react_days` and `react_ticks`.
- **A heart, a tear or a flame above who reacts**, right over their own head at
  every zoom, with the name of the selected person on top of it.
- **A phone gets a header of one line**, with Pause, speed, Rain, Save and Admin
  in a menu, and two fingers zoom the map. Who only watches finds just Admin
  there.
- The speed choice shows only with the built-in brain.
- Fixed: a name is no longer written behind a house's "Zzz" sign.
- Fixed: a finished bridge joins the far shore at once; before, people used it
  only after a save and a load.
- Saves of older versions are not supported: start a new village.

## 0.16.0

- **A day that is spread out** (new rules `spread_day`, 1 in a new
  world, and `spread_max`, 9 ticks): each person has a fixed shift,
  drawn from the world's seed and their name alone, most near the
  middle and a few up to an hour and a half each way. It moves
  waking, bedtime, the clock meals and the morning choice — never
  how long anybody sleeps — so the village no longer wakes, eats
  and asks the AI all at the same moment; at most five questions land
  in one tick, the rest staying due for the next tick. School keeps its hours,
  evening company keeps its time, and a child follows a living parent
  in its own house, else a grown-up in its house, else its own hours;
  growing up switches it to its own hours. The panel says "an early bird"
  or "a late riser" for the far-out ones, the same all day. A save from before the rule loads with
  `spread_day` 0 and goes on as before.
- **Bridges** (new rule `bridges`, 1 in a new world, only from the
  stone village stage on while `layout` and `evolve` are on): a
  village builds one straight line of water squares with land at both
  ends where the water makes ways long — at most `bridge_max` squares,
  `bridge_wood` wood and `bridge_stone` stone and `bridge_work` ticks
  per square, worked from the land beside it. Where is measured, not
  guessed: each crossing is judged by the steps it saves on ways from
  house and store doors to fields, bushes, rocks, trees and shores,
  below `bridge_min_saved` steps there is no bridge, never two within
  `bridge_gap`, and at most `bridge_max_total` in all. Bridges are the
  last thing a village spends wood and stone on, before stone paths:
  only when food is not short, no home, store, well, archive or
  school is wanted or being built, and the store keeps
  `bridge_wood_reserve` wood and `stone_reserve` stone. A finished
  bridge is walked like a path, and the quickest-way search and the
  land pieces know it at once; nothing is built on it. The map draws
  built bridges with posts, the feed says once when the first one is
  built, and Discoveries gains `Bridges`. A save from before the rule
  loads with `bridges` 0 and goes on as before.
- **Stone paths** (new rule `stone_paths`, 1 in a new world, only from
  the stone village stage on while `layout` and `evolve` are on):
  any adult paves the busiest worn paths with stone, square
  by square — one stone from the store and `stone_work` ticks of work,
  last priority: never while food is short, a home, store, well,
  archive or school is wanted or being built, or the store would fall
  below `stone_reserve`, and at most `stone_workers` people at a time.
  A stone path never fades, walks at `stone_speed` percent, and the
  quickest-way search knows it; a building placed on one takes the
  stone with it. The map draws stone paths grey, the feed says once
  when the first one is laid, and Discoveries gains `Stone paths`. A
  save from before the rule loads with `stone_paths` 0 and goes on as
  before.
- **Children learn to write, at school or at home** (new rule `school`,
  on in a new world, only while `writing` and `care` are on): a child
  no longer knows how to write because a parent can. Older children
  learn it at school, ten mornings to writing and then a job, or at
  home from a parent or an old grandparent who can write, in 30 days;
  the panels say how far along a child is, and the teacher's panel
  names its pupils. The idea of writing comes at latest 40 days after
  the first workshop was finished, with a feed line, and the school
  is a new discovery. A save from before the rule loads with
  `school` 0 and goes on as before.
- **The school at work**: once an archive stands, a village wants a
  school and offers a teacher job (one place, only to somebody who
  can write) who teaches from 8:00 to 12:00 and helps with the rest
  of the day. Children and the teacher walk to the school at 06:00
  and sleep at home; one who fell asleep away from home rises
  overnight once rested and walks home first, and a hungry pupil eats
  before school, from 04:00, instead of walking to the storehouse in
  the lesson.
  The school shows on the map and in the list of jobs as
  "teachers 1 of 1", and TRY-IT's day-180 example is saved at 10:00
  in the middle of a school morning.
- **A village is played about a fifth faster**: the rules used most are
  read by place instead of by name. The same villages come out.
- **A new start clears the old story**: the page no longer shows the life
  of somebody from the village before.
- **With `--day auto`** the time limit of an AI request counts from the
  moment the AI has a free place, not from when it was asked.

## 0.15.5

- **The village waits for its AI**: when the AI server is off, or has another
  model loaded, the village stands still and the page says why. It goes on by
  itself when its own model is back. A village you paused stays paused.

## 0.15.4

- **People sleep at home**: in a new village everybody with a house goes home
  in time for the night. Before, seven in ten slept in the street, though they
  had a house. Older saves go on as they were (the rule `go_home`).
- **A clearer panel**: who somebody is, what they do now and why, and what is
  wrong come first; the rest opens section by section. The numbers of the AI
  are a small table behind a short line.

## 0.15.3

- **People who look different**: everybody has an own mix of hair, hat, skin
  and clothes, the same on the map, in the list and in the panel. Old people
  are grey, some with a beard or a stick; children differ too, and walk.
- **You see the work**: fishing, farming, chopping, quarrying, building and
  carrying each have their own animation. With reduced motion on, people
  hold a still pose.

## 0.15.2

- **No addresses in what people see**: when the AI does not answer, a
  villager's reason says "The AI did not answer, so Mira went by habit."
  The technical error goes to the server's log only. A save from before is
  cleaned when it is loaded.
- **The version on the page**, small in the header's corner.
- **Real names for children** (new rule `real_names`, on in a new world):
  common first names like the founders'. A name comes free again when its
  grave is cleared. A world saved before the rule keeps its old names.
- **AI statistics**: requests, failures and tokens in and out, in total and
  for the village's current day. They survive a restart and do not change
  the village.

## 0.15.1

- **Fewer haulers** (rule `sizes`): builders and haulers have places too,
  three and two and one more of each for every twelve adults. With a real
  model half the village went hauling every day, and a new village could
  starve in its first winter.

## 0.15.0

- **Longer lives** (new rule `care`, on in a new world): people live for
  about 320 days instead of 120 and are children for 80 instead of 12.
  Small children have to be looked after, by an old grandparent or else by
  their parents, who get less work done; they eat half. Older children
  pick berries. Old people do half the work and teach their grandchildren.
  Fewer children are born when there is no time or food for them, and in
  need everybody works. The page says who looks after whom. A world saved
  before the rule keeps its short lives.
- **Building sizes** (new rule `sizes`, on in a new world): a well is one
  square, new storehouses are 3×3, workshops and archives 3×2, and a farm
  is a red farmhouse with twelve field squares around it, instead of a
  building as big as its field. Buildings that stand keep their size.
- **Places per job** (same rule): two farmers for every farm and two for
  the first field, one quarrier for every loose rock and four for a pit,
  one toolmaker for a workshop. A job without a free place is no longer
  on offer, the village's AI is told so, and the list of villagers begins
  with who works where: "farmers 4 of 18". Fishing, berries, wood,
  building and hauling are open to everybody.
- **A full store no longer stops a camp** (same rule): with nothing but food
  in it no stone fitted, so no house was built and no child was born. A
  tenth of the store now stays free for wood and stone.
- **The land** (new rule `land`, on in a new world): some ground is good
  soil, drawn dark, and crops grow half as fast again on it outside
  winter; the ground around the rocks is stony, drawn grey, and a quarry
  pit there gives half as much stone again. The village puts its farms on
  good soil within reach and joins them into one farmland instead of
  spreading them, and it keeps other buildings off good soil when it can.
  It no longer opens a site across a river that is near in a straight
  line and far on foot: such a site stayed open for good. Nothing is built
  on a farm's field any more; only the first field was safe before. A world saved
  before the rule goes on without it; the ground comes with a new world.
- **Back to the family tree**: a story opened from the family tree sometimes
  came without its button back, when the page refreshed just then.
- **The family chooser's died-out picks fit their buttons
  (fault 15)**: the text of a died-out family in "Choose my
  family" ("Fennel — 0 alive · 4 ever · died out, last was Otto,
  day 79") ran past the right edge of its button and was cut
  off at the edge of the box, and on a wide window the box had
  a sideways scrollbar. The picks now wrap inside their
  buttons, with no sideways scrolling. `checks/wa-family-picker-text.sh`
  holds it at 1280x800 and 390x844.
- **The family chooser answers the keyboard (fault 14)**: opening
  ☆ My family now moves the focus into the chooser, and Tab cycles
  through its ×, every family pick and "Choose no family" and
  wraps back instead of walking the whole page first — on a wide
  window it took 74 Tabs, past the feed's names, to reach the first
  pick. Every `wa-button` host now also carries `tabIndex 0`, as a
  plain button did (the shadow button was tabbable, the host read
  as `-1`). `checks/wa-family-picker-keyboard.sh` holds it at
  1280x800 and 390x844, including choosing a family with Enter
  alone.
- **Four villager-panel faults fixed after part 3**: while the
  village runs, the panel no longer drifts up 8px on every poll
  (a rebuilt `wa-button` renders its shadow a moment later and
  scroll anchoring shifted the panel; the panel now opts out of
  scroll anchoring and its own scroll restore stands); Escape
  from Families returns the focus to the family-name button that
  opened it, not to the Families button in the header; Escape
  from a villager's panel goes back to the villager list and
  focuses the villager's row (rows are focusable now), with only
  the `×` button — or a second Escape — returning the focus to
  Inspector; and Follow, like My person and My family beside it,
  is a filled-outlined button, so its gold text reads on the
  dark box instead of on a cream one. `checks/wa-person-fixes.sh`
  holds all four on a running village at both sizes.
- **The villager's panel on Web Awesome parts (part 3 of the panels
  goal)**: the villager's panel and the life story move to the same
  parts, theme and list helper as Families. Every pressable in the
  panel — Follow, My person, My family, the family-name button, the
  relatives under a life story, the way back to the family tree, the
  chips and the away card's close — is a `wa-button` keeping its id,
  class and `aria-*` attributes; the story, the kin lists and the
  family chooser refresh through `OEList.sync`, and the panel's own
  drawing only rebuilds when a poll actually changed something, so
  focus, scroll and marked text stay put through refreshes. Escape
  goes back one step (away card, family chooser, panel) and closing
  returns the focus to the opener; a story opened from a family tree
  still goes back to the families list. Names, texts, order and
  buttons are unchanged, and the game is untouched (the state hashes
  of seeds 1, 2 and 3 after 14400 ticks are the same as before).
  `checks/wa-villager.sh` holds outcomes 3, 4 and 5 for the
  villager's panel in a real browser, and the layout check now finds
  nothing in either panel (56 baseline faults remain, all outside
  them).
- **Families on Web Awesome parts (part 2 of the panels goal)**:
  Web Awesome 3.16.0 (`@awesome.me/webawesome`, MIT) is vendored
  under `web/vendor/webawesome/` — only the parts used (13 components
  plus the icon library), 495,840 bytes, with the licence and
  `tools/copy-webawesome.mjs` to copy them again from the package —
  and served by the program itself, with the page's own icons and
  letters, so nothing is fetched from another site. One theme for the
  whole page (`web/wa-theme.css`: the game's colours, system letters,
  square corners, buttons tall enough for a phone) and one way to
  refresh a list (`web/list-helper.js`, `OEList.sync`: keep the row,
  change only what differs). `web/PANELS.md` describes which part for
  what, the theme and the helper, with a runnable example
  (`web/PANELS-example.html`) and the library's own guide beside it
  (`web/PANELS-guide/`). The Families panel is now a `wa-drawer`: a
  sheet from below on a phone, at the side below the header on a wide
  window, with the same names, texts, order and buttons as before;
  Escape goes back one step and focus returns to the Families button,
  and the list keeps its focus and scroll position through refreshes.
  `checks/wa-families.sh` holds outcomes 3, 4 and 5 for Families in a
  real browser, and the layout check's four Families
  `covered-pressable` lines have left `checks/layout-baseline.txt`
  (57 faults remain). The villager's panel stays on plain markup
  until part 3.
- **Families after part 2**: the eight faults a round of checks and
  use found in the Web Awesome Families panel are fixed, each legged
  in the new `checks/families-wa-fixes.sh` (both sizes, real
  browser). Escape in a tree now goes back to the list and focuses
  the family row — the panel's capture-phase Escape handler stops
  the drawer's own handler on the same `document` — closing only on
  a second Escape. On a wide window the drawer is shown without a
  modal (a shimmed `showModal`, `position: fixed`, and a `z-index`
  above the map canvas), so the header is neither dimmed nor inert
  and Pause toggles while Families stands at the side. The theme
  now sets the neutral colours, so the close and "All families"
  buttons are dark with light text instead of near-white boxes.
  Tree nodes put name, "died" and "child of …" on separate lines,
  and the dashed couple lines are drawn below the person boxes
  instead of behind them. TRY-IT's day-400 count is corrected to
  `7 alive · 13 died out` (the `9 · 11` figure was the day-100
  village's).
- **Families panel follows a resize**: resizing the window while
  Families is open now moves the open panel with it — a side panel
  opened at 1280x800 becomes the phone sheet from below at 390x844
  (inside the window, last row reachable), and a sheet opened on a
  phone becomes the side panel below the header when widened back,
  modal on a phone and not on a wide window, with focus kept on
  its row. `checks/families-resize.sh` legs both ways, twice.
- **Layout check (part 1 of the panels goal)**: `checks/layout-check.sh`
  opens every panel of the page — closed, Families with its tree,
  Discoveries, Villagers, Villager and Admin — at 1280x800 and
  390x844 on a village of 400 days, and measures cut-off or
  sticking-out text, broken words, pressables under 44x44 pixels on
  the phone, pressables covered by something else, sideways page
  scroll and page errors. It tests itself on every run by putting
  one fault of each kind into the open page on purpose, at both
  sizes, and compares what it finds with
  `checks/layout-baseline.txt` (61 faults present before this goal,
  including those in Families and the villager's panel): a new
  fault fails, and so does a baseline line that is no longer true.
  The page itself is unchanged.

## 0.14.1

- The dead stay dead in the book of lives: somebody whose place went to
  a newborn on the night a relative died got one more line in their
  story, and their family counted them as living again.
- **The page no longer freezes** when two names meet: since people walk
  without stopping, rounding could make a name look for a free place for
  ever.

## 0.14.0

- **Family names** (part 1): everybody has a family name, kept in the
  book of lives and out of the state hash. Couples take the name fewer
  living people have (the older person's on a tie), children take
  their parents' name on the birth day, and a family that loses its
  last carrier to death or to a new couple gets one feed line naming
  that person; the biggest family is news on a clear lead change, at
  most once in ten days. Both lines are in the feed's **News** tab
  as well as in **All**, with the died-out line keeping its colon.
  The villager panel shows the full name with
  the family name as a button, and a Families button in the header
  opens the list: the living first, biggest on top, then the died-out
  with the day the last one died and who it was. Old saves load and
  get names as far as the book still knows.
- **Family tree** (part 2): choosing a family in the Families list
  shows its tree — generations from its first people down, couples
  beside each other, children under their parents, the dead looking
  different from the living. The tree scrolls inside its own box,
  choosing somebody in it shows their life story with a way back to
  the tree, and it works by keyboard and on a watch-only server
  (`GET /api/family-tree?family=ID`). The tree is kept with the
  family, so it outlasts the book forgetting somebody who died long
  ago — the people and whose child they were stay, and a forgotten
  person shows as "somebody" — and it rides save, load and replay.
  Over the twelve villages (seeds 1–12, 400 days) every family alive
  on day 400 has its whole tree, each person once, each child under
  its parents, also with two partners and with people who married
  in. A tree rebuilt from a save made before family names still
  puts partners beside each other, and the tree box fits the window
  on a phone, with every person's text inside their box and the
  lines clear of names and generation headings. On a phone the
  Families list and tree are as tall, and the list stays scrolled
  to the bottom, whether Families is opened from the header or
  from a villager's family-name button; parent-to-child lines
  route around the generation headings instead of vanishing behind
  them. A life story opened from the tree is headed with the full
  name, the family name as a button, and its "Back to the family
  tree" button closes the story and returns to the tree on a
  desktop too, not only on a phone, and the way back stays when a
  relative is followed from the Family list in the story. Each
  couple's children hang from a line of their own in the tree,
  separate from the other
  couples' lines. Pressing **Escape** from a life story opened
  in the tree goes back to the list of families and **Escape**
  again closes it, on a phone too, where the story closes the
  Families box to show. Pressing a forgotten "somebody" in the
  tree says the book of lives has forgotten them, with the way
  back to the tree. The tree heading counts a one-person family
  as "1 person · 1 generation". Pressing **Tab** moves through
  every family row in the list, living and died-out alike, and
  focus on a family row or on a villager's family-name button is
  kept while the list refreshes.
- **My family and renaming a family** (part 3): next to "My
  person" a "My family" chooser remembers a family in this browser
  across reloads, rings its people in gold on the map, and shares
  the away card's six lines with "My person" news; when the family
  dies out the card says so, names the last one, and offers its
  tree. The card counts its died-out heading toward the six lines
  and says each event once, even when both news sources tell of
  it — a coupling told from either partner counts once — and the
  villager panel's row of Follow / "My person" /
  "My family" buttons keeps every label whole inside its button,
  as does the "this family" badge on the Families list.
  In the admin panel a family can be given a name of its own
  — 2 to 20 letters, accents allowed, a space, hyphen or
  apostrophe only between letters, duplicates refused with a
  reason on the page, behind the admin login — and the new name is
  everywhere at once: panel, list, tree and new feed lines, for
  living and dead alike and for children born later. Renames ride
  the save, a load and a replay. A villager added in the admin
  panel begins a family of their own at once, paused village
  included. `checks/my-family.sh` and
  `checks/family-rename.sh` try both in a real browser, with
  `checks/my-family-away-died-out.sh`,
  `checks/my-family-away-duplicate.sh`,
  `checks/families-admin-add.sh` and
  `checks/families-panel-row.sh` and
  `checks/families-here-badge.sh` for the card, the add, the
  panel row and the badge.
- **Smooth walking**: people no longer stop halfway between two tiles.
  A step on the map now lasts as long as a step in the village, at
  every pace, and moves without small jerks.

## 0.13.0

- **Writing and the archive**: after a workshop stands, the first loss
  of a job or of the well brings the idea of writing things down. The
  village builds an archive (20 wood, 6 stone, 30 work, 2×2), fills it
  with one book for each of the eight jobs and for building a well, and
  reads a subject back from its book when nobody living knows it well.
  Tapping the archive lists its books — what each is about, who wrote
  it and on which day, and whether anybody living still knows it — and
  a villager's panel shows `can write`, with the idea, books and
  readings in its life story. The archive burns like other buildings,
  books and all. The rule `writing` (1 in a new world, 0 in a save from
  before it) carries it, with `archive_wood`, `archive_stone`,
  `archive_work`, `writing_work` and `writing_wood`.

## 0.12.0

- **Discoveries**: a button in the header opens what the village has
  found so far, with a count beside it (`8 of 9` on a day-100 seed-1
  village: house, farm plot, stone village, town, henhouse, quarry
  pit, workshop and well). Found entries say the day and season and
  what the thing gives the village; what is not found yet shows as
  `???` with one hint that never names it. The list updates while it
  is open, new findings are marked until you close it (remembered in
  this browser only), and only what the current rules can bring is
  listed. The findings ride the life-story book in the save, so they
  stay found after a restart and when a building has burned down;
  `GET /api/discoveries` serves the same list to anybody watching.
- **Status strip**: the row under the header (stage, stock, population
  and what is missing for the next stage) used to run past the right
  edge of the window — on a phone the `stored` count was cut off
  mid-value, with its scrollbar hidden and nothing showing that there
  was more. It now wraps onto a second line instead of scrolling, so
  every value is readable in full at 1280x800 and at 390x844.

## 0.11.0

Fires come to the village, people carry water to fight them, and out of that
trouble somebody gets the first invention, the well. The rule `disasters`
(0 off, 1 calm, 2 normal, 3 harsh; 2 in a new world) carries it, and the rule
`fire` switches this one kind off; worlds saved before this version load with
`disasters` 0 and go on with the same state hash.

- Conversations on a slower model server: the choice how to spend the evening waits
  up to 8 seconds for a conversation somebody listens to, so the model gets to write
  it. All other decisions still go first.
- People who lost somebody talk about it in more ways, and after the first days
  about other things too.

- **No two people are alike**, so no two villages are. The rule `people` (1 in
  a new world, 0 switches it off) carries it; worlds saved before it load with
  `people` 0 and go on with the same state hash.

- **Stats, levels and a favourite job**: strength, dexterity, intelligence and
  charisma, partly from the parents; work gives experience in five levels, and
  children learn from others. With food enough people do what they like.
- **Villages differ in size**: a shy village stays smaller, a sociable one grows
  bigger.
- **A full store saves the forest**: with `nature` on, a woodcutter whose store
  takes no more wood plants trees until no stump is left, then takes other work.
- **It is visible**: the villager panel shows stats, levels and favourite job, the
  Villagers list begins with what the people of the village are like.
- **A fire**: first smoke over a building and a line in the feed that says where
  and why — the summer heat, or a hearth in a house where people live. Then
  flames. Adults nearby stop their work, or wake up, and carry water from the
  nearest shore; rain puts a fire out. If they are too late the building is a
  ruin, its people sleep outside until they have another home, a storehouse
  takes its share of the goods with it, and the fire may reach the next
  building. A fire can kill, but rarely, and only somebody who fights it or
  sleeps inside.
- **The idea**: after a fire the feed may say "Mira fought the fire and thought
  of a well". From then on the village can build wells. Knowledge lives in
  people: whoever builds a well beside somebody who knows learns it, a child
  learns from a parent, and when the last one who knows dies the feed says so —
  a later fire can bring the idea back.
- **The well**: costs 4 wood, 10 stone and 24 work. Tapping a well says what it
  is for: water to put out fires, and fields within 5 steps grow a quarter
  faster outside winter. The village wants one for every 20 people.
- **Start a fire**: the admin panel has a button beside the one for rain, also
  when `disasters` is 0.
- **The report**: `run` prints a line for every fire — the day, the building,
  the cause, how long it burned, what was lost and who died — and `--metrics`
  writes the same numbers (`fires`, `wells`, `knowers`, `ruins`).
- **The new rules**: `disasters` (the four levels), `fire`, `fire_chance`,
  `fire_burn`, `fire_buckets`, `fire_near`, `fire_safe_days`, `fire_spread`,
  `fire_deaths`, `idea_chance`, `well_people` and `well_growth`, each one a
  number in the admin panel.

Whoever watches can listen to the villagers. Watching changes nothing in the
village: no rule, and the same saves and state hashes.

- **Conversations**: two who talk in the evening have a small sign above them.
  Tapping it, or following one of them, opens 3 to 6 short lines about what is so
  in their lives: work, family, food, season, a birth, a death.
- **Who writes them**: the model, when a page asks, once for all watchers, after
  every decision and at most 10 a minute; otherwise built-in lines.

Pick **My person** and come back to see how they are.

- **Life stories**: everybody's panel tells their life, from birth to death, with
  the day and the season. The server keeps them in the save; the state hash,
  replays and older saves stay as they are.
- **While you were away**: a card with at most six lines, about your person, the
  family and the village. After a death it offers the relatives to follow next.

The village keeps its dead in one yard, new fields in one block, and walks
around planted squares. The rule `tidy` (1 in a new world, 0 switches it off)
carries it; worlds saved before it load with `tidy` 0 and go on with the same
state hash.

- **Graveyard**: the first death picks a reachable spot just outside the village, about 4–8 squares from the nearest building, with room to grow.
  Graves go there in rows, the page draws a fence, and nothing else is built
  on it.
- **Fields**: a new farm plot gets its eight squares as one neat block and
  prefers a place beside another plot. Old fields stay where they are.
- **Walking**: a planted square costs more (`crop_cost`). People go around
  unless they work there, and planted squares stay walkable.

## 0.10.0

The village lives from the land and has to look after it: the forest grows
back and its woodcutters plant, farmers grow a second crop in winter, and a
stone village keeps hens. The rule `nature` (1 in a new world, 0 switches all
of it off) carries it; worlds saved before this version load with `nature` 0
and go on with the same state hash.

- **The forest lasts**: a felled tree leaves a stump that is a tree again
  after `tree_days` (4) days — but only near standing trees, so a thin forest
  stops spreading. When fewer than `plant_below` (70)% of the trees stand,
  woodcutters plant a sapling on a stump they felled beside (`plant_work` 3
  ticks of work, no materials, full hands fine); a sapling is a tree after
  `sapling_days` (4) days and cannot be felled.
- **Winter gives food**: in winter, and on the last autumn days when grain
  planted now would not ripen, farmers plant roots instead of grain. Roots
  grow through the winter (one step every second tick, rain or not) and a ripe
  root tile gives `root_food` (2) food instead of the grain's 3.
- **Chickens belong to the village**: the stone village builds henhouses
  (14 wood, 2 stone, 18 work, 2x2), each starting with 2 hens. A day, a
  henhouse's hens eat `hen_feed` (5) food per 10 hens a day from the store —
  only when there is at least a day of food in store — then lay
  `hen_eggs` (1) egg per hen, and every `hen_days` (3) days there is one hen
  more, up to `hen_max` (8). With less than a day of food in store nobody is
  fed, nothing is laid, and one hen a day is slaughtered for `hen_meat` (2)
  food; new hens come when there is plenty again. Foragers fetch the eggs.
- **It is visible**: `run` prints one line a day with the stage, quarry pits,
  workshops, henhouses, hens, standing trees and tools, and `--metrics`
  writes the same numbers; the page draws stump, sapling, tree, grain and
  roots apart, a tap on a henhouse says how many hens live there and how many
  eggs lie ready, and the feed tells the first sapling, the first winter
  roots, the first henhouse and the first hen slaughtered in a hungry time.

## 0.9.0

A village never runs out of stone for good: it can dig a quarry pit, become a
town, and in a town people make tools that make their work faster. Worlds saved
before this go on exactly as they were; a new world has all of it.

- **Stone lasts**: when the loose rocks it can reach hold less than `pit_at`
  (20) stone, the village builds a **quarry pit** — 12 wood, no stone, so a
  village without stone can still build one. Quarriers dig stone at its door,
  one stone every `pit_work` (10) ticks; a rock still goes first. On the seeds
  that used to run dry (512, 612, 621, 650) stone keeps coming in: seed 512
  brings 128 stone between day 100 and 150.
- **A town**: the third stage, after the stone village — 45 people, food for 4
  days, 100 wood and 60 stone. All five seeds 1-5 reach it within 200 days and
  the four that used to run dry reach it on day 48 to 79; no village is a town
  before it was a stone village.
- **Tools**: the town builds one **workshop** (20 wood, 10 stone, 30 work)
  where a `toolmaker` makes tools from 2 wood and 1 stone, 12 ticks of work
  each. A tool is kept in the store and taken by a farmer, woodcutter,
  quarrier or builder who has none and stands beside a store — nobody walks
  extra for it. With a tool the same work takes fewer ticks — the work counts
  two where it counted one in `tool_speed` (50) percent of ticks — and farming
  plants the square again in the same tick as the harvest. A tool wears out
  after `tool_uses` (60) uses, and the work goes on without one until there is
  a new one. Making tools never takes materials an open site, house or
  storehouse is waiting for, and nobody makes tools with less than 2 days of
  food in store.
- **The page**: the top bar shows the tools in store (`tools 12`) beside
  stone; the pit and the workshop are drawn like the other buildings, with
  their own art, and a tap says what they are, what they give and why they
  stand there; a villager's panel says `has a tool`. The map names every
  building with its own name — `stone house`, `big storehouse` — and the feed
  tells of the first pit, the town and the first tool. Where buildings stand
  close, only some show their name, so that names never run over each other.
- **Headless**: `run` prints the tools in store each day, and `--metrics`
  writes `stage`, `stone_in` and `tools` per day.
- **New rules**, all in the admin panel with the others: `town` (1 in new
  worlds, 0 keeps the old world exactly), `pit_work` 10, `pit_at` 20,
  `tool_wood` 2, `tool_stone` 1, `tool_work` 12, `tool_uses` 60 and
  `tool_speed` 50. A world saved before this goal loads with `town` 0 and
  replays with the same state hash, also with `rules/thriving.json`.

Known from the blind town play (2026-12-25): tapping the middle of a 2x2
building can select the worker standing at its door rather than the building
itself.

## 0.8.0

Villages live through the years. Worlds saved before this keep their rules; a
new world has seasons and old age.

- **Seasons, old age and generations**: a year has spring, summer, autumn and
  winter, 10 days each, and in winter nothing grows. People work ahead for it,
  age, die of old age and leave their home to their family, and their children
  take over. The top bar shows the season, the map changes with it, and a
  villager's panel shows age, partner, parents and children. A village that dies
  out or loses half its people says why. New rules: `years` (1 in new worlds),
  `life_days`, `winter_days`, `winter_fish`, `choosy_days` and `crowd_places`.
- **Long games are faster**: 120 days take about a third of the time on a 64 map
  and half on a 128 map, and a village that has run for years no longer gets
  slower.
- **A loaded village builds where it would have built without the save.** Before,
  a village with farm plots took its first field for bigger after loading, and
  avoided good spots.

Known: switching `years` on in an old village can cost it more than half its
people, because nearly everybody has the same age; it recovers. Start a new
world instead. The file of `run --save` keeps every decision and grows with the
length of the run.

## 0.7.0

Villages evolve, on bigger maps, and it matters where a building stands. Worlds
saved before this go on exactly as they were; a new world has all of it.

- **Villages evolve**: a village starts as a wooden camp and becomes a stone
  village when it has enough people, homes, food and materials. The bar above
  the map shows what is missing. A stone village upgrades houses and storehouses
  in place, and the admin panel can upgrade or demolish the building you tapped.
  New rules: `evolve` (1 in new worlds) and `rebuild` (0; lets a village move
  buildings to a better spot).
- **It matters where a building stands**: people walk around houses, storehouses
  and fishing huts and use them from their door. Squares that people often walk
  on become paths, which are faster and fade when nobody uses them. A new
  building goes where it saves the most walking. The map shows doors and paths,
  and a tap on a building says why it stands there. New rules: `layout`,
  `path_speed`, `path_steps` and `path_fade`. `run --metrics` reports the squares
  walked.
- **Bigger maps**: a world can be 64, 96 or 128 squares a side, with `--map-size`
  for `serve`, `run` and `sweep`, or **Map** under New world in the admin panel.
  The default is 64. Older versions cannot open a save of a bigger map.
- **How full the storehouses are** shows in the top bar, as `stored 577/900`.
- **Deaths stay counted** after loading a save or resuming an autosave. Before,
  the count went back to 0.

Known: on a 64 map a village can run out of stone before it becomes a stone
village, and then stays a camp.

## 0.6.0

- **A village that grows**: villagers work the day on their chosen job and
  look after their own needs in a sensible order, so the village feeds
  itself, builds homes and grows. A new world lives by the
  `rules/thriving.json` defaults (`shifts` 1, `storehouse_cap` 300,
  `eat_relief` 50, `harvest_food` 3, `catch_fish` 2); older saves load and
  go on under the rules they were saved with.
- **Tap a villager to see what comes first for it now and why**:
  `fisher: fishing for food, food for 3 days in store`, `hungry (82):
  walking to the storehouse, 23 food there` — the villager list shows the
  same priority in short.
- **`sweep` tries many settings side by side**:
  `openemergence sweep --rules FILE --vary FILE --seeds 1-20 --ticks 4320
  --llm stub` runs every combination at once on half of the cores
  (`--jobs N` changes that) and prints one best-first row per setting —
  seeds meeting the target, starved, starved while food was in store,
  houses, births, final population and the seeds that failed — with
  `--out FILE` writing the full table as CSV.
- The day-by-day report says for each death what the villager was doing,
  how far it was from food and how much food was in store.
- A recorded world replays exactly under its own rules: the synchronous
  stub day plan rides the save.

## 0.5.4

- **A new world keeps the server's rules**: when `serve` was started with
  `--rules FILE`, a world started from the admin panel now begins with those
  rules too. Before, it fell back to the standard ones.

## 0.5.3

Villagers can work a whole day, found families and grow a village. Off until
you switch it on; without it nothing changes, and old saves and recordings play
exactly as before.

- **A job for the day**: with the rule `shifts` on, a villager chooses a job
  each morning and works on it all day. Eating and sleeping need no choice.
- **Evenings and families**: company makes friends, friends become couples,
  couples get a house and children.
- **Switch it on** with `--rules rules/thriving.json`, or set its five rules in
  the admin panel: `shifts` 1, `storehouse_cap` 300, `eat_relief` 50,
  `harvest_food` 3, `catch_fish` 2. A new world starts with the standard rules,
  so start the world first and then set them.
- **What to expect**: with the built-in brain, villages of 20 grow to about 44
  people in 30 days. With Qwen 3.5 9B they survive and grow, to about 30: it
  chooses jobs little better than chance.
- **Fewer questions for a model**: about 2.3 a day for each adult, not 8.
- **A clearer page**: a thin bar with the stocks, the feed as a chat box under
  the map, and one panel on the right. The admin controls are behind **Admin**.
- **A run with `--rules` can be replayed**, and the game computes about 8 times
  faster.

## 0.5.2

Villagers with an AI model can feed themselves.

- **They walk to what they choose**: "gather, bush 61,37", "plant, field" or
  "take, storehouse" chosen from a distance starts with the walk. Before, the
  game refused it and the villager stood still until it starved.
- **One answer picks up to 3 berries**, not one: a model answers too rarely to
  feed a villager berry by berry.
- **A late or failed answer no longer starves them**: the safety net also
  steps in when the model gave no answer. Answers are asked to be short, which
  makes them faster.
- **They know where food is**: the model is told where the storehouse is, that
  everyone may take food there, and how many crops are ripe or growing. A bare
  field is no longer named as food.
- **Replays are exact again** when a model's answer lands while its villager
  walks, and when a plan ends in an action that was carried out.

## 0.5.1

The container of 0.5.0 made to work in a swarm.

- **The image is published**: the release names it in lowercase
  (`ghcr.io/<owner>/<repository>`), as a registry requires.
- **It can save**: the image's non-root user owns `/data`, so autosaves and
  named saves reach the volume.
- **It continues**: `deploy/stack.yml` passes `--resume`, and `serve --resume`
  on its own, still empty autosave directory starts a new village instead of
  stopping.
- **A new world keeps its autosaves**: the newest autosave is the last one
  written. Before, an older village that lived longer outranked a new one.

## 0.5.0

The village you can play with: an admin panel in the browser beside the map,
an AI-versus-stub comparison, and a container that fits a Docker Swarm.

- **Admin panel**: rules (every game number with its default and range,
  changed while the village runs, marked and resettable), world (add food/wood/
  stone/fish, add a villager, feed or wake the selected one, rain, a new world
  with a chosen seed and rules), brain (switch the whole village between the
  stub and a model, or one villager; live model, reply time, failures and the
  last prompt/answer) and saves (save, list, load, download). With a password
  (`--admin-password-file` or `OPENEMERGENCE_ADMIN_PASSWORD`) everyone can
  watch and only a logged-in session can change anything; a password-less
  non-loopback serve is watch-only and says so in the log.
- **`compare`**: `openemergence compare --llm URL --model NAME --seeds 1-5
  --ticks 1440` plays the same worlds with the stub and the model side by
  side — alive, starved, starved-while-food-in-store, houses, births,
  questions asked, answers failed — and reports the `--safety-net` setting
  (on by default; with the net off a villager can starve through its own
  choices).
- **Swarm**: `deploy/stack.yml` — one replica, a named volume for the
  autosaves, the admin password as a Docker secret, a `/healthz` health
  check, CPU/memory limits and Traefik labels on an external network, with
  host, network, image tag and model address as variables (`example.com`
  examples). The image runs as a non-root user; replacing a container
  continues the village from its last autosave.
- **`rules`**: `openemergence rules > rules.json` writes the game numbers;
  `run`, `serve` and the panel's new world take such a file, refusing
  unknown names and out-of-range values.

## 0.4.0

The working village: villagers gather wood, stone and fish into a shared
storehouse, choose their own jobs, propose buildings and carry the materials,
and grow when there is food and housing — all without orders from the player.

- **Resources**: `chop` a tree (4 ticks → 2 wood; the tree becomes a stump
  that regrows after 2 game days), `quarry` a rock tile (6 ticks → 1 stone;
  a tile holds 10, then becomes grass) and `fish` from a grass tile next to
  water (6 ticks → 1 fish, 4 within 5 tiles of a fishing hut). Eating a fish
  lowers hunger by 30, like a berry or a crop. A villager carries 10 items.
- **Storehouse**: `deposit` puts carried items into an adjacent storehouse
  (100 items each; the village capacity is the sum), `take` takes up to 10;
  a deposit that doesn't fit is refused. Routine eating takes food from a
  storehouse when a villager is next to it and carries none.
- **Jobs**: woodcutter, quarrier, fisher, farmer, builder, hauler or none —
  named in the day plan and changeable daily; the model gets the village
  state (stock, open sites and what they need, population, sleeping-outside
  count, job counts) and the stub chooses by need.
- **Buildings**: house (10 wood, 4 stone, 12 work; sleeps 4, beds restore 4
  energy/tick), storehouse (15/6/20; +100 capacity), fishing hut (8/0/10)
  and farm plot (4/0/6; 8 more field tiles) — 2×2 on grass (farm plot 4×2),
  not touching water/trees/rock/buildings, ≤12 tiles from a storehouse, at
  most 2 open sites. `propose` opens a site or refuses with a reason;
  builders `deliver` materials and `build` 1 work/tick; new house beds go to
  villagers sleeping outside, families first.
- **Families and births**: two adults scoring each other ≥50, sharing a house
  with a free bed while the storehouse holds ≥2 food per villager, have a
  child (once per 3 game days per house). A child eats but never works and
  becomes an adult with a job after 4 game days; the population cap is 60.
- **The page**: a village panel (`food 34 · wood 12 · stone 5 · fish 3`,
  population with births and deaths, open sites with progress), a villager
  list (name, job, current action, hunger/energy/health bars; a row click
  selects that villager, a phone tab under the map), buildings and sites
  drawn with atlas sprites and speech bubbles. Everything new rides the
  save, the metrics and the state hash — replay stays exact.
- **An honest note**: the stock village usually shrinks over 30 game days —
  the seed-1 4320-tick stub run ends with 17 of 20 villagers alive and
  1 house built, starvation deaths reported with their cause. A growing
  village is the next goal.

## 0.3.0

The planning village: each villager asks the model for a day plan each
morning and runs its own routine in between, so the model server is asked
far less often; time runs as fast as the model keeps up; and a village can
run for days, surviving restarts.

- **Day plans**: at 06:00 (or when a villager wakes after it) the model
  returns a goal and 3–6 steps; the selected villager's panel shows the
  plan with the current step marked, and the feed prints
  `Mira plans: stock up berries for Ana (model)`. A refused step is
  skipped and noted; an empty or invalid plan triggers a decision, then
  the fallback.
- **Routine actions** need no model: eating when hunger is above 70 and
  food is carried, sleeping 22:00–06:00 or when energy is below 15 — the
  feed marks them `(routine)`, and a careless model can't starve the
  village.
- **Fewer asks**: `run --metrics m.json` reports `classes` (plan step,
  routine, decision, fallback) and `asks` per game day — at most 80 asks
  a day for 10 villagers, against goal 2's ~245.
- **Slots are used**: with a model URL `serve` asks the server its slot
  count (`GET /props` on the server root, llama.cpp's `llama-server`) and
  prints `model server: 8 slots` (or `slot count unknown, using 2`);
  `--llm-parallel` still overrides. Every request carries `max_tokens`
  and `chat_template_kwargs: {"enable_thinking": false}` unless
  `--llm-think on` (`--llm-max-tokens N`, default 300, doubles for a day
  plan).
- **Model panel**: requests open and waiting, average reply time and the
  last game day's shares (`model 82% · routine 12% · fallback 6%`), or
  `stub` without a model.
- **Auto speed**: `--day auto` retunes the day length every 10 real
  seconds from the model requests (waits over 3 s or waiting over slots →
  +25% to `--day-max`; none waited and under half busy → −25% to
  `--day-min`); in auto a villager never falls back for slowness, only on
  a timeout or an invalid reply. The speed selector gains an **auto**
  choice and the panel shows the pace, e.g. `1 day = 4 min (auto)`.
- **Autosave and resume**: `serve --autosave DIR` writes the whole world
  (map, villagers, needs, plans, memories, relationships, clock, RNG) at
  06:00 every game day, keeps the newest 7, and `serve --resume DIR`
  continues from the newest — no replay of history, exact replay still
  holds from any autosave onward.

## 0.2.0

The living village: a real landscape, villagers who remember and like or
dislike each other, a PixiJS page that works on a phone, and a language-model
mode that keeps the world running while the model thinks.

- **Real landscape**: every seed builds 2–4 lakes, one river (1–2 tiles wide)
  with fords, 3–6 forests and fully connected grass;
  `run --seed N --ticks 0 --metrics m.json` reports the terrain counts (the
  rule checks run for seeds 1–20).
- **Memory and relationships**: each villager remembers up to 20 events (meals,
  meetings, empty bushes, rain, food given, berries stolen, deaths seen) and
  keeps a score for every other villager — 30 or more a friend, −30 or less a
  rival. The stub avoids bushes it remembers as empty and hands food (`give`)
  to a hungry friend; `run --no-memory` switches memory off for the comparison.
- **New action `give`**: hand one carried item to an adjacent villager.
- **PixiJS page, phone-ready**: `web/vendor/pixi.min.js` (MIT) draws the map,
  names and rain. Below 700 CSS pixels the map fills the width, the controls
  sit in one row, every button is at least 44 px, a tap within one tile
  selects a villager, and the selected panel shows memories, friends and
  rivals plus `thinking…` while the model works.
- **Background model requests**: `serve` asks the model without freezing the
  clock — `--llm-parallel N` (default 2) caps open requests, `--llm-timeout D`
  (default 30s) bounds each; replies apply at their arrival tick, the feed
  marks `(model)`/`(stub)`/`(fallback: …)`, and saves still replay exactly.

## 0.1.0

The first OpenEmergence release: a village simulation you watch in your web
browser — ten villagers fed by a language model, and one god power: rain.

- `openemergence serve [--seed N] [--port P] [--load FILE]` starts a new world
  (the same seed always builds the same world) and prints `seed N`, then
  `open http://localhost:P`; Ctrl+C stops it; `--load FILE` continues a saved
  world where it stopped.
- The embedded page shows the 64×64 map — grass, water, trees, berry bushes,
  farm field — with 10 named villagers, and a side panel: day and time,
  Pause/Play, speed (1×/4×/16×), Rain, Save (shows the saved file's path) and
  an event feed of the latest decisions with their reasons. Clicking a
  villager selects it: hunger/energy/health bars, what it carries, its current
  action and its last 10 decisions with reasons.
- **Rain** makes it rain for one game day: rain shows on the map and crops on
  the field grow twice as fast while it lasts.
- Villager decisions come from a language model: `--llm stub` (the default)
  needs no model; `--llm http://HOST:PORT/v1 --model NAME` uses any
  OpenAI-compatible chat completions server (e.g. llama-server). A server that
  is down, slow or returns nonsense triggers a safe fallback action, the feed
  says so, and the world keeps running.
- Headless: `openemergence run --seed N --ticks T [--llm ...] [--rain-at
  TICK] [--save FILE] [--metrics FILE]` and `openemergence replay FILE` (the
  state hash plus `replay ok`, or the first tick where the state differs).
  Saves hold every decision, so a replay never calls the model.
- `openemergence --version` prints the VERSION manifest content exactly.
- A Dockerfile builds and runs `openemergence serve`; pushing a `v0.1.0` tag
  builds the linux x86_64 binary and publishes the GitHub Release whose notes
  are this section.
