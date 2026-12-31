package sim

// The tick loop: GOAL.md L24 needs, L25 food, L26 actions the engine checks,
// L27 the events at which a Brain is asked, and movement one tile a tick
// along a path avoiding water and trees.

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Tick advances one tick and returns the feed events it produced.
//
// Order: needs move (hunger +1; energy -1 awake / +3 asleep; health -1 above
// hunger 90 or below energy 10 else +1 up to 100; death at 0 leaves a grave),
// bushes regrow 1 berry per 36 ticks, walkers take one step (an arrival ends
// the action -> ask), then the event asks: world start, 06:00/22:00, hunger
// passing 70, energy dropping below 20, and new adjacencies. The world spawns
// at 00:00 — inside GOAL.md L23's night — so its start is an event for
// everyone: the stub's night rule (GOAL.md L30) puts the village to sleep
// instead of leaving it idle with draining energy. A need (hunger >= 70,
// energy < 20) that outlives its action asks again while the villager is
// awake and idle, so nobody is stranded at energy 0 between events. At most
// MaxAsksPerTick asks per villager per tick bounds instant-action chains.
func (w *World) Tick() []Event {
	w.tick++
	w.burned = nil // goal-9 M8b: last tick's burns are spent, never saved
	w.yearsTick()
	if w.layoutOn() {
		w.clearTheWay()
	}
	w.fireTick()    // goal-9 M1: the fire burns and goes out, also with shifts off
	w.callHelpers() // goal-9 M4: the adults near a fire answer its call, every tick of it
	w.fireDay()     // goal-9 M5: fires come by themselves, once a day at the hour the dice picks
	// Goal-4 M1b (GOAL "Wood"): a stump grows back into a tree after 2 game
	// days (the tile was a tree all along — the stump only blocks chopping).
	// Goal-8 M1: with nature on, a due stump becomes a tree only where a
	// standing tree is within 2 squares; a lonely one is due again a day
	// later. The due stumps are collected first and every one is decided on
	// the forest as it was before this tick, then the map changes — so Go's
	// map order cannot matter. Without the rule the loop is what it was.
	if w.natureOn() {
		var due []int
		grow := make(map[int]bool, len(w.stumpAt))
		for i, regrow := range w.stumpAt {
			if regrow <= w.tick {
				due = append(due, i)
				grow[i] = w.treeNear(i)
			}
		}
		for _, i := range due {
			if _, sap := w.saplings[i]; sap {
				// goal-8 M2: a sapling is a tree in sapling_days, with or
				// without trees near it.
				delete(w.stumpAt, i)
				delete(w.saplings, i)
			} else if grow[i] {
				delete(w.stumpAt, i)
			} else {
				w.stumpAt[i] = w.tick + DayTicks
			}
		}
	} else {
		for i, regrow := range w.stumpAt {
			if regrow <= w.tick {
				delete(w.stumpAt, i)
				delete(w.saplings, i) // a sapling turned into a tree before the rule went off
			}
		}
	}
	// M6: decisions recorded during this tick (mixed into its state hash).
	n0 := len(w.decisions)
	var events []Event
	n := len(w.villagers)
	asks := make([]int, n)
	// M5 (GOAL.md "Model requests"): replies that landed while the world was
	// between ticks are applied here, at the tick they arrive, before the
	// tick's own needs and asks — the save records that tick, so replay stays
	// exact. A synchronous brain has no arrivals (the interface check fails).
	if ab, ok := w.brain.(AsyncBrain); ok {
		for _, a := range ab.Arrivals() {
			if i := w.villagerByName(a.Name); i >= 0 && !w.villagers[i].Dead {
				evs, _ := w.applyDecision(i, a.Decision, "decision")
				w.decisions[len(w.decisions)-1].Landed = true
				events = append(events, evs...)
			}
		}
	}
	if rb, ok := w.brain.(*replayBrain); ok {
		for _, d := range rb.landed() {
			if i := w.villagerByName(d.Villager); i >= 0 && !w.villagers[i].Dead {
				evs, _ := w.applyDecision(i, d.decision(), "decision")
				w.decisions[len(w.decisions)-1].Landed = true
				events = append(events, evs...)
			}
		}
	}
	// M2a (GOAL "How a person uses it"): a day plan that landed in the
	// background is held and announced at the tick it arrives, then its
	// steps run like any other plan; an invalid or failed plan ask triggers
	// a decision instead (GOAL "Day plan reply").
	if pb, ok := w.brain.(planAsyncBrain); ok {
		for _, a := range pb.PlanArrivals() {
			i := w.villagerByName(a.Name)
			if i < 0 || w.villagers[i].Dead {
				continue
			}
			// goal-3 GOAL outcome 9: every landed plan with its tick goes
			// into the save, invalid ones too — the replay re-runs this
			// handler, and the ask the invalid plan triggers holds the
			// same ask slot the live run held (M6 replay parity).
			sp := SavePlan{Tick: w.tick, Villager: a.Name, OK: a.OK}
			if a.OK {
				sp.Goal, sp.Steps, sp.Source = a.Plan.Goal, a.Plan.Steps, a.Plan.Source
			}
			w.planLog = append(w.planLog, sp)
			if a.OK && validPlan(a.Plan) {
				p := a.Plan
				if p.Source == "" {
					p.Source = "stub"
				}
				w.villagers[i].plan, w.villagers[i].planIdx = &p, 0
				w.villagers[i].modelFirst = false // a usable plan takes over the day again (M4b)
				ev := Event{Tick: w.tick, Villager: w.villagers[i].Name, Action: "plans", Reason: p.Goal, Source: p.Source}
				w.pushFeed(ev)
				events = append(events, ev)
				events = append(events, w.askMany(i, &asks, false)...)
			} else if asks[i] == 0 {
				// The day plan is unusable (M4b): a model brain's villager
				// stays model-first — the engine asks it for the next action
				// instead of letting the routine rules fill the day.
				w.villagers[i].modelFirst = w.modelBacked()
				evs, _, _ := w.askDecision(i, &asks)
				events = append(events, evs...)
			}
		}
	}
	pos := make([][2]int, n)
	wasSleeping := make([]bool, n) // M1b-2: a wake after 06:00 earns a day plan
	for i := range w.villagers {
		v := &w.villagers[i]
		pos[i] = [2]int{v.X, v.Y}
		wasSleeping[i] = v.Sleeping
		if v.Dead {
			continue
		}
		if v.Hunger < 100 {
			v.Hunger += w.appetite(i) // M3-pre: the registry's hunger per tick
			if v.Hunger > 100 {
				v.Hunger = 100
			}
		}
		if v.Sleeping {
			if v.Energy < 100 {
				// GOAL goal-4 "Buildings": a bed restores 4 energy a tick
				// instead of 3 — the villager's own house bed when it has one.
				rec := w.Rule("outside_energy_per_tick")
				if v.Home >= 0 && v.Home < len(w.buildings) {
					if hb := w.buildings[v.Home]; hb.Kind == "house" && hb.Done {
						rec = w.Rule("bed_energy_per_tick") + hb.made().sleep
					}
				}
				v.Energy += rec
				if v.Energy > 100 {
					v.Energy = 100
				}
			}
		} else if v.Energy > 0 {
			v.Energy--
		}
		if v.Hunger > HealthHungerAt || v.Energy < HealthEnergyAt {
			v.Health--
		} else if v.Health < 100 {
			v.Health++
		}
		old := v.Health > 0 && w.dueToDie(i)
		burnedText, isBurned := w.burned[i] // goal-9 M8b: the collapse killed them
		if v.Health <= 0 || old || isBurned {
			v.Health = 0
			v.Dead = true
			// M9 (T5's retained death-report leg, GOAL L9): the death line
			// names what the villager was doing, how far it was from food
			// and how much food was in store — captured before Action
			// becomes "grave" and before the carry goes back (the carry was
			// the villager's, not the village's store).
			wasAction := v.Action
			if wasAction == "" {
				wasAction = "idle"
			}
			storeFood := w.village.Food + w.village.Fish
			tilesFromFood := w.nearestFoodTiles(v.X, v.Y)
			v.Action = "grave"
			v.path = nil
			dieX, dieY := v.X, v.Y
			w.bury(i)
			// goal-5 M5a (GOAL outcome 6, compare's column): a starvation
			// death while the storehouse still held food is counted — before
			// the dead villager's carry goes back, so the carry is not the
			// village's store.
			if !old && v.Hunger > HealthHungerAt && w.village.Food+w.village.Fish > 0 {
				w.starvedInStore++
			}
			// Goal-4 M1c (GOAL "Buildings"/"Storehouse"): a villager's carried
			// materials go back to the village storehouse when they die — the
			// shared stock does not lose what a carrier was hauling, so a site
			// is never stranded by the death of its hauler. With the rule
			// `years` the household comes first.
			w.bequeath(i)
			w.village.Food += v.Carry
			w.village.Wood += v.CarryWood
			w.village.Stone += v.CarryStone
			w.village.Fish += v.CarryFish
			v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
			// M5 (GOAL outcome 6): a death stays listed — the record goes
			// into /api/state's deaths[] (the panel's death list) and the
			// feed says "Ana died: starved".
			cause := "exhausted"
			if old {
				cause = oldAge
			} else if v.Hunger > HealthHungerAt {
				cause = "starved"
			}
			if isBurned {
				cause = "fire"
			}
			w.deaths = append(w.deaths, Death{Name: v.Name, Tick: w.tick, Cause: cause, Age: max(0, w.Age(i))})
			// The feed/report line carries the cause plus the doing, the
			// tiles from food and the store (GOAL L9; the form the retired
			// G6M8 yardstick pinned); deaths[] keeps the bare cause for the
			// panel's `Name died: cause` list.
			de := Event{Tick: w.tick, Villager: v.Name, Action: "died",
				Reason: fmt.Sprintf("%s: was %s %d tiles from food, %d food in store", cause, wasAction, tilesFromFood, storeFood)}
			if isBurned {
				de.Reason = burnedText // goal-9 M8b: killed by the fire in the building
			}
			if w.yearsOn() {
				if last := w.farewell(i, cause); old {
					de.Reason = cause + ", " + last
				} else if last != "" { // the other causes keep their line
					w.say("%s was %s.", v.Name, last)
				}
			}
			w.pushFeed(de)
			events = append(events, de)
			w.noteDeath(i) // react.go: the close people hear of it
			w.lost(i)
			w.lastWellKnower(i) // goal-9 M12: the last who knew how to build a well
			w.writingIdea(i)    // writing: the first loss after the workshop
			// M4a: a death it saw — every living villager next to the dead
			// one remembers it.
			for j := range w.villagers {
				if j == i || w.villagers[j].Dead {
					continue
				}
				if abs(w.villagers[j].X-dieX)+abs(w.villagers[j].Y-dieY) == 1 {
					w.remember(j, Memory{Tick: w.tick, Kind: MemDeath, Text: "saw " + v.Name + " die", Other: v.Name, BushX: -1, BushY: -1})
				}
			}
			continue
		}
	}
	winter := w.winter()                            // years.go: nothing grows
	if !winter && w.tick%w.BushRegrowEvery() == 0 { // M3-pre: the berry_regrow_ticks rule, scale-divided
		cap := w.bushCap
		if cap <= 0 {
			cap = BushCapacity
		}
		for b := range w.bushes {
			if w.bushes[b].Berries < cap {
				w.bushes[b].Berries++
			}
		}
	}
	// Crops grow one tick per tick, twice as fast while it rains (GOAL.md
	// L9/L25: ripe in 288 dry ticks, 144 while it rains). Goal-8 M3: a root
	// tile grows like grain outside winter; in winter grain rests and roots
	// grow 1 every second tick, rain or not, counted from w.tick.
	richer := w.landOn() && w.extra(w.Rule("soil_growth"))
	for f := range w.field {
		tile := &w.field[f]
		if !tile.Planted || tile.Ripe() {
			continue
		}
		if winter {
			if !tile.Roots || w.tick%2 != 0 {
				continue
			}
			tile.Growth++
		} else {
			tile.Growth++
			if w.IsRaining() {
				tile.Growth++
			}
			if w.wellNear(tile.X, tile.Y, WellRange) && w.tick*w.Rule("well_growth")/100 > (w.tick-1)*w.Rule("well_growth")/100 {
				tile.Growth++ // goal-9 M11: the well's water, outside winter
			}
			if richer && w.goodSoil(tile.Y*w.size+tile.X) {
				tile.Growth++
			}
		}
		if tile.Growth > CropRipeTicks {
			tile.Growth = CropRipeTicks
		}
	}
	if w.shiftsOn() { // shift.go: a job for the day instead of an ask per step
		return w.endTick(w.shiftTick(events), n0)
	}
	tod := w.tick % DayTicks
	night := tod >= 132 || tod < 36      // 22:00 until 06:00 (GOAL "Routine")
	spawnEvent := w.tick == 1            // the world just spawned: 00:00, night
	planEvent := spawnEvent || tod == 36 // 06:00 (and the spawn): a day plan
	// Walkers take one step; arriving ends the move_to action.
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || len(v.path) == 0 {
			continue
		}
		w.walk(i)
		if len(v.path) == 0 {
			w.noteEmptyBush(i) // M4a: arriving next to an empty bush notes it
			if v.gatherIntent && w.adjacentBush(i) >= 0 {
				// M5 (GOAL outcome 6): the model's careless gather is one
				// decision — recorded at the ask, and the walk and the
				// picking belong to it: a walk ending beside a bush
				// holding berries completes the gather here, so a walk is
				// never a wasted cycle while the village hungers.
				w.execute(i, Decision{Action: "gather", Source: "model", Reason: "the model's gather"})
				de := Event{Tick: w.tick, Villager: v.Name, Action: "gather", Reason: "the model's gather, on arrival", Source: "model"}
				w.pushFeed(de)
				events = append(events, de)
			} else if v.gatherIntent && w.SafetyNet != nil && w.modelBacked() && v.Hunger >= w.SafetyNet.StarveH {
				// goal-5 M6b rung 2 (GOAL outcome 4): the net's gather walk
				// ended on a stripped bush — the villager stands down and
				// the next ask re-routes it through the net's full errand
				// order (a farmer back to the field, a forager to the next
				// reachable food) instead of looping stripped bushes.
				v.gatherIntent = false
				v.Action = "idle"
			}
			// The walk ended: a held plan goes back to its current step (an
			// arrival is not an ask event — GOAL "When the model is asked").
			// On a plan-event tick the clock re-plans below, so the old plan
			// is not continued into the new day. Only the plan flow runs a
			// step at this arrival, live and replay alike (M6): with the
			// day plan riding the save (T4), a replayed walker holds the
			// plan the live run held, so the plan alone owns the arrival —
			// a recorded decision without a plan belongs to the trigger
			// that recorded it (a need ask after the routine errand), and
			// consuming it here stole it from that trigger (Isla @224).
			if !planEvent && v.plan != nil {
				events = append(events, w.askMany(i, &asks, false)...)
			}
		}
	}
	// M1b-2 (GOAL "When the model is asked"): 06:00 wakes the sleepers and
	// asks a day plan; 22:00 is not an ask — the routine sleeps the night.
	if tod == 36 {
		for i := range w.villagers {
			if !w.villagers[i].Dead && w.villagers[i].Sleeping {
				w.villagers[i].Sleeping = false
				w.villagers[i].Action = "idle"
			}
		}
	}
	for i := range w.villagers {
		if w.villagers[i].Dead || asks[i] > 0 {
			continue
		}
		if planEvent {
			// A day plan at 06:00 (GOAL: at 06:00, or when a villager wakes
			// after it): the morning anchor — not spaced out (the spacing
			// rule governs the discretionary need/meeting asks, which are
			// gated from this plan's tick). A fresh plan from the new view,
			// the plan ask free.
			w.villagers[i].plan, w.villagers[i].planIdx = nil, -1
			events = append(events, w.askMany(i, &asks, false)...)
		}
	}
	// Another villager coming adjacent is a meeting (GOAL: next to a friend, a
	// rival, or a villager it hasn't met today — a decision), and a meeting for
	// both memories (M4a: "which villager it met"). A villager met today is not
	// asked again the same day; a friend or rival is.
	for i := range w.villagers {
		for j := i + 1; j < n; j++ {
			if w.villagers[i].Dead || w.villagers[j].Dead {
				continue
			}
			if !w.adjacent(i, j) || wasAdjacent(pos, i, j) {
				continue
			}
			w.remember(i, Memory{Tick: w.tick, Kind: MemMet, Text: "met " + w.villagers[j].Name, Other: w.villagers[j].Name, BushX: -1, BushY: -1})
			w.remember(j, Memory{Tick: w.tick, Kind: MemMet, Text: "met " + w.villagers[i].Name, Other: w.villagers[i].Name, BushX: -1, BushY: -1})
			met := w.metToday[i][j]
			w.metToday[i][j], w.metToday[j][i] = true, true
			if w.meetingWorth(i, j, met) && w.askReady(i) && asks[i] == 0 {
				events = append(events, w.askMany(i, &asks, true)...)
			}
			if w.meetingWorth(j, i, met) && w.askReady(j) && asks[j] == 0 {
				events = append(events, w.askMany(j, &asks, true)...)
			}
		}
	}
	// M1e (GOAL "Families and births", the meeting rule): housemates actually
	// meet daily — at 21:00 a villager with a finished house bed walks home
	// (the bed is in the house), so the house's residents share the evening
	// beside each other and the meeting ask fires: the talk scores climb
	// toward BirthScoreMin. The measured blocker this lifts: the house-1
	// residents topped out at 15/50 mutual while they scattered on food work,
	// and a scattered pair meets at most once a day (metToday). Gated above
	// the subsistence line (the sustain rework's gate, GOAL's birth number):
	// a food-bound village cannot spare its evenings — the ungated walk pulled
	// the house's residents off the last forage and the late run lost two more
	// hands (measured: 15 vs 17 survivors). Above the line the work the
	// evening asks for is affordable. Children sleep outside (GOAL) and never
	// walk home; a nap ends for the evening meet; a walker finishes its
	// current walk first; hunger at the health line keeps a hand home.
	if tod == 126 {
		alive := 0
		for i := range w.villagers {
			if !w.villagers[i].Dead {
				alive++
			}
		}
		if w.village.Food+w.village.Fish > 2*alive {
			for bi, b := range w.buildings {
				if b.Kind != "house" || !b.Done {
					continue
				}
				k := 0
				for i := range w.villagers {
					v := &w.villagers[i]
					if v.Dead || v.IsChild || v.Home != bi || len(v.path) > 0 || v.Hunger >= HealthHungerAt {
						continue
					}
					tx, ty := b.X+(k%2), b.Y+(k/2)
					if w.layoutOn() {
						ty = w.doorTile(b) / w.size
					}
					k++
					if v.X == tx && v.Y == ty {
						continue // already home
					}
					if p := w.pathFor(i, tx, ty); len(p) > 0 {
						v.path = p
						w.markFieldWalk(i, tx, ty)
						v.Action = "move_to"
						v.Sleeping = false
					}
				}
			}
		}
	}
	// M4b (GOAL outcome 5, "When the model is asked"): model-first ask
	// cadence — when a model brain's day plan was unusable or finished, the
	// villager holds no plan and the game asks the model for the next action
	// (a decision) instead of letting the routine rules fill the day. The
	// 6-tick spacing gates a live ask (askReady) like every trigger; a reply
	// still in flight is not asked again (async: the villager keeps its
	// action). A replay consumes its recorded model-first decision at the
	// tick it was recorded (M6 replay parity) — the recorded decision stands
	// in for the arrival the live run applied at that tick, so it does not
	// own the tick's ask slot.
	for i := range w.villagers {
		v := &w.villagers[i]
		rec := w.brainHasRecordedFor(v.Name)
		// T4: the model-first loop consumes a recorded decision only for a
		// model-backed live run (docModelRun != 2); a stub world's recorded
		// decision belongs to the trigger that recorded it (Isla @224).
		if !v.modelFirst && !(rec && w.docModelRun != 2) {
			continue
		}
		if v.Dead || v.Sleeping || v.plan != nil || len(v.path) > 0 || asks[i] > 0 || w.foodErrandWork(i) {
			continue // M3-pre: the errand's own work at a food source keeps the villager (foodErrandWork)
		}
		if ab, ok := w.brain.(AsyncBrain); ok && ab.Waiting(v.Name) {
			continue
		}
		if !w.askReady(i) && !rec {
			continue
		}
		events = append(events, w.askMany(i, &asks, true)...)
		if rec && !v.modelFirst {
			asks[i] = 0
		}
	}
	// M1b-1 (GOAL "Routine"): eating and sleeping happen without the model —
	// eat when hunger is above 70 and food is carried, sleep from 22:00
	// until 06:00 or when energy is below 15; afterwards the villager goes
	// back to its current plan step (routines never touch the plan). GOAL
	// L27: the model is asked at the events, "anything else is routine" —
	// so the routine covers the villagers no ask reached this tick (an ask
	// answered them; M1b-2's ask rules retire the overlapping edges). 06:00
	// wakes the sleepers whatever happened before. A walker finishes its
	// walk first (the M1a rhythm: the action ends, then the rest); a nap
	// ends at the next scheduled event, like M1a's energy-crossing sleep.
	// M1e (GOAL "Fish"/"Resources"/"Buildings", the ask-economy rework): the
	// village's stock above the subsistence line — GOAL's own birth number,
	// "the storehouse holds at least 2 food per villager" — is what makes
	// multi-tick work sustainable, and only in a village with hands to spare
	// (the errand gate's 15: the stock world and larger; a small mechanics
	// world keeps every hand on the forage and the meetings). Below the line,
	// work yields to the forage that feeds the village (the ledger's break-even
	// trap: a fisher pulled off the bushes loses more berries than his shore
	// commute banks — measured on seed 1) unless Economy.SustainMode opens a
	// gate around it (internal/sim/economy.go); above it, the work the ask
	// budget starts carries tick by tick.
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead {
			continue
		}
		if asks[i] > 0 {
			continue // this tick's ask owns the villager
		}
		if v.Hunger > HungerRoutineAt && (v.Carry > 0 || v.CarryFish > 0) && !w.SuppressRoutineEat(i) {
			// GOAL goal-4 "Fish": a fish eases hunger like a berry — the
			// routine meal takes carried fish too (execute eats fish first).
			events = append(events, w.routineAction(i, Decision{Action: "eat", Reason: "hunger above 70 with food carried"})...)
		} else if v.Hunger > HungerRoutineAt && v.Carry == 0 && v.CarryFish == 0 && w.nextToStorehouse(v.Y*w.size+v.X) && (w.village.Food > 0 || w.village.Fish > 0) {
			// GOAL goal-4 "Storehouse": routine eating takes food from the
			// storehouse when the villager is next to it and carries no food.
			// M3-pre: a material carrier eats from the store too (the meal
			// goes to hunger, not to the hands) — GOAL L29 owns the hungry.
			// M1 economy rework (GOAL "Fish"): a fish eases hunger like a
			// berry, so the storehouse's fish is food too — the meal takes
			// the food first and the fish once the food is gone, and a
			// fisher's deposited catch feeds the village instead of sitting
			// in a dead column.
			if w.village.Food > 0 {
				w.village.Food--
			} else {
				w.village.Fish--
			}
			v.Hunger -= w.Rule("eat_relief")
			if v.Hunger < 0 {
				v.Hunger = 0
			}
			v.Action = "eat"
			v.Sleeping = false
			ev := Event{Tick: w.tick, Villager: v.Name, Action: "eat", Reason: "storehouse food", Source: "routine"}
			w.pushFeed(ev)
			w.dayActions["eat"]++
			w.dayRoutines++
			w.classCounts["routine"]++
			events = append(events, ev)
		} else if w.errandIdle(i) {
			// M3a (GOAL "Stay alive"), M3-pre widened: hunger puts work down
			// and sends the villager to whichever food source it can reach
			// soonest — the routine layer's errand, for every hungry idle
			// villager past the routine line (the old band stopped at the
			// health line and at any day plan; GOAL L29 owns them all).
			// It leaves at the routine line, early enough to arrive.
			events = append(events, w.survivalErrand(i)...)
		} else if w.walkerStarving(i) {
			// M3-pre (GOAL L29): a starving walker re-decides — the pin that
			// froze walkers is gone. The path and the day plan go down for
			// the errand, and the survival order sends the villager to the
			// soonest food instead of finishing the old walk.
			v.path = nil
			v.plan, v.planIdx = nil, -1
			events = append(events, w.survivalErrand(i)...)
		}
		if v.Sleeping && (v.Hunger > HealthHungerAt || (!night && v.Energy >= EnergyWakeAt)) {
			// A daytime nap ends when energy has recovered (GOAL "When
			// the model is asked": "or when a villager wakes after 06:00:
			// a day plan"). A night's sleep holds until 06:00 — except a
			// starving villager, who wakes at night too and goes to eat
			// (GOAL M3a: "a starving one wakes up, also at night").
			v.Sleeping = false
			v.Action = "idle"
			if v.Hunger > HealthHungerAt && len(v.path) == 0 {
				events = append(events, w.survivalErrand(i)...)
			}
		}
		if w.goHomeOn() && !v.Sleeping && !w.isHomeWalk(i) && v.Energy >= 5 && (night || v.Energy < w.Rule("energy_routine_at")) && w.goHomeToSleep(i) {
			// Rule go_home (shifts off): turn for home before the routine
			// sleep drops the villager where it stands; the walk is taken
			// by the walkers loop next tick.
		} else if !v.Sleeping && len(v.path) == 0 && v.Hunger <= HealthHungerAt && (night || v.Energy < w.Rule("energy_routine_at")) {
			events = append(events, w.routineAction(i, Decision{Action: "sleep", Reason: "night or energy below 15"})...)
		}
		// M1e (GOAL counts work in ticks): a villager mid-way through multi-tick
		// work (fish 6, chop 4, quarry 6, build 1 work a tick) that no ask owned
		// this tick carries the work one more tick — the ask economy (at most 10
		// asks a villager a day, GOAL outcome 5) starts the work, the ticks carry
		// it, routine like eating and sleeping. The gate is Economy.SustainAllows
		// (internal/sim/economy.go): above the village's subsistence line work
		// outranks the forage; below it the mode gate decides (mode 0, the
		// committed default, keeps the work latent); the work ends when the
		// villager moves, sleeps, its hunger passes the routine meal line
		// (70 — the line the role routing works under), or the target is gone.
		if w.SustainAllows(i) && !v.Sleeping && v.workKind != "" && len(v.path) == 0 && v.Hunger <= HungerRoutineAt {
			events = append(events, w.sustainWork(i)...)
		}
	}
	// M1b-2 (GOAL L28): a villager that wakes after 06:00 — a day nap ended by
	// a routine meal or an applied action — earns a fresh day plan, the same as
	// the 06:00 clock ask. The 06:00 wake itself is the clock ask (planEvent)
	// and the night's sleep ends there, so this is the day wake only. A villager
	// already asked this tick keeps that ask (the 6-tick spacing governs).
	if tod > 36 && tod < 132 {
		for i := range w.villagers {
			v := &w.villagers[i]
			if v.Dead || !wasSleeping[i] || v.Sleeping || asks[i] > 0 || w.isHomeWalk(i) {
				continue // the evening walk home finishes before the day wake re-plans it
			}
			v.plan, v.planIdx = nil, -1
			events = append(events, w.askMany(i, &asks, false)...)
		}
	}
	// M1b-2 (GOAL "When the model is asked"): a need earns a decision — hunger
	// above 90, or health below 30 with no food carried. The ask rules gate it
	// (never twice within 6 ticks); the routine covers everything else.
	// goal-5 M6b rung 2: on a model-backed net world the need line widens to
	// the net's starving line — the rescue asks the starving every 6 ticks
	// from hunger 70, not at 90 (a corrected idle walk must not wait 20+
	// ticks for the next ask). Stub worlds and replays keep the need's line.
	needLine := NeedHungerAt
	if w.SafetyNet != nil && w.modelBacked() {
		needLine = w.SafetyNet.StarveH
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.Sleeping || asks[i] > 0 || len(v.path) > 0 || w.foodErrandWork(i) {
			continue // M3-pre: a villager mid the errand's fish work is not asked (it resets the cycle)
		}
		if !w.askReady(i) {
			continue
		}
		if v.Hunger > needLine || (v.Health < NeedHealthAt && v.Carry <= 0) {
			events = append(events, w.askMany(i, &asks, true)...)
		}
	}
	return w.endTick(events, n0)
}

// endTick closes a tick: the day's row and the day's turn at midnight, then the
// hash of the state and of the decisions recorded since n0.
func (w *World) endTick(events []Event, n0 int) []Event {
	if w.tick%DayTicks == 0 { // the day just ended: freeze its metrics row
		w.dayStats = append(w.dayStats, w.daySnapshot(w.tick/DayTicks-1))
		w.dayActions = make(map[string]int)
		w.dayWalked = 0
		w.dayStoneIn = 0
		w.daySaplings, w.dayRoots, w.dayEggs = 0, 0, 0 // goal-8 M6: the nature counters start fresh
		if w.layoutOn() {
			w.fadePaths()
		}
		// M2a: the day's source shares become the model panel's last-day
		// shares, and the counters start fresh for the new day.
		w.lastDaySrc = make(map[string]int, len(w.daySources))
		for k, v := range w.daySources {
			w.lastDaySrc[k] = v
		}
		w.daySources = make(map[string]int)
		w.lastDayRouts, w.dayRoutines = w.dayRoutines, 0
		for i := range w.metToday { // M1b-2: "met today" resets at the day's end
			for j := range w.metToday[i] {
				w.metToday[i][j] = false
			}
		}
		w.birthDay = 0 // goal-4 M1d: the day's birth count starts fresh
		if w.shiftsOn() {
			events = append(events, w.households()...)
		} else {
			events = append(events, w.dayTurnVillage()...) // goal-4 M1d: children grow, qualifying houses birth
		}
		w.henDay()          // goal-8 M4: the henhouses eat, lay and multiply at the day's turn
		w.childKnowledge()  // goal-9 M12: a child with a living parent who knows learns at midnight
		w.childWriting()    // writing: a child with a living parent who can write can write (school.go: slowly at home)
		w.workshopIdeaDue() // school: the idea of writing does not wait for ever past the first workshop
	}
	w.peopleTick()
	for _, ev := range w.keepLives() {
		w.pushFeed(ev)
		events = append(events, ev)
	}
	// M6: the per-tick state hash goes into the save, so a replay can report
	// the first tick where the state differs (GOAL.md L12/L18). It also covers
	// the decisions recorded this tick (PLAN M6 item: the hash covers the
	// decision log, so a tampered decision differs).
	st := w.StateHash()
	w.states = append(w.states, st)
	w.hashes = append(w.hashes, mixTickHash(st, decisionDigest(w.decisions[n0:])))
	return events
}

// askMany runs villager i's plan flow (wantDecision false) or asks one
// decision (true). The plan flow: a villager that holds a plan runs its
// current step (steps consume ask slots — a recorded decision is one Decide
// in a replay, so replay parity holds); a refused step is skipped, noted in
// the feed and answered by a decision at once (the one exception to the
// 6-tick spacing); a finished plan is cleared and answered by a decision; a
// villager with no plan asks a Planner for one (a plan ask records no
// decision and consumes no slot — its steps do). An invalid plan triggers a
// decision instead (GOAL "Day plan reply"). An applied eat, gather, plant or
// harvest ends instantly, so it chains into the next step; everything else
// waits for the next event. The ask count is bounded by MaxAsksPerTick.
//
// With an AsyncBrain (M5, GOAL.md "Model requests") the ask runs in the
// background: Decide returns immediately with an empty Decision, a villager
// whose reply is already in flight is not asked again, and nothing is
// recorded while the villager waits — it keeps its current action until the
// reply lands (Tick applies arrivals at the tick they arrive).
func (w *World) askMany(i int, asks *[]int, wantDecision bool) []Event {
	if wantDecision {
		// A need, meeting, finished-plan or failed-step decision: one action
		// (GOAL L29/L31). It does not chain — chaining over-harvests the bush
		// and still ends in a walk, and a single decision per trigger is what
		// the 6-tick spacing governs.
		evs, _, _ := w.askDecision(i, asks)
		return evs
	}
	var out []Event
	for {
		if (*asks)[i] >= MaxAsksPerTick {
			return out
		}
		v := &w.villagers[i]
		// A villager holding a plan runs its current step.
		if v.plan != nil && v.planIdx >= 0 && v.planIdx < len(v.plan.Steps) {
			step := v.plan.Steps[v.planIdx]
			(*asks)[i]++
			d := Decision{Action: step.Action, Target: step.Target, Reason: step.Why, Source: v.plan.Source}
			if rb, ok := w.brain.(*replayBrain); ok {
				rb.Decide(VillagerView{Name: v.Name}) // the recorded step is this one: not an answer to a later ask
			}
			evs, applied := w.applyDecision(i, d, "plan_step")
			out = append(out, evs...)
			if applied && d.Action != "move_to" && len(v.path) > 0 {
				return out // the step walks to its place first (errandTile) and runs on arrival
			}
			v.planIdx++
			if !applied {
				// The step is refused: skipped and noted in the feed (GOAL
				// "Day plan reply"), then a decision at once — a failed step
				// is the one exception to the 6-tick spacing (GOAL).
				w.pushFeed(Event{Tick: w.tick, Villager: v.Name, Action: "skipped " + step.Action, Reason: "refused by the engine", Source: v.plan.Source})
				if v.planIdx >= len(v.plan.Steps) {
					v.plan, v.planIdx = nil, -1
				}
				evs, _, _ := w.askDecision(i, asks)
				return append(out, evs...)
			}
			if v.planIdx >= len(v.plan.Steps) {
				// The plan is finished: cleared, and a decision (one action)
				// next — GOAL "When the model is asked": the plan is finished,
				// a decision. It does not chain into a fresh plan (a replay
				// hands the recorded decisions one ask at a time; M6 parity).
				// A step is finished (M4b): only a model brain's plan hands
				// the day over to decisions — read the source BEFORE clearing
				// the plan (nil deref otherwise).
				src := v.plan.Source
				v.plan, v.planIdx = nil, -1
				v.modelFirst = w.modelBacked() && src == "model"
				evs, _, _ := w.askDecision(i, asks)
				return append(out, evs...)
			}
			if d.Action != "eat" && d.Action != "gather" &&
				d.Action != "plant" && d.Action != "harvest" &&
				d.Action != "fish" && // goal-4 M1d-pre: fishing chains in a plan — six ticks of work give one fish (GOAL "Fish"), so a fisher's plan banks its fish ticks in one arrival instead of one fish per ask
				d.Action != "build" { // M1 economy rework: build chains in a plan like fishing — 1 work a tick (GOAL "Buildings"), and the food-bound village's site was stall-bound at one work per meeting; a chain banks the plan's work ticks at the trigger that finds the villager beside the ready site
				return out // move_to/sleep/talk/give/idle: the next event continues
			}
			continue // an instant step chains into the next one
		}
		// No plan: a Planner answers one (GOAL: a day plan at 06:00 or when
		// the villager wakes). The plan ask is free: it records no decision
		// and consumes no slot.
		if p, ok := w.brain.(Planner); ok {
			w.askCounts["plan"]++
			w.lastAsk[i] = w.tick
			got, err := p.Plan(w.view(i))
			if err == ErrPlanPending {
				// M2a: the plan ask runs in the background (serve);
				// record nothing and keep the current action until the
				// PlanArrival lands. The pending ask owns the villager
				// this tick (its ask slot), so the routine layer does
				// not turn a waiting villager into a routine action.
				(*asks)[i]++
				return out
			}
			if err == nil && validPlan(got) {
				if got.Source == "" {
					got.Source = "stub"
				}
				// T4 (GOAL Conventions "replay stays exact"): the synchronous
				// day plan rides the save with its tick, so a full-history
				// replay re-sets it where the live run set it instead of
				// rebuilding villagers without the plans they lived with.
				// A replay's own brain answers from the save and records
				// nothing.
				if !w.brainIsRecorded() {
					w.planLog = append(w.planLog, SavePlan{Tick: w.tick, Villager: v.Name, OK: true, Goal: got.Goal, Steps: got.Steps, Source: got.Source, Sync: true})
				}
				v.plan, v.planIdx = &got, 0
				v.modelFirst = false // a usable plan takes over the day again (M4b)
				ev := Event{Tick: w.tick, Villager: v.Name, Action: "plans", Reason: got.Goal, Source: got.Source}
				w.pushFeed(ev)
				out = append(out, ev) // the feed prints the morning plan line (GOAL: `Mira plans: ...`)
				continue
			}
			// An empty or invalid plan triggers a decision instead (GOAL).
			// M4b: a model brain's villager stays model-first until a usable
			// plan lands — the model, not routine, gets the next asks.
			v.modelFirst = w.modelBacked()
		}
		// No plan and no Planner (a replay, or a serve brain): a replay
		// drains the recorded run's plan flow in order — one decision per
		// step it ran plus the finished/refused-step decision — until its
		// brain withholds (nothing recorded this tick), reproducing the
		// run exactly (M6 replay parity). A live brain answers one action
		// per trigger (GOAL: a decision is one action), so its answer ends
		// the ask unless the action was instant (goal 2's rhythm: the
		// action ended, ask again; M5's blockingDelta test pins one ask).
		recorded := w.brainIsRecorded()
		limit := MaxAsksPerTick
		if recorded {
			limit = PlanStepsMax + 2
		}
		for {
			evs, got, instant := w.askDecision(i, asks)
			out = append(out, evs...)
			if !got || (*asks)[i] >= limit {
				return out
			}
			if !instant && !recorded {
				return out
			}
		}
	}
}

// askDecision asks the Brain for one action and records it (GOAL: a decision
// is one action, as in goal 2). It is the ask behind a meeting, a need, a
// failed step, a finished plan or an invalid plan; the trigger-level asks are
// spaced 6 ticks apart (askReady), this plan-flow consequence is not. It
// reports whether a decision was obtained (false when the answer is withheld —
// the replay brain withholds, an async reply is pending — so the villager
// keeps its current action) and whether an instant action (eat, gather, plant,
// harvest) was applied. The no-plan/no-Planner path chains while a decision
// comes, consuming every recorded decision in order (M6 replay parity); the
// need/meeting/finished path chains while an instant action lands (goal 2's
// rhythm: the action ended, ask again), so a decision resolves a need in one
// trigger instead of stranding the villager until the next 6-tick window.
func (w *World) askDecision(i int, asks *[]int) ([]Event, bool, bool) {
	v := &w.villagers[i]
	(*asks)[i]++
	w.askCounts["decision"]++
	w.lastAsk[i] = w.tick
	d := Decision{Action: "idle", Reason: "no brain"}
	if w.brain != nil {
		if ab, ok := w.brain.(AsyncBrain); ok {
			if ab.Waiting(v.Name) {
				return nil, false, false // reply in flight: keep the current action
			}
			got, err := ab.Decide(w.view(i))
			if err != nil || got.Action == "" {
				return nil, false, false // pending: the background ask is in flight
			}
			d = got
		} else {
			got, err := w.brain.Decide(w.view(i))
			if err != nil {
				// A withheld answer (the replay brain: nothing recorded
				// for this villager this tick) keeps the current action,
				// exactly the pending async ask above — M6 serve-save
				// parity.
				return nil, false, false
			}
			if got.Action != "" {
				d = got
			}
		}
	}
	evs, applied := w.applyDecision(i, d, "decision")
	instant := applied && (d.Action == "eat" || d.Action == "gather" ||
		d.Action == "plant" || d.Action == "harvest")
	return evs, true, instant
}

// brainHasRecordedFor reports whether the world's brain holds an unanswered
// recorded decision for that villager (a replay's). Only such a brain is asked
// at an arrival — the recorded run's plan flow ran a step there, and the
// arrival consumes it (M6); GOAL's ask events never include a bare arrival.
func (w *World) brainHasRecordedFor(name string) bool {
	ra, ok := w.brain.(recordedAnswers)
	return ok && ra.hasRecordedFor(name)
}

// modelBacked reports whether the world's brain asks the model (M4b): a
// model-first villager (unusable or finished day plan) keeps the model — not
// the routine rules — on the next asks. The stub is not model-backed, so its
// ≤80 asks/day budget is untouched.
func (w *World) modelBacked() bool {
	mb, ok := w.brain.(interface{ ModelBacked() bool })
	return ok && mb.ModelBacked()
}

// brainIsRecorded reports whether the world's brain holds recorded decisions
// (a replay's), whose plan flow the no-plan ask path drains in order (M6
// parity). A live brain asks one action per trigger.
func (w *World) brainIsRecorded() bool {
	_, ok := w.brain.(recordedAnswers)
	return ok
}

// routineAction carries one routine action out (M1b-1, GOAL "Routine"): the
// engine performs it without asking the model, the feed marks it "(routine)"
// and the routine class counts it. It is not a decision, so the save records
// none — a replay re-runs the routine itself from the same state.
func (w *World) routineAction(i int, d Decision) []Event {
	if !w.execute(i, d) {
		return nil // a routine that cannot happen is not an action
	}
	v := &w.villagers[i]
	ev := Event{Tick: w.tick, Villager: v.Name, Action: d.Action, Reason: d.Reason, Source: "routine"}
	w.pushFeed(ev)
	w.dayActions[d.Action]++
	w.dayRoutines++
	w.classCounts["routine"]++
	return []Event{ev}
}

// sustainWork advances one work tick for a villager still at its work (M1e,
// GOAL "Fish"/"Resources"/"Buildings": work is counted in ticks — 6 fish ticks
// give 1 fish, 4 chop ticks 2 wood, 6 quarry ticks 1 stone, build adds 1 work a
// tick). The ask started the work; the quiet ticks carry it, marked routine.
// A refusal means the target is gone (tree felled, rock spent, site done): the
// work state clears and the next event asks again.
func (w *World) sustainWork(i int) []Event {
	v := &w.villagers[i]
	kind := v.workKind
	w.finishKind = ""
	evs := w.routineAction(i, Decision{Action: kind, Reason: "the work continues"})
	if len(evs) == 0 {
		v.workKind, v.workTile = "", -1
		return nil
	}
	if w.finishKind != "" { // a build completed on this tick (GOAL "Buildings")
		evs[len(evs)-1].Reason = w.finishKind + " finished"
		w.finishKind = ""
	}
	return evs
}

// pushFeed appends one feed event and trims the feed to its last 50 (the
// same trim applyDecision gives recorded decisions).
func (w *World) pushFeed(ev Event) {
	w.feed = append(w.feed, ev)
	if len(w.feed) <= 50 {
		return
	}
	// Everyday lines go first: up to 25 news lines stay, however old.
	drop, news := -1, 0
	for i, e := range w.feed {
		if isNews(e) {
			news++
		} else if drop < 0 {
			drop = i
		}
	}
	if drop < 0 || news > 25 {
		drop = slices.IndexFunc(w.feed, isNews)
	}
	w.feed = slices.Delete(w.feed, drop, drop+1)
}

func isNews(e Event) bool {
	return e.Villager == villageVoice || e.Action == "birth" || e.Action == "couple" || e.Action == "died" || strings.HasSuffix(e.Reason, " finished")
}

// applyDecision carries one decided action out: the engine checks it
// (execute), the feed and the save record it at the current tick with its
// source, the metrics count the source (M5, GOAL outcome 5) and the action's
// class (M1a: plan_step/decision, or fallback when the source says so —
// GOAL outcome 2). It reports the feed event and whether the action was
// possible. Both askMany (a synchronous reply) and Tick (a landed background
// reply) go through here, so a decision is recorded exactly the same way
// wherever it came from.
func (w *World) applyDecision(i int, d Decision, class string) ([]Event, bool) {
	// goal-5 M6b rung 2 (GOAL outcome 4): the safety net is the one choice
	// the rules may correct — a model-sourced idle for a villager that needs
	// food is routed to food it can reach; every other decision stands. A
	// recorded brain (a replay) keeps its recorded decisions (M6 parity).
	// A model that failed to answer (the fallback's idle) starves it as surely.
	if w.SafetyNet != nil && class == "decision" && byModel(d) && d.Action == "idle" && !w.brainIsRecorded() {
		if c, ok := w.netCorrect(i, d); ok {
			d = c
		}
	}
	v := &w.villagers[i]
	w.finishKind = "" // only this action's completion is reported below
	// Goal-4 M1d-pre (GOAL "Jobs"): a decision that names a job routes it onto
	// the villager — the naming is the decision's content, so it holds even
	// when the action itself is refused. A child never works and an unknown
	// name is refused (the job stays what it was).
	if d.Job != "" && validJob(d.Job) && !v.IsChild {
		v.Job = d.Job
	}
	applied := w.execute(i, d)
	// M4c: a refused gather says why on the feed — "bush empty" is the
	// failure outcome 4's comparison counts (GOAL.md: gathers that fail
	// on an empty bush). The saved decision keeps the brain's reason.
	reason := d.Reason
	if !applied && d.Action == "gather" {
		reason += w.gatherRefusal(i)
	}
	// Goal-4 M1c: a refused proposal says why (GOAL "Buildings": the refusal
	// carries a reason; M6's feed gate reads it).
	if !applied && d.Action == "propose" && w.proposeRefusal != "" {
		if reason != "" {
			reason += ", "
		}
		reason += w.proposeRefusal
	}
	// goal-4 M1c: a building that finished on this action carries the
	// decision's own feed line as "<kind> finished" (GOAL "Buildings": the
	// feed shows the house rise) — one event, one counted action.
	if w.finishKind != "" {
		reason = w.finishKind + " finished"
	}
	ev := Event{Tick: w.tick, Villager: v.Name, Action: d.Action, Reason: reason, Source: d.Source}
	w.feed = append(w.feed, ev)
	if len(w.feed) > 50 {
		w.feed = w.feed[len(w.feed)-50:]
	}
	// Every decision with its tick goes into the save (GOAL.md L32: a
	// replay never needs the model).
	w.decisions = append(w.decisions, SaveDecision{
		Tick: w.tick, Villager: v.Name, Action: d.Action,
		Target: d.Target, Say: d.Say, Reason: d.Reason, Source: d.Source,
		Job: d.Job, // goal-4 M1d-pre: the named job rides the save (GOAL "Conventions")
	})
	v.recent = append(v.recent, RecentDecision{Tick: w.tick, Action: d.Action, Target: d.Target, Say: d.Say, Reason: d.Reason})
	if len(v.recent) > 10 {
		v.recent = v.recent[len(v.recent)-10:]
	}
	w.dayActions[d.Action]++ // the metrics count every decided action
	w.countSource(d.Source)
	w.countClass(d, class)
	return []Event{ev}, applied
}

// countClass tallies one recorded decision's action class (M1a, GOAL
// outcome 2). A fallback decision is the fallback class whatever step asked
// it; the rest keep the class the engine gave them (plan_step/decision;
// routine arrives with M1b's routine rules).
func (w *World) countClass(d Decision, class string) {
	if d.Source == "fallback" {
		class = "fallback"
	}
	w.classCounts[class]++
}

// villagerByName finds a villager's index by its (unique) spawn name; -1
// when no villager carries it.
func (w *World) villagerByName(name string) int {
	for i := range w.villagers {
		if w.villagers[i].Name == name {
			return i
		}
	}
	return -1
}

// execute applies a decision and reports whether it was possible. The engine
// refuses impossible actions (GOAL.md L26: gathering from an empty bush,
// eating with nothing carried); a refusal leaves the villager idle.
func (w *World) execute(i int, d Decision) bool {
	v := &w.villagers[i]
	if d.Action != "move_to" {
		v.path = nil
	}
	if d.Action != "gather" {
		v.gatherIntent = false // a new decision supersedes a walk's gather intent
	}
	if d.Action != "fish" {
		v.fishWork = 0 // banked fish ticks belong to the current fishing spot
	}
	if d.Action != "write" && d.Action != "read" && (v.workKind == "write" || v.workKind == "read") {
		v.workKind, v.workTile = "", -1 // the book in hand is put down; the ticks banked stay
	}
	if byModel(d) {
		if x, y, ok := w.errandTile(i, d); ok {
			if path := w.pathFor(i, x, y); len(path) > 0 {
				v.path = path
				w.markFieldWalk(i, x, y)
				v.gatherIntent = d.Action == "gather"
				v.Action = "move_to"
				v.Sleeping = false
				v.workKind, v.workTile = "", -1
				return true
			}
		}
	}
	switch d.Action {
	case "eat":
		// GOAL goal-4 "Fish": a fish eases hunger like a berry — the meal
		// takes carried fish first, then any other carried food.
		if v.Carry <= 0 && v.CarryFish > 0 {
			v.CarryFish--
		} else if v.Carry > 0 {
			v.Carry--
		} else {
			v.Action = "idle"
			return false
		}
		v.Hunger -= w.Rule("eat_relief")
		if v.Hunger < 0 {
			v.Hunger = 0
		}
		v.Action = "eat"
		v.Sleeping = false
		// M4a: a meal is remembered ("what it ate").
		w.remember(i, Memory{Tick: w.tick, Kind: MemAte, Text: "ate food", BushX: -1, BushY: -1})
		return true
	case "gather":
		bi := w.adjacentBush(i)
		if bi < 0 {
			// A model's gather away from a bush walked there above
			// (errandTile). The stub keeps goal-2's refusal — its
			// empty-bush probe is outcome 4's comparison.
			v.gatherIntent = false
			w.noteEmptyBush(i) // M4a: the bush it reached for is empty
			v.Action = "idle"
			return false
		}
		w.bushes[bi].Berries--
		v.gatherIntent = false
		if v.carryTotal() < w.Rule("carry_cap") {
			v.Carry++
		}
		// A model is asked a few times a day, the stub at every berry: one
		// berry (30 ticks of hunger) an answer starves it beside a full bush,
		// so its gather fills up to 3 berries. More strips the bush for the
		// next villager: at 5 a careless model starves the village (G3M5).
		for byModel(d) && w.bushes[bi].Berries > 0 && v.Carry < 3 && v.carryTotal() < w.Rule("carry_cap") {
			w.bushes[bi].Berries--
			v.Carry++
		}
		v.Action = "gather"
		v.Sleeping = false
		if w.bushes[bi].Berries == 0 {
			w.noteBerriesTaken(bi, i) // M4a/M4b: walkers to this bush remember the theft and score it −10
		}
		return true
	case "sleep":
		v.Sleeping = true
		v.Action = "sleep"
		return true
	case "talk":
		ai := w.adjacentVillager(i)
		if ai < 0 {
			v.Action = "idle"
			return false
		}
		v.Action = "talk"
		v.Sleeping = false
		// M4a: the speech is remembered by speaker and listener ("which
		// villager it met and what they said").
		w.remember(i, Memory{Tick: w.tick, Kind: MemTalked, Text: "told " + w.villagers[ai].Name + ": " + d.Say, Other: w.villagers[ai].Name, BushX: -1, BushY: -1})
		w.remember(ai, Memory{Tick: w.tick, Kind: MemTalked, Text: "heard " + v.Name + ": " + d.Say, Other: v.Name, BushX: -1, BushY: -1})
		w.noteTalk(i, ai) // M4b: talking is +5 for both
		return true
	case "give":
		// M4c (GOAL.md "Relationships"): hand 1 carried food or berry to an
		// adjacent villager. Nothing carried, no one adjacent or a full
		// receiver: refused. The receiver's +15 and "received food" memory
		// go through noteFoodReceived (M4b's hook).
		if v.Carry <= 0 {
			v.Action = "idle"
			return false
		}
		ai := w.adjacentVillager(i)
		if ai < 0 || w.villagers[ai].carryTotal() >= w.Rule("carry_cap") {
			v.Action = "idle"
			return false
		}
		v.Carry--
		w.villagers[ai].Carry++
		v.Action = "give"
		v.Sleeping = false
		w.noteFoodReceived(ai, v.Name)
		return true
	case "plant":
		fi := w.fieldAt(v.X, v.Y)
		if fi < 0 || w.field[fi].Planted {
			v.Action = "idle" // not on the field, or the tile is taken
			return false
		}
		w.field[fi].Planted = true
		w.field[fi].Growth = 0
		w.field[fi].Roots = w.rootsNow() // goal-8 M3: roots late in autumn and in winter
		w.rootsPlanted(fi)               // goal-8 M7: the feed tells of the first winter roots
		v.Action = "plant"
		v.Sleeping = false
		return true
	case "harvest":
		fi := w.fieldAt(v.X, v.Y)
		if fi < 0 || !w.field[fi].Ripe() || v.carryTotal() >= w.Rule("carry_cap") {
			v.Action = "idle" // not ripe, not on the field, or hands full
			return false
		}
		w.takeToolIfBesideStore(i)    // goal-7 M4: a toolless farmer beside a store takes one
		add := w.Rule("harvest_food") // M3-pre: the registry's crop yield
		if w.field[fi].Roots {
			add = w.Rule("root_food") // goal-8 M3: a root tile gives root_food
			w.dayRoots++              // goal-8 M6: the metrics row carries the day's root harvests
		}
		if v.carryTotal()+add > w.Rule("carry_cap") {
			add = w.Rule("carry_cap") - v.carryTotal()
		}
		v.Carry += add
		w.field[fi].Planted = false // the tile is bare again
		w.field[fi].Growth = 0
		w.field[fi].Roots = false // a bare square holds no crop (goal-8 M3)
		w.wearTool(i, 1)          // one harvest is one use (GOAL "Tools")
		if v.Tool > 0 {
			// farming has no longer work to speed up: a farmer with a tool
			// plants the square again in the same tick as the harvest
			w.field[fi].Planted = true
			w.field[fi].Growth = 0
			w.field[fi].Roots = w.rootsNow() // goal-8 M3: the right crop for the season
			w.rootsPlanted(fi)               // goal-8 M7
		}
		v.Action = "harvest"
		v.Sleeping = false
		return true
	case "chop":
		// GOAL goal-4 "Wood": 4 ticks of work on one adjacent tree give 2
		// wood and leave a stump that grows back after 2 game days.
		ti := w.adjacentTree(v.Y*w.size + v.X)
		if ti < 0 || v.carryTotal()+w.Rule("chop_wood") > w.Rule("carry_cap") {
			v.Action = "idle" // no tree next to it, or the wood would overflow
			return false
		}
		w.takeToolIfBesideStore(i) // goal-7 M4: a toolless woodcutter beside a store takes one
		w.treeWork[ti] += w.effort(i)
		v.Action = "chop"
		v.Sleeping = false
		v.workKind, v.workTile = "chop", ti // M1e: the work continues tick by tick at the tree
		if w.treeWork[ti] >= w.Rule("chop_work") {
			delete(w.treeWork, ti)
			v.CarryWood += w.Rule("chop_wood")
			regrow := w.Rule("stump_regrow_days")
			if w.natureOn() {
				regrow = w.Rule("tree_days") // goal-8 M1: the forest grows back slowly
			}
			w.stumpAt[ti] = w.tick + regrow*DayTicks
			v.workKind, v.workTile = "", -1
			w.wearTool(i, 1) // one finished tree is one use (GOAL "Tools")
		}
		return true
	case "plant_tree":
		// goal-8 M2: a woodcutter plants a sapling where a tree fell —
		// plant_work ticks on the stump (its treeWork is free while it is a
		// stump) give a sapling that stumpAt makes a tree in sapling_days.
		// Planting needs nothing in hand and works with full hands.
		if !w.natureOn() {
			v.Action = "idle"
			return false
		}
		ti := w.adjacentStumpToPlant(v.Y*w.size + v.X)
		if ti < 0 {
			v.Action = "idle"
			return false
		}
		w.treeWork[ti] += w.effort(i)
		v.Action = "plant_tree"
		v.Sleeping = false
		v.workKind, v.workTile = "plant_tree", ti
		if w.treeWork[ti] >= w.Rule("plant_work") {
			delete(w.treeWork, ti)
			w.saplings[ti] = true
			w.daySaplings++ // goal-8 M6: the metrics row carries the day's saplings
			if len(w.saplings) == 1 {
				w.say("The first sapling is planted.") // goal-8 M7: "first" is read from the world
			}
			w.stumpAt[ti] = w.tick + w.Rule("sapling_days")*DayTicks
			v.workKind, v.workTile = "", -1
		}
		return true
	case "quarry":
		// GOAL goal-4 "Stone": 6 ticks of work on one adjacent rock tile
		// give 1 stone; the tile holds 10 stone, then becomes grass.
		ri := w.adjacentRock(v.Y*w.size + v.X)
		if ri < 0 {
			// goal-7 M1 (GOAL "Quarry pit"): with no rock beside it, the
			// pit's door gives stone — every pit_work ticks one stone and
			// the pit never runs out (Building.Dug, town.go).
			bi := w.pitDoor(v.X, v.Y)
			if bi < 0 || v.carryTotal()+1 > w.Rule("carry_cap") {
				v.Action = "idle"
				return false
			}
			b := &w.buildings[bi]
			w.takeToolIfBesideStore(i) // goal-7 M4: a toolless quarrier beside a store takes one
			b.Dug += w.effort(i)
			v.Action = "quarry"
			v.Sleeping = false
			v.workKind, v.workTile = "quarry", -1
			if b.Dug >= w.pitWork(b) {
				b.Dug = 0
				v.CarryStone++
				v.workKind, v.workTile = "", -1
				w.wearTool(i, 1) // one finished stone is one use (GOAL "Tools")
			}
			return true
		}
		if v.carryTotal()+1 > w.Rule("carry_cap") {
			v.Action = "idle"
			return false
		}
		w.takeToolIfBesideStore(i)
		w.rockWork[ri] += w.effort(i)
		v.Action = "quarry"
		v.Sleeping = false
		v.workKind, v.workTile = "quarry", ri // M1e: the work continues tick by tick at the rock tile
		if w.rockWork[ri] >= w.Rule("quarry_work") {
			delete(w.rockWork, ri)
			v.CarryStone++
			w.rockAt[ri]--
			if w.rockAt[ri] <= 0 {
				delete(w.rockAt, ri) // the tile is grass again
			}
			v.workKind, v.workTile = "", -1
			w.wearTool(i, 1) // one finished stone is one use (GOAL "Tools")
		}
		return true
	case "fish":
		// GOAL goal-4 "Fish": from a tile next to water, 6 ticks give 1
		// fish — 4 within 5 tiles of a fishing hut (M1c builds them).
		if !w.nextToWater(v.Y*w.size+v.X) || v.carryTotal()+1 > w.Rule("carry_cap") {
			v.Action = "idle"
			return false
		}
		need := w.Rule("fish_work")
		if w.nearFishingHut(v.Y*w.size + v.X) {
			need = w.Rule("fish_work_hut")
		}
		if w.winter() {
			need *= w.Rule("winter_fish")
		}
		v.fishWork++
		v.Action = "fish"
		v.Sleeping = false
		v.workKind, v.workTile = "fish", -1 // M1e: the work continues tick by tick at the shore
		if v.fishWork >= need {
			v.fishWork = 0
			v.CarryFish += min(w.Rule("catch_fish"), w.Rule("carry_cap")-v.carryTotal()) // the shore-stay fisher banks the next fish tick by tick (workKind stands)
		}
		return true
	case "deposit":
		// GOAL goal-4 "Storehouse": carried items go into an adjacent
		// storehouse; a deposit that does not fit the village capacity (the
		// sum of its storehouses, 300 items each — rules/thriving.json, T3a) is refused.
		if !w.nextToStorehouse(v.Y*w.size+v.X) || v.carryTotal() == 0 || v.carryTotal() > w.villageFree() {
			v.Action = "idle"
			return false
		}
		w.village.Food += v.Carry
		w.village.Wood += v.CarryWood
		w.village.Stone += v.CarryStone
		w.village.Fish += v.CarryFish
		w.dayStoneIn += v.CarryStone // goal-7 M6: the metrics row carries the stone brought in
		v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
		v.Action = "deposit"
		v.Sleeping = false
		return true
	case "take":
		// GOAL goal-4 "Storehouse": take up to 10 from an adjacent
		// storehouse — haul-first (M1c): what the village's open sites
		// still need goes to the carrier before food, so the storehouse's
		// materials reach the sites without new chop/quarry trips.
		if !w.nextToStorehouse(v.Y*w.size + v.X) {
			v.Action = "idle"
			return false
		}
		n := w.Rule("carry_cap") - v.carryTotal()
		if n <= 0 {
			v.Action = "idle"
			return false
		}
		needWood, needStone := 0, 0
		for _, si := range w.openSites() {
			needWood += w.buildings[si].WoodNeed
			needStone += w.buildings[si].StoneNeed
		}
		tw := 0
		if d := needWood - v.CarryWood; d > 0 {
			tw = d
			if tw > n {
				tw = n
			}
			if tw > w.village.Wood {
				tw = w.village.Wood
			}
		}
		ts := 0
		if d := needStone - v.CarryStone; d > 0 {
			ts = d
			if ts > n-tw {
				ts = n - tw
			}
			if ts > w.village.Stone {
				ts = w.village.Stone
			}
		}
		tf := n - tw - ts
		if Economy.TakeMatOnly {
			// M1 (NOTES 2026-12-22, sixteenth session shape (4)): a
			// construction take hauls only what the open sites still need —
			// the food ride drained the pantry on small sites (the measured
			// take→deposit revolving door's late form).
			tf = 0
		}
		if tf > w.village.Food {
			tf = w.village.Food
		}
		if tw+ts+tf <= 0 {
			v.Action = "idle"
			return false
		}
		w.village.Wood -= tw
		w.village.Stone -= ts
		w.village.Food -= tf
		v.CarryWood += tw
		v.CarryStone += ts
		v.Carry += tf
		v.Action = "take"
		v.Sleeping = false
		return true
	case "propose":
		// GOAL goal-4 "Buildings": propose (a building type and a tile)
		// opens a construction site under the placement rules, and is
		// refused with a reason when they do not hold (the feed carries
		// the reason — w.proposeRefusal, applied by applyDecision).
		kind, px, py, ok := parsePropose(d.Target)
		w.proposeRefusal = ""
		if !ok {
			w.proposeRefusal = "unknown building kind"
			v.Action = "idle"
			return false
		}
		if r := w.proposeReason(kind, px, py); r != "" {
			w.proposeRefusal = r
			v.Action = "idle"
			return false
		}
		spec := w.specFor(kind)
		b := Building{Kind: kind, X: px, Y: py, WoodNeed: spec.wood, StoneNeed: spec.stone, Sized: w.sizesOn()}
		if w.layoutOn() {
			b.Why = w.rate(kind)(px, py).why
		}
		w.buildings = append(w.buildings, b)
		w.clearStoneUnder(b)
		w.clearTheWay() // nothing is in it without the rule
		v.Action = "propose"
		v.Sleeping = false
		return true
	case "deliver":
		// GOAL goal-4 "Buildings": a builder delivers materials from what
		// it carries to the site it stands next to.
		si := w.siteAdjacentTo(v.Y*w.size + v.X)
		if si < 0 {
			v.Action = "idle"
			return false
		}
		b := &w.buildings[si]
		mw, ms := b.WoodNeed, b.StoneNeed
		if mw > v.CarryWood {
			mw = v.CarryWood
		}
		if ms > v.CarryStone {
			ms = v.CarryStone
		}
		if mw == 0 && ms == 0 {
			v.Action = "idle"
			return false // nothing carried that the site still needs
		}
		b.WoodNeed -= mw
		b.StoneNeed -= ms
		v.CarryWood -= mw
		v.CarryStone -= ms
		if b.Kind == "archive" { // writing: delivering to the archive is working on it
			w.archiveBuildTick(i, si)
		}
		v.Action = "deliver"
		v.Sleeping = false
		return true
	case "build":
		// GOAL goal-4 "Buildings": once all materials are there, build
		// adds 1 work a tick; the building is done when its work is
		// complete — the house's beds go to the sleep-outside villagers
		// and the farm plot adds its 8 field tiles.
		si := w.siteAdjacentTo(v.Y*w.size + v.X)
		if si < 0 {
			v.Action = "idle"
			return false
		}
		b := &w.buildings[si]
		if b.WoodNeed+b.StoneNeed > 0 {
			v.Action = "idle"
			return false // materials missing
		}
		w.takeToolIfBesideStore(i) // goal-7 M4: a toolless builder beside a store takes one
		before := b.Work
		b.Work += w.effort(i)
		w.wearTool(i, b.Work/4-before/4) // every 4 work of building is one use (GOAL "Tools")
		if b.Kind == "well" {            // goal-9 M12: knowledge lives in people
			w.wellBuildTick(i, si)
		}
		if b.Kind == "archive" { // writing: can-write passes on the site, like the well
			w.archiveBuildTick(i, si)
		}
		v.Action = "build"
		v.Sleeping = false
		v.workKind, v.workTile = "build", si // M1e: the work continues tick by tick at the site
		if b.Work >= w.workFor(*b) {
			v.workKind, v.workTile = "", -1
			if b.Task != "" {
				w.finishTask(si)
				return true
			}
			b.Done = true
			if b.Kind == "workshop" && w.workshopDone == 0 { // school: the first workshop's finish starts the idea's deadline
				w.workshopDone = w.tick
			}
			if b.Kind == "archive" && b.WriterBuilt { // writing: everyone who built on the site learns, even those who built before the writer arrived
				for j := range w.villagers {
					if !w.villagers[j].Dead && !w.villagers[j].IsChild && w.villagers[j].ArchiveBuilt > 0 {
						w.villagers[j].CanWrite = true
					}
				}
			}
			if b.Kind == "school" { // school: the feed says when the school opens
				w.say("The school is open.")
			}
			if b.Kind == "henhouse" { // goal-8 M4: a finished henhouse starts with 2 hens
				b.Hens = 2
				houses := 0 // goal-8 M7: the feed tells of the first henhouse
				for _, hb := range w.buildings {
					if hb.Kind == "henhouse" {
						houses++
					}
				}
				if houses == 1 {
					w.say("The first henhouse is finished.")
				}
			}
			// applyDecision carries this decision's feed line as "<kind>
			// finished" (one event, one counted action — GOAL "Buildings").
			w.finishKind = b.Kind
			if b.Kind == "quarry_pit" { // goal-7 M7: the feed tells of the big moments
				pits := 0
				for _, pb := range w.buildings {
					if pb.Kind == "quarry_pit" && pb.Done {
						pits++
					}
				}
				if pits == 1 {
					w.say("The quarry pit is finished.")
				}
			}
			if b.Kind == "house" {
				w.assignBeds(si)
			}
			if b.Kind == "farm_plot" {
				w.addPlotTiles(si)
			}
		}
		return true
	case "toolmake":
		// goal-7 M3 (GOAL "Tools"): the toolmaker works at the workshop's
		// door — every tool_work ticks one tool, made from the materials in
		// hand (Building.Dug, town.go); the tool is in the store.
		bi := w.workshopDoor(v.X, v.Y)
		if bi < 0 {
			v.Action = "idle"
			return false
		}
		b := &w.buildings[bi]
		b.Dug++
		v.Action = "toolmake"
		v.Sleeping = false
		v.workKind, v.workTile = "toolmake", -1
		if b.Dug >= w.Rule("tool_work") {
			b.Dug = 0
			v.CarryWood -= w.Rule("tool_wood")
			v.CarryStone -= w.Rule("tool_stone")
			w.village.Tools++
			if !w.toolSeen { // goal-7 M7: the feed tells of the first tool (display only, off the hash)
				w.toolSeen = true
				w.say("The first tool is made.")
			}
			v.workKind, v.workTile = "", -1
		}
		return true
	case "write", "read":
		// writing: a book takes writing_work ticks at the archive's door,
		// one person at a time on a subject, never while the village is
		// short of food or fighting a fire. Writing takes writing_wood and
		// somebody who knows the subject well; reading only a subject
		// nobody living knows well, and gives it back up to skilled.
		if !w.writingOn() || w.short() || w.fire != nil || !slices.Contains(bookSubjects, d.Target) {
			v.Action = "idle"
			return false
		}
		bi, ok := w.archive()
		if !ok || !w.buildings[bi].atArchiveDoor(v.X, v.Y) {
			v.Action = "idle"
			return false
		}
		b := &w.buildings[bi]
		var bk *Book
		if d.Action == "write" {
			if !v.CanWrite || !w.knowsSubjectWell(i, d.Target) ||
				slices.ContainsFunc(b.Books, func(bk Book) bool { return bk.Subject == d.Target }) {
				v.Action = "idle"
				return false
			}
			for j := range w.villagers {
				if j != i && w.busyWith(j, bi) == d.Target {
					v.Action = "idle"
					return false
				}
			}
			if v.bookWork == 0 {
				if v.bookSubject != d.Target {
					v.bookWork = 0
				}
				if w.village.Wood < w.Rule("writing_wood") {
					v.Action = "idle"
					return false
				}
				w.village.Wood -= w.Rule("writing_wood")
			}
		} else {
			for k := range b.Books {
				if b.Books[k].Subject == d.Target {
					bk = &b.Books[k]
					break
				}
			}
			if bk == nil || w.subjectKnown(d.Target) {
				v.Action = "idle"
				return false
			}
			for j := range w.villagers {
				if j != i && w.busyWith(j, bi) == d.Target {
					v.Action = "idle"
					return false
				}
			}
		}
		if v.bookWork > 0 && v.bookSubject != d.Target {
			v.bookWork = 0 // a different book starts from nothing
		}
		v.bookSubject = d.Target
		v.bookWork++
		v.Action = d.Action
		v.Sleeping = false
		v.shift.Goal = "archive" // the hunger branch leaves a book in hand alone
		v.workKind, v.workTile = d.Action, bi
		if v.bookWork >= w.Rule("writing_work") {
			v.bookWork, v.bookSubject, v.workKind, v.workTile = 0, "", "", -1
			if d.Action == "write" {
				b.Books = append(b.Books, Book{Subject: d.Target, Author: v.Name, Day: w.tick/DayTicks + 1})
				w.say("%s wrote a book about %s.", v.Name, subjectLabel(d.Target))
				w.lifeNote(i, LifeWrote, 0, 0, d.Target, "")
			} else {
				author := w.villagerByName(bk.Author)
				v.CanWrite = true
				if d.Target == "well" {
					w.learn(i)
				} else if k := slices.Index(ShiftJobs, d.Target); k >= 0 {
					v.person.Work[k] = w.Rule("level_work") * skilled * skilled
				}
				what := "how to build a well"
				if d.Target != "well" {
					what = "the work of a " + d.Target
				}
				w.say("%s learned %s from %s's book.", v.Name, what, bk.Author)
				// Who is a life-book ID, not the author's place in the
				// villagers list (which shifts as graves are cleared);
				// bk.Author keeps the name when the author is gone.
				who := 0
				if author >= 0 && author < len(w.lives.Places) {
					who = w.lives.Places[author]
				}
				w.lifeNote(i, LifeLearned, who, 0, d.Target, bk.Author)
			}
		}
		return true
	case "move_to":
		x, y, ok := w.parsePoint(d.Target)
		if !ok {
			v.Action = "idle"
			return false
		}
		path := w.pathFor(i, x, y)
		if len(path) == 0 {
			v.Action = "idle" // already there or unreachable: refuse
			return false
		}
		v.path = path
		w.markFieldWalk(i, x, y)
		v.Action = "move_to"
		v.Sleeping = false
		v.workKind, v.workTile = "", -1 // M1e: work ends when the villager walks off it
		return true
	default: // idle and anything unknown
		if d.Action == "idle" && v.Sleeping {
			// M4b (GOAL "When the model is asked": a decision may mean "carry
			// on"): an idle reply never wakes a sleeping villager — the sleep
			// routine holds until 06:00 or the energy wake.
			return false
		}
		v.Action = "idle"
		v.Sleeping = false
		return false
	}
}

// stockDays is goal-5 M6a (GOAL "AI decides for itself"): how many game days
// the storehouse's food lasts at the current population. Hunger rises 1 a
// tick and one meal relieves EatRelief hunger, so the village eats
// Villagers*DayTicks/EatRelief food a day.
func stockDays(w *World, villagers int) int {
	if villagers <= 0 {
		return 0
	}
	relief := w.Rule("eat_relief")
	if relief <= 0 {
		return 0
	}
	return w.village.Food * relief / (villagers * DayTicks)
}

func (w *World) view(i int) VillagerView {
	v := &w.villagers[i]
	nx, ny := w.nearestGatherTileFor(i)
	fi := w.fieldAt(v.X, v.Y)
	onField := fi >= 0
	planted, ripe := false, false
	if onField {
		planted, ripe = w.field[fi].Planted, w.field[fi].Ripe()
	}
	nfx, nfy := w.nearestFieldTileFor(i)
	var adjTiles []string
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x < 0 || y < 0 || x >= w.size || y >= w.size {
			adjTiles = append(adjTiles, "edge")
			continue
		}
		adjTiles = append(adjTiles, w.tileName(y*w.size+x))
	}
	adjName := ""
	if w.adjacentVillager(i) >= 0 {
		adjName = w.villagers[w.adjacentVillager(i)].Name
	}
	// M4c (GOAL.md "Relationships"): the hunger of an adjacent friend — a
	// villager i scores at FriendAt or above (the stub gives above 70).
	adjFriendHunger := -1
	for j := range w.villagers {
		if j == i || w.villagers[j].Dead || !w.adjacent(i, j) {
			continue
		}
		if w.Relation(i, j) >= FriendAt {
			adjFriendHunger = w.villagers[j].Hunger
			break
		}
	}
	// M4c (GOAL.md "Memory"): the stub's empty-bush window — the view lists
	// the tiles remembered empty within EmptyBushSkipTicks ticks and hides
	// an adjacent empty bush inside that window.
	skip := w.emptyBushSkip(i)
	adjEmptyBush := false
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x < 0 || y < 0 || x >= w.size || y >= w.size {
			continue
		}
		if bi, ok := w.bushAt[y*w.size+x]; ok && w.bushes[bi].Berries == 0 && !tileIn(skip, [2]int{x, y}) {
			adjEmptyBush = true
			break
		}
	}
	// Goal-4 M1b (GOAL.md "Resources"/"Storehouse"): the village work view —
	// the resources next to the villager and the nearest tile each can be
	// acted from (the stub walks to the shore, a tree or the storehouse).
	adjTree, adjRock, nearWater := false, false, false
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x < 0 || y < 0 || x >= w.size || y >= w.size {
			continue
		}
		j := y*w.size + x
		if w.tiles[j] == Tree && !w.isStump(j) {
			adjTree = true
		}
		if n, ok := w.rockAt[j]; ok && n > 0 {
			adjRock = true
		}
		if w.tiles[j] == Water {
			nearWater = true
		}
	}
	adjStore := w.nextToStorehouse(v.Y*w.size + v.X)
	nwX, nwY, _ := w.gatherTileMatching(v.X, v.Y, func(x, y int) bool {
		return w.nextToWater(y*w.size + x)
	})
	ntX, ntY, _ := w.gatherTileMatching(v.X, v.Y, func(x, y int) bool {
		return w.adjacentTree(y*w.size+x) >= 0
	})
	ripeTiles, growingTiles := 0, 0
	for _, f := range w.field {
		if f.Ripe() {
			ripeTiles++
		} else if f.Planted {
			growingTiles++
		}
	}
	nsX, nsY, _ := w.gatherTileMatching(v.X, v.Y, func(x, y int) bool {
		return w.nextToStorehouse(y*w.size + x)
	})
	nrX, nrY, _ := w.gatherTileMatching(v.X, v.Y, func(x, y int) bool {
		return w.adjacentRock(y*w.size+x) >= 0
	})
	// Goal-4 M1c (GOAL "Buildings"): the village's construction work the
	// stub and the model see — the open sites, the nearest one's walkable
	// tile and what it still needs, who sleeps outside, and the building
	// the village most needs (a house while anyone sleeps outside) with the
	// first tile it may open one on.
	sites := w.openSites()
	siteX, siteY, siteAdj, siteReady, siteNW, siteNS := -1, -1, false, false, 0, 0
	siteKind := ""
	if len(sites) > 0 {
		best, bestSite := 1<<30, -1
		for _, si := range sites {
			b := w.buildings[si]
			fw, fh := b.Span()
			// the walkable tile beside the footprint nearest the villager
			for dy := -1; dy <= fh; dy++ {
				for dx := -1; dx <= fw; dx++ {
					tx, ty := b.X+dx, b.Y+dy
					if tx < 0 || ty < 0 || tx >= w.size || ty >= w.size || !w.passable(tx, ty) {
						continue
					}
					onRing := (dx >= 0 && dx < fw && (dy == -1 || dy == fh)) || (dy >= 0 && dy < fh && (dx == -1 || dx == fw))
					if !onRing {
						continue
					}
					if d := abs(tx-v.X) + abs(ty-v.Y); d < best {
						best, bestSite, siteX, siteY = d, si, tx, ty
					}
				}
			}
		}
		siteAdj = w.siteAdjacentTo(v.Y*w.size+v.X) >= 0
		if bestSite >= 0 {
			b := w.buildings[bestSite]
			siteReady = b.WoodNeed+b.StoneNeed == 0
			siteNW, siteNS = b.WoodNeed, b.StoneNeed
			siteKind = b.Kind
		}
	}
	sleepingOutside, villagers := 0, 0
	// Goal-4 M2 (GOAL "What the model is told"): how many living villagers
	// hold each job — the village state the model's user message carries.
	jobs := map[string]int{}
	for i := range w.villagers {
		if !w.villagers[i].Dead {
			villagers++
			if w.villagers[i].Home < 0 {
				sleepingOutside++
			}
			j := w.villagers[i].Job
			if j == "" {
				j = "none"
			}
			jobs[j]++
		}
	}
	buildKind := ""
	buildX, buildY := -1, -1
	// The stub proposes the next building only when the open sites no longer
	// need materials — one site at a time, so the village's hands finish it
	// (GOAL allows two; the engine caps them, the stub just does not split
	// its labour). The house comes first while anyone sleeps outside (GOAL
	// "Buildings": the house's beds are what the village sleeps outside for).
	// M1e (GOAL outcome 1, the withdrawn ceiling's missed lever): the house
	// comes first while anyone sleeps outside (the stock's 10 wood covers its
	// need from day 0, so the site opens as soon as the stone stockpiles —
	// measured house day 12 on cdc9ee5), and the village expands — farm plots
	// (repeatable, +8 field tiles a plot: the scalable crop food, GOAL L38),
	// then a storehouse once the stock nears its capacity (+100 a storehouse,
	// GOAL L36) and the third plot. One site at a time: the open site's needs
	// own the hands until it is done (measured: a plot site opened before the
	// house chain blocked its errands — no house by day 20 — and the M5 field
	// golden lost its rain margin).
	houses, plots, storehouses, huts := 0, 0, 0, 0
	for _, b := range w.buildings {
		if !b.Done {
			continue
		}
		switch b.Kind {
		case "house":
			houses++
		case "farm_plot":
			plots++
		case "storehouse":
			storehouses++
		case "fishing_hut":
			huts++
		}
	}
	sitesBusy := false
	for _, si := range sites {
		if b := w.buildings[si]; b.WoodNeed+b.StoneNeed > 0 {
			sitesBusy = true
			break
		}
	}
	if !sitesBusy {
		switch {
		case sleepingOutside > 0 && houses < 1:
			buildKind = "house"
		case Economy.HutChain == 1 && huts < 1 && storehouses < 2:
			buildKind = "storehouse" // the M1 chain's second storehouse, shore-side
		case Economy.HutChain == 1 && huts < 1 && storehouses >= 2:
			buildKind = "fishing_hut" // the shore hut: 4-tick fish within 5 (GOAL L37)
		case plots < 2:
			buildKind = "farm_plot"
		case sleepingOutside > 0 && houses < 3:
			buildKind = "house"
		case Economy.HutChain == 2 && huts < 1 && storehouses < 2:
			buildKind = "storehouse"
		case Economy.HutChain == 2 && huts < 1 && storehouses >= 2:
			buildKind = "fishing_hut"
		case w.villageFree() < 30:
			buildKind = "storehouse"
		case plots < 3:
			buildKind = "farm_plot"
		}
		if buildKind != "" {
			if Economy.Shore == 1 && (buildKind == "storehouse" || buildKind == "fishing_hut") {
				// The chain's placement: the legal tile closest to water — the
				// 12-tile rule binds placement, not walking (NOTES 2026-12-22,
				// twelfth session), and the shore commute is the fish ledger's
				// wall (thirteenth session).
				buildX, buildY = w.firstBuildTileShore(buildKind)
			} else {
				buildX, buildY = w.firstBuildTile(buildKind)
			}
		}
	}
	return VillagerView{
		IsChild: w.villagers[i].IsChild,
		Name:    v.Name, Hunger: v.Hunger, Energy: v.Energy, Health: v.Health,
		Carry: v.Carry, Night: w.IsNight(), X: v.X, Y: v.Y,
		Job:          v.Job, // goal-4 M1d-pre (GOAL "Jobs"): the villager's current job
		AdjacentBush: w.adjacentBushFor(i) >= 0,
		NearestBushX: nx, NearestBushY: ny,
		OnField:            onField,
		FieldPlanted:       planted,
		FieldRipe:          ripe,
		FieldShift:         w.margin(),
		NearestFieldX:      nfx,
		NearestFieldY:      nfy,
		AdjacentVillager:   w.adjacentVillager(i),
		CarryWood:          v.CarryWood,
		CarryStone:         v.CarryStone,
		CarryFish:          v.CarryFish,
		AdjacentTree:       adjTree,
		AdjacentRock:       adjRock,
		NearWater:          nearWater,
		AdjacentStorehouse: adjStore,
		NearestWaterX:      nwX,
		NearestWaterY:      nwY,
		NearestTreeX:       ntX,
		NearestTreeY:       ntY,
		NearestStorehouseX: nsX,
		NearestStorehouseY: nsY,
		RipeTiles:          ripeTiles,
		GrowingTiles:       growingTiles,
		// Goal-4 M1c (GOAL "Buildings"): the village's construction work.
		OpenSites:         len(sites),
		SiteAdjacent:      siteAdj,
		SiteReady:         siteReady,
		SiteNeedWood:      siteNW,
		SiteNeedStone:     siteNS,
		SiteX:             siteX,
		SiteY:             siteY,
		SiteKind:          siteKind,
		SleepingOutside:   sleepingOutside,
		Villagers:         villagers,
		Jobs:              jobs,
		VillageStockDays:  stockDays(w, villagers),
		BuildKind:         buildKind,
		BuildX:            buildX,
		BuildY:            buildY,
		VillageFood:       w.village.Food,
		VillageWood:       w.village.Wood,
		VillageStone:      w.village.Stone,
		VillageFish:       w.village.Fish,
		NearestRockX:      nrX,
		NearestRockY:      nrY,
		Day:               w.tick / DayTicks,
		Personality:       v.Personality,
		Time:              w.clockString(w.tick),
		TileUnder:         w.tileName(v.Y*w.size + v.X),
		AdjacentTiles:     adjTiles,
		AdjacentName:      adjName,
		Recent:            append([]RecentDecision(nil), v.recent...),
		Memories:          w.modelMemories(i),
		AdjacentRelations: w.adjacentRelations(i),
		// M4c (GOAL.md "Relationships"/"Memory").
		AdjacentFriendHunger: adjFriendHunger,
		AdjacentEmptyBush:    adjEmptyBush,
		EmptyBushes:          skip,
	}
}

// adjacentRelations is what the model gets of the relationships (M4b,
// GOAL.md: "the model gets the scores of the villagers next to it"): the
// living villagers orthogonally adjacent to i, both sides of each pair.
func (w *World) adjacentRelations(i int) []Relation {
	var out []Relation
	for j := range w.villagers {
		if j != i && !w.villagers[j].Dead && w.adjacent(i, j) {
			out = append(out, Relation{
				Name: w.villagers[j].Name, Score: w.Relation(i, j), Reverse: w.Relation(j, i),
			})
		}
	}
	return out
}

// tileName names a tile for the model's user message (GOAL.md L28: nearby
// tiles): the farm field reads as "field", else its terrain kind.
func (w *World) tileName(i int) string {
	if w.isField(i) {
		return "field"
	}
	switch w.tiles[i] {
	case Tree:
		return "tree"
	case Water:
		return "water"
	default:
		return "grass"
	}
}

// clockString renders a tick as the game clock HH:MM (10 game minutes a
// tick, GOAL.md L23).
func (w *World) clockString(tick int) string {
	min := (tick % DayTicks) * 10
	return fmt.Sprintf("%02d:%02d", min/60, min%60)
}

var dirs = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// Goal-4 M1b (GOAL.md "Resources"/"Storehouse"): the village helpers — the
// resource overlays, the carry total and the storehouse adjacency.

// isStump reports whether a chopped tree stands on tile i as a stump (it
// grows back into a tree StumpRegrowDays later).
func (w *World) isStump(i int) bool { _, ok := w.stumpAt[i]; return ok }

// carryTotal is what the villager carries of any kind — the cap is 10 items
// across food, wood and stone (GOAL "Resources").
func (v *Villager) carryTotal() int { return v.Carry + v.CarryWood + v.CarryStone + v.CarryFish }

// adjacentTree returns an orthogonally adjacent chopable tree tile (a stump
// is not a tree), -1 when none.
func (w *World) adjacentTree(i int) int {
	x, y := i%w.size, i/w.size
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		j := ny*w.size + nx
		if w.tiles[j] == Tree && !w.isStump(j) {
			return j
		}
	}
	return -1
}

// adjacentRock returns an orthogonally adjacent rock tile still holding
// stone, -1 when none.
func (w *World) adjacentRock(i int) int {
	x, y := i%w.size, i/w.size
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		j := ny*w.size + nx
		if n, ok := w.rockAt[j]; ok && n > 0 {
			return j
		}
	}
	return -1
}

// nextToWater reports whether the villager stands on a tile orthogonally
// adjacent to water — the shore a fisher works from (GOAL "Fish").
func (w *World) nextToWater(i int) bool {
	x, y := i%w.size, i/w.size
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx >= 0 && ny >= 0 && nx < w.size && ny < w.size && w.tiles[ny*w.size+nx] == Water {
			return true
		}
	}
	return false
}

// nearFishingHut reports whether a finished fishing hut stands within
// FishingHutRange tiles (Chebyshev, to the hut's footprint) — fishing near
// one takes FishWorkHut ticks instead of FishWork.
func (w *World) nearFishingHut(i int) bool {
	x, y := i%w.size, i/w.size
	for _, b := range w.buildings {
		if b.Kind != "fishing_hut" || !usable(b) {
			continue
		}
		dx, dy := x-b.X, y-b.Y
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if dx <= FishingHutRange+1 && dy <= FishingHutRange+1 {
			return true
		}
	}
	return false
}

// storehouseKey reads off the storehouses what nearStore depends on —
// place, whether they stand, whether they burn, and the footprint the
// Sized flag chooses — into the scratch buffer and returns it. A
// change to any of them changes the key, so a change anywhere
// invalidates the cache. The scratch is reused, so a call allocates
// nothing.
func (w *World) storehouseKey() []int64 {
	key := w.nearStoreScratch[:0]
	for _, b := range w.buildings {
		if b.Kind != "storehouse" {
			continue
		}
		key = append(key, int64(b.X), int64(b.Y), int64(b2(b.Done)), int64(b.Burn), int64(b2(b.Sized)))
	}
	key = append(key, int64(b2(w.layoutOn())))
	w.nearStoreScratch = key
	return key
}

// buildNearStore marks the squares next to a finished storehouse: the
// row south of its footprint when layout is on, else its 2x2 footprint
// and the squares one out along its sides.
func (w *World) buildNearStore() []bool {
	out := make([]bool, len(w.tiles))
	for _, b := range w.buildings {
		if b.Kind != "storehouse" || !usable(b) {
			continue
		}
		if w.layoutOn() {
			if fw, fh := b.Span(); fh > 0 {
				for x := b.X; x < b.X+fw; x++ {
					if x >= 0 && x < w.size && b.Y+fh >= 0 && b.Y+fh < w.size {
						out[(b.Y+fh)*w.size+x] = true
					}
				}
			}
			continue
		}
		// the footprint itself and one square out along each side of
		// it: a square is next to it when one of its neighbours stands
		// in it, and every square of the 2x2 has such a neighbour.
		// Diagonals are not next to it.
		ring := func(x, y int) {
			if x >= 0 && x < w.size && y >= 0 && y < w.size {
				out[y*w.size+x] = true
			}
		}
		for y := b.Y; y <= b.Y+1; y++ {
			ring(b.X-1, y)
			ring(b.X, y)
			ring(b.X+1, y)
			ring(b.X+2, y)
		}
		for x := b.X; x <= b.X+1; x++ {
			ring(x, b.Y-1)
			ring(x, b.Y+2)
		}
	}
	return out
}

// nextToStorehouse reports whether the villager stands orthogonally adjacent
// to a finished storehouse's footprint — the tiles deposit/take and the
// routine storehouse meal work from (GOAL "Storehouse"). The squares are
// kept and rebuilt only when a storehouse changes; the key is read off the
// storehouses themselves, so a change anywhere invalidates it.
func (w *World) nextToStorehouse(i int) bool {
	key := w.storehouseKey()
	if w.nearStore != nil && slices.Equal(key, w.nearStoreKey) {
		return i < len(w.nearStore) && w.nearStore[i]
	}
	w.nearStore, w.nearStoreKey = w.buildNearStore(), slices.Clone(key)
	return i < len(w.nearStore) && w.nearStore[i]
}

// villageCapacity is the sum of the village's storehouses (100 items each,
// GOAL "Storehouse"); villageFree is the room a deposit may still fill.
func (w *World) villageCapacity() int {
	n := 0
	for _, b := range w.buildings {
		if b.Kind == "storehouse" && b.Done {
			n += w.holds(b)
		}
	}
	return n
}

func (w *World) villageFree() int {
	free := w.villageCapacity() - (w.village.Food + w.village.Wood + w.village.Stone + w.village.Fish)
	if free < 0 {
		return 0
	}
	return free
}

// isBush reports whether a bush stands on tile i (a missing map key is not
// a bush — the zero value would read as one).
func (w *World) isBush(i int) bool {
	_, ok := w.bushAt[i]
	return ok
}

// passable reports whether a villager can stand on (x,y): grass, water and
// trees block (GOAL.md L26: paths avoid water and trees), except a square
// of a finished bridge, which is walkable over the water.
func (w *World) passable(x, y int) bool {
	if x < 0 || y < 0 || x >= w.size || y >= w.size {
		return false
	}
	return w.tiles[y*w.size+x] == Grass || w.bridgeDone(y*w.size+x)
}

// gatherRefusal explains a refused gather for the feed: an empty bush stands
// adjacent (the berries are gone) or no bush at all.
func (w *World) gatherRefusal(i int) string {
	v := &w.villagers[i]
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x < 0 || y < 0 || x >= w.size || y >= w.size {
			continue
		}
		if w.isBush(y*w.size + x) {
			return ", bush empty"
		}
	}
	return ", no bush"
}

// adjacentBush returns the index of an orthogonally adjacent bush holding
// berries, or -1.
func (w *World) adjacentBush(i int) int {
	v := &w.villagers[i]
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x < 0 || y < 0 || x >= w.size || y >= w.size {
			continue
		}
		if bi, ok := w.bushAt[y*w.size+x]; ok && w.bushes[bi].Berries > 0 {
			return bi
		}
	}
	return -1
}

// adjacentBushFor is villager i's own adjacent bush: a neighbour bush
// holding berries that no other living villager stands beside. Two
// villagers sharing one bush eat it down faster than it regrows (four
// berries a game day), so one of them must find its own; a villager with
// no unshared bush beside it is not "beside a bush".
func (w *World) adjacentBushFor(i int) int {
	v := &w.villagers[i]
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x < 0 || y < 0 || x >= w.size || y >= w.size {
			continue
		}
		bi, ok := w.bushAt[y*w.size+x]
		if !ok || w.bushes[bi].Berries <= 0 {
			continue
		}
		if !w.bushShared(i, x, y) {
			return bi
		}
	}
	return -1
}

// bushShared reports whether another living villager stands orthogonally
// beside the bush on tile (bx,by).
func (w *World) bushShared(i, bx, by int) bool {
	for j := range w.villagers {
		if j == i || w.villagers[j].Dead {
			continue
		}
		if w.villagers[j].X == bx && w.villagers[j].Y == by {
			continue
		}
		if abs(w.villagers[j].X-bx)+abs(w.villagers[j].Y-by) == 1 {
			return true
		}
	}
	return false
}

// gatherableFor is gatherable for villager i: a bush holding berries not
// shared with another villager stands adjacent to (x,y).
func (w *World) gatherableFor(i, x, y int) bool {
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		if bi, ok := w.bushAt[ny*w.size+nx]; ok && w.bushes[bi].Berries > 0 && !w.bushShared(i, nx, ny) {
			return true
		}
	}
	return false
}

// gatherable reports whether a bush holding berries stands orthogonally
// adjacent to (x,y).
func (w *World) gatherable(x, y int) bool {
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		if bi, ok := w.bushAt[ny*w.size+nx]; ok && w.bushes[bi].Berries > 0 {
			return true
		}
	}
	return false
}

// nearestGatherTile breadth-first searches passable tiles for the nearest
// one adjacent to a bush holding berries; -1,-1 when none is reachable.
func (w *World) nearestGatherTile(x0, y0 int) (int, int) {
	if w.layoutOn() {
		x, y, _ := w.nearest(x0, y0, w.gatherable)
		return x, y
	}
	type pt struct{ x, y int }
	seen := make([]bool, len(w.tiles))
	seen[y0*w.size+x0] = true
	queue := append(make([]pt, 0, 512), pt{x0, y0})
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			q := pt{p.x + d[0], p.y + d[1]}
			if !w.passable(q.x, q.y) || seen[q.y*w.size+q.x] {
				continue
			}
			seen[q.y*w.size+q.x] = true
			if w.gatherable(q.x, q.y) {
				return q.x, q.y
			}
			queue = append(queue, q)
		}
	}
	return -1, -1
}

// nearestGatherTileFor breadth-first searches passable tiles for villager i's
// nearest tile beside a bush holding berries that no other villager is
// already walking to (villagers waking together would otherwise all walk to
// the same nearest bush and strip it, leaving the late ones without food).
// It falls back to the nearest own bush tile when every such bush is
// claimed; -1,-1 when none is reachable.
func (w *World) nearestGatherTileFor(i int) (int, int) {
	v := &w.villagers[i]
	claimed := map[[2]int]bool{}
	for j := range w.villagers {
		if j == i || w.villagers[j].Dead {
			continue
		}
		if p := w.villagers[j].path; len(p) > 0 {
			claimed[p[len(p)-1]] = true
		}
	}
	if x, y, ok := w.gatherTileMatching(v.X, v.Y, func(x, y int) bool {
		return w.gatherableFor(i, x, y) && !claimed[[2]int{x, y}]
	}); ok {
		return x, y
	}
	if x, y, ok := w.gatherTileMatching(v.X, v.Y, func(x, y int) bool {
		return w.gatherableFor(i, x, y)
	}); ok {
		return x, y
	}
	return w.nearestGatherTile(v.X, v.Y)
}

// gatherTileMatching breadth-first searches passable tiles from (x0,y0) for
// the nearest one matching; -1,-1,false when none is reachable.
func (w *World) gatherTileMatching(x0, y0 int, match func(x, y int) bool) (int, int, bool) {
	if w.layoutOn() {
		return w.nearest(x0, y0, match)
	}
	type pt struct{ x, y int }
	seen := make([]bool, len(w.tiles))
	seen[y0*w.size+x0] = true
	queue := append(make([]pt, 0, 512), pt{x0, y0})
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			q := pt{p.x + d[0], p.y + d[1]}
			if !w.passable(q.x, q.y) || seen[q.y*w.size+q.x] {
				continue
			}
			seen[q.y*w.size+q.x] = true
			if match(q.x, q.y) {
				return q.x, q.y, true
			}
			queue = append(queue, q)
		}
	}
	return -1, -1, false
}

// nearestFieldTileFor is the view's nearest actionable field tile for
// villager i: the nearest one no other villager is already walking to
// (villagers waking together would otherwise all stand on the same tile,
// and two villagers on one tile are not neighbours), falling back to the
// plain nearest; -1,-1 when the whole field is growing or unreachable.
func (w *World) nearestFieldTileFor(i int) (int, int) {
	v := &w.villagers[i]
	claimed := map[[2]int]bool{}
	for j := range w.villagers {
		if j == i || w.villagers[j].Dead {
			continue
		}
		if p := w.villagers[j].path; len(p) > 0 {
			claimed[p[len(p)-1]] = true
		}
	}
	if x, y, ok := w.nearestFieldTileMatching(v.X, v.Y, func(f FieldTile) bool {
		return f.Ripe() && !claimed[[2]int{f.X, f.Y}]
	}); ok {
		return x, y
	}
	if x, y, ok := w.nearestFieldTileMatching(v.X, v.Y, func(f FieldTile) bool {
		return !f.Planted && !claimed[[2]int{f.X, f.Y}]
	}); ok {
		return x, y
	}
	return w.nearestFieldTile(v.X, v.Y)
}

// nearestFieldTile breadth-first searches passable tiles for the nearest farm
// field tile a villager can act on — a ripe one first (harvest), else a bare
// one (plant); -1,-1 when the whole field is growing or nothing is reachable.
func (w *World) nearestFieldTile(x0, y0 int) (int, int) {
	if x, y, ok := w.nearestFieldTileMatching(x0, y0, func(f FieldTile) bool { return f.Ripe() }); ok {
		return x, y
	}
	x, y, _ := w.nearestFieldTileMatching(x0, y0, func(f FieldTile) bool { return !f.Planted })
	return x, y
}

// nearestFieldTileMatching breadth-first searches passable tiles for the
// nearest farm field tile matching; -1,-1,false when none is reachable.
func (w *World) nearestFieldTileMatching(x0, y0 int, match func(FieldTile) bool) (int, int, bool) {
	if w.layoutOn() {
		return w.nearestField(x0, y0, match)
	}
	type pt struct{ x, y int }
	seen := make([]bool, len(w.tiles))
	seen[y0*w.size+x0] = true
	queue := append(make([]pt, 0, 512), pt{x0, y0})
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			q := pt{p.x + d[0], p.y + d[1]}
			if !w.passable(q.x, q.y) || seen[q.y*w.size+q.x] {
				continue
			}
			seen[q.y*w.size+q.x] = true
			if fi := w.fieldAt(q.x, q.y); fi >= 0 && match(w.field[fi]) {
				return q.x, q.y, true
			}
			queue = append(queue, q)
		}
	}
	return -1, -1, false
}

// pathTo returns the steps from (x0,y0) to (x1,y1), one tile each, avoiding
// water and trees; empty when the target is impassable or unreachable.
func (w *World) pathTo(x0, y0, x1, y1 int) [][2]int {
	if !w.passable(x1, y1) {
		return nil
	}
	if w.layoutOn() {
		return w.route(x0, y0, x1, y1)
	}
	type pt struct{ x, y int }
	start := pt{x0, y0}
	prev := make([]pt, len(w.tiles))
	seen := make([]bool, len(w.tiles))
	seen[y0*w.size+x0] = true
	queue := append(make([]pt, 0, 512), start)
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p.x == x1 && p.y == y1 {
			var steps [][2]int
			cur := pt{x1, y1}
			for cur != start {
				steps = append(steps, [2]int{cur.x, cur.y})
				cur = prev[cur.y*w.size+cur.x]
			}
			for i, j := 0, len(steps)-1; i < j; i, j = i+1, j-1 {
				steps[i], steps[j] = steps[j], steps[i]
			}
			return steps
		}
		for _, d := range dirs {
			q := pt{p.x + d[0], p.y + d[1]}
			if !w.passable(q.x, q.y) || seen[q.y*w.size+q.x] {
				continue
			}
			seen[q.y*w.size+q.x] = true
			prev[q.y*w.size+q.x] = p
			queue = append(queue, q)
		}
	}
	return nil
}

func (w *World) adjacent(i, j int) bool {
	a, b := &w.villagers[i], &w.villagers[j]
	return abs(a.X-b.X)+abs(a.Y-b.Y) == 1
}

// isHomeWalk reports whether villager i is walking to its own finished
// house's footprint — the evening walk home (M1e's meeting rule), the one
// walk the day-wake re-plan does not interrupt.
func (w *World) isHomeWalk(i int) bool {
	v := &w.villagers[i]
	if len(v.path) == 0 || v.Home < 0 || v.Home >= len(w.buildings) {
		return false
	}
	b := w.buildings[v.Home]
	if b.Kind != "house" || !b.Done {
		return false
	}
	p := v.path[len(v.path)-1]
	return abs(p[0]-b.X)+abs(p[1]-b.Y) <= 2 || w.layoutOn() && b.atDoor(p[0], p[1])
}

func wasAdjacent(pos [][2]int, i, j int) bool {
	return abs(pos[i][0]-pos[j][0])+abs(pos[i][1]-pos[j][1]) == 1
}

func adjacentVillagerAt(w *World, i int) int {
	for j := range w.villagers {
		if j != i && !w.villagers[j].Dead && w.adjacent(i, j) {
			return w.villagers[j].ID
		}
	}
	return -1
}

func (w *World) adjacentVillager(i int) int { return adjacentVillagerAt(w, i) }

// byModel reports a decision that stands in for a model's answer: its own, or
// the fallback taken when it failed to give one.
func byModel(d Decision) bool { return d.Source == "model" || d.Source == "fallback" }

// errandTile is where a model's villager must walk before it can do what the
// model chose: the prompt offers "bush 31,18", "field" and "storehouse" as
// targets, so an action chosen from a distance starts with the walk instead of
// being refused (refused, the villager stood still and starved asking for the
// same bush). ok is false when it is already there or no such place is left.
func (w *World) errandTile(i int, d Decision) (int, int, bool) {
	v := &w.villagers[i]
	here := v.Y*w.size + v.X
	near := func(match func(tile int) bool) (int, int, bool) {
		if match(here) {
			return -1, -1, false
		}
		return w.gatherTileMatching(v.X, v.Y, func(x, y int) bool { return match(y*w.size + x) })
	}
	bush := func() (int, int, bool) {
		if w.adjacentBush(i) >= 0 {
			return -1, -1, false
		}
		// The named bush while it holds berries (the target is the bush or
		// the tile beside it), else the nearest one nobody walks to yet.
		if nx, ny, ok := w.pointIn(d.Target); ok {
			if x, y, ok := w.gatherTileMatching(v.X, v.Y, func(x, y int) bool {
				if x == nx && y == ny {
					return w.gatherable(x, y)
				}
				bi, isBush := w.bushAt[ny*w.size+nx]
				return isBush && w.bushes[bi].Berries > 0 && abs(x-nx)+abs(y-ny) == 1
			}); ok {
				return x, y, true
			}
		}
		x, y := w.nearestGatherTileFor(i)
		return x, y, x >= 0
	}
	field := func(match func(FieldTile) bool) (int, int, bool) {
		if fi := w.fieldAt(v.X, v.Y); fi >= 0 && match(w.field[fi]) {
			return -1, -1, false
		}
		return w.nearestFieldTileMatching(v.X, v.Y, match)
	}
	room := v.carryTotal() < w.Rule("carry_cap")
	switch d.Action {
	case "gather":
		return bush()
	case "harvest":
		if room {
			return field(func(f FieldTile) bool { return f.Ripe() })
		}
	case "plant":
		return field(func(f FieldTile) bool { return !f.Planted })
	case "take":
		if room && w.village.Food+w.village.Wood+w.village.Stone > 0 {
			return near(w.nextToStorehouse)
		}
	case "deposit":
		if v.carryTotal() > 0 {
			return near(w.nextToStorehouse)
		}
	case "chop":
		if room {
			return near(func(t int) bool { return w.adjacentTree(t) >= 0 })
		}
	case "quarry":
		if room {
			return near(func(t int) bool { return w.adjacentRock(t) >= 0 })
		}
	case "fish":
		if room {
			return near(w.nextToWater)
		}
	case "move_to":
		if _, _, ok := w.parsePoint(d.Target); ok {
			return -1, -1, false // a plain tile: move_to's own walk
		}
		target := strings.ToLower(d.Target)
		switch {
		case strings.Contains(target, "bush"):
			return bush()
		case strings.Contains(target, "storehouse"):
			return near(w.nextToStorehouse)
		case strings.Contains(target, "field"):
			if w.fieldAt(v.X, v.Y) < 0 {
				x, y := w.nearestFieldTileFor(i)
				return x, y, x >= 0
			}
		}
	}
	return -1, -1, false
}

var pointPattern = regexp.MustCompile(`(\d+)\s*,\s*(\d+)`)

// pointIn finds the tile a target names, also inside words ("bush 31,18").
func (w *World) pointIn(s string) (int, int, bool) {
	return w.parsePoint(pointPattern.FindString(s))
}

func (w *World) parsePoint(s string) (int, int, bool) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return 0, 0, false
	}
	x, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	y, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	if x < 0 || y < 0 || x >= w.size || y >= w.size {
		return 0, 0, false
	}
	return x, y, true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
