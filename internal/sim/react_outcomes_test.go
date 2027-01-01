package sim_test

import (
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestReactOutcomes12 is GOAL "Success looks like" outcomes 3 and 4, the
// way GOAL states them: the built-in brain, default rules, map 64,
// seeds 1 to 12, 300 days, run side by side. Of the births, deaths and
// burned buildings with somebody close, at least 90% get a visitor on
// the same or the next day, and between 30% and 80% of those asked go.
// With reactions on the twelve villages together keep at least 95% of
// the people and of the food in store of the run with the rule off, and
// at most 5 more people starve in all twelve together.
func TestReactOutcomes12(t *testing.T) {
	type outcome struct {
		events, asked, went, visited, askedEvents, expired, trips int
		pop                                                       [2]int // survivors at days 200, 300
		food                                                      [2]int // food and fish in store at days 200, 300
		starved                                                   int
	}
	run := func(seed int64, on bool) outcome {
		w := sim.NewWorld(seed)
		w.SetRule("own_plans", 0) // pinning the reaction goal's game, before own plans
		if !on {
			if err := w.SetRule("day_talk", 0); err != nil {
				t.Error(err)
			}
		}
		w.SetBrain(llm.NewStub(seed))
		var o outcome
		for day := 0; day < 300; day++ {
			for range sim.DayTicks {
				w.Tick()
			}
			switch day + 1 {
			case 200, 300:
				o.pop[(day+1)/100-2] = w.Survivors()
				food, _, _, fish := w.Stock()
				o.food[(day+1)/100-2] = food + fish
			}
		}
		o.events, o.asked, o.went, o.visited, o.askedEvents, o.expired, o.trips, _ = w.ReactStats()
		for _, d := range w.Deaths() {
			if d.Cause == "starved" {
				o.starved++
			}
		}
		return o
	}
	results, offResults := make([]outcome, 12), make([]outcome, 12)
	var wg sync.WaitGroup
	for s := 1; s <= 12; s++ {
		wg.Add(1)
		go func(s int) {
			defer wg.Done()
			results[s-1] = run(int64(s), true)
			offResults[s-1] = run(int64(s), false)
		}(s)
	}
	wg.Wait()
	events, asked, went, visited, askedEvents, onPop, offPop, onFood, offFood, onStarved, offStarved := 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0
	for s, o := range results {
		t.Logf("seed %d: %d events, %d askedEvents, %d expired, %d asked, %d went, %d trips, %d visited, pop %v, food %v",
			s+1, o.events, o.askedEvents, o.expired, o.asked, o.went, o.trips, o.visited, o.pop, o.food)
		events, asked, went, visited, askedEvents = events+o.events, asked+o.asked, went+o.went, visited+o.visited, askedEvents+o.askedEvents
		// Measured at day 300: the store dips mid-winter and recovers,
		// so a day-200 snapshot would measure the trough, not the cost.
		onPop, offPop = onPop+o.pop[1], offPop+offResults[s].pop[1]
		onFood, offFood = onFood+o.food[1], offFood+offResults[s].food[1]
		onStarved, offStarved = onStarved+o.starved, offStarved+offResults[s].starved
	}
	t.Run("outcome3", func(t *testing.T) {
		if events == 0 {
			t.Fatal("no birth, death or fire had somebody close in 300 days")
		}
		if askedEvents == 0 {
			t.Fatal("no event had somebody close who was free to go")
		}
		if float64(visited) < 0.9*float64(askedEvents) {
			t.Errorf("%d of %d events with somebody close and free got a visitor, want at least 90%%", visited, askedEvents)
		}
		if asked == 0 {
			t.Fatal("nobody was asked to go there or carry on")
		}
		if share := float64(went) / float64(asked); share < 0.3 || share > 0.8 {
			t.Errorf("%d of %d asked went (%.0f%%), want between 30%% and 80%%", went, asked, 100*share)
		}
	})
	t.Run("outcome4", func(t *testing.T) {
		if float64(onPop) < 0.95*float64(offPop) {
			t.Errorf("with reactions the villages have %d people at day 300, want at least 95%% of the %d without", onPop, offPop)
		}
		if float64(onFood) < 0.95*float64(offFood) {
			t.Errorf("with reactions the villages have %d food in store at day 300, want at least 95%% of the %d without", onFood, offFood)
		}
		if extra := onStarved - offStarved; extra > 5 {
			t.Errorf("with reactions %d starved deaths, %d more than the %d without", onStarved, extra, offStarved)
		}
	})
}
