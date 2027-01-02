package sim_test

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// midMorning plays villages of seed 1 and up until a save in the middle of a
// school morning has somebody at the school's door and a child partly taught at
// home and partly at school. Which village has one differs with every change to
// how villages live.
func midMorning(t *testing.T) (*sim.World, sim.SaveDoc, int64) {
	t.Helper()
	for seed := int64(1); seed <= 12; seed++ {
		w := sim.NewWorld(seed)
		w.SetRule("spread_day", 0) // the unspread day
		w.SetRule("own_plans", 0)  // and the game before own plans
		w.SetBrain(llm.NewStub(seed))
		for day := 0; day < 300; day++ {
			ticks(w, 60) // 10:00
			doc := w.Snapshot()
			atDoor, mixed := false, false
			for _, v := range doc.Villagers {
				atDoor = atDoor || v.AtSchoolTicks > 0
				// writeDays counts a morning as school_morning_days
				// home days, so more than that is days learned at home.
				mixed = mixed || v.IsChild && v.SchoolMornings > 0 && v.WriteDays > 3*v.SchoolMornings
			}
			if atDoor && mixed {
				return w, doc, seed
			}
			ticks(w, sim.DayTicks-60)
		}
	}
	t.Fatal("no mid-morning save with somebody at the school's door and a partly home-taught pupil in 300 days of seeds 1 to 12")
	return nil, sim.SaveDoc{}, 0
}

// TestSchoolSavesAndReplaysMidMorning is GOAL outcome 8 for the school
// at work: a save taken in the middle of a school morning, with a child
// partly taught at home and partly at school, replays, loads to the same
// state, and goes on exactly as the never-saved world.
func TestSchoolSavesAndReplaysMidMorning(t *testing.T) {
	w, doc, seed := midMorning(t)
	if r := sim.ReplaySave(doc); !r.OK {
		t.Fatalf("replay of the mid-morning save: %+v", r)
	}
	loaded, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatalf("load the save: %v", err)
	}
	loaded.SetBrain(llm.NewStub(seed)) // a save carries no brain
	if got := loaded.StateHash(); got != w.StateHash() {
		t.Fatalf("loaded state %016x, want %016x", got, w.StateHash())
	}
	for range 200 * sim.DayTicks {
		w.Tick()
		loaded.Tick()
	}
	if got := loaded.StateHash(); got != w.StateHash() {
		t.Fatalf("after 200 more days: loaded state %016x, want %016x", got, w.StateHash())
	}
}
