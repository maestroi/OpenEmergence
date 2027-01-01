package sim_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// eventful plays a village in which everything happens that changes what the
// engine keeps, and calls check after every tick: fires, a farm taken down,
// rules changed halfway, people added, a save and load with people on their way.
func eventful(t *testing.T, seed int64, days int, check func(w *sim.World) string) {
	w := village(seed, "chosen")
	w.SetRule("path_steps", 12)
	w.SetRule("stone_work", 1)
	for i := 1; i <= days*sim.DayTicks; i++ {
		w.Tick()
		if bad := check(w); bad != "" {
			t.Fatal(bad)
		}
		day := i / sim.DayTicks
		switch i % (10 * sim.DayTicks) {
		case 3*sim.DayTicks + 61:
			w.AdminFire(day % len(w.Buildings()))
		case 5*sim.DayTicks + 61:
			rule := []struct {
				name  string
				value int
			}{{"path_speed", 150}, {"crop_cost", 150}, {"path_steps", 20}, {"stone_speed", 90}, {"crop_cost", 300}, {"path_speed", 120}, {"path_steps", 8}, {"old_work", 30}, {"care_time", 50}, {"child_days", 50}}[day/10%10]
			if err := w.AdminSetRule(rule.name, rule.value); err != nil {
				t.Fatal(err)
			}
		case 6*sim.DayTicks + 61:
			w.AdminAddVillager()
		case 7*sim.DayTicks + 61:
			for b, at := range w.Buildings() {
				if at.Kind == "farm_plot" && day > 40 {
					w.AdminDemolish(b)
					break
				}
			}
		case 8*sim.DayTicks + 61:
			text, err := json.Marshal(w.Snapshot())
			if err != nil {
				t.Fatal(err)
			}
			var doc sim.SaveDoc
			if err := json.Unmarshal(text, &doc); err != nil {
				t.Fatal(err)
			}
			if w, err = sim.LoadSave(doc); err != nil {
				t.Fatal(err)
			}
			w.SetBrain(llm.NewStub(seed))
		}
	}
	t.Logf("seed %d: %d alive, %d buildings, %d fires, %d stone squares, %d bridges", seed, w.Survivors(), len(w.Buildings()), len(w.Fires()), len(w.StonePaths()), len(w.Bridges()))
}

// keeps runs check after every tick of three eventful villages.
func keeps(t *testing.T, check func(w *sim.World) string) {
	for seed := int64(1); seed <= 3; seed++ {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			eventful(t, seed, 120, check)
		})
	}
}

// The ground kept between searches is the ground there is, after every tick.
func TestWaysKeepTheGroundThereIs(t *testing.T) { keeps(t, (*sim.World).StaleWays) }

// A kept search back leads along the squares a search over the whole map takes.
func TestWaysBackLeadTheSameWay(t *testing.T) { keeps(t, (*sim.World).StaleWaysBack) }

// What the state hash keeps of every villager is what it would write now.
func TestHashKeepsNothingOld(t *testing.T) { keeps(t, (*sim.World).StaleHash) }
