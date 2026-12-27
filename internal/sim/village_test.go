package sim

import (
	"reflect"
	"testing"
)

// needJobBrain scripts the M1d-pre job channel the way the stub uses it
// (GOAL "Jobs"): a decision names the job the villager works by need — a
// scarce storehouse (under 2 food per villager) names fishers and farmers, a
// plentiful one (over 5) names builders. The engine routes the named job onto
// the villager; the brain itself only names.
type needJobBrain struct {
	n int // asks answered so far
}

func (b *needJobBrain) Decide(v VillagerView) (Decision, error) {
	b.n++
	role := "builder"
	if v.VillageFood < 2*v.Villagers {
		role = "fisher"
		if b.n%2 == 0 {
			role = "farmer"
		}
	} else if v.VillageFood > 5*v.Villagers {
		role = "builder"
	}
	return Decision{Action: "idle", Job: role, Source: "stub"}, nil
}

// TestJobsByNeed pins goal-4 M1d-pre's job channel (GOAL "Jobs": a villager
// names its job and the job can change from one day to the next): a decision
// that names a job routes it onto the villager (Villager.Job), the name rides
// the recorded decision, the save and the state hash, a child never takes a
// job and an unknown name is refused — and the need rule's shape holds
// through the channel: a scripted need-brain leaves more fishers+farmers in a
// scarce village than in a plentiful one.
func TestJobsByNeed(t *testing.T) {
	// 1. The engine routes a named job onto the villager, and records it —
	// even when the named action itself is refused (naming is the decision's
	// content; an idle action applies as false).
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(&needJobBrain{})
	w.applyDecision(0, Decision{Action: "idle", Job: "fisher", Source: "stub"}, "decision")
	if got := w.villagers[0].Job; got != "fisher" {
		t.Errorf("a decision naming %q must route onto the villager, got %q", "fisher", got)
	}
	ds := w.Decisions()
	if len(ds) == 0 || ds[len(ds)-1].Job != "fisher" {
		t.Errorf("the named job must ride the recorded decision, got %+v", ds)
	}
	// 2. A child never works (GOAL "Families and births"): a named job is refused.
	w.villagers[1].IsChild = true
	w.applyDecision(1, Decision{Action: "idle", Job: "fisher", Source: "stub"}, "decision")
	if got := w.villagers[1].Job; got != "none" {
		t.Errorf("a child must never take a job, got %q", got)
	}
	w.villagers[1].IsChild = false
	// 3. An unknown job name is refused.
	w.applyDecision(0, Decision{Action: "idle", Job: "chef", Source: "stub"}, "decision")
	if got := w.villagers[0].Job; got != "fisher" {
		t.Errorf("an unknown job name must be refused, job became %q", got)
	}
	// 4. The job rides the save and the state hash (GOAL "Conventions").
	doc := w.Snapshot()
	if doc.Villagers[0].Job != "fisher" {
		t.Errorf("save villager job %q, want fisher", doc.Villagers[0].Job)
	}
	w2, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	if w2.villagers[0].Job != "fisher" {
		t.Errorf("loaded villager job %q, want fisher", w2.villagers[0].Job)
	}
	doc.Villagers[0].Job = "farmer"
	w3, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave (tampered): %v", err)
	}
	if w3.StateHash() == w.StateHash() {
		t.Error("state hash must cover the job (GOAL Conventions: replay stays exact)")
	}
	// 5. The replay brain hands the named job back, so a replay re-applies it.
	rb := &replayBrain{queue: w.Decisions()}
	rb.ensure()
	d, err := rb.Decide(w.view(0))
	if err != nil || d.Job != "fisher" {
		t.Errorf("replay must return the recorded job: %q, %v", d.Job, err)
	}
	// 6. The need rule's shape through the channel: a scarce village (the
	// scripted brain names fisher/farmer) ends with more fishers+farmers than
	// a plentiful one (it names builders).
	scarce := NewWorld(1)
	scarce.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	scarce.village.Food = 0         // under 2 food per villager
	scarce.SetBrain(&needJobBrain{})
	plentiful := NewWorld(1)
	plentiful.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	plentiful.village.Food = 100       // over 5 per villager (cap 100/storehouse)
	plentiful.SetBrain(&needJobBrain{})
	for i := 0; i < 3; i++ {
		scarce.Tick()
		plentiful.Tick()
	}
	count := func(w *World, role string) int {
		n := 0
		for _, v := range w.villagers {
			if v.Job == role {
				n++
			}
		}
		return n
	}
	sFood := count(scarce, "fisher") + count(scarce, "farmer")
	pFood := count(plentiful, "fisher") + count(plentiful, "farmer")
	if sFood <= pFood {
		t.Errorf("jobs must shift with need: scarce fisher+farmer %d, plentiful %d", sFood, pFood)
	}
	if count(scarce, "builder") != 0 {
		t.Errorf("a scarce village names no builders, got %d", count(scarce, "builder"))
	}
}

// TestVillageWorld pins the goal-4 stock world (GOAL.md "How a person uses
// it", PLAN M1a): 20 villagers, one storehouse beside the field holding
// 20 food + 10 wood, no houses, villagers with no job. The village rides the
// save and the state hash (GOAL "Conventions"), so a save round trip keeps
// stock, buildings and jobs, and a tampered stock differs in the hash.
func TestVillageWorld(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	if n := len(w.Villagers()); n != 20 {
		t.Fatalf("stock world: %d villagers, want 20 (GOAL-4 default)", n)
	}
	stock := w.VillageStock()
	if stock.Food != 20 || stock.Wood != 10 || stock.Stone != 0 || stock.Fish != 0 { // starting_stock 20 (the GOAL-4 stock world, M1a golden)
		t.Errorf("storehouse stock %+v, want food 20 wood 10 stone 0 fish 0", stock)
	}
	bs := w.Buildings()
	if len(bs) != 1 {
		t.Fatalf("want exactly one building (the storehouse, no houses), got %+v", bs)
	}
	if bs[0].Kind != "storehouse" || !bs[0].Done {
		t.Errorf("the stock building must be a finished storehouse, got %+v", bs[0])
	}
	// Beside the field: one footprint tile orthogonally adjacent to a field
	// tile, and every footprint tile grass.
	adj := false
	for _, f := range w.Field() {
		for dx := 0; dx < 2; dx++ {
			for dy := 0; dy < 2; dy++ {
				man := f.X - bs[0].X - dx
				if man < 0 {
					man = -man
				}
				mdy := f.Y - bs[0].Y - dy
				if mdy < 0 {
					mdy = -mdy
				}
				if man+mdy == 1 {
					adj = true
				}
			}
		}
	}
	if !adj {
		t.Errorf("storehouse at (%d,%d) is not beside the field at (%d,%d)", bs[0].X, bs[0].Y, FieldX0, FieldY0)
	}
	for _, v := range w.Villagers() {
		if v.Job != "none" {
			t.Fatalf("villager %s starts with job %q, want none", v.Name, v.Job)
		}
	}
	// The save carries the village: stock, buildings and jobs.
	doc := w.Snapshot()
	if doc.Village.Food != 20 || doc.Village.Wood != 10 {
		t.Errorf("save village %+v, want food 20 wood 10", doc.Village)
	}
	if len(doc.Buildings) != 1 || doc.Buildings[0].Kind != "storehouse" || !doc.Buildings[0].Done {
		t.Errorf("save buildings %+v, want one finished storehouse", doc.Buildings)
	}
	w2, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	if got := w2.VillageStock(); got != stock {
		t.Errorf("loaded stock %+v, want %+v", got, stock)
	}
	if got := w2.Buildings(); len(got) != 1 || !reflect.DeepEqual(got[0], bs[0]) {
		t.Errorf("loaded buildings %+v, want %+v", got, bs)
	}
	for i, v := range w2.Villagers() {
		if v.Job != "none" {
			t.Fatalf("loaded villager %s job %q, want none", v.Name, v.Job)
		}
		_ = i
	}
	// The state hash covers the village stock: a tampered document differs.
	doc.Village.Food = 21
	w3, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave (tampered): %v", err)
	}
	if w3.StateHash() == w.StateHash() {
		t.Error("state hash must cover the village stock (GOAL Conventions: replay stays exact)")
	}
}
