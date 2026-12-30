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

// TestSchoolHomePanelLine drives the real web/app.js through tools/oe-mapshot:
// a child learning at home shows "Learns to write from Mira · 7 of 30 days"
// and a villager who can write shows "can write" — the school half of GOAL
// "How a person uses it" that part 1 can hold. The state is a live capture
// through stateOf with the two lines injected as /api/state would carry
// them (sim.HomeTeacher feeds HomeTeacher/WriteDays/WriteNeed).
func TestSchoolHomePanelLine(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
	}
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for range 144 {
		w.Tick()
	}
	st := stateOf(w, nil)
	if len(st.Villagers) < 2 {
		t.Fatal("the capture has fewer than two villagers")
	}
	st.Villagers[0].HomeTeacher = "Mira"
	st.Villagers[0].WriteDays = 7
	st.Villagers[0].WriteNeed = 30
	st.Villagers[1].CanWrite = true

	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	doc, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, doc, 0o644); err != nil {
		t.Fatal(err)
	}
	runMapshot := func(id int) string {
		t.Helper()
		root := filepath.Join("..", "..")
		out, err := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"), filepath.Join(root, "web", "app.js"), statePath, "--click", "vrow-"+strconv.Itoa(id)).CombinedOutput()
		if err != nil {
			t.Fatalf("oe-mapshot: %v\n%s", err, out)
		}
		var sum struct {
			Texts map[string]string `json:"texts"`
		}
		if err := json.Unmarshal(out, &sum); err != nil {
			t.Fatalf("bad oe-mapshot output %q: %v", out, err)
		}
		return sum.Texts["sel"]
	}
	if got := runMapshot(st.Villagers[0].ID); !strings.Contains(got, "Learns to write from Mira · 7 of 30 days") {
		t.Errorf("child panel must show the home-learning line; got %q", got)
	}
	if got := runMapshot(st.Villagers[1].ID); !strings.Contains(got, "Can write") {
		t.Errorf("writer panel must show can write; got %q", got)
	}
}
