package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// layoutWorld is ten days of seed 1.
func layoutWorld(t *testing.T) *sim.World {
	t.Helper()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 10*sim.DayTicks; i++ {
		w.Tick()
	}
	return w
}

func TestLayoutState(t *testing.T) {
	st := stateOf(layoutWorld(t), nil)
	if len(st.Paths) == 0 {
		t.Error("the state has no paths")
	}
	if len(st.Buildings) < 5 {
		t.Fatalf("only %d buildings after ten days", len(st.Buildings))
	}
	for i, b := range st.Buildings {
		wide, high := max(2, b.W), max(2, b.H) // the first store says no size: two by two
		var want []int
		for x := range wide {
			want = append(want, (b.Y+high)*sim.DefaultMapSize+b.X+x)
		}
		if b.Kind == "farm_plot" {
			want = nil
		}
		if fmt.Sprint(b.Doors) != fmt.Sprint(want) {
			t.Errorf("%s: doors %v, want %v", b.Kind, b.Doors, want)
		}
		// 57 letters with the name before it are one line on a phone
		if b.Why == "" || len(b.Kind+". "+b.Why) > 57 || i > 0 && !strings.Contains(b.Why, "steps") {
			t.Errorf("%s: %q does not say in a short line why it stands there", b.Kind, b.Why)
		}
	}
}

func TestLayoutMetrics(t *testing.T) {
	w := layoutWorld(t)
	p := filepath.Join(t.TempDir(), "m.json")
	if err := writeMetrics(p, w.Size(), w.DayStats(), gameDays(w.TickCount()), nil, nil, nil, 0, 0, false); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Walked float64 `json:"walked_per_person_day"`
		Days   []struct {
			Walked     int `json:"walked"`
			Population int `json:"population"`
		} `json:"days"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	walked, people := 0, 0
	for _, d := range m.Days[:10] { // the eleventh has only begun
		walked, people = walked+d.Walked, people+d.Population
	}
	if want := float64(walked) / float64(people); m.Walked != want || want < 20 || want > 100 {
		t.Errorf("%.1f squares walked a person a day, want %.1f, between 20 and 100", m.Walked, want)
	}
}

func TestLayoutPage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available")
	}
	st := stateOf(layoutWorld(t), nil)
	st.Villagers = st.Villagers[:0] // nobody in front of the building
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(state, b, 0o644); err != nil {
		t.Fatal(err)
	}
	house := st.Buildings[len(st.Buildings)-1]
	stock, stores := st.Village, 0
	for _, b := range st.Buildings {
		if b.Kind == "storehouse" && b.Done {
			stores++
		}
	}
	stored := fmt.Sprintf("stored %d/%d", stock.Food+stock.Wood+stock.Stone+stock.Fish, stores*300)
	root := filepath.Join("..", "..")
	run := func(size [2]string, taps ...string) (sum struct {
		Sprites map[string]int
		Texts   map[string]string
	}) {
		args := append([]string{filepath.Join(root, "tools", "oe-mapshot"), filepath.Join(root, "web", "app.js"), state, "--width", size[0], "--height", size[1]}, taps...)
		out, err := exec.Command(node, args...).CombinedOutput()
		if err == nil {
			err = json.Unmarshal(out, &sum)
		}
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return sum
	}
	for _, size := range [][2]string{{"1280", "800"}, {"390", "844"}} {
		at := []string{"--tap", fmt.Sprint(house.X*8 + 8), fmt.Sprint(house.Y*8 + 8)} // its middle, in the tool's 8 a square
		sum := run(size, at...)
		if sum.Sprites["path"] == 0 || sum.Sprites["door"] == 0 {
			t.Errorf("%v: %d path and %d door sprites on the map", size, sum.Sprites["path"], sum.Sprites["door"])
		}
		if got := sum.Texts["village-panel"]; !strings.Contains(got, stored) {
			t.Errorf("%v: the top bar reads %q, want %q in it", size, got, stored)
		}
		if sum.Sprites["trail"] > 0 {
			t.Errorf("%v: %d painted road sprites that are no path", size, sum.Sprites["trail"])
		}
		if got := sum.Texts["why"]; !strings.HasSuffix(got, ". "+house.Why) {
			t.Errorf("%v: tapping the %s shows %q, want its name and %q", size, house.Kind, got, house.Why)
		}
		if got := run(size, append(at, "--tap", "4", "4")...).Texts["why"]; got != "" {
			t.Errorf("%v: %q still shows after a tap on the ground", size, got)
		}
	}
	// A door nobody walked to is a doorstep, not a piece of path.
	st.Paths = nil
	if b, err = json.Marshal(st); err == nil {
		err = os.WriteFile(state, b, 0o644)
	}
	if err != nil {
		t.Fatal(err)
	}
	if sum := run([2]string{"1280", "800"}); sum.Sprites["path"] > 0 || sum.Sprites["door"] == 0 {
		t.Errorf("no paths in the village, but %d path and %d door sprites", sum.Sprites["path"], sum.Sprites["door"])
	}
}
