package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func askFamilyTree(t *testing.T, box *worldBox, family int) familyTreeJSON {
	t.Helper()
	rec := httptest.NewRecorder()
	newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", t.TempDir(), nil, 1, nil, nil).ServeHTTP(rec,
		httptest.NewRequest("GET", "/api/family-tree?family="+strconv.Itoa(family), nil))
	if rec.Code != 200 {
		t.Fatalf("/api/family-tree?family=%d: %d %s", family, rec.Code, rec.Body)
	}
	var out familyTreeJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestFamilyTreeAPI is the tree over HTTP: day 0 is twenty families
// of one person in one generation, day 100's biggest family has its
// whole tree, and the endpoint refuses what it should.
func TestFamilyTreeAPI(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	out := askFamilyTree(t, newWorldBox(w), 1)
	if out.Family.Name == "" || out.Family.Ever != 1 || len(out.Generations) != 1 || len(out.Generations[0]) != 1 {
		t.Fatalf("day 0 tree: %+v", out)
	}
	if got := out.Generations[0][0]; !got.Alive || got.Generation != 0 || got.Name == "" || got.Name == "somebody" {
		t.Errorf("day 0 person: %+v", got)
	}
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	list := askFamilies(t, newWorldBox(w))
	biggest := list.Families[0]
	tree := askFamilyTree(t, newWorldBox(w), biggest.ID)
	if tree.Family.Name != biggest.Name || tree.Family.Ever != biggest.Ever || tree.Family.Alive != biggest.Alive {
		t.Errorf("tree family %+v does not match the list entry %+v", tree.Family, biggest)
	}
	total := 0
	seen := map[int]bool{}
	for _, row := range tree.Generations {
		for _, p := range row {
			total++
			if seen[p.ID] {
				t.Errorf("person %d stands in the tree twice", p.ID)
			}
			seen[p.ID] = true
			if p.Name == "" {
				t.Errorf("person %d has no name", p.ID)
			}
		}
	}
	if total != tree.Family.Ever {
		t.Errorf("tree has %d people, the list says %d ever", total, tree.Family.Ever)
	}
	if len(tree.Generations) < 2 {
		t.Errorf("day 100 biggest family has %d generations, want at least 2", len(tree.Generations))
	}
	// A family that was never used, and a non-number, are refused.
	for _, url := range []string{"/api/family-tree?family=9999", "/api/family-tree?family=abc", "/api/family-tree"} {
		rec := httptest.NewRecorder()
		newHandler(w).ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
		if rec.Code != http.StatusNotFound && rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s: %d, want 404 or 400", url, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	newHandler(w).ServeHTTP(rec, httptest.NewRequest("POST", "/api/family-tree?family=1", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/family-tree: %d", rec.Code)
	}
}
