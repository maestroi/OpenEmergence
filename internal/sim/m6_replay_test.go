package sim

// M6 Saves replay exactly (GOAL.md L12/L18/L32): ReplaySave rebuilds the
// world from the save's seed, decisions and god actions — never the model —
// and the per-tick state hashes it replays against pin the first differing
// tick. Expectations are GOAL.md's own numbers (rain ripens in 144 ticks,
// L9/L25) and the save contract (PLAN: decisions+god with tick).

import "testing"

// scriptBrain is a fixed script of decisions per villager, so a test world
// evolves only through decisions — exactly what a replay can reproduce.
type scriptBrain struct {
	byName map[string][]Decision
	next   map[string]int
}

func newScriptBrain() *scriptBrain {
	return &scriptBrain{byName: map[string][]Decision{}, next: map[string]int{}}
}

func (b *scriptBrain) script(name string, ds ...Decision) {
	b.byName[name] = append(b.byName[name], ds...)
}

func (b *scriptBrain) Decide(v VillagerView) (Decision, error) {
	list := b.byName[v.Name]
	if b.next[v.Name] >= len(list) {
		return Decision{Action: "idle", Reason: "script exhausted"}, nil
	}
	d := list[b.next[v.Name]]
	b.next[v.Name]++
	return d, nil
}

// TestM6ReplayReproducesRecordedRun: a save from a scripted run replays to
// the same state hash, and a save with no god action (god: null, the QA note)
// replays too.
func TestM6ReplayReproducesRecordedRun(t *testing.T) {
	w := NewWorld(7)
	b := newScriptBrain()
	for _, v := range w.Villagers() {
		b.script(v.Name, Decision{Action: "move_to", Target: "30,30", Reason: "to the field"})
	}
	w.SetBrain(b)
	for i := 0; i < 60; i++ {
		w.Tick()
	}
	doc := w.Snapshot()
	if doc.God != nil {
		t.Fatalf("test world must have no god actions (nil-tolerance case), got %v", doc.God)
	}
	res := ReplaySave(doc)
	if res.Err != nil {
		t.Fatalf("replay error: %v", res.Err)
	}
	if !res.OK {
		t.Fatalf("clean save must replay ok, got differ at tick %d", res.DifferTick)
	}
	// The replay's state line is the save's last per-tick hash (world state +
	// that tick's decision digest — the hash covers the decision log).
	last := doc.Hashes[len(doc.Hashes)-1]
	if res.Hash != last {
		t.Fatalf("replay hash %016x != save's last tick hash %016x", res.Hash, last)
	}
}

// TestM6ReplayRainTicksAlign: god actions fire at the tick they were
// recorded at, so rain-shortened crop growth (GOAL.md L9/L25: ripe in 144
// ticks while it rains) reproduces tick for tick. A crop planted at spawn
// ripens inside the rain; the replay must not drift a tick either way.
func TestM6ReplayRainTicksAlign(t *testing.T) {
	w := NewWorldScaled(3, 10, 1) // the replay-parity golden rides the 10-villager world: a sync scripted brain
	w.SetRule("shifts", 0)        // T3a (recorded: the replay rebuilds the world from its defaults): the default world lives by thriving (shifts on); this test pins the ask-driven world
	// chains asks differently from a replay drain under 9 simultaneous askers (the
	// recorded sync-stub dead end, LESSONS); serve+model replay stays exact (m6_asyncreplay)
	b := newScriptBrain()
	for _, v := range w.Villagers() {
		b.script(v.Name,
			Decision{Action: "move_to", Target: "30,30", Reason: "to the field"},
			Decision{Action: "plant", Reason: "plant the field"})
	}
	w.SetBrain(b)
	w.Rain() // god action at tick 0, as `run --rain-at 0` fires it
	planted := false
	for i := 0; i < 200; i++ {
		w.Tick()
		for _, f := range w.Field() {
			if f.Planted {
				planted = true
			}
		}
	}
	if !planted {
		t.Fatal("test world never planted a field tile")
	}
	doc := w.Snapshot()
	// T3a: the rule pin is recorded (the replay rebuilds the world from its
	// defaults), so the save holds the set_rule god beside the rain one.
	if len(doc.God) != 2 || doc.God[0].Tick != 0 || doc.God[0].Action != "set_rule" || doc.God[1].Tick != 0 || doc.God[1].Action != "rain" {
		t.Fatalf("save must hold the god actions with their ticks, got %v", doc.God)
	}
	res := ReplaySave(doc)
	if res.Err != nil {
		t.Fatalf("replay error: %v", res.Err)
	}
	last := doc.Hashes[len(doc.Hashes)-1]
	if !res.OK || res.Hash != last {
		t.Fatalf("rain run must replay exactly (god tick alignment), got %+v", res)
	}
}

// TestM6ReplayTamperedDecisionTick: moving one recorded decision to another
// tick makes the state differ; the first differing tick is reported (the
// spawn event asks every villager at tick 1, so the shifted decision is
// missing there).
func TestM6ReplayTamperedDecisionTick(t *testing.T) {
	w := NewWorld(7)
	w.SetRule("shifts", 0) // T3a (recorded: the replay rebuilds the world from its defaults): the default world lives by thriving (shifts on); this test pins the ask-driven world
	b := newScriptBrain()
	for _, v := range w.Villagers() {
		b.script(v.Name, Decision{Action: "move_to", Target: "30,30", Reason: "to the field"})
	}
	w.SetBrain(b)
	for i := 0; i < 60; i++ {
		w.Tick()
	}
	doc := w.Snapshot()
	doc.Decisions[0].Tick++
	res := ReplaySave(doc)
	if res.Err != nil {
		t.Fatalf("replay error: %v", res.Err)
	}
	if res.OK {
		t.Fatal("tampered save must not replay ok")
	}
	if res.DifferTick != 1 {
		t.Fatalf("first differing tick must be 1 (spawn ask), got %d", res.DifferTick)
	}
}
