package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// goal-5 M2c (GOAL "World"/"Saves", GOAL "Facts about the target"): a new
// world starts with a chosen seed, villager count and rules set (a rule
// override shows in the rules list); saves round-trip under a name (save,
// list, download, load); admin changes ride the save and replay (replaying a
// world with its recorded admin changes gives the same state hash) and a
// world touched by an admin is marked in its metrics. Red until the M2c API
// and the god-log recording exist.

type m2cState struct {
	Seed      int64          `json:"seed"`
	Tick      int            `json:"tick"`
	Villagers []villagerJSON `json:"villagers"`
	Feed      []string       `json:"feed"`
}

func fetchM2cState(t *testing.T, srv *httptest.Server) m2cState {
	t.Helper()
	resp, err := http.Get(srv.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	body := new(bytes.Buffer)
	body.ReadFrom(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("GET /api/state answered %d: %s", resp.StatusCode, body.String())
	}
	var st m2cState
	if err := json.Unmarshal(body.Bytes(), &st); err != nil {
		t.Fatalf("GET /api/state: %v (%s)", err, body.String())
	}
	return st
}

// newM2cHandler serves w with named saves in a temp directory (M2c).
func newM2cHandler(t *testing.T, w *sim.World) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	box := newWorldBox(w)
	return httptest.NewServer(newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", dir, nil, 1, nil, nil))
}

func TestG5M2cNewWorldEndpoint(t *testing.T) {
	w := sim.NewWorld(1)
	srv := newM2cHandler(t, w)
	defer srv.Close()

	code, body := adminPost(t, srv, "/api/admin/world", `{"seed":7,"villagers":5,"rules":[{"name":"eat_relief","value":40}]}`) // M3-pre: 40 is a change now (the default is 50)
	if code != 200 {
		t.Fatalf("POST /api/admin/world answered %d: %s", code, body)
	}
	st := fetchM2cState(t, srv)
	if st.Seed != 7 {
		t.Errorf("new world seed %d, want 7", st.Seed)
	}
	if len(st.Villagers) != 5 {
		t.Errorf("new world has %d villagers, want 5", len(st.Villagers))
	}
	// a rule override shows in the rules list
	resp, err := http.Get(srv.URL + "/api/admin/rules")
	if err != nil {
		t.Fatal(err)
	}
	rules := new(bytes.Buffer)
	rules.ReadFrom(resp.Body)
	resp.Body.Close()
	var rl struct {
		Rules []struct {
			Name    string `json:"name"`
			Value   int    `json:"value"`
			Changed bool   `json:"changed"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(rules.Bytes(), &rl); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range rl.Rules {
		if r.Name == "eat_relief" {
			found = true
			if r.Value != 40 || !r.Changed {
				t.Errorf("eat_relief = %d changed %v, want 40 true", r.Value, r.Changed)
			}
		}
	}
	if !found {
		t.Error("the rules list lacks eat_relief")
	}
	if !strings.Contains(strings.Join(st.Feed, "\n"), "admin:") {
		t.Errorf("the new world logged no admin: line: %v", st.Feed)
	}
	// refusals: zero villagers, an unknown rule and an out-of-range value
	for _, bad := range []string{`{"seed":8,"villagers":0}`, `{"seed":8,"villagers":4,"rules":[{"name":"__nope__","value":1}]}`, `{"seed":8,"villagers":4,"rules":[{"name":"eat_relief","value":99999}]}`} {
		if code, body := adminPost(t, srv, "/api/admin/world", bad); code != 400 {
			t.Errorf("POST /api/admin/world %s answered %d: %s (want 400)", bad, code, body)
		}
	}
	if st2 := fetchM2cState(t, srv); st2.Seed != 7 || len(st2.Villagers) != 5 {
		t.Errorf("a refused new world changed the world: seed %d, %d villagers", st2.Seed, len(st2.Villagers))
	}
}

// A server started with --rules FILE starts the panel's new worlds with it too;
// rules sent along with the new world win over the file.
func TestNewWorldKeepsTheRulesFile(t *testing.T) {
	box := newWorldBox(sim.NewWorld(1))
	box.rulesPath = "../../rules/thriving.json"
	srv := httptest.NewServer(newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", t.TempDir(), nil, 1, nil, nil))
	defer srv.Close()
	code, body := adminPost(t, srv, "/api/admin/world", `{"seed":7,"villagers":5,"rules":[{"name":"eat_relief","value":40}]}`)
	if code != 200 {
		t.Fatalf("POST /api/admin/world answered %d: %s", code, body)
	}
	if w := box.get(); w.Seed() != 7 || w.Rule("shifts") != 1 || w.Rule("storehouse_cap") != 300 || w.Rule("eat_relief") != 40 {
		t.Fatalf("seed %d, shifts %d, storehouse_cap %d, eat_relief %d; want 7, 1, 300, 40", w.Seed(), w.Rule("shifts"), w.Rule("storehouse_cap"), w.Rule("eat_relief"))
	}
}

func TestG5M2cSavesRoundTrip(t *testing.T) {
	w := sim.NewWorld(1)
	for i := 0; i < 5; i++ {
		w.Tick()
	}
	srv := newM2cHandler(t, w)
	defer srv.Close()

	code, body := adminPost(t, srv, "/api/admin/saves", `{"name":"t1"}`)
	if code != 200 {
		t.Fatalf("POST /api/admin/saves answered %d: %s", code, body)
	}
	// the list carries the name
	resp, err := http.Get(srv.URL + "/api/admin/saves")
	if err != nil {
		t.Fatal(err)
	}
	lb := new(bytes.Buffer)
	lb.ReadFrom(resp.Body)
	resp.Body.Close()
	var list []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(lb.Bytes(), &list); err != nil {
		t.Fatalf("GET /api/admin/saves: %v (%s)", err, lb.String())
	}
	n := 0
	for _, e := range list {
		if e.Name == "t1" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the saves list holds t1 %d times, want 1: %s", n, lb.String())
	}
	// the download is the save document itself
	resp, err = http.Get(srv.URL + "/api/admin/saves/download?name=t1")
	if err != nil {
		t.Fatal(err)
	}
	db := new(bytes.Buffer)
	db.ReadFrom(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("download answered %d: %s", resp.StatusCode, db.String())
	}
	var doc struct {
		Seed int64 `json:"seed"`
		Tick int   `json:"tick"`
	}
	if err := json.Unmarshal(db.Bytes(), &doc); err != nil {
		t.Fatalf("download is not the save document: %v (%s)", err, db.String())
	}
	if doc.Seed != 1 || doc.Tick != 5 {
		t.Errorf("download holds seed %d tick %d, want seed 1 tick 5", doc.Seed, doc.Tick)
	}
	// a new world, then load t1 back: the world is the saved one again
	if code, body := adminPost(t, srv, "/api/admin/world", `{"seed":9,"villagers":3}`); code != 200 {
		t.Fatalf("POST /api/admin/world answered %d: %s", code, body)
	}
	code, body = adminPost(t, srv, "/api/admin/saves/load", `{"name":"t1"}`)
	if code != 200 {
		t.Fatalf("POST /api/admin/saves/load answered %d: %s", code, body)
	}
	st := fetchM2cState(t, srv)
	if st.Seed != 1 || st.Tick != 5 || len(st.Villagers) != 20 {
		t.Errorf("after load: seed %d tick %d, %d villagers; want seed 1 tick 5, 20", st.Seed, st.Tick, len(st.Villagers))
	}
	// bad names and unknown saves are refused
	for _, bad := range []string{`{"name":""}`, `{"name":"../evil"}`, `{"name":"a/b"}`} {
		if code, _ := adminPost(t, srv, "/api/admin/saves", bad); code != 400 {
			t.Errorf("POST /api/admin/saves %s answered %d (want 400)", bad, code)
		}
	}
	resp, err = http.Post(srv.URL+"/api/admin/saves/load", "application/json", strings.NewReader(`{"name":"ghost"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Errorf("loading an unknown save answered %d (want 404)", resp.StatusCode)
	}
}

func TestG5M2cAdminChangesRideSaveAndReplay(t *testing.T) {
	w := sim.NewWorldScaled(3, 5, 1)
	for i := 0; i < 10; i++ {
		w.Tick()
	}
	if err := w.AdminAddStock("food", 5); err != nil {
		t.Fatal(err)
	}
	if _, err := w.AdminAddVillager(); err != nil {
		t.Fatal(err)
	}
	if err := w.AdminSetRule("eat_relief", 40); err != nil { // M3-pre: 40 is a change now (the default is 50)
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		w.Tick()
	}
	doc := w.Snapshot()
	// the changed rule rides the save document
	hasRule := false
	for _, r := range doc.Rules {
		if r.Name == "eat_relief" && r.Value == 40 {
			hasRule = true
		}
	}
	if !hasRule {
		t.Errorf("the save document lacks the changed rule: %+v", doc.Rules)
	}
	// replaying the world with its recorded admin changes gives the same state hash
	res := sim.ReplaySave(doc)
	if !res.OK {
		t.Fatalf("replay of an admin-touched world differs at tick %d (err %v)", res.DifferTick, res.Err)
	}
	// the loaded reference world carries the rule too
	loaded, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := loaded.Rules().Get("eat_relief"); !ok || v != 40 {
		t.Errorf("the loaded world's eat_relief = %d (found %v), want 40", v, ok)
	}
}

func TestG5M2cAdminTouchedMarked(t *testing.T) {
	w := sim.NewWorld(1)
	if w.AdminTouched() {
		t.Error("a fresh world is already marked admin-touched")
	}
	if err := w.AdminAddStock("food", 5); err != nil {
		t.Fatal(err)
	}
	if !w.AdminTouched() {
		t.Error("an admin-touched world is not marked")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "m.json")
	ac := w.AskCounts()
	if err := writeMetrics(p, w.Size(), w.DayStats(), gameDays(w.TickCount()), w.TerrainCounts(), w.SourceCounts(), w.Classes(), ac["decision"], ac["plan"], w.AdminTouched()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["admin_touched"] != true {
		t.Errorf("the metrics lack admin_touched: true: %s", b)
	}
	// a world no admin touched is marked false
	w2 := sim.NewWorld(2)
	p2 := filepath.Join(dir, "m2.json")
	ac2 := w2.AskCounts()
	if err := writeMetrics(p2, w2.Size(), w2.DayStats(), gameDays(w2.TickCount()), w2.TerrainCounts(), w2.SourceCounts(), w2.Classes(), ac2["decision"], ac2["plan"], w2.AdminTouched()); err != nil {
		t.Fatal(err)
	}
	b2, _ := os.ReadFile(p2)
	if !strings.Contains(string(b2), `"admin_touched": false`) {
		t.Errorf("an untouched world's metrics lack admin_touched: false: %s", b2)
	}
}

func TestG5M2cPageControls(t *testing.T) {
	page := readWorldPage(t)
	for _, id := range []string{
		"admin-new-seed", "admin-new-villagers", "admin-world-new",
		"admin-save-name", "admin-save-do", "admin-saves-load", "admin-saves-list",
	} {
		if !strings.Contains(page, `id="`+id+`"`) {
			t.Errorf("the page lacks the M2c control %s", id)
		}
	}
	for _, ep := range []string{"/api/admin/world", "/api/admin/saves/load", "/api/admin/saves/download", "/api/admin/saves"} {
		if !strings.Contains(page, ep) {
			t.Errorf("the page never fetches %s", ep)
		}
	}
}
