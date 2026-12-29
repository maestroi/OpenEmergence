package sim

import "testing"

// TestSchoolPupilSleepsAtHome — pupils sleep at home, not at the
// school's door: at nightfall a pupil walks home, a pupil asleep
// before 04:00 stays asleep where it fell, and a rested pupil rises
// at 04:00 and walks to the school, so a far home still reaches the
// door by 8:00 for the two hours a morning needs. The old behaviour
// sent pupils to sleep at the door overnight (seed 1, day 160, 02:40:
// nine pupils asleep in the open at the school door).
func TestSchoolPupilSleepsAtHome(t *testing.T) {
	// schoolPupilHomeWorld puts pupil 1 at (30,30), a school at
	// (20,20) and a house at (40,30) that is the pupil's home.
	schoolPupilHomeWorld := func(t *testing.T) *World {
		t.Helper()
		w := schoolHomeWorld(t, 0, 1, 50)
		w.buildings = append(w.buildings, Building{Kind: "school", X: 20, Y: 20, Done: true})
		home := len(w.buildings)
		w.buildings = append(w.buildings, Building{Kind: "house", X: 40, Y: 30, Done: true})
		v := &w.villagers[1]
		v.X, v.Y = 30, 30
		v.Home = home
		v.Energy, v.Hunger = 100, 0
		return w
	}

	// Nightfall awake: walk home, not to the school.
	w := schoolPupilHomeWorld(t)
	w.tick = 132 // 22:00, night
	w.shiftStep(1)
	v := &w.villagers[1]
	if v.Sleeping {
		t.Fatal("a pupil met nightfall away from home and slept where it stood")
	}
	if len(v.path) == 0 {
		t.Fatal("a pupil at nightfall did not walk anywhere")
	}
	if v.shift.TX != 41 || v.shift.TY != 32 {
		t.Fatalf("a pupil at nightfall walks to (%d,%d), want its home's door (41,32)", v.shift.TX, v.shift.TY)
	}
	if v.shift.Goal == "school" {
		t.Fatal("a pupil at nightfall walks to the school instead of home")
	}

	// Asleep before 04:00: stays asleep, away from the school door.
	w = schoolPupilHomeWorld(t)
	w.villagers[1].Sleeping, w.villagers[1].Action = true, "sleep"
	w.villagers[1].Energy = 80
	w.tick = 16 // 02:40
	w.shiftStep(1)
	if !w.villagers[1].Sleeping {
		t.Fatal("a pupil rose at 02:40 and walked away from home")
	}
	if len(w.villagers[1].path) > 0 {
		t.Fatal("a pupil asleep at 02:40 started a walk")
	}

	// Rested at 04:00: rises and walks to the school.
	w = schoolPupilHomeWorld(t)
	w.villagers[1].Sleeping, w.villagers[1].Action = true, "sleep"
	w.villagers[1].Energy = 80
	w.tick = 24 // 04:00
	w.shiftStep(1)
	if w.villagers[1].Sleeping {
		t.Fatal("a rested pupil stayed asleep at 04:00")
	}
	if len(w.villagers[1].path) == 0 || w.villagers[1].shift.Goal != "school" {
		t.Fatalf("a rested pupil at 04:00 did not walk to the school: path=%d goal=%q", len(w.villagers[1].path), w.villagers[1].shift.Goal)
	}
}
