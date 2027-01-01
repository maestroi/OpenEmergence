# Inventions: the design

Rule `inventions`, 0 in a new world. Written before the code, with the numbers
of a quick version in which an effect was simply switched on for everybody
from day 120 (seeds 1 to 12, 400 days, built-in brain, averages from day 300).

## What limits a village

| always on | food per person, `people_max` 60 | food per person, `people_max` 150 |
|---|---|---|
| nothing | 40.1 | 28.1 |
| one food more per harvest | 40.6 | 28.8 |
| manure: crops a quarter ahead | 40.9 | 27.8 |
| eating an eighth less | 41.5 | 29.0 |
| 15 fish a day | 40.1 | 27.7 |
| 30 fruit a day, summer and autumn | 40.7 | 27.9 |
| 600 food takes half the room | 45.8 | not measured |
| all of them | 47.4 | 32.7 |

Food is not what these villages lack: **room** is. The store is full for most
of the year, so more harvest is thrown away. Only what makes food keep or
take less room shows in "food per person". So three of the six give room
(drying, pits, and the hard bread of the ovens; with drying alone it was more
than half of the gain), and manure is
out: it did the least for its work, and more people starved with it (13 to 4
with 60 people, 58 to 39 with 150; one run each, so partly chance).

## The six

| invention | who thinks of it | what it gives | what it costs |
|---|---|---|---|
| crop rotation | farmer | one food more per harvest of somebody who knows it | a tick more work per harvest; nobody does it while the store is full |
| fish traps | fisher | fish without standing there, in winter too, half as much | wood, rots after 20 days; more than three traps share the same fish |
| drying racks | fisher, forager | dried food takes half the room | wood and work for every batch, four foods a person at most |
| grain pits | hauler, quarrier, builder | room for food outside the store | wood and digging every year; a food a day goes bad in each |
| fruit trees | forager | fruit every summer and autumn, for years | nothing for the first 40 days |
| better ovens | builder, toolmaker, hauler, quarrier | a home with an oven and somebody who knows it eats an eighth less, and hard bread keeps under its roof | stone to build, wood to burn |

## How one comes about

1. At midnight a grown-up with some days and a level in a job may get an idea
   from that job: more likely with a higher level, more intelligence, and when
   the invention answers what the village is short of. Every village leans its
   own way (from the seed), and a few inventions never come to it. The more
   the village has found, the rarer the next idea.
2. It is asked: try it or let it go; after a failure, try again or give up.
   Only in the daytime, at most one a tick, and only in a tick in which no job
   choice is due.
3. The trial stands on a square of the map. It takes an hour or two a day for
   some days and food, wood or stone from the store, only out of a well filled
   one. Each try makes the next more likely to work.
4. What works is in `Villager.Knows`, like the well: learned from somebody in
   the same job, from a parent, at school, or from a book.
5. Each effect is in the hands of who knows it: they harvest, set, dry, dig,
   plant or bake.
6. `villageProblem` and `trialMeans` (inventions.go) are the two places for
   the mayor.
