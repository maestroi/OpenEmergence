# Goal
In an OpenEmergence village people **talk during the day** and **react to what happens** to each other: somebody who watches sees
neighbours chat at work, friends come by for a new child, and people stand together after a death or a fire.

## How a person uses it
- Start a new village and watch it as always (`openemergence serve`). In the middle of the day the small sign `…` appears
  above people who work side by side or meet at the storehouse, not only in the evening. Tap it and read what they say.
- The conversation stays open until its last line is read, also when the two have walked on.
- When a child is born, somebody dies or a building burns down, the people who are close to it hear of it. Each decides for itself:
  go there, or carry on. The feed says it in one line: "Mira and Tom go to Ada, who lost Per."
- On the map those who react have a small picture above them for a few hours: a heart for a birth, a tear for a
  death, a flame for a fire. Whoever went stands with the others for a while and then goes back to work.
- Selecting a person shows what is on its mind: "Sad · its friend Per died yesterday", "Happy · Ada had a child today".

## What it is
- **A rule `day_talk`**, 1 in a new world. All below belongs to it; the evening's conversations stay as they are.
- **Talking by day**: two grown-ups who are awake and within three squares of each other for a while, at work, at rest or at the
  storehouse, can have a conversation. It costs no work: they go on with what they do. Both like each other a little
  better or worse for it, by the same rules as in the evening, but less. Nobody begins more than two a day, and the same
  two talk by day only once a day.
- **What they talk about fits the moment**: the work they do now, the weather, the time of the day, and first of all what
  happened today to one of them or to the village.
- **What happens**: a birth, a death, and a building that burns down. Those who hear of it are the family and the friends of
  whom it happened to (for a building: who lived or worked there and their friends), at most six people, the closest
  first. Who sleeps hears it after waking up.
- **The reaction is a choice**, asked like the choice of a job: `go there` or `carry on`, with a reason in a few words. The
  village's AI makes it with what it knows: what happened, to whom, how it feels about that person, its character and its
  work. The built-in brain decides from the same facts: closer and more sociable people go more often.
- **Going there**: to the parents' home, to the grave, or to the burned building. They stand together for an hour, talk about it,
  and go back to work. The one it happened to likes those who came better for it.
- **First things first**: nobody goes who is very hungry, looks after small children, teaches or goes to school that morning, or
  carries water; and nobody while a building still burns.
- **It stays on the mind** for three days: the panel says it, conversations come back to it, and the AI hears it in one short line
  when it chooses a job or how to spend the evening.

## Success looks like
All with the built-in brain (`--llm stub`), default rules, map 64, seeds 1 to 12, days 100 to 300, unless it says otherwise.
1. **People talk by day**: in every village at least 20 conversations a day begin between 8:00 and 17:00 on average, and on an average
   day more than half of the grown-ups have one. Today it is about none between 10:00 and 17:00.
2. **They talk about what is so**: a conversation by day never says it is evening or that the work is done, and on the day of a
   birth, a death or a fire at least 80% of the conversations of the people it happened to are about it.
3. **People react**: at least 90% of the births, deaths and burned buildings that have somebody close who is free to go get at least
   one visitor on the same or the next day. Over the 12 villages between 30% and 80% of those asked go: it is a choice.
4. **The village can afford it**: with the rule on, the 12 villages together have at least 95% of the people and of the food in store
   they have with it off, and at most 5 more people starve in all 12 together.
5. **The AI is not flooded**: no tick has more questions than without the rule, and the choice of a job never waits longer than two
   ticks for a reaction.
6. **The page shows it**, at 1280x800 and 390x844: a sign above two people at noon, their conversation to its last line after
   they have parted, the picture above people who react, people together at a grave and at a home with a new child, and the line in
   the panel. Nothing is cut off or covers something else.
7. **Nothing changes without it**: with `day_talk` 0, `openemergence run -seed 1 -ticks 14400` ends in the same state as the version
   before this goal, and so do seeds 2 and 3.
8. **Save, load and replay are exact** with the rule on: also when saved while people walk to somebody, and stand together there.
9. **It stays fast**: a village of 300 days takes at most 5% longer than with the rule off.

## Facts about the target
Measured on the game itself, the version with the spread-out day, in the 12 villages above:
- A game day is 144 ticks of ten minutes. A village has 47 to 59 people.
- A village has 22 to 32 conversations a day. They are between 5:00 and 10:00 and between 16:00 and 23:00, while people rest or seek
  company. Between 10:00 and 17:00 there is about none.
- Every day between 8:00 and 17:00, 106 to 212 pairs of grown-ups who are awake are within three squares of each other for an hour or
  longer, and 160 to 330 pairs come next to each other.
- In 200 days a village has 6 to 21 births, 20 to 25 deaths and 2 to 8 fires. On 43 to 63 of those days one of them happens.
  About two thirds of the deaths are by day. Who dies has 5 to 7 grown-up friends on average.
- The store never has food for less than 4 days in that time, so an empty store is not among the things people react to here.
- `internal/sim/talk.go` has who talks with whom and `TalkView`, all that is true about the two. A conversation there changes nothing
  and is in neither the save nor the state hash; `chat` in `internal/sim/shift.go` begins it and changes how the two like each other.
- `internal/llm/talk.go` asks the AI for the lines, at most 2 at once and 10 a minute, only when a page asks; its text says "It is
  evening, after work." every time. `internal/llm/talk_lines.go` has the built-in lines, many of them about an evening.
  Both check that nobody says what is not so.
- `web/talk.js` draws the signs and opens a conversation; `/api/talk?a=ID&b=ID` has lines only while the two are talking.
- The choices of a job and of the evening are `ChoiceView` and `choices` in `internal/sim/shift.go`; `spread_day` lets at most five
  questions into one tick, and `internal/sim/spread.go` says whose turn it is.
- Graves stand in the graveyard for ten days (`internal/sim/tidy.go`). Fires are in `internal/sim/fire.go`, and the life
  stories in `internal/sim/lives.go`.
- A village of 300 days takes about 25 seconds on one core.

## Conventions
- The page looks and speaks like the rest of the game: the same colours, pixel art and plain words. The villager's panel is
  built as `web/PANELS.md` says.
- Rules stay in `internal/sim`. Numbers a person may want to change (conversations a day, how many hear of something, how long it stays
  on the mind) are rules in the admin panel like the others.
- What people say stays true and friendly enough to read aloud: the checks the evening's conversations have hold by day too.

## Done means
- Tests for outcomes 1 to 5 and 7 to 9, and a script under `checks/` for outcome 6 in a real browser. The test over 12 villages runs them
  side by side, plays each village once per setting and takes no more than two minutes on 4 cores.
- Older tests and checks that play a fixed seed from before this rule set `day_talk` to 0 and keep asking what they asked.
- A chapter in the README beside "Listening to villagers", a line in ARCHITECTURE.md and one under "Unreleased" in the CHANGELOG.
- `./verify.sh` passes. One branch, ready for a pull request to `main`. No release.

## Non-goals
Conversations that change a job or a plan; quarrels; feasts and funerals as events of the whole village; talks of three or more; children
who talk; plans that last for days; reactions to an empty store; saves from versions before this goal; a larger village.

## Constraints
- Go 1.22 or newer with the standard library only; plain JavaScript with what is already in `web/vendor`. No new dependencies and
  nothing loaded from another site.
- Tests never call a real model.
- Never commit binaries, saves or pictures from a check.
