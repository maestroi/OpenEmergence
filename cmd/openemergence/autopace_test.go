package main

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"openemergence"
	"openemergence/internal/sim"
)

// TestAutoPace — M6a rung 1 (GOAL.md L6 + checks/G3M6.sh contract, the
// references for the expected values): the speed selector gains an auto
// choice beside 1×/4×/16×, the panel shows the current pace (GOAL's example
// `1 day = 4 min (auto)`), and with the stub `--day auto` runs at
// `--day-min` (72 s), so /api/state carries pace:{mode:"auto",
// day_seconds:72} and POST /api/speed speed=auto selects it.
func TestAutoPace(t *testing.T) {
	// GOAL.md L6's example pace string, verbatim.
	if got := formatPace(240, true); got != "1 day = 4 min (auto)" {
		t.Errorf("formatPace(240s, auto) = %q, want %q", got, "1 day = 4 min (auto)")
	}
	if got := formatPace(72, false); got != "1 day = 72 s" {
		t.Errorf("formatPace(72s, fixed) = %q, want %q", got, "1 day = 72 s")
	}
	// --day auto resolves to --day-min; a duration resolves as given;
	// anything else is an error. The default floor is GOAL.md L6's 72s.
	if defaultDayMin != 72*time.Second {
		t.Errorf("default --day-min = %v, want 72s (GOAL.md L6)", defaultDayMin)
	}
	auto, d, err := parseDaySpec("auto", defaultDayMin)
	if err != nil || !auto || d != 72*time.Second {
		t.Errorf(`parseDaySpec("auto", 72s) = (%v, %v, %v), want (true, 72s, nil)`, auto, d, err)
	}
	auto, d, err = parseDaySpec("4m", 72*time.Second)
	if err != nil || auto || d != 4*time.Minute {
		t.Errorf(`parseDaySpec("4m") = (%v, %v, %v), want (false, 4m, nil)`, auto, d, err)
	}
	if _, _, err := parseDaySpec("bogus", 72*time.Second); err == nil {
		t.Error(`parseDaySpec("bogus") must fail`)
	}
	// The embedded page's speed selector offers auto beside 1×/4×/16×
	// (G3M6.sh page leg: an auto control and "(auto)" in the panel).
	page, err := fs.ReadFile(openemergence.Web, "web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<option value="1"`, `<option value="4"`, `<option value="16"`, `<option value="auto"`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("index.html speed select lacks %s", want)
		}
	}
	// G3M6.sh stub leg: serve --day auto + stub → /api/state
	// pace:{mode:"auto", day_seconds:72}; selecting auto via /api/speed
	// gets there from the fixed default too.
	w := sim.NewWorld(1)
	// dayMin unset: setAuto must fall back to the default 72s floor.
	ctrl := &paceCtrl{speed: 1, fixedLen: 72 * time.Second, dayLen: 72 * time.Second}
	srv := httptest.NewServer(newHandlerLocked(w, nil, ctrl, "", nil))
	defer srv.Close()

	getPace := func() paceJSON {
		r, err := http.Get(srv.URL + "/api/state")
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var st struct {
			Pace paceJSON `json:"pace"`
		}
		if err := json.NewDecoder(r.Body).Decode(&st); err != nil {
			t.Fatal(err)
		}
		return st.Pace
	}
	if p := getPace(); p.Mode != "fixed" || p.DaySeconds != 72 {
		t.Errorf("default pace = %+v, want {mode:fixed day_seconds:72}", p)
	}
	r, err := http.Post(srv.URL+"/api/speed", "text/plain", strings.NewReader("speed=auto"))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/speed speed=auto → %d, want 200", r.StatusCode)
	}
	if p := getPace(); p.Mode != "auto" || p.DaySeconds != 72 {
		t.Errorf("auto pace = %+v, want {mode:auto day_seconds:72}", p)
	}
	if p := getPace(); !strings.HasSuffix(p.Text, "(auto)") {
		t.Errorf("pace text %q must carry the (auto) mark", p.Text)
	}
}
