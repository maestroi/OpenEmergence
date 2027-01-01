package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestChronicle(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for range 125 * sim.DayTicks {
		w.Tick()
	}
	h := newHandlerBox(newWorldBox(w), nil, &paceCtrl{speed: 1}, "", t.TempDir(), nil, 1, nil, nil)
	ask := func(path string, out any) {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	before := w.StateHash()

	// Page by page it is the whole story: nothing twice, nothing left out.
	var whole chronicleJSON
	ask("/api/chronicle?limit=300", &whole)
	if whole.More {
		t.Fatal("more than 300 events: read the whole story another way here")
	}
	var read []momentJSON
	for at := w.CurrentTick() + 1; ; {
		var page chronicleJSON
		ask("/api/chronicle?limit=7&before="+str(at), &page)
		read = append(read, page.Events...)
		if !page.More {
			break
		}
		at = page.Events[len(page.Events)-1].Tick
	}
	if str2(read) != str2(whole.Events) {
		t.Errorf("%d events page by page, %d at once", len(read), len(whole.Events))
	}
	kinds, last := map[string]int{}, w.CurrentTick()
	for _, e := range whole.Events {
		kinds[e.Kind]++
		if e.Tick > last || e.When == "" || !strings.HasSuffix(e.Text, ".") || strings.Contains(e.Text, "  ") {
			t.Errorf("%+v after tick %d", e, last)
		}
		if last = e.Tick; e.Kind != "village" && e.Kind != "family" && len(e.People) == 0 {
			t.Errorf("about nobody: %+v", e)
		}
	}
	// Each birth once, though it is in the lives of both parents too.
	if kinds["birth"] != w.Births() || kinds["death"] != len(w.Deaths()) || kinds["couple"] == 0 || kinds["village"] == 0 {
		t.Errorf("%v for %d births and %d deaths", kinds, w.Births(), len(w.Deaths()))
	}
	var some chronicleJSON
	ask("/api/chronicle?kind=birth,death&limit=300", &some)
	if len(some.Events) != kinds["birth"]+kinds["death"] {
		t.Errorf("%d births and deaths of %v", len(some.Events), kinds)
	}
	ask("/api/chronicle?after="+str(whole.Events[2].Tick), &some)
	if len(some.Events) > 2 {
		t.Errorf("%d new since the third newest", len(some.Events))
	}

	var p populationJSON
	ask("/api/population", &p)
	if n := len(p.People); p.From != 1 || n != w.CurrentTick()/sim.DayTicks+1 || len(p.Born) != n || p.People[n-1] != w.Survivors() {
		t.Errorf("%+v, %d live now", p, w.Survivors())
	}

	// The lean state has everybody, and the long lists of one only.
	var full, lean stateJSON
	ask("/api/state", &full)
	ask("/api/state?detail=1", &lean)
	if str2(full.Villagers[1]) != str2(lean.Villagers[1]) || len(lean.Villagers) != len(full.Villagers) || len(lean.Villagers[2].Last) != 0 {
		t.Error("detail=1 should leave villager 1 whole and shorten the others")
	}
	if w.StateHash() != before {
		t.Error("looking changed the world")
	}
}

func str2(v any) string { b, _ := json.Marshal(v); return string(b) }

// The game is the page and the 2D one stays; both are locked for who may not
// change anything, and neither shows the raw token.
func TestPages(t *testing.T) {
	t.Setenv("OPENEMERGENCE_PAGE", "")
	page := func(h http.Handler, path string) string {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || strings.Contains(rec.Body.String(), oeLockToken) {
			t.Errorf("%s: %d, or the raw token", path, rec.Code)
		}
		return rec.Body.String()
	}
	h := newHandler(sim.NewWorld(1))
	game, classic := page(h, "/"), page(h, "/classic")
	if !strings.Contains(game, "/game/main.js") || !strings.Contains(classic, "/app.js") || page(h, "/game/") != game {
		t.Error("/ should be the game and /classic the 2D page")
	}
	if lock := `<meta name="oe-lock" `; !strings.Contains(game, lock+">") || !strings.Contains(page(watchOnlyWrap(h), "/"), lock+"disabled") {
		t.Error("the game page does not say whether it is locked")
	}
	t.Setenv("OPENEMERGENCE_PAGE", "classic")
	if page(h, "/") != classic {
		t.Error("OPENEMERGENCE_PAGE=classic should put the 2D page first")
	}
}
