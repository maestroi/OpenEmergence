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

// TestSchoolChildPanel drives the real web/app.js through
// tools/oe-mapshot: a child at school shows "At school · 4 of 10
// days, learns to write", a child that can write shows "can write"
// and "At school · learns farming" (the word from BOOK_SUBJECTS), a
// child that can write with nobody teaching shows only "At school",
// and a child with no lesson still shows its home teacher. The state
// is a live capture through stateOf with the school fields injected
// as /api/state would carry them (sim.SchoolLesson feeds School).
func TestSchoolChildPanel(t *testing.T) {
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
	if len(st.Villagers) < 4 {
		t.Fatal("the capture has fewer than four villagers")
	}
	st.Villagers[0].CanWrite = false
	st.Villagers[0].School = &schoolJSON{Days: 4, Need: 10}
	st.Villagers[1].CanWrite = true
	st.Villagers[1].School = &schoolJSON{Days: 10, Need: 10, Learns: "farmer"}
	st.Villagers[2].CanWrite = true
	st.Villagers[2].School = &schoolJSON{Days: 10, Need: 10}
	st.Villagers[3].CanWrite = false
	st.Villagers[3].HomeTeacher = "Mira"
	st.Villagers[3].WriteDays = 7
	st.Villagers[3].WriteNeed = 30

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
	if got := runMapshot(st.Villagers[0].ID); !strings.Contains(got, "At school · 4 of 10 days, learns to write") {
		t.Errorf("child at school must show the days line; got %q", got)
	}
	if got := runMapshot(st.Villagers[1].ID); !strings.Contains(got, "Can write") || !strings.Contains(got, "At school · learns farming") {
		t.Errorf("writing child must show can write and learns farming; got %q", got)
	}
	if got := runMapshot(st.Villagers[2].ID); !strings.Contains(got, "At school") || strings.Contains(got, "learns") {
		t.Errorf("writing child with no teacher must show only At school; got %q", got)
	}
	if got := runMapshot(st.Villagers[3].ID); !strings.Contains(got, "Learns to write from Mira · 7 of 30 days") {
		t.Errorf("child with no lesson must show the home-learning line; got %q", got)
	}
}
