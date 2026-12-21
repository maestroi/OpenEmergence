package llm

// Throwaway measurement: does the seed-1 stub world (20 villagers, 4320
// ticks) ever meet GOAL's birth preconditions — a house with beds, a pair of
// bed-sharing adults each scoring the other >=50, food >= 2 per villager?

import (
	"testing"

	"openemergence/internal/sim"
)

func TestBirthsProbe(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(NewStub(1))
	houseTick := -1
	for i := 0; i < 4320; i++ {
		w.Tick()
		for _, b := range w.Buildings() {
			if b.Kind == "house" && b.Done && houseTick < 0 {
				houseTick = i
			}
		}
	}
	t.Logf("house done at tick %d, tick now %d", houseTick, w.CurrentTick())
	t.Logf("stock %+v survivors %d", w.VillageStock(), w.Survivors())
	// beds
	bedHolders := []int{}
	for _, v := range w.Villagers() {
		if !v.Dead && v.Home >= 0 {
			bedHolders = append(bedHolders, v.ID)
		}
	}
	t.Logf("bed holders: %v", bedHolders)
	// best mutual pair overall and among bed holders
	best := 0
	bestPair := ""
	for i := 0; i < 20; i++ {
		for j := i + 1; j < 20; j++ {
			a, b := w.Relation(i, j), w.Relation(j, i)
			m := min(a, b)
			if m > best {
				best = m
				bestPair = itoa(i) + "/" + itoa(j)
			}
		}
	}
	t.Logf("best mutual pair: %s score %d", bestPair, best)
	bestBed, bestBedPair := 0, ""
	for _, i := range bedHolders {
		for _, j := range bedHolders {
			if i >= j {
				continue
			}
			m := min(w.Relation(i, j), w.Relation(j, i))
			if m > bestBed {
				bestBed = m
				bestBedPair = itoa(i) + "/" + itoa(j)
			}
		}
	}
	t.Logf("best mutual bed pair: %s score %d", bestBedPair, bestBed)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	s := ""
	for i > 0 {
		s = string(rune('0'+i%10)) + s
		i /= 10
	}
	return s
}
