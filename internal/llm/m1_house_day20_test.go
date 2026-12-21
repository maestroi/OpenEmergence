package llm

// M1 economy rework (GOAL "Buildings", the M1c run leg): the stock village
// raises its house within the first 20 game days. The M1c yardstick runs
// `run --seed 1 --ticks 2880` (20 game days) and greps the feed for
// "finished" with `.days[].buildings.house >= 1` — on the committed tree the
// house site opens on day 26 (the farm_plot-first view burns the 10 starting
// wood down to 6, the wood errand only stocks after the stone is done, and
// the stone errand crawls), so the 2880-tick leg fails while the 4320-tick
// leg (TestHouseFinishesInStockRun) passes. This test pins the faster chain:
// the same seed-1 stock world, 20 game days, at least one house done.

import (
	"testing"

	"openemergence/internal/sim"
)

func TestHouseFinishesByDay20InStockRun(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(NewStub(1))
	for i := 0; i < 20*sim.DayTicks; i++ {
		w.Tick()
	}
	done := 0
	for _, b := range w.Buildings() {
		if b.Kind == "house" && b.Done {
			done++
		}
	}
	if done < 1 {
		t.Errorf("no house finished in the 20-game-day stock run (buildings: %+v)", w.Buildings())
	}
}
