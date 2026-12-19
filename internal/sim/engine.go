package sim

// The tick loop: GOAL.md L24 needs, L25 food, L26 actions the engine checks,
// L27 the events at which a Brain is asked, and movement one tile a tick
// along a path avoiding water and trees.

import (
	"fmt"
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
	// M6: decisions recorded during this tick (mixed into its state hash).
	n0 := len(w.decisions)
	var events []Event
	// M5 (GOAL.md "Model requests"): replies that landed while the world was
	// between ticks are applied here, at the tick they arrive, before the
	// tick's own needs and asks — the save records that tick, so replay stays
	// exact. A synchronous brain has no arrivals (the interface check fails).
	if ab, ok := w.brain.(AsyncBrain); ok {
		for _, a := range ab.Arrivals() {
			if i := w.villagerByName(a.Name); i >= 0 && !w.villagers[i].Dead {
				evs, _ := w.applyDecision(i, a.Decision, "decision")
				events = append(events, evs...)
			}
		}
	}
	n := len(w.villagers)
	asks := make([]int, n)
	pos := make([][2]int, n)
	hungerCross := make([]bool, n)
	energyCross := make([]bool, n)
	for i := range w.villagers {
		v := &w.villagers[i]
		pos[i] = [2]int{v.X, v.Y}
		if v.Dead {
			continue
		}
		wasH, wasE := v.Hunger, v.Energy
		if v.Hunger < 100 {
			v.Hunger++
		}
		if v.Sleeping {
			if v.Energy < 100 {
				v.Energy += 3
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
		if v.Health <= 0 {
			v.Health = 0
			v.Dead = true
			v.Action = "grave"
			v.path = nil
			// M4a: a death it saw — every living villager next to the dead
			// one remembers it.
			for j := range w.villagers {
				if j == i || w.villagers[j].Dead {
					continue
				}
				if abs(w.villagers[j].X-v.X)+abs(w.villagers[j].Y-v.Y) == 1 {
					w.remember(j, Memory{Tick: w.tick, Kind: MemDeath, Text: "saw " + v.Name + " die", Other: v.Name, BushX: -1, BushY: -1})
				}
			}
			continue
		}
		hungerCross[i] = wasH < HungerEventAt && v.Hunger >= HungerEventAt
		energyCross[i] = wasE >= EnergyEventAt && v.Energy < EnergyEventAt
	}
	if w.tick%BushRegrowEvery == 0 {
		for b := range w.bushes {
			if w.bushes[b].Berries < BushCapacity {
				w.bushes[b].Berries++
			}
		}
	}
	// Crops grow one tick per tick, twice as fast while it rains (GOAL.md
	// L9/L25: ripe in 288 dry ticks, 144 while it rains).
	for f := range w.field {
		tile := &w.field[f]
		if !tile.Planted || tile.Ripe() {
			continue
		}
		tile.Growth++
		if w.IsRaining() {
			tile.Growth++
		}
		if tile.Growth > CropRipeTicks {
			tile.Growth = CropRipeTicks
		}
	}
	// Walkers take one step; arriving ends the move_to action -> ask.
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || len(v.path) == 0 {
			continue
		}
		step := v.path[0]
		v.path = v.path[1:]
		v.X, v.Y = step[0], step[1]
		if len(v.path) == 0 {
			w.noteEmptyBush(i) // M4a: arriving next to an empty bush notes it
			// The walk ended: the plan's next step was made for the walk's
			// start — a fresh plan from the arrived view keeps the plan
			// honest (GOAL.md L27: the action ended, ask again). The plan
			// ask is free, so replay parity holds.
			v.plan, v.planIdx = nil, -1
			events = append(events, w.askMany(i, &asks)...)
		}
	}
	tod := w.tick % DayTicks
	night := tod >= 132 || tod < 36      // 22:00 until 06:00 (GOAL "Routine")
	timeEvent := tod == 36 || tod == 132 // 06:00 and 22:00
	spawnEvent := w.tick == 1            // the world just spawned: 00:00, night
	for i := range w.villagers {
		if w.villagers[i].Dead || asks[i] > 0 {
			continue
		}
		if timeEvent || spawnEvent || hungerCross[i] || energyCross[i] {
			// The plan answered the last ask; a new need or the clock earns
			// a fresh plan (GOAL.md L28: a day plan at 06:00/when a villager
			// wakes; L34: the needs — eat above 70, sleep at night — come
			// first and the plan resumes after them). A held plan must not
			// carry a villager past its own need.
			w.villagers[i].plan, w.villagers[i].planIdx = nil, -1
			events = append(events, w.askMany(i, &asks)...)
		}
	}
	// Another villager coming adjacent is an event for both (GOAL.md L27),
	// and a meeting for both memories (M4a: "which villager it met").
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
			if asks[i] > 0 || asks[j] > 0 {
				continue
			}
			// A meeting re-answers the ask (GOAL.md L30: next to a friend,
			// a rival or an unmet villager — a decision): a fresh plan from
			// the met view, the plan ask free for replay parity.
			w.villagers[i].plan, w.villagers[i].planIdx = nil, -1
			w.villagers[j].plan, w.villagers[j].planIdx = nil, -1
			events = append(events, w.askMany(i, &asks)...)
			events = append(events, w.askMany(j, &asks)...)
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
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead {
			continue
		}
		if v.Sleeping && tod == 36 {
			v.Sleeping = false
			v.Action = "idle"
		}
		if asks[i] > 0 {
			continue // this tick's ask owns the villager
		}
		if v.Hunger > HungerRoutineAt && v.Carry > 0 {
			events = append(events, w.routineAction(i, Decision{Action: "eat", Reason: "hunger above 70 with food carried"})...)
		}
		if !v.Sleeping && len(v.path) == 0 && (night || v.Energy < EnergyRoutineAt) {
			events = append(events, w.routineAction(i, Decision{Action: "sleep", Reason: "night or energy below 15"})...)
		}
	}
	// A need that outlives its action: hunger >= 70 or energy < 20 while the
	// villager is awake, has no action under way (no path) and was not asked
	// this tick — the action ended or was refused, so ask again (GOAL.md L27
	// "when its current action ends or fails"; the stub resolves it by eating
	// or sleeping, L29-30). Without this the one-shot edges strand a villager
	// at hunger 100 / energy 0 losing health between events and it dies —
	// GOAL.md #2 needs the village to survive on its own.
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.Sleeping || len(v.path) > 0 || asks[i] > 0 {
			continue
		}
		if v.Hunger >= HungerEventAt || v.Energy < EnergyEventAt {
			// A need that outlives its action gets a fresh plan too — a held
			// talk or walk must not carry the villager past its hunger.
			v.plan, v.planIdx = nil, -1
			events = append(events, w.askMany(i, &asks)...)
		}
	}
	if w.tick%DayTicks == 0 { // the day just ended: freeze its metrics row
		w.dayStats = append(w.dayStats, w.daySnapshot(w.tick/DayTicks-1))
		w.dayActions = make(map[string]int)
	}
	// M6: the per-tick state hash goes into the save, so a replay can report
	// the first tick where the state differs (GOAL.md L12/L18). It also covers
	// the decisions recorded this tick (PLAN M6 item: the hash covers the
	// decision log, so a tampered decision differs).
	w.hashes = append(w.hashes, mixTickHash(w.StateHash(), decisionDigest(w.decisions[n0:])))
	return events
}

// askMany asks the Brain for villager i and carries the decision out. An
// applied eat, gather, plant or harvest ends instantly (no walk), so it chains
// into another ask (the action ended, GOAL.md L27); everything else waits for
// the next event. The ask count is bounded by MaxAsksPerTick.
//
// M1a (GOAL "Day plan"): a villager that holds a plan runs its current step
// instead of a fresh decision — steps consume ask slots (a recorded decision
// is one Decide in a replay, so replay parity holds), a refused step is
// skipped and noted in the feed, a finished plan is asked again, and a
// villager with no plan asks a Planner for one (a plan ask records no
// decision and consumes no slot — its steps do). An invalid plan triggers a
// decision instead (GOAL "Day plan reply").
//
// With an AsyncBrain (M5, GOAL.md "Model requests") the ask runs in the
// background: Decide returns immediately with an empty Decision, a villager
// whose reply is already in flight is not asked again, and nothing is
// recorded while the villager waits — it keeps its current action until the
// reply lands (Tick applies arrivals at the tick they arrive).
func (w *World) askMany(i int, asks *[]int) []Event {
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
			evs, applied := w.applyDecision(i, d, "plan_step")
			out = append(out, evs...)
			v.planIdx++
			if !applied {
				// The step is refused: skipped and noted in the feed (GOAL
				// "Day plan reply"); the chain ends on a refusal, as in goal 2.
				w.pushFeed(Event{Tick: w.tick, Villager: v.Name, Action: "skipped " + step.Action, Reason: "refused by the engine", Source: v.plan.Source})
				if v.planIdx >= len(v.plan.Steps) {
					v.plan, v.planIdx = nil, -1
				}
				return out
			}
			if v.planIdx >= len(v.plan.Steps) {
				// The plan is finished: cleared, and this ask ends — the
				// next event asks for a new plan. It does not chain into
				// one inside this ask: a replay hands the recorded
				// decisions to the engine one ask at a time, and a chained
				// ask would record more decisions than the replay consumes
				// (M6 replay parity).
				v.plan, v.planIdx = nil, -1
				return out
			}
			if d.Action != "eat" && d.Action != "gather" &&
				d.Action != "plant" && d.Action != "harvest" {
				return out // move_to/sleep/talk/give/idle: the next event continues
			}
			continue // an instant step chains into the next one
		}
		// No plan: a Planner answers one (GOAL: a day plan at 06:00 or when
		// the villager wakes — M1b pins the full ask rules). The plan ask is
		// free: it records no decision and consumes no slot.
		if p, ok := w.brain.(Planner); ok {
			w.askCounts["plan"]++
			got, err := p.Plan(w.view(i))
			if err == nil && validPlan(got) {
				if got.Source == "" {
					got.Source = "stub"
				}
				v.plan, v.planIdx = &got, 0
				w.pushFeed(Event{Tick: w.tick, Villager: v.Name, Action: "plans", Reason: got.Goal, Source: got.Source})
				continue
			}
			// An empty or invalid plan triggers a decision instead (GOAL).
		}
		(*asks)[i]++
		w.askCounts["decision"]++
		d := Decision{Action: "idle", Reason: "no brain"}
		if w.brain != nil {
			if ab, ok := w.brain.(AsyncBrain); ok {
				if ab.Waiting(v.Name) {
					return out // reply in flight: keep the current action
				}
				got, err := ab.Decide(w.view(i))
				if err != nil || got.Action == "" {
					return out // pending: the background ask is in flight
				}
				d = got
			} else {
				got, err := w.brain.Decide(w.view(i))
				if err != nil {
					// A withheld answer (the replay brain: nothing recorded
					// for this villager this tick) keeps the current action,
					// exactly the pending async ask above — M6 serve-save
					// parity.
					return out
				}
				if got.Action != "" {
					d = got
				}
			}
		}
		evs, applied := w.applyDecision(i, d, "decision")
		out = append(out, evs...)
		if !applied || (d.Action != "eat" && d.Action != "gather" &&
			d.Action != "plant" && d.Action != "harvest") {
			return out
		}
	}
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
	w.classCounts["routine"]++
	return []Event{ev}
}

// pushFeed appends one feed event and trims the feed to its last 50 (the
// same trim applyDecision gives recorded decisions).
func (w *World) pushFeed(ev Event) {
	w.feed = append(w.feed, ev)
	if len(w.feed) > 50 {
		w.feed = w.feed[len(w.feed)-50:]
	}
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
	v := &w.villagers[i]
	applied := w.execute(i, d)
	// M4c: a refused gather says why on the feed — "bush empty" is the
	// failure outcome 4's comparison counts (GOAL.md: gathers that fail
	// on an empty bush). The saved decision keeps the brain's reason.
	reason := d.Reason
	if !applied && d.Action == "gather" {
		reason += w.gatherRefusal(i)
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
	switch d.Action {
	case "eat":
		if v.Carry <= 0 {
			v.Action = "idle"
			return false
		}
		v.Carry--
		v.Hunger -= EatRelief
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
			w.noteEmptyBush(i) // M4a: the bush it reached for is empty
			v.Action = "idle"
			return false
		}
		w.bushes[bi].Berries--
		if v.Carry < CarryCap {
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
		if ai < 0 || w.villagers[ai].Carry >= CarryCap {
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
		v.Action = "plant"
		v.Sleeping = false
		return true
	case "harvest":
		fi := w.fieldAt(v.X, v.Y)
		if fi < 0 || !w.field[fi].Ripe() || v.Carry >= CarryCap {
			v.Action = "idle" // not ripe, not on the field, or hands full
			return false
		}
		add := HarvestFood
		if v.Carry+add > CarryCap {
			add = CarryCap - v.Carry
		}
		v.Carry += add
		w.field[fi].Planted = false // the tile is bare again
		w.field[fi].Growth = 0
		v.Action = "harvest"
		v.Sleeping = false
		return true
	case "move_to":
		x, y, ok := parsePoint(d.Target)
		if !ok {
			v.Action = "idle"
			return false
		}
		path := w.pathTo(v.X, v.Y, x, y)
		if len(path) == 0 {
			v.Action = "idle" // already there or unreachable: refuse
			return false
		}
		v.path = path
		v.Action = "move_to"
		v.Sleeping = false
		return true
	default: // idle and anything unknown
		v.Action = "idle"
		v.Sleeping = false
		return false
	}
}

func (w *World) view(i int) VillagerView {
	v := &w.villagers[i]
	nx, ny := w.nearestGatherTile(v.X, v.Y)
	fi := w.fieldAt(v.X, v.Y)
	onField := fi >= 0
	planted, ripe := false, false
	if onField {
		planted, ripe = w.field[fi].Planted, w.field[fi].Ripe()
	}
	nfx, nfy := w.nearestFieldTile(v.X, v.Y)
	var adjTiles []string
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x < 0 || y < 0 || x >= MapSize || y >= MapSize {
			adjTiles = append(adjTiles, "edge")
			continue
		}
		adjTiles = append(adjTiles, w.tileName(y*MapSize+x))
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
		if x < 0 || y < 0 || x >= MapSize || y >= MapSize {
			continue
		}
		if bi, ok := w.bushAt[y*MapSize+x]; ok && w.bushes[bi].Berries == 0 && !tileIn(skip, [2]int{x, y}) {
			adjEmptyBush = true
			break
		}
	}
	return VillagerView{
		Name: v.Name, Hunger: v.Hunger, Energy: v.Energy, Health: v.Health,
		Carry: v.Carry, Night: w.IsNight(), X: v.X, Y: v.Y,
		AdjacentBush: w.adjacentBush(i) >= 0,
		NearestBushX: nx, NearestBushY: ny,
		OnField:           onField,
		FieldPlanted:      planted,
		FieldRipe:         ripe,
		NearestFieldX:     nfx,
		NearestFieldY:     nfy,
		AdjacentVillager:  w.adjacentVillager(i),
		Personality:       v.Personality,
		Time:              w.clockString(w.tick),
		TileUnder:         w.tileName(v.Y*MapSize + v.X),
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

// isBush reports whether a bush stands on tile i (a missing map key is not
// a bush — the zero value would read as one).
func (w *World) isBush(i int) bool {
	_, ok := w.bushAt[i]
	return ok
}

// passable reports whether a villager can stand on (x,y): grass, water and
// trees block (GOAL.md L26: paths avoid water and trees).
func (w *World) passable(x, y int) bool {
	if x < 0 || y < 0 || x >= MapSize || y >= MapSize {
		return false
	}
	return w.tiles[y*MapSize+x] == Grass
}

// gatherRefusal explains a refused gather for the feed: an empty bush stands
// adjacent (the berries are gone) or no bush at all.
func (w *World) gatherRefusal(i int) string {
	v := &w.villagers[i]
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x < 0 || y < 0 || x >= MapSize || y >= MapSize {
			continue
		}
		if w.isBush(y*MapSize + x) {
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
		if x < 0 || y < 0 || x >= MapSize || y >= MapSize {
			continue
		}
		if bi, ok := w.bushAt[y*MapSize+x]; ok && w.bushes[bi].Berries > 0 {
			return bi
		}
	}
	return -1
}

// gatherable reports whether a bush holding berries stands orthogonally
// adjacent to (x,y).
func (w *World) gatherable(x, y int) bool {
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
			continue
		}
		if bi, ok := w.bushAt[ny*MapSize+nx]; ok && w.bushes[bi].Berries > 0 {
			return true
		}
	}
	return false
}

// nearestGatherTile breadth-first searches passable tiles for the nearest
// one adjacent to a bush holding berries; -1,-1 when none is reachable.
func (w *World) nearestGatherTile(x0, y0 int) (int, int) {
	type pt struct{ x, y int }
	seen := map[pt]bool{{x0, y0}: true}
	queue := []pt{{x0, y0}}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			q := pt{p.x + d[0], p.y + d[1]}
			if seen[q] || !w.passable(q.x, q.y) {
				continue
			}
			seen[q] = true
			if w.gatherable(q.x, q.y) {
				return q.x, q.y
			}
			queue = append(queue, q)
		}
	}
	return -1, -1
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
	type pt struct{ x, y int }
	seen := map[pt]bool{{x0, y0}: true}
	queue := []pt{{x0, y0}}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			q := pt{p.x + d[0], p.y + d[1]}
			if seen[q] || !w.passable(q.x, q.y) {
				continue
			}
			seen[q] = true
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
	type pt struct{ x, y int }
	start := pt{x0, y0}
	prev := map[pt]pt{}
	seen := map[pt]bool{start: true}
	queue := []pt{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p.x == x1 && p.y == y1 {
			var steps [][2]int
			cur := pt{x1, y1}
			for cur != start {
				steps = append(steps, [2]int{cur.x, cur.y})
				cur = prev[cur]
			}
			for i, j := 0, len(steps)-1; i < j; i, j = i+1, j-1 {
				steps[i], steps[j] = steps[j], steps[i]
			}
			return steps
		}
		for _, d := range dirs {
			q := pt{p.x + d[0], p.y + d[1]}
			if seen[q] || !w.passable(q.x, q.y) {
				continue
			}
			seen[q] = true
			prev[q] = p
			queue = append(queue, q)
		}
	}
	return nil
}

func (w *World) adjacent(i, j int) bool {
	a, b := &w.villagers[i], &w.villagers[j]
	return abs(a.X-b.X)+abs(a.Y-b.Y) == 1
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

func parsePoint(s string) (int, int, bool) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return 0, 0, false
	}
	x, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	y, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	if x < 0 || y < 0 || x >= MapSize || y >= MapSize {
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
