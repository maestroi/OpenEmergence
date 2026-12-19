package sim

// M6 replay (GOAL.md L12/L18/L32): rebuild the world from the save's seed,
// re-applying every recorded decision and god action at its recorded tick —
// the model is never called, the save holds every decision. The per-tick
// state hashes the save carries pin the first tick where the state differs.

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
func ReplaySave(doc SaveDoc) ReplayResult {
	p := NewWorld(doc.Seed)
	god := map[int]bool{}
	for _, g := range doc.God {
		if g.Action == "rain" {
			god[g.Tick] = true
		}
	}
	byTick := map[int][]SaveDecision{}
	for _, d := range doc.Decisions {
		byTick[d.Tick] = append(byTick[d.Tick], d)
	}
	hashes := doc.Hashes
	for t := 1; t <= doc.Tick; t++ {
		if god[t-1] { // recorded at world tick t-1, fires before that tick's step
			p.Rain()
		}
		p.SetBrain(&replayBrain{queue: byTick[t]})
		p.Tick()
		// The save's per-tick hash covers the world state and the tick's
		// recorded decisions (PLAN M6 item), so the replay mixes the same
		// digest over the decisions the save recorded for that tick.
		if t-1 < len(hashes) && mixTickHash(p.StateHash(), decisionDigest(byTick[t])) != hashes[t-1] {
			return ReplayResult{DifferTick: t}
		}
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

// replayBrain hands the engine one villager's recorded decisions for the
// current tick, in recorded order; an ask with nothing left recorded is an
// idle — the divergence the per-tick hash comparison then catches.
type replayBrain struct {
	queue  []SaveDecision
	byName map[string][]SaveDecision
	next   map[string]int
}

func (b *replayBrain) Decide(v VillagerView) (Decision, error) {
	if b.byName == nil {
		b.byName = map[string][]SaveDecision{}
		b.next = map[string]int{}
		for _, d := range b.queue {
			b.byName[d.Villager] = append(b.byName[d.Villager], d)
		}
	}
	list := b.byName[v.Name]
	i := b.next[v.Name]
	if i >= len(list) {
		return Decision{Action: "idle", Reason: "no recorded decision"}, nil
	}
	b.next[v.Name] = i + 1
	d := list[i]
	return Decision{Action: d.Action, Target: d.Target, Say: d.Say, Reason: d.Reason, Source: d.Source}, nil
}
