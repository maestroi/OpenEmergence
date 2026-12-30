package sim

import "testing"

// TestSchoolPupilSleepsAtHome — pupils sleep at home, not at the
// school's door: at nightfall a pupil walks home, a pupil asleep at
// home stays asleep until 06:00, and a pupil who fell asleep away
// from home rises overnight once rested and walks home, so the 06:00
// walk to the school starts from home (a school is placed near
// homes) instead of from the store, where a tired child may have
// fallen asleep. Seed 1, day 160, 02:40 used to show nine pupils
// asleep in the open at the school door.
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
	if !w.buildings[v.Home].atDoor(v.shift.TX, v.shift.TY) {
		t.Fatalf("a pupil at nightfall walks to (%d,%d), want its home's door (40 or 41,32)", v.shift.TX, v.shift.TY)
	}
	if v.shift.Goal == "school" {
		t.Fatal("a pupil at nightfall walks to the school instead of home")
	}

	// Asleep away from home, rested: rises overnight and walks home,
	// not to the school.
	w = schoolPupilHomeWorld(t)
	w.villagers[1].Sleeping, w.villagers[1].Action = true, "sleep"
	w.villagers[1].Energy = 80
	w.tick = 16 // 02:40
	w.shiftStep(1)
	if w.villagers[1].Sleeping {
		t.Fatal("a rested pupil asleep away from home stayed asleep at 02:40")
	}
	if len(w.villagers[1].path) == 0 || w.villagers[1].shift.Goal == "school" {
		t.Fatalf("a rested pupil at 02:40 did not walk home: path=%d goal=%q", len(w.villagers[1].path), w.villagers[1].shift.Goal)
	}
	if s := w.villagers[1].shift; !w.buildings[w.villagers[1].Home].atDoor(s.TX, s.TY) {
		t.Fatalf("a rested pupil at 02:40 walks to (%d,%d), want its home's door (41,32)", w.villagers[1].shift.TX, w.villagers[1].shift.TY)
	}

	// Asleep at home: stays asleep until 06:00, then walks to school.
	w = schoolPupilHomeWorld(t)
	w.villagers[1].X, w.villagers[1].Y = 41, 32 // at its home's door
	w.villagers[1].Sleeping, w.villagers[1].Action = true, "sleep"
	w.villagers[1].Energy = 80
	w.tick = 16 // 02:40
	w.shiftStep(1)
	if !w.villagers[1].Sleeping {
		t.Fatal("a pupil asleep at home rose at 02:40")
	}
	w.tick = 36 // 06:00
	w.shiftStep(1)
	if w.villagers[1].Sleeping {
		t.Fatal("a pupil at home stayed asleep at 06:00")
	}
	if len(w.villagers[1].path) == 0 || w.villagers[1].shift.Goal != "school" {
		t.Fatalf("a pupil at home at 06:00 did not walk to the school: path=%d goal=%q", len(w.villagers[1].path), w.villagers[1].shift.Goal)
	}
}
