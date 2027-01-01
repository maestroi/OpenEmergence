# Ideas

What OpenEmergence could get next, one line per idea, the first ones first. A full goal is written only when an idea
is up next. What is done leaves this list and goes to CHANGELOG.md.

The question behind it all: can an AI run a society when every villager has a mind of its own?

## Faults to fix first

- **Nobody very hungry beside a full store.** In the released game (0.15.5, built-in brain, day 180) 8 to 19 villagers pass hunger 90 with food for 11 days in store. The school goal repairs part of it.

## First: the AI has room for more

The AI has nothing to do for most of a day: everybody asks at the same moment in the morning, once more in the evening, and routine does the rest.

- **More people by default**: `people_max` allows up to 150, and is 60 in a new village. With 150 people up to 10 live in one house (4 with 60): build more houses first. The AI also gets more questions.
- **More conversations in the day**: people who work side by side or meet at the storehouse talk. It hardly touches food and work.
- **People react to what happens**: a birth, a death, a fire, a nearly empty store.

## Next

Learned from Banished, Manor Lords, Dwarf Fortress and RimWorld. The test for each idea: does it give people a harder or more personal choice?

- **Firewood and cold**: in winter a house needs wood, or the people in it get cold and ill. Now winter only touches food. Wood becomes a choice: build, or stay warm.
- **A garden of your own**: a family grows vegetables or keeps hens behind its house, and decides itself whether to share. The first step to "mine and yours".
- **Mood with reasons**: how somebody feels, and why, in a few words: "Sad: lost a friend. Glad: a warm house." It steers what they choose.
- **Stone paths**: a busy path becomes a stone one, for stone and work, and people walk faster on it. Worn paths, 20% faster, exist.
- **Fish and food differ**: now both fill the same hunger. For example fish spoils sooner, or eating both keeps people healthier.
- **Better storehouses**: more steps than the one that exists (half as much room again, from the stone village on), such as a cellar where food keeps.

## Big

- **The mayor**: a smarter AI steers the village, with a suggestion box for whoever watches.
- **Family money and better jobs**: people earn something, so a choice matters more.
- **Resources with an unknown use**: the village finds out what they are for.
- **More discoveries**, each shown as `???` with a small hint.

## The long line: from a camp to a people

Learned from human history, Anno and Civilization. In this order, each one because the village needs it, not because a player clicks it.

- **Needs that grow**: a fed village wants more than food: warmth, clothes, company, beauty. Each need asks for new work and new ideas.
- **Customs**: what many people do for a long time becomes "how we do things here", such as a harvest feast or sharing in winter.
- **Agreements**: after the same quarrel a few times the village makes a rule, and some people break it. Around 150 people trust alone is no longer enough.
- **Steps forward**: no fixed tree of inventions. A problem that gets bigger asks for a bigger idea: a bucket, a well, a ditch to the fields. What the land offers decides what is found first, and one choice closes another.
- **Water shapes a village**: fresh water, good soil and fish draw people to rivers and coasts, and a flood now and then is the price.
- **Islands, boats and a second village**: first a raft to fish further out, then a boat, then another island with other soil, other goods and other customs. They trade, marry and bring ideas home.

## Later

- **One AI per family**, for villages too large to give everybody one.
- **Open to visitors**: they follow "their" person or register a family name.
