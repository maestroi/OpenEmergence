package llm

// Throwaway measurement 2: daily stock/survivors curve and talk-pair dynamics
// of the seed-1 stub world (20 villagers, 4320 ticks).

import (
	"testing"

	"openemergence/internal/sim"
)

func TestBirthsProbe2(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(NewStub(1))
	talks := map[[2]int]int{}
	prevFeed := 0
	for day := 0; day < 30; day++ {
		for i := 0; i < sim.DayTicks; i++ {
			w.Tick()
		}
		// count talk feed events this day
		for _, ev := range w.Feed() {
			_ = ev
		}
		st := w.VillageStock()
		t.Logf("day %2d: pop %2d food %3d wood %2d stone %2d fish %2d houses %d",
			day, w.Survivors(), st.Food, st.Wood, st.Stone, st.Fish, countHouses(w))
	}
	_ = talks
	_ = prevFeed
	// relation histogram
	hist := map[int]int{}
	pairs := [][2]int{}
	for i := 0; i < 20; i++ {
		for j := i + 1; j < 20; j++ {
			a, b := w.Relation(i, j), w.Relation(j, i)
			m := min(a, b)
			hist[m/10*10]++
			if m >= 15 {
				pairs = append(pairs, [2]int{i, j})
			}
		}
	}
	t.Logf("mutual-score histogram (bucket->pairs): %v", hist)
	for _, p := range pairs {
		t.Logf("pair %d/%d: %d/%d", p[0], p[1], w.Relation(p[0], p[1]), w.Relation(p[1], p[0]))
	}
}

func countHouses(w *sim.World) int {
	n := 0
	for _, b := range w.Buildings() {
		if b.Kind == "house" && b.Done {
			n++
		}
	}
	return n
}
