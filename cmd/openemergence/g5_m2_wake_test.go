package main

// goal-5 M2 (GOAL "World": "feed or wake the selected villager"; PLAN
// contract: villager action add|feed|wake): the wake action over HTTP, the
// panel's wake control, and the admin-touched metrics leg (`run --load`
// writes a save's world with its admin mark). Red until those exist.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// TestG5M2WakeActionOverHTTP: POST /api/admin/villager {"action":"wake"}
// wakes a sleeping villager on the live village, logs the admin: line, and
// refuses a villager that is not sleeping.
func TestG5M2WakeActionOverHTTP(t *testing.T) {
	w := sim.NewWorld(1)
	for i := 0; i < 60; i++ {
		asleep := false
		for _, v := range w.Villagers() {
			if !v.Dead && v.Sleeping {
				asleep = true
			}
		}
		if asleep {
			break
		}
		w.Tick()
	}
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	st := fetchM2bState(t, srv)
	id := -1
	for _, v := range st.Villagers {
		if v.Action == "sleep" {
			id = v.ID
			break
		}
	}
	if id < 0 {
		t.Skip("no villager is asleep in the state right now")
	}
	code, body := adminPost(t, srv, "/api/admin/villager", `{"action":"wake","id":`+itoa(id)+`}`)
	if code != 200 {
		t.Fatalf("POST /api/admin/villager wake answered %d: %s", code, body)
	}
	after := fetchM2bState(t, srv)
	for _, v := range after.Villagers {
		if v.ID == id && v.Action == "sleep" {
			t.Errorf("villager %d still sleeps in the state after the wake", id)
		}
	}
	if countAdmin(t, after, "woken") < 1 {
		t.Errorf("the feed lacks the admin wake line: %v", after.Feed)
	}
	// waking an awake villager again is refused with 400
	if code, body := adminPost(t, srv, "/api/admin/villager", `{"action":"wake","id":`+itoa(id)+`}`); code != 400 {
		t.Errorf("wake on an awake villager answered %d: %s (want 400)", code, body)
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	return string(b)
}

// TestG5M2WakeButtonOnPage: the World section carries a wake control.
func TestG5M2WakeButtonOnPage(t *testing.T) {
	srv := httptest.NewServer(newHandler(sim.NewWorld(1)))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/classic")
	if err != nil {
		t.Fatal(err)
	}
	body := new(strings.Builder)
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		body.Write(buf[:n])
		if err != nil {
			break
		}
	}
	resp.Body.Close()
	if !strings.Contains(body.String(), `id="admin-villager-wake"`) {
		t.Error("the page has no wake control (id=\"admin-villager-wake\")")
	}
}

// TestG5M2RunLoadWritesAdminTouchedMetrics: `run --load FILE --metrics F`
// continues a saved world and its metrics carry admin_touched for an
// admin-touched world and false for a clean one (GOAL "Facts about the
// target": a world touched by an admin is marked in its metrics).
func TestG5M2RunLoadWritesAdminTouchedMetrics(t *testing.T) {
	dir := t.TempDir()
	save := filepath.Join(dir, "w.json")
	w := sim.NewWorld(1)
	if err := w.AdminAddStock("food", 5); err != nil {
		t.Fatal(err)
	}
	if err := writeSaveFile(save, w); err != nil {
		t.Fatal(err)
	}
	m := filepath.Join(dir, "m.json")
	if rc := run([]string{"--load", save, "--ticks", "1", "--metrics", m}); rc != 0 {
		t.Fatalf("run --load answered %d", rc)
	}
	b, err := os.ReadFile(m)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		AdminTouched bool `json:"admin_touched"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if !doc.AdminTouched {
		t.Errorf("the admin-touched world's metrics say admin_touched=false")
	}
	// a clean world's metrics say false — the leg can fail
	m2 := filepath.Join(dir, "m2.json")
	if rc := run([]string{"--seed", "1", "--ticks", "1", "--metrics", m2}); rc != 0 {
		t.Fatalf("clean run answered %d", rc)
	}
	b2, err := os.ReadFile(m2)
	if err != nil {
		t.Fatal(err)
	}
	var doc2 struct {
		AdminTouched bool `json:"admin_touched"`
	}
	if err := json.Unmarshal(b2, &doc2); err != nil {
		t.Fatal(err)
	}
	if doc2.AdminTouched {
		t.Errorf("a clean world's metrics say admin_touched=true")
	}
}
