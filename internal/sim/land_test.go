package sim

import (
	"math"
	"slices"
	"testing"
)

// The ground comes from the seed: the map stays as it was, a world from a save
// has the same ground, and without the rule there is none.
func TestLandGround(t *testing.T) {
	for _, size := range MapSizes {
		for seed := int64(1); seed <= 8; seed++ {
			w := NewWorldSized(seed, 20, 1, size)
			soil, stony := w.Soil(), w.Stony()
			near := 0
			for _, s := range soil {
				if w.tiles[s] != Grass || w.isBush(s) || w.isField(s) || w.rockAt[s] > 0 {
					t.Fatalf("size %d seed %d: soil on a square that is taken", size, seed)
				}
				if math.Hypot(float64(s%size-size/2), float64(s/size-size/2)) < soilFar+soilRadius {
					near++
				}
			}
			if near < 5*PlotFieldTiles || len(stony) == 0 {
				t.Errorf("size %d seed %d: %d squares of soil near the middle, %d of stony ground", size, seed, near, len(stony))
			}
			back, err := LoadSave(w.Snapshot())
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(back.Soil(), soil) || !slices.Equal(back.Stony(), stony) {
				t.Errorf("size %d seed %d: a save has other ground", size, seed)
			}
		}
	}
}

// Crops on good soil are ripe sooner, a pit on stony ground gives a stone sooner.
func TestLandGives(t *testing.T) {
	w := NewWorld(1)
	soil := w.Soil()[0]
	w.field = []FieldTile{{X: soil % w.size, Y: soil / w.size, Planted: true}, {X: FieldX0, Y: FieldY0, Planted: true}}
	w.villagers = nil
	for range 100 {
		w.Tick()
	}
	if good, plain := w.field[0].Growth, w.field[1].Growth; good != plain+50 {
		t.Errorf("grown %d on good soil and %d elsewhere, want 50 more", good, plain)
	}
	pit := Building{Kind: "quarry_pit"}
	for _, s := range w.Stony() {
		if pit.X, pit.Y = s%w.size, s/w.size; w.stonyPit(pit.X, pit.Y) {
			break
		}
	}
	if on, off := w.pitWork(&pit), w.pitWork(&Building{Kind: "quarry_pit", X: soil % w.size, Y: soil / w.size}); on >= off {
		t.Errorf("a stone takes %d on stony ground and %d elsewhere", on, off)
	}
}

// Nothing is built on the field of a farm; before, only the field from the first
// day was safe, and farms lost squares to houses and to each other.
func TestLandKeepsFields(t *testing.T) {
	w := NewWorld(1)
	w.village.Wood = 100
	x, y := w.firstBuildTile("farm_plot")
	w.buildings = append(w.buildings, Building{Kind: "farm_plot", X: x, Y: y, Done: true})
	w.addPlotTiles(len(w.buildings) - 1)
	for _, f := range w.field[16:] {
		for _, kind := range []string{"house", "farm_plot"} {
			if w.clearFootprint(kind, f.X, f.Y) {
				t.Errorf("a %s may stand on the field at %d,%d", kind, f.X, f.Y)
			}
		}
	}
}

// Nothing is built across a river with the bridge far away: seed 58 kept such a
// store open for good, 12 squares from the last one and 90 steps on foot.
func TestLandNotAcrossTheRiver(t *testing.T) {
	w := NewWorld(1)
	st := w.buildings[0]
	x, y := st.X+8, st.Y
	for t := range w.tiles { // open grass, and a river with no way across but at the edge
		w.tiles[t] = Grass
		if t%w.size == st.X+5 && t/w.size < w.size-1 {
			w.tiles[t] = Water
		}
	}
	w.bushes, w.bushAt, w.rockAt, w.field = nil, map[int]int{}, map[int]int{}, nil
	if s := w.rate("house")(x, y); s.score >= 0 {
		t.Errorf("a house across the river is judged fine: %+v", s)
	}
	if s := w.rate("house")(st.X-6, st.Y); s.score < 0 {
		t.Error("a house on this side is refused")
	}
}
