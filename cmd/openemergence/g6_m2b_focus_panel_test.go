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

// TestG6M2bFocusPanel pins goal-6 M2b (GOAL "How a person uses it"): tapping
// a villager shows what comes first for it now and why — the selected panel
// renders the full focus line (`hungry (82): walking to the storehouse, 23
// food there`) and the villager list shows the same in short — through the
// real web/app.js, in both the desktop and the phone layout. Driven headlessly
// with tools/oe-mapshot (LESSONS: greps can't see rendering): the state is a
// live seed-1 capture through stateOf (test data, not a golden), and the
// expectations are that capture's own focus lines.
func TestG6M2bFocusPanel(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
	}
	w := sim.NewWorld(1)
	pinOldWorld(t, w) // T3a: this test pins the ask-driven world (the rules-less world lives by thriving)
	w.SetBrain(llm.NewStub(1))
	for tick := 0; tick < 1440; tick++ { // M3-pre re-recorded: t1440 is the measured seed-1 state with a hungry villager (t720 is now fully fed)
		w.Tick()
	}
	st := stateOf(w, nil)

	// pick a hungry villager (GOAL's example line) and another for the list leg
	var sel *villagerJSON
	for i := range st.Villagers {
		v := &st.Villagers[i]
		if v.Focus.Short == "" || v.Focus.Full == "" {
			t.Fatalf("villager %s lacks the focus line in /api/state", v.Name)
		}
		if sel == nil && strings.HasPrefix(v.Focus.Short, "hungry (") {
			sel = v
		}
	}
	if sel == nil {
		t.Fatal("no hungry villager in the seed-1 1440-tick state")
	}
	var other *villagerJSON
	for i := range st.Villagers {
		if st.Villagers[i].ID != sel.ID {
			other = &st.Villagers[i]
			break
		}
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
		selText := texts["sel"]
		list := texts["villager-list"]
		if !strings.Contains(selText, sel.Focus.Full) {
			t.Errorf("%s: selected panel must show the focus line and why %q; got %q", leg.name, sel.Focus.Full, g6m2bTail(selText, 300))
		}
		if !strings.Contains(list, sel.Focus.Short) {
			t.Errorf("%s: villager list must show the selected villager's short %q; got %q", leg.name, sel.Focus.Short, g6m2bTail(list, 300))
		}
		if strings.Contains(list, sel.Focus.Full) {
			t.Errorf("%s: villager list must show the short, not the full line %q; got %q", leg.name, sel.Focus.Full, g6m2bTail(list, 300))
		}
		if !strings.Contains(list, other.Focus.Short) {
			t.Errorf("%s: villager list must show every villager's short %q; got %q", leg.name, other.Focus.Short, g6m2bTail(list, 300))
		}
	}
}

func g6m2bTail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
}
