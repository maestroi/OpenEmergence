package sim

// M6 replay (GOAL.md L12/L18/L32): rebuild the world from the save's seed,
// re-applying every recorded decision and god action at its recorded tick —
// the model is never called, the save holds every decision. The per-tick
// state hashes the save carries pin the first tick where the state differs.

import "errors"

// errNoRecordedDecision is the replay brain's withheld answer: the save
// recorded nothing for this villager this tick (serve's reply for the ask is
// still in flight), so the engine keeps the villager's current action.
var errNoRecordedDecision = errors.New("no recorded decision")

// ReplayResult is what a replay of one save document produced.
type ReplayResult struct {
	OK         bool   // the replayed world matched the save, hash and all
	Hash       uint64 // the replayed world's final state hash
	DifferTick int    // first tick where the state differs (0 when OK)
	Err        error  // the save could not be read as a world at all
}

// ReplaySave re-applies a save document's decisions and god actions from its
// seed. God actions fire when the replayed world stands on the tick they were
// recorded at (Rain() records the tick it fired on), and each tick's recorded
// decisions are handed to the engine in recorded order — the same ask order
// the recorded run had, so the world evolves identically. After every tick
// the replayed StateHash is compared against the save's recorded hash for
// that tick; the first mismatch is the first differing tick. With no
// per-tick hashes the final state is compared against the save's own world.
// A windowed save that carries the raw per-tick state hashes (`states`)
// re-pins every tick's decision digest, so a decision shifted anywhere inside
// the window is caught at the tick it left or joined (M6 tamper clause).
func ReplaySave(doc SaveDoc) ReplayResult {
	doc = scrubSaveDoc(beforeRules(doc))
	// M7 (GOAL.md L42): a windowed save (baseTick > 0 — an autosave holding
	// the whole world state plus the decisions since the previous autosave)
	// never replays history: the saved world is the reference, and the last
	// recorded per-tick hash pins it against the decisions the document
	// carries. A replay never calls a model either way.
	if doc.BaseTick > 0 {
		if len(doc.Hashes) == 0 {
			return ReplayResult{Err: errors.New("replay: windowed save carries no hashes")}
		}
		for _, d := range doc.Decisions {
			if d.Tick <= doc.BaseTick {
				return ReplayResult{Err: errors.New("replay: windowed save holds a decision before its baseTick")}
			}
		}
		// M6 tamper clause on a windowed save (2026-12-21): the document
		// carries the raw state hash of every tick in the window, so each
		// tick's recorded decision digest is re-pinned against it — a
		// decision shifted inside the window breaks the tick it left or
		// joined, not only the last tick's digest.
		if len(doc.States) == len(doc.Hashes) && len(doc.States) > 0 {
			byTick := map[int][]SaveDecision{}
			for _, d := range doc.Decisions {
				byTick[d.Tick] = append(byTick[d.Tick], d)
			}
			for i, h := range doc.Hashes {
				t := doc.BaseTick + i + 1
				if mixTickHash(doc.States[i], decisionDigest(byTick[t])) != h {
					return ReplayResult{DifferTick: t}
				}
			}
		}
		w, err := LoadSave(doc)
		if err != nil {
			return ReplayResult{Err: err}
		}
		var last []SaveDecision
		for _, d := range doc.Decisions {
			if d.Tick == doc.Tick {
				last = append(last, d)
			}
		}
		want := doc.Hashes[len(doc.Hashes)-1]
		if mixTickHash(w.StateHash(), decisionDigest(last)) != want {
			return ReplayResult{DifferTick: doc.Tick}
		}
		return ReplayResult{OK: true, Hash: want}
	}
	if err := CheckMapSize(doc.mapSize()); err != nil {
		return ReplayResult{Err: err}
	}
	p := NewWorldSized(doc.Seed, doc.VillagerCount, doc.ResourceScale, doc.mapSize())
	p.docModelRun = doc.ModelRun // T4: the model-first loop's rec leg
	p.oldAges = true             // until the log says "ages" (giveAges)
	// T3b: a pre-change document (no RulesFormat 1) was saved under the
	// pre-change defaults; the replayed world starts under them too, so it
	// goes on under the rules the save was made with (M9: "loads and replays
	// under the rules it was saved with").
	if doc.RulesFormat != 1 {
		if err := applyPreChangeDefaults(p); err != nil {
			return ReplayResult{Err: err}
		}
	}
	// goal-5 M2c: every god action recorded at a tick — rain and the admin
	// actions alike, with their parameters — fires before the next tick, in
	// recorded order (GOAL "Facts about the target": replaying a world with
	// its recorded admin changes gives the same state hash).
	god := map[int][]SaveGod{}
	for _, g := range doc.God {
		god[g.Tick] = append(god[g.Tick], g)
	}
	byTick := map[int][]SaveDecision{}
	for _, d := range doc.Decisions {
		byTick[d.Tick] = append(byTick[d.Tick], d)
	}
	// goal-3 GOAL outcome 9: the save records every landed plan with its
	// tick, so the replay re-runs the engine's plan-arrival handler (a valid
	// plan is held and its steps run; an invalid one asks a decision, holding
	// the ask slot the live run held) instead of letting the routine layer
	// fill the gap (M6 replay parity under plan asks). T4: a synchronous
	// plan (Sync) does not ride the arrival handler — the replay re-sets it
	// through the Planner path at the tick and trigger where the live run
	// answered it, without the extra ask the handler fires for async plans.
	plansByTick := map[int][]PlanArrival{}
	syncByTick := map[int]map[string][]Plan{}
	for _, p := range doc.Plans {
		if p.Sync {
			m := syncByTick[p.Tick]
			if m == nil {
				m = map[string][]Plan{}
				syncByTick[p.Tick] = m
			}
			m[p.Villager] = append(m[p.Villager], Plan{Goal: p.Goal, Steps: p.Steps, Source: p.Source})
			continue
		}
		plansByTick[p.Tick] = append(plansByTick[p.Tick], PlanArrival{
			Name: p.Villager, OK: p.OK,
			Plan: Plan{Goal: p.Goal, Steps: p.Steps, Source: p.Source},
		})
	}
	hashes := doc.Hashes
	for t := 1; t <= doc.Tick; t++ {
		if len(god[t-1]) > 0 { // recorded at world tick t-1, fires before that tick's step
			for _, g := range god[t-1] {
				applyGodAction(p, g)
			}
		}
		p.SetBrain(&replayBrain{queue: byTick[t], plans: plansByTick[t], sync: syncByTick[t]})
		p.Tick()
		// The save's per-tick hash covers the world state and the tick's
		// recorded decisions (PLAN M6 item), so the replay mixes the same
		// digest over the decisions the save recorded for that tick.
		if t-1 < len(hashes) && mixTickHash(p.StateHash(), decisionDigest(byTick[t])) != hashes[t-1] {
			return ReplayResult{DifferTick: t}
		}
	}
	// goal-5 M2c QA reopen: a god action recorded at the save's own current
	// tick happens after that tick's recorded hash (the panel acts between
	// ticks), so it fires after the last tick's step and before the final
	// state comparison — a save taken right after an admin change must replay
	// to the same hash, not differ at its last tick.
	for _, g := range god[doc.Tick] {
		applyGodAction(p, g)
	}
	got := p.StateHash()
	// The save's own world is the other pin: a save whose recorded state does
	// not match what its decisions rebuild differs at its last tick.
	if ref, err := LoadSave(doc); err == nil && got != ref.StateHash() {
		return ReplayResult{DifferTick: doc.Tick}
	}
	// The replay's state line is the save's last per-tick hash (world state +
	// the tick's decision digest), so `replay` prints what the save recorded.
	return ReplayResult{OK: true, Hash: mixTickHash(got, decisionDigest(byTick[doc.Tick]))}
}

// applyGodAction re-applies one recorded god action to a replayed world
// (goal-5 M2c: the admin changes ride the replay, in recorded order).
func applyGodAction(w *World, g SaveGod) {
	switch g.Action {
	case "rain":
		w.Rain()
	case "add_stock":
		w.AdminAddStock(g.Kind, g.Amount)
	case "add_villager":
		w.AdminAddVillager()
	case "feed":
		w.AdminFeed(g.ID)
	case "wake":
		w.AdminWake(g.ID)
	case "upgrade":
		w.AdminUpgrade(g.ID)
	case "demolish":
		w.AdminDemolish(g.ID)
	case "fire": // goal-9 M1: the picked index, so the replay strikes the same building
		w.AdminFire(g.ID)
	case "set_rule":
		w.Rules().Set(g.Rule, g.Value)
	case "reset_rules":
		w.Rules().Reset()
	case "ages":
		w.oldAges = false
	case "rename_family": // families are out of the state hash, but the
		// replay's book must carry the same names as the live one did
		w.renameFamily(g.ID, g.Name)
	}
}

// replayBrain hands the engine one villager's recorded decisions for the
// current tick, in recorded order; an ask with nothing recorded is withheld
// (an error) — the villager keeps its current action, exactly the serve ask
// whose reply is still in flight (M6 serve-save parity: serve's replies land
// a tick after the ask that started them and are recorded at the arrival
// tick, so an applied idle fallback would reset the action one tick early).
type replayBrain struct {
	queue    []SaveDecision
	plans    []PlanArrival     // the plans the save recorded for this tick (outcome 9)
	sync     map[string][]Plan // the synchronous plans the save recorded for this tick (T4)
	byName   map[string][]SaveDecision
	next     map[string]int
	nextSync map[string]int
}

// Plan is the Planner leg of the replay (T4): a synchronous day plan the
// save recorded for this villager at this tick is re-set where the live run
// answered it — the engine's plan-ask path, so the trigger, the clearing and
// the step flow all run exactly as they ran live. A villager with nothing
// recorded falls through to the no-plan path, which drains the recorded
// decisions (M6 parity).
func (b *replayBrain) Plan(v VillagerView) (Plan, error) {
	list := b.sync[v.Name]
	i := b.nextSync[v.Name]
	if i >= len(list) {
		return Plan{}, errNoRecordedDecision
	}
	if b.nextSync == nil {
		b.nextSync = map[string]int{}
	}
	b.nextSync[v.Name] = i + 1
	return list[i], nil
}

// PlanArrivals hands the engine the plans the save recorded for this tick, so
// the engine's plan-arrival handler re-runs exactly as the live run ran it
// (a valid plan is held and its steps run; an invalid one asks a decision).
func (b *replayBrain) PlanArrivals() []PlanArrival { return b.plans }

func (b *replayBrain) Decide(v VillagerView) (Decision, error) {
	b.ensure()
	list := b.byName[v.Name]
	i := b.next[v.Name]
	if i >= len(list) {
		return Decision{}, errNoRecordedDecision
	}
	b.next[v.Name] = i + 1
	d := list[i]
	return d.decision(), nil
}

func (d SaveDecision) decision() Decision {
	return Decision{Action: d.Action, Target: d.Target, Say: d.Say, Reason: d.Reason, Source: d.Source, Job: d.Job}
}

// landed takes this tick's replies that arrived between ticks out of the
// queue, in recorded order.
func (b *replayBrain) landed() []SaveDecision {
	var out, rest []SaveDecision
	for _, d := range b.queue {
		if d.Landed {
			out = append(out, d)
		} else {
			rest = append(rest, d)
		}
	}
	b.queue, b.byName = rest, nil
	return out
}

// ensure builds the per-villager decision lists once.
func (b *replayBrain) ensure() {
	if b.byName == nil {
		b.byName = map[string][]SaveDecision{}
		b.next = map[string]int{}
		for _, d := range b.queue {
			b.byName[d.Villager] = append(b.byName[d.Villager], d)
		}
	}
}

// hasRecordedFor reports whether an unanswered recorded decision is queued for
// this villager at the current tick (the engine consumes it at the arrival the
// recorded run's plan flow ran a step — M6 replay parity).
func (b *replayBrain) hasRecordedFor(name string) bool {
	b.ensure()
	return b.next[name] < len(b.byName[name])
}
