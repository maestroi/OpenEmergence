package sim_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

var villageRe = regexp.MustCompile(`"village":"[^"]*",`)

func trunc(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n]) + "..."
	}
	return string(b)
}

func TestZZDiverge(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetRule("spread_day", 0)
	w.SetBrain(llm.NewStub(1))
	var doc sim.SaveDoc
	caught := false
	for day := 0; day < 300 && !caught; day++ {
		for range sim.DayTicks {
			w.Tick()
			if w.TickCount()%sim.DayTicks != 60 {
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
		t.Fatal("not caught")
	}
	fmt.Printf("caught at tick %d\n", w.TickCount())
	loaded, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	loaded.SetBrain(llm.NewStub(1))
	for step := 0; step < 200*sim.DayTicks; step++ {
		w.Tick()
		loaded.Tick()
		a, _ := json.Marshal(w.Snapshot())
		b, _ := json.Marshal(loaded.Snapshot())
		a = villageRe.ReplaceAll(a, []byte{})
		b = villageRe.ReplaceAll(b, []byte{})
		if string(a) == string(b) {
			continue
		}
		// find first differing villager
		var da, db struct {
			Villagers []map[string]any `json:"villagers"`
		}
		_ = json.Unmarshal(a, &da)
		_ = json.Unmarshal(b, &db)
		fmt.Printf("first snapshot diff at tick %d (villagers %d vs %d)\n", w.TickCount(), len(da.Villagers), len(db.Villagers))
		for i := 0; i < len(da.Villagers) && i < len(db.Villagers); i++ {
			if fmt.Sprint(da.Villagers[i]) != fmt.Sprint(db.Villagers[i]) {
				ja, _ := json.Marshal(da.Villagers[i])
				jb, _ := json.Marshal(db.Villagers[i])
				// find first byte diff
				for k := 0; k < len(ja) && k < len(jb); k++ {
					if ja[k] != jb[k] {
						fmt.Printf("villager %d first diff at byte %d:\n  orig:   ...%s...\n  loaded: ...%s...\n", i, k, ja[max(0, k-100):min(len(ja), k+150)], jb[max(0, k-100):min(len(jb), k+150)])
						break
					}
				}
				fmt.Printf("villager %d names orig=%v loaded=%v\n", i, da.Villagers[i]["name"], db.Villagers[i]["name"])
				break
			}
		}
		var ma, mb map[string]any
		_ = json.Unmarshal(a, &ma)
		_ = json.Unmarshal(b, &mb)
		for k := range ma {
			if k == "villagers" || k == "states" || k == "hashes" {
				continue
			}
			if fmt.Sprint(ma[k]) != fmt.Sprint(mb[k]) {
				ja, _ := json.Marshal(ma[k])
				jb, _ := json.Marshal(mb[k])
				fmt.Printf("top field %s differs (len %d vs %d):\n  orig:   %s\n  loaded: %s\n", k, len(ja), len(jb), trunc(ja, 300), trunc(jb, 300))
			}
		}
		_ = strings.Contains
		fmt.Printf("len orig %d loaded %d\n", len(a), len(b))
		return
	}
	fmt.Println("no snapshot divergence")
}
