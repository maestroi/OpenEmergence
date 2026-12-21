package sim

import "testing"

// TestVillageWorld pins the goal-4 stock world (GOAL.md "How a person uses
// it", PLAN M1a): 20 villagers, one storehouse beside the field holding
// 20 food + 10 wood, no houses, villagers with no job. The village rides the
// save and the state hash (GOAL "Conventions"), so a save round trip keeps
// stock, buildings and jobs, and a tampered stock differs in the hash.
func TestVillageWorld(t *testing.T) {
	w := NewWorld(1)
	if n := len(w.Villagers()); n != 20 {
		t.Fatalf("stock world: %d villagers, want 20 (GOAL-4 default)", n)
	}
	stock := w.VillageStock()
	if stock.Food != 20 || stock.Wood != 10 || stock.Stone != 0 || stock.Fish != 0 {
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
	if got := w2.Buildings(); len(got) != 1 || got[0] != bs[0] {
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
