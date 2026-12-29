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

// TestG6T3FocusNamesTheJob pins T3c: the stub's order of needs is the jobs
// system's — the body first (eat, sleep), then the chosen work — and the
// panel line and the list name the job in the same words as before with it:
// `farmer: harvesting the field, food for 3 days in store` (the panel's full
// line), `farmer` (the list's short), rendered desktop and phone through the
// real web/app.js. The GOAL `hungry (82): …` form stays in the ask-driven
// world, which never names a job.
func TestG6T3FocusNamesTheJob(t *testing.T) {
	reasons := map[string]string{
		"farmer":     "harvesting the field",
		"forager":    "gathering berries",
		"fisher":     "fishing for food",
		"woodcutter": "cutting wood",
		"quarrier":   "quarrying stone",
		"builder":    "building the house",
		"hauler":     "hauling materials",
	}

	// 1. the default (thriving, shifts-on) world: a working villager's line
	//    names the chosen job, the job's work and the store in GOAL's words.
	w := sim.NewWorld(1)
	w.SetRule("land", 0)       // in the newer village somebody at work is too tired to go on, and the line says so
	w.SetRule("care", 0)       // and long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	w.SetBrain(llm.NewStub(1))
	found := map[string]bool{}
	var sel *villagerJSON // a farmer's state entry for the render legs
	var st stateJSON      // captured at the farmer's daytime state
	for tick := 0; tick < 1440; tick++ {
		w.Tick()
		tod := tick % sim.DayTicks
		if tod < 44 || tod >= 102 { // day, after the morning choice, before the evening
			continue
		}
		for j, v := range w.Villagers() {
			if v.Dead || v.IsChild || v.Sleeping || v.Hunger >= sim.HungerRoutineAt {
				continue
			}
			job := w.Shift(j).Do
			reason, ok := reasons[job]
			if !ok {
				continue
			}
			f := w.Focus(j)
			if f.Short != job {
				t.Fatalf("villager %s working as %s: focus short = %q, want %q", v.Name, job, f.Short, job)
			}
			prefix := job + ": " + reason + ", food for "
			if !strings.HasPrefix(f.Full, prefix) || !strings.HasSuffix(f.Full, " in store") {
				t.Fatalf("villager %s as %s: focus full = %q, want %q… in store", v.Name, job, f.Full, prefix)
			}
			found[job] = true
			if sel == nil && job == "farmer" {
				st = stateOf(w, nil) // capture this daytime state for the render legs
				for i := range st.Villagers {
					if st.Villagers[i].ID == v.ID {
						sel = &st.Villagers[i]
						break
					}
				}
			}
		}
	}
	for _, job := range []string{"farmer", "forager"} {
		if !found[job] {
			t.Errorf("no %s named in the default world's 1440 ticks", job)
		}
	}
	if sel == nil {
		t.Fatal("no farmer found to render")
	}
	if !strings.HasPrefix(sel.Focus.Full, "farmer: harvesting the field, food for ") {
		t.Fatalf("captured farmer focus full = %q", sel.Focus.Full)
	}

	// 2. the panel and the list render it through the real web/app.js, on
	//    the desktop and on the phone (M2b's drive).
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
	}
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	doc, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, doc, 0o644); err != nil {
		t.Fatal(err)
	}
	runMapshot := func(args ...string) map[string]string {
		t.Helper()
		root := filepath.Join("..", "..")
		full := append([]string{
			filepath.Join(root, "tools", "oe-mapshot"),
			filepath.Join(root, "web", "app.js"),
			statePath,
		}, args...)
		out, err := exec.Command(node, full...).CombinedOutput()
		if err != nil {
			t.Fatalf("oe-mapshot %v: %v\n%s", args, err, out)
		}
		var sum struct {
			Texts map[string]string `json:"texts"`
		}
		if err := json.Unmarshal(out, &sum); err != nil {
			t.Fatalf("bad oe-mapshot output %q: %v", out, err)
		}
		return sum.Texts
	}
	legs := []struct {
		name string
		args []string
	}{
		{"desktop", []string{"--click", "vrow-" + strconv.Itoa(sel.ID)}},
		{"phone", []string{"--width", "390", "--height", "844", "--click", "vrow-" + strconv.Itoa(sel.ID)}},
	}
	for _, leg := range legs {
		texts := runMapshot(leg.args...)
		if !strings.Contains(texts["sel"], sel.Focus.Full) {
			t.Errorf("%s: selected panel must show %q; got %q", leg.name, sel.Focus.Full, g6m2bTail(texts["sel"], 300))
		}
		if !strings.Contains(texts["villager-list"], sel.Focus.Short) {
			t.Errorf("%s: villager list must show the job %q; got %q", leg.name, sel.Focus.Short, g6m2bTail(texts["villager-list"], 300))
		}
	}

	// 3. the ask-driven world keeps the GOAL forms: no job is ever named
	//    there (the jobs system's order does not apply), so `hungry (82): …`
	//    and `building the house: …` stay what the stub says.
	wo := sim.NewWorld(1)
	pinOldWorld(t, wo)
	wo.SetBrain(llm.NewStub(1))
	for tick := 0; tick < 720; tick++ {
		wo.Tick()
		for j, v := range wo.Villagers() {
			if v.Dead {
				continue
			}
			f := wo.Focus(j)
			if _, ok := reasons[f.Short]; ok {
				t.Fatalf("ask-driven world: villager %s focus short = %q names a job; the GOAL forms must stay", v.Name, f.Short)
			}
		}
	}
}
