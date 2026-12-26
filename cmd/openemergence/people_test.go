package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// The page shows the stats, the levels and the favourite job of the selected
// villager, on a desktop and on a phone, and nothing of it without the rule.
func TestPeoplePage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	for _, on := range []int{1, 0} {
		w := sim.NewWorld(3)
		if err := w.SetRule("people", on); err != nil {
			t.Fatal(err)
		}
		w.SetBrain(llm.NewStub(3))
		for range 20 * sim.DayTicks {
			w.Tick()
		}
		st := stateOf(w, nil)
		if on == 0 {
			if b, _ := json.Marshal(st); strings.Contains(string(b), `"person"`) || strings.Contains(string(b), `"character"`) {
				t.Error("without the rule the state still tells about people")
			}
			continue
		}
		var v villagerJSON
		for _, x := range st.Villagers {
			if x.Person != nil && !x.IsChild && len(x.Person.Levels) > 0 {
				v = x
				break
			}
		}
		if v.Person == nil {
			t.Fatal("after 20 days nobody has a level")
		}
		file := filepath.Join(t.TempDir(), "state.json")
		b, _ := json.Marshal(st)
		if err := os.WriteFile(file, b, 0o644); err != nil {
			t.Fatal(err)
		}
		for _, width := range []string{"1280", "390"} {
			out, err := exec.Command(node, "../../tools/oe-mapshot", "../../web/app.js", file, "--width", width, "--height", "844", "--click", "vrow-"+strconv.Itoa(v.ID)).Output()
			var got struct{ Texts map[string]string }
			if err != nil || json.Unmarshal(out, &got) != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			l := v.Person.Levels[0]
			for _, want := range []string{"Likes best · " + v.Person.Likes, "strength", "dexterity", "intelligence", "charisma", l.Job + " " + strconv.Itoa(l.Level)} {
				if !strings.Contains(got.Texts["sel"], want) {
					t.Errorf("width %s: the panel lacks %q: %s", width, want, got.Texts["sel"])
				}
			}
			if !strings.Contains(got.Texts["villager-list"], st.Village.Character) {
				t.Errorf("width %s: the list doesn't say %q", width, st.Village.Character)
			}
		}
	}
}
