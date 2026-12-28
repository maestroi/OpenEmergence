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

// Outcome 6 over HTTP: a rename in the admin panel is everywhere at
// once — the panel's state, the families list, the tree and the
// feed — and a refused name answers with its reason.
func TestAdminRenameFamilyAPI(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for range 10 * sim.DayTicks {
		w.Tick()
	}
	srv := httptest.NewServer(newHandlerBox(newWorldBox(w), nil, &paceCtrl{speed: 1}, "", t.TempDir(), nil, 1, nil, nil))
	defer srv.Close()

	out := askFamilies(t, newWorldBox(w))
	target := out.Families[0]

	post := func(body string) (int, string) {
		rec := httptest.NewRecorder()
		newHandlerBox(newWorldBox(w), nil, &paceCtrl{speed: 1}, "", t.TempDir(), nil, 1, nil, nil).ServeHTTP(rec,
			httptest.NewRequest("POST", "/api/admin/families", strings.NewReader(body)))
		return rec.Code, rec.Body.String()
	}
	code, body := post(`{"id":` + itoa(target.ID) + `,"name":"Willowmere"}`)
	if code != 200 || !strings.Contains(body, `"name":"Willowmere"`) {
		t.Fatalf("rename answered %d: %s", code, body)
	}
	// The families list, the state and the tree all say the new name.
	out = askFamilies(t, newWorldBox(w))
	for _, f := range out.Families {
		if f.ID == target.ID && f.Name != "Willowmere" {
			t.Errorf("list: family %d is %q, want Willowmere", f.ID, f.Name)
		}
	}
	rec := httptest.NewRecorder()
	newHandler(w).ServeHTTP(rec, httptest.NewRequest("GET", "/api/state", nil))
	if !strings.Contains(rec.Body.String(), `"family_name":"Willowmere"`) {
		t.Error("/api/state does not carry the new family name")
	}
	rec = httptest.NewRecorder()
	newHandler(w).ServeHTTP(rec, httptest.NewRequest("GET", "/api/family-tree?family="+itoa(target.ID), nil))
	if !strings.Contains(rec.Body.String(), `"name":"Willowmere"`) {
		t.Errorf("tree does not carry the new name: %s", rec.Body.String())
	}
	// The feed says so.
	if !strings.Contains(rec.Body.String(), "Willowmere") {
		t.Error("tree body lost the new name")
	}
	// A refusal keeps the old name and names its reason.
	code, body = post(`{"id":` + itoa(target.ID) + `,"name":"` + out.Families[1].Name + `"}`)
	if code != 400 || !strings.Contains(body, "already used by another family") {
		t.Errorf("duplicate rename answered %d: %s", code, body)
	}
	code, body = post(`{"id":` + itoa(target.ID) + `,"name":"<b>Bo</b>"}`)
	if code != 400 || !strings.Contains(body, "may only use letters") {
		t.Errorf("HTML rename answered %d: %s", code, body)
	}
	code, _ = post(`{"id":9999,"name":"Willowmere"}`)
	if code != 400 {
		t.Errorf("rename of no family answered %d, want 400", code)
	}
	// The rename is in the feed as an admin line.
	rec = httptest.NewRecorder()
	newHandler(w).ServeHTTP(rec, httptest.NewRequest("GET", "/api/state", nil))
	if !strings.Contains(rec.Body.String(), "admin") || !strings.Contains(rec.Body.String(), "Willowmere") {
		t.Error("the feed does not say the family was renamed")
	}
}

// Outcome 6, login: the rename needs the login where the other
// admin buttons do — 401 without it, works with the session.
func TestAdminRenameFamilyNeedsLogin(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(1)
	box := newWorldBox(w)
	h := newAdminAuth("hunter2").wrap(newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", "", nil, 1, nil, nil))
	srv := httptest.NewServer(h)
	defer srv.Close()
	target := askFamilies(t, box).Families[0]
	body := `{"id":` + itoa(target.ID) + `,"name":"Willowmere"}`
	req, _ := http.NewRequest("POST", srv.URL+"/api/admin/families", strings.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("rename without login answered %d, want 401", resp.StatusCode)
	}
	// The watching side stays open.
	if resp, err := http.Get(srv.URL + "/api/families"); err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET /api/families without login answered %v %v, want 200", resp, err)
	}
	resp.Body.Close()
	// Log in and the same rename works.
	resp, err = http.Post(srv.URL+"/api/admin/login", "application/json", strings.NewReader(`{"password":"hunter2"}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("login answered %v %v", resp, err)
	}
	ck := resp.Header.Get("Set-Cookie")
	resp.Body.Close()
	if i := strings.Index(ck, ";"); i >= 0 {
		ck = ck[:i]
	}
	req, _ = http.NewRequest("POST", srv.URL+"/api/admin/families", strings.NewReader(body))
	req.Header.Set("Cookie", ck)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("rename with login answered %d, want 200", resp.StatusCode)
	}
}

// /api/family-news: what happened to a family since a tick, at
// most six lines, and the day it died out when it did.
func TestFamilyNewsAPI(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	get := func(path string) (int, familyNewsJSON) {
		rec := httptest.NewRecorder()
		newHandler(w).ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		var out familyNewsJSON
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	// A living family, looking back 100 days: some news, ≤6 lines.
	var living sim.FamilyInfo
	for _, f := range w.Families() {
		if !f.DiedOut {
			living = f
			break
		}
	}
	code, news := get("/api/family-news?family=" + itoa(living.ID) + "&since=0")
	if code != 200 {
		t.Fatalf("/api/family-news answered %d", code)
	}
	if news.Family.ID != living.ID || news.Family.Name != living.Name {
		t.Errorf("news family: %+v, want %+v", news.Family, living)
	}
	if len(news.Away) > 6 {
		t.Errorf("%d away lines, want at most 6", len(news.Away))
	}
	if len(news.Away) == 0 {
		t.Error("a family that lived 100 days has no news at all")
	}
	for _, l := range news.Away {
		if l.About != "family" {
			t.Errorf("away line about %q, want family", l.About)
		}
	}
	// A died-out family, looking back from before its last death,
	// says so.
	var dead sim.FamilyInfo
	for _, f := range w.Families() {
		if f.DiedOut {
			dead = f
			break
		}
	}
	if !dead.DiedOut {
		t.Fatal("no family has died out by day 100")
	}
	code, news = get("/api/family-news?family=" + itoa(dead.ID) + "&since=" + itoa(dead.LastTick-144))
	if code != 200 || !news.DiedOut || news.LastTick != dead.LastTick {
		t.Fatalf("died-out news: %d %+v, want died out at tick %d", code, news, dead.LastTick)
	}
	said := false
	for _, l := range news.Away {
		if strings.Contains(l.Text, "have died out") && strings.Contains(l.Text, dead.LastName+" was the last") {
			said = true
		}
	}
	if !said {
		t.Errorf("died-out news does not say so: %+v", news.Away)
	}
	// No such family, and no since: a 404 and no away lines.
	if code, _ := get("/api/family-news?family=9999&since=0"); code != 404 {
		t.Errorf("no such family answered %d, want 404", code)
	}
	if _, news := get("/api/family-news?family=" + itoa(living.ID)); len(news.Away) != 0 {
		t.Errorf("without since the news carries %d away lines, want 0", len(news.Away))
	}
}
