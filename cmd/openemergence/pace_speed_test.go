package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"openemergence/internal/sim"
)

// TestPaceFollowsSpeedSelector — fix item from the M11 release play (NOTES
// 2026-12-25, ux gap 2): `speed=16` changes the tick rate but /api/state's
// pace stayed `day_seconds: 72` / "1 day = 72 s" at every speed, while the
// README promises the panel shows the CURRENT pace ("1× = 2 ticks/s so 16×
// = 4.5 s per day"). Expected values come from the README's own arithmetic
// (72 s day / 16 = 4.5 s), not from this code's output.
func TestPaceFollowsSpeedSelector(t *testing.T) {
	w := sim.NewWorld(1)
	ctrl := &paceCtrl{speed: 1, fixedLen: 72 * time.Second, dayLen: 72 * time.Second}
	srv := httptest.NewServer(newHandlerLocked(w, nil, ctrl, "", nil))
	defer srv.Close()

	// Decode day_seconds as a float so the test compiles and fails on the
	// value (72 vs 4.5), not on a type.
	getPace := func() (float64, string) {
		r, err := http.Get(srv.URL + "/api/state")
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var st struct {
			Pace struct {
				DaySeconds float64 `json:"day_seconds"`
				Text       string  `json:"text"`
			} `json:"pace"`
		}
		if err := json.NewDecoder(r.Body).Decode(&st); err != nil {
			t.Fatal(err)
		}
		return st.Pace.DaySeconds, st.Pace.Text
	}

	if ds, _ := getPace(); ds != 72 {
		t.Errorf("1x pace day_seconds = %v, want 72", ds)
	}

	// The item's check shape: POST speed=16 as a form field.
	r, err := http.Post(srv.URL+"/api/speed", "text/plain", strings.NewReader("speed=16"))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatalf("POST /api/speed speed=16: want 200, got %d", r.StatusCode)
	}
	ds, text := getPace()
	if ds != 4.5 {
		t.Errorf("pace day_seconds at speed 16 = %v, want 4.5 (README: 72 s day / 16)", ds)
	}
	if text != "1 day = 4.5 s" {
		t.Errorf("pace text at speed 16 = %q, want %q", text, "1 day = 4.5 s")
	}

	// speed=4 → 72/4 = 18 s; back to 1× → 72 s.
	if r, err := http.Post(srv.URL+"/api/speed", "text/plain", strings.NewReader("speed=4")); err != nil || r.StatusCode != 200 {
		t.Fatalf("POST /api/speed speed=4: %v", err)
	} else {
		r.Body.Close()
	}
	if ds, _ := getPace(); ds != 18 {
		t.Errorf("pace day_seconds at speed 4 = %v, want 18", ds)
	}
	if r, err := http.Post(srv.URL+"/api/speed", "text/plain", strings.NewReader("speed=1")); err != nil || r.StatusCode != 200 {
		t.Fatalf("POST /api/speed speed=1: %v", err)
	} else {
		r.Body.Close()
	}
	if ds, text := getPace(); ds != 72 || text != "1 day = 72 s" {
		t.Errorf("pace back at 1x = (%v, %q), want (72, %q)", ds, text, "1 day = 72 s")
	}

	// The auto tuner's +25% steps land on fractions (98.876953125 s was
	// measured live): the report rounds to a tenth, whole seconds and the
	// 4.5 s at 16× untouched.
	if got := formatPace(98.876953125, true); got != "1 day = 98.9 s (auto)" {
		t.Errorf("formatPace(98.876953125s, auto) = %q, want %q", got, "1 day = 98.9 s (auto)")
	}
}
