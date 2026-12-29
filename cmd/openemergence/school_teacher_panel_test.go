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

// TestSchoolTeacherPanel drives the real web/app.js through
// tools/oe-mapshot: the teacher shows "Job · teacher" and its pupils
// by name ("Teaches · Ana, Lio"), a teacher with no pupils shows no
// Teaches line, and the villager list carries "teachers 1 of 1" from
// JobPlaces. The state is a live capture through stateOf with the
// school fields injected as /api/state would carry them
// (sim.SchoolPupils feeds Teaches, sim.JobPlaces feeds Village.Jobs).
func TestSchoolTeacherPanel(t *testing.T) {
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
	if len(st.Villagers) < 3 {
		t.Fatal("the capture has fewer than three villagers")
	}
	st.Villagers[0].Job = "teacher"
	st.Villagers[0].Teaches = []string{"Ana", "Lio"}
	st.Villagers[1].Job = "teacher"
	st.Village.Jobs = []sim.JobPlace{{Job: "teacher", At: 1, Of: 1}}

	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	doc, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, doc, 0o644); err != nil {
		t.Fatal(err)
	}
	runMapshot := func(click string) map[string]string {
		t.Helper()
		root := filepath.Join("..", "..")
		args := []string{filepath.Join(root, "tools", "oe-mapshot"), filepath.Join(root, "web", "app.js"), statePath}
		if click != "" {
			args = append(args, "--click", click)
		}
		out, err := exec.Command(node, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("oe-mapshot: %v\n%s", err, out)
		}
		var sum struct {
			Texts map[string]string `json:"texts"`
		}
		if err := json.Unmarshal(out, &sum); err != nil {
			t.Fatalf("bad oe-mapshot output %q: %v", out, err)
		}
		return sum.Texts
	}
	if got := runMapshot("vrow-" + strconv.Itoa(st.Villagers[0].ID))["sel"]; !strings.Contains(got, "Job · teacher") || !strings.Contains(got, "Teaches · Ana, Lio") {
		t.Errorf("teacher panel must show Job · teacher and Teaches · Ana, Lio; got %q", got)
	}
	if got := runMapshot("vrow-" + strconv.Itoa(st.Villagers[1].ID))["sel"]; strings.Contains(got, "Teaches ·") {
		t.Errorf("teacher with no pupils must show no Teaches line; got %q", got)
	}
	if list := runMapshot("")["villager-list"]; !strings.Contains(list, "teachers 1 of 1") {
		t.Errorf("villager-list must show teachers 1 of 1; got %q", list)
	}
}
