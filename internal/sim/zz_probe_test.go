package sim_test

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestZZProbeSeed12(t *testing.T) {
	w := sim.NewWorld(12)
	w.SetRule("day_talk", 0)
	w.SetRule("own_plans", 0)
	w.SetBrain(llm.NewStub(12))
	seen := map[string]bool{}
	for day := 0; day < 220; day++ {
		for range sim.DayTicks {
			w.Tick()
		}
		for _, b := range w.Buildings() {
			if b.Done && !seen[b.Kind] {
				seen[b.Kind] = true
				t.Logf("day %d %s stands (level %d)", day+1, b.Kind, b.Level)
			}
		}
		for _, v := range w.Villagers() {
			if v.CanWrite && !seen["writer"] {
				seen["writer"] = true
				t.Logf("day %d first writer %s", day+1, v.Name)
			}
		}
	}
	// print houses counts at day 200-ish is lost; just feed lines about writing/workshop
	for _, e := range w.Feed() {
		t.Logf("feed %d %s %s %s", e.Tick, e.Villager, e.Action, e.Reason)
	}
}
