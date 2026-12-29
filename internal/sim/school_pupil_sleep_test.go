package sim

import "testing"

// TestSchoolPupilSleepsAtSchool — a pupil who fell asleep away from home
// rises overnight once rested and walks to the school's door, like the
// teacher: the morning then finds it at the door however far home (or
// the store, where a tired child may have fallen asleep) is, instead of
// a 35-step walk from 06:00 that reaches the door at 11:00, under the
// two hours a morning needs. Seed 11's Fonia slept at 52,44 with the
// school at 23,33.
func TestSchoolPupilSleepsAtSchool(t *testing.T) {
	// Sleeping away from the door, rested: rises overnight and walks.
	w := schoolHomeWorld(t, 0, 1, 50)
	w.buildings = append(w.buildings, Building{Kind: "school", X: 20, Y: 20, Done: true})
	v := &w.villagers[1]
	v.X, v.Y = 30, 30
	v.Sleeping, v.Action = true, "sleep"
	v.Energy, v.Hunger = 80, 0
	w.tick = 140 // 23:20, night
	if !w.teacherOn() {
		t.Fatal("the school does not stand in the pupil world")
	}
	w.shiftStep(1)
	if v.Sleeping {
		t.Fatal("a rested pupil stayed asleep overnight away from the school door")
	}
	if len(v.path) == 0 || v.shift.Goal != "school" {
		t.Fatalf("a rested pupil did not walk to the school door: path=%d goal=%q", len(v.path), v.shift.Goal)
	}

	// Nightfall awake at full energy: the same, where the night branch
	// used to sleep in place because the energy was not below 95.
	w = schoolHomeWorld(t, 0, 1, 50)
	w.buildings = append(w.buildings, Building{Kind: "school", X: 20, Y: 20, Done: true})
	v = &w.villagers[1]
	v.X, v.Y = 30, 30
	v.Energy, v.Hunger = 100, 0
	w.tick = 132 // 22:00, night
	w.shiftStep(1)
	if v.Sleeping {
		t.Fatal("a pupil met nightfall away from home and slept where it stood")
	}
	if len(v.path) == 0 || v.shift.Goal != "school" {
		t.Fatalf("a pupil at nightfall did not walk to the school door: path=%d goal=%q", len(v.path), v.shift.Goal)
	}
}
