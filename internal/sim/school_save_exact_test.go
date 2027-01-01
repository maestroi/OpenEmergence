package sim_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestSchoolSaveStaysExact200Days saves seed 1 at a mid-morning where
// somebody stands at the school's door and a pupil has learned partly at
// home and partly at school (WriteDays more than 3 per SchoolMornings),
// then goes on 200 days in the loaded world and the original side by
// side: the state hash must match at every tick and the save document
// at every day's end.
//
// The probe this replaces compared the two save documents with a JSON
// marshal of each, on every tick. A Snapshot carries the whole decision
// history since the base tick, so marshaling it 28,800 times was
// quadratic in the history and alone ran past the test timeout — the
// comparison, not the game, was slow. StateHash covers the school
// fields (hashSchool), so it is checked per tick, and the full
// document is compared once a day with reflect.DeepEqual; JSON is
// used only to say what differed when a day-boundary comparison fails,
// because JSON is what a save file compares (DeepEqual tells nil and
// empty slices apart, a save file does not).
func TestSchoolSaveStaysExact200Days(t *testing.T) {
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
	t.Logf("caught at tick %d", w.TickCount())
	loaded, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatalf("load the save: %v", err)
	}
	loaded.SetBrain(llm.NewStub(1)) // a save carries no brain
	if got := loaded.StateHash(); got != w.StateHash() {
		t.Fatalf("loaded state %016x, want %016x", got, w.StateHash())
	}
	for step := 0; step < 200*sim.DayTicks; step++ {
		w.Tick()
		loaded.Tick()
		if got, want := loaded.StateHash(), w.StateHash(); got != want {
			t.Fatalf("state diverged at tick %d: loaded %016x, original %016x", w.TickCount(), got, want)
		}
		if w.TickCount()%sim.DayTicks != 0 {
			continue
		}
		a, b := w.Snapshot(), loaded.Snapshot()
		// Lives.Village is not state: a load names a nameless book from
		// the state hash (loadLives), and a fresh world in a test never
		// has one, so the two documents always differ there. The probe
		// this replaces stripped the field the same way.
		if a.Lives != nil {
			a.Lives.Village = ""
		}
		if b.Lives != nil {
			b.Lives.Village = ""
		}
		if reflect.DeepEqual(a, b) {
			continue
		}
		aj, bj := marshalDoc(t, a), marshalDoc(t, b)
		if string(aj) == string(bj) {
			continue // nil against empty, which a save file does not tell apart
		}
		reportSaveDiff(t, w.TickCount(), aj, bj)
	}
}

// marshalDoc marshals a save document, failing the test on error.
func marshalDoc(t *testing.T, doc sim.SaveDoc) []byte {
	t.Helper()
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal save document: %v", err)
	}
	return b
}

// reportSaveDiff names the first villager and the first top-level field
// where two save documents differ, then fails the test.
func reportSaveDiff(t *testing.T, tick int, aj, bj []byte) {
	t.Helper()
	var da, db struct {
		Villagers []map[string]any `json:"villagers"`
	}
	if err := json.Unmarshal(aj, &da); err == nil {
		if err := json.Unmarshal(bj, &db); err == nil {
			for i := 0; i < len(da.Villagers) && i < len(db.Villagers); i++ {
				if fmt.Sprint(da.Villagers[i]) == fmt.Sprint(db.Villagers[i]) {
					continue
				}
				ja, _ := json.Marshal(da.Villagers[i])
				jb, _ := json.Marshal(db.Villagers[i])
				for k := 0; k < len(ja) && k < len(jb); k++ {
					if ja[k] != jb[k] {
						t.Fatalf("save documents diverged at tick %d, villager %d, byte %d:\n  original: ...%s...\n  loaded:   ...%s...", tick, i, k,
							ja[max(0, k-100):min(len(ja), k+150)], jb[max(0, k-100):min(len(jb), k+150)])
					}
				}
				t.Fatalf("save documents diverged at tick %d, villager %d (lengths %d vs %d)", tick, i, len(ja), len(jb))
			}
		}
	}
	var ma, mb map[string]any
	if err := json.Unmarshal(aj, &ma); err == nil {
		if err := json.Unmarshal(bj, &mb); err == nil {
			for k := range ma {
				if k == "villagers" || fmt.Sprint(ma[k]) == fmt.Sprint(mb[k]) {
					continue
				}
				ja, _ := json.Marshal(ma[k])
				jb, _ := json.Marshal(mb[k])
				t.Fatalf("save documents diverged at tick %d, top field %s (%d vs %d bytes):\n  original: %s\n  loaded:   %s", tick, k, len(ja), len(jb), ja, jb)
			}
		}
	}
	t.Fatalf("save documents diverged at tick %d (%d vs %d bytes) with no differing villager or top field found", tick, len(aj), len(bj))
}
