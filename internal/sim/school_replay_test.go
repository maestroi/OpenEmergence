package sim_test

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestSchoolSavesAndReplaysMidMorning is GOAL outcome 8 for the school
// at work: a save taken in the middle of a school morning, with a child
// partly taught at home and partly at school, replays, loads to the same
// state, and goes on exactly as the never-saved world.
func TestSchoolSavesAndReplaysMidMorning(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetRule("spread_day", 0) // pins the recorded hash of the unspread day
	w.SetRule("own_plans", 0)  // and the game before own plans
	w.SetBrain(llm.NewStub(1))
	var doc sim.SaveDoc
	caught := false
	for day := 0; day < 300 && !caught; day++ {
		for range sim.DayTicks {
			w.Tick()
			if w.TickCount()%sim.DayTicks != 60 { // 10:00, mid-morning
				continue
			}
			doc = w.Snapshot()
			atDoor, mixed := false, false
			for _, v := range doc.Villagers {
				if v.AtSchoolTicks > 0 {
					atDoor = true
				}
				// writeDays counts a morning as school_morning_days
				// home days, so more than that is days learned at home.
				if v.IsChild && v.SchoolMornings > 0 && v.WriteDays > 3*v.SchoolMornings {
					mixed = true
				}
			}
			if atDoor && mixed {
				caught = true
				break
			}
		}
	}
	if !caught {
		t.Fatal("no mid-morning save with somebody at the school's door and a partly home-taught pupil in the first 300 days of seed 1")
	}
	if r := sim.ReplaySave(doc); !r.OK {
		t.Fatalf("replay of the mid-morning save: %+v", r)
	}
	loaded, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatalf("load the save: %v", err)
	}
	loaded.SetBrain(llm.NewStub(1)) // a save carries no brain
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
