# Goal
In an OpenEmergence village grown-ups **make plans of their own that last for days**: learn a trade, become the teacher, live near
somebody they love, get closer to somebody. Whoever watches sees what a person wants, how far it is, and whether it works out.

## How a person uses it
- Start a new village and watch it as always (`openemergence serve`). From time to time the feed says that somebody made up their mind:
  "Mira wants to become a good builder." Days later: "Mira is a good builder now, as she wanted." Or: "Mira gave up building."
- Selecting a person shows the plan near the top of its panel, with why and how far it is: "Wants to live near its sister Ada ·
  because she just lost Per · looking for a place, day 3".
- What the person does fits the plan: it picks that work when the village can spare it, spends its evenings with
  the one it wants to know better, and moves when a place comes free.
- People talk about it: "I'd like to live closer to my sister." Friends ask how it is going.
- The person's life story keeps the plans that worked out and the ones it gave up.

## What it is
- **A rule `own_plans`**, 1 in a new world. All below belongs to it.
- **Four kinds of plan**, each made of things the game already has:
  - **a trade**: reach the next level in a job it is not the best in yet;
  - **the teacher**: teach at the school, for somebody who can write. If it can't write yet, learning that is the first step;
  - **live near** a parent, a grown-up child, a brother, a sister or a close friend: a home at most 6 squares from theirs;
  - **get closer** to somebody it knows a little: become friends.
- **Making a plan is a choice**, asked like the choice of a job, with a reason in a few words. A grown-up without a plan is offered at most
  four that are possible for it now, and "no plan". The village's AI chooses with what it knows of itself: character, work, family,
  friends and what is on its mind. The built-in brain chooses from the same facts.
- **One plan at a time.** After one has ended, or after "no plan", it is not asked again for some days.
- **The plan is a wish, not an order.** The AI hears it in one short line when it chooses a job or the evening. Hunger, small children,
  an empty store, a fire and the work the village lacks come first, as today.
- **It ends**: reached, given up because it became impossible (the friend died, the school burned down), or given up after a number of
  days, 20 at first, without getting there. Each end is said once in the feed.
- **Moving house** goes by the rules for homes that exist: only into a free place, a couple moves together with its small children, and
  nobody else loses a bed by it.

## Success looks like
All with the built-in brain (`--llm stub`), default rules, map 64, seeds 1 to 12, days 100 to 300, unless it says otherwise.
1. **People have plans**: on an average day in every village between 30% and 80% of the grown-ups have one, and over the 12 villages each
   of the four kinds makes up at least 10% of the plans begun.
2. **Plans work out, not always**: of the plans that ended, 40% to 85% were reached, over the 12 villages together, and each kind was
   reached at least once in at least 8 of them.
3. **Plans matter**: people with a trade plan do that work on at least half as many more days as the same people do in a village with the
   rule off, over the 12 villages together; and nobody's plan "live near" is called reached while the two homes are more than 6 squares apart.
4. **The village can afford it**: with the rule on, the 12 villages together have at least 95% of the people and of the food in store they have
   with it off, and at most 5 more people starve in all 12 together.
5. **The AI is not flooded**: no tick has more questions than without the rule, the choice of a job never waits longer than two ticks for a
   plan, and nobody is asked about a plan more than once in three days.
6. **It is said truly**: the panel, the feed, the life story and what people say about a plan always match the plan the person has: who,
   what, and how far.
7. **The page shows it**, at 1280x800 and 390x844: a person's plan with its reason and how far it is, the feed's lines when one begins
   and ends, and the ended plans in the life story. Nothing is cut off or covers something else.
8. **Nothing changes without it**: with `own_plans` 0, `openemergence run --seed 1 --ticks 14400 --llm stub` ends in the same state as the version
   before this goal, and so do seeds 2 and 3.
9. **Save, load and replay are exact** with the rule on, also when saved in the middle of a plan and on the day somebody moves.
10. **It stays fast**: a village of 300 days takes at most 5% longer than with the rule off.

## Facts about the target
Measured on version 0.17.0, the 12 villages above, on day 200:
- A village has 45 to 62 people, 33 to 42 of them grown-ups. Each grown-up has 5 to 10 friends on average.
- The best level a grown-up has in any job is 2 for about half of them, 3 for a quarter, 4 or 5 for one to six. Levels go up to 5.
- 5 to 20 grown-ups in a village did one and the same job every day of their last days. 4 to 20 work in their favourite job.
- 11 to 35 pairs of a parent and a grown-up child live in different houses, most of them more than 12 squares apart.
- A village has one teacher at most, and has a school in 11 of the 12.
- Version 0.17.0 with `--seed N --ticks 14400 --llm stub`: seed 1 `state: 2cc143a27605c263`, seed 2 `state: 6880b197fe48ada2`,
  seed 3 `state: 6cd9a2e9551facad`.
- A game day is 144 ticks of ten minutes. A village of 300 days takes about 25 seconds on one core.
- The choices are `ChoiceView`, `choices`, `slotOptions` and `applyChoice` in `internal/sim/shift.go`; `internal/sim/react.go` has the newest
  kind of choice, whether to go to somebody. `internal/sim/spread.go` says whose turn it is and how many questions fit in one tick.
- The built-in brain and the AI's text for a choice are in `internal/llm/choose.go`; `favourite` there gives people the work they love.
- Homes are given out in `assignHomes` in `internal/sim/household.go`: only somebody without a home, a new couple, or somebody a couple
  needs the room of moves today. `Relation` says how much two people like each other.
- Levels, stats and the favourite job are in `internal/sim/people.go`; writing, the school and the teacher in `school.go`; the life stories and
  what can happen in a life in `lives.go`.
- `Mind` in `react.go` is what somebody has on its mind; it reaches the panel, the AI and the talks. What people say, and the check that it
  is true, is in `internal/sim/talk.go`, `internal/llm/talk.go` and `internal/llm/talk_lines.go`.

## Conventions
- The page looks and speaks like the rest of the game: the same colours, pixel art and plain words. The villager's panel is
  built as `web/PANELS.md` says.
- Rules stay in `internal/sim`. Numbers a person may want to change (days until somebody gives up, days between two plans, squares that count
  as near) are rules in the admin panel like the others.
- Somebody else is removing the support for villages from older versions at the same time. So write nothing for older saves, and keep the new
  code in files of its own where that is natural.

## Done means
- Tests for outcomes 1 to 6 and 8 to 10, and a script under `checks/` for outcome 7 in a real browser. The test over 12 villages runs them
  side by side, plays each village once per setting and takes no more than two minutes on 4 cores.
- Older tests and checks that play a fixed seed set `own_plans` to 0 and keep asking what they asked.
- A chapter in the README beside "Listening to villagers", a line in ARCHITECTURE.md and one under "Unreleased" in the CHANGELOG. The idea
  leaves IDEAS.md.
- `./verify.sh` passes. One branch, ready for a pull request to `main`. No release.

## Non-goals
Plans of children; plans two people make together; quarrels over a plan; new jobs or buildings; more people in a village; saves from
versions before this goal.

## Constraints
- Go 1.22 or newer with the standard library only; plain JavaScript with what is already in `web/vendor`. No new dependencies and
  nothing loaded from another site.
- Tests never call a real model.
- Never commit binaries, saves or pictures from a check.
