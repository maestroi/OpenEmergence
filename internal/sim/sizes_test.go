package sim

import (
	"slices"
	"testing"
)

// A farm is a farmhouse in the corner of a full block of field, farms join
// without overlap, and taking one down takes its own squares and no others.
func TestSizesFarm(t *testing.T) {
	w := NewWorld(1)
	w.village.Wood = 100
	for n := range 5 {
		x, y := w.firstBuildTile("farm_plot")
		if why := w.proposeReason("farm_plot", x, y); x < 0 || why != "" {
			t.Fatalf("farm %d at %d,%d: %s", n, x, y, why)
		}
		if _, _, _, touch := w.farmhouse(x, y, w.farmland()); n > 0 && touch == 0 {
			t.Errorf("farm %d does not join the farmland", n)
		}
		w.buildings = append(w.buildings, Building{Kind: "farm_plot", X: x, Y: y, Done: true, Sized: true})
		w.addPlotTiles(len(w.buildings) - 1)
	}
	if want := 16 + 5*farmSquares; len(w.field) != want {
		t.Fatalf("%d field squares, want %d", len(w.field), want)
	}
	seen := map[int]bool{}
	for i := range w.buildings {
		if w.buildings[i].Kind != "farm_plot" {
			continue
		}
		mine := w.plotFields(i)
		if len(mine) != farmSquares {
			t.Errorf("farm %d has %d squares, want %d", i, len(mine), farmSquares)
		}
		for _, k := range mine {
			if seen[k] {
				t.Errorf("field square %d belongs to two farms", k)
			}
			seen[k] = true
		}
	}
	back, err := LoadSave(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if last := len(w.buildings) - 1; !slices.Equal(back.plotFields(last), w.plotFields(last)) {
		t.Error("a save forgets which squares a farm brought")
	}
}

// What stands keeps its size when the rule changes, and so in an old save.
func TestSizesStay(t *testing.T) {
	w := NewWorld(1)
	w.buildings = append(w.buildings, Building{Kind: "well", X: 5, Y: 5, Done: true}, Building{Kind: "well", X: 9, Y: 9, Done: true, Sized: true})
	n := len(w.buildings)
	for _, on := range []int{0, 1} {
		w.SetRule("sizes", on)
		old, _ := w.buildings[n-2].Span()
		small, _ := w.buildings[n-1].Span()
		if old != 2 || small != 1 {
			t.Errorf("sizes %d: wells of %d and %d squares wide, want 2 and 1", on, old, small)
		}
	}
	if fw, fh := w.buildings[0].Span(); fw != 2 || fh != 2 {
		t.Error("the first store is not a small one")
	}
}

// A camp with a store full of food still takes stone for its next house.
func TestSizesRoomForStone(t *testing.T) {
	w := NewWorld(1)
	w.village = Village{Food: w.villageCapacity()*9/10 - 5}
	d := w.doorTile(w.buildings[0])
	v := &w.villagers[0]
	v.X, v.Y, v.Carry, v.CarryStone = d%w.size, d/w.size, 10, 4
	w.haul(0)
	if limit := w.villageCapacity() * 9 / 10; w.village.Food != limit || w.village.Stone != 4 {
		t.Errorf("%d food and %d stone in store, want %d and 4", w.village.Food, w.village.Stone, limit)
	}
}

// A job is on offer while it has a free place, and an answer that comes after
// the last place went is not taken.
func TestSizesPlaces(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 1)
	if n, limited := w.places("farmer"); n != farmPlaces || !limited {
		t.Fatalf("%d places for farmers without a farm, want %d", n, farmPlaces)
	}
	if _, limited := w.places("fisher"); limited {
		t.Error("the lake is full")
	}
	for i := range farmPlaces {
		w.villagers[i].shift.Do = "farmer"
	}
	morning := w.slotOptions("morning")
	if slices.Contains(w.openJobs(5, morning), "farmer") {
		t.Error("a third farmer is asked for with two places")
	}
	if !slices.Contains(w.openJobs(0, morning), "farmer") {
		t.Error("a farmer cannot stay one")
	}
	w.villagers[5].shift.Need, w.villagers[5].shift.Slot = true, "morning"
	if w.applyChoice(5, Choice{Do: "farmer"}, false); w.villagers[5].shift.Do == "farmer" {
		t.Error("a full job was taken")
	}
	w.SetRule("sizes", 0)
	if len(w.openJobs(5, morning)) != len(morning) || w.JobPlaces() != nil {
		t.Error("places without the rule")
	}
}

// A brain that wants everybody to haul gets a few haulers: the others find
// other work, so the store fills before winter.
func TestSizesFewHaulers(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 1)
	for i := range w.villagers {
		w.villagers[i].shift.Need, w.villagers[i].shift.Slot = true, "morning"
		w.applyChoice(i, Choice{Do: "hauler"}, false)
	}
	_, adults, _ := w.people()
	if n, want := w.workersIn("hauler", -1), haulerPlaces+adults/12; n != want {
		t.Errorf("%d of %d adults haul, want %d", n, adults, want)
	}
	w.SetRule("sizes", 0)
	if _, limited := w.places("hauler"); limited {
		t.Error("a limit without the rule")
	}
}
