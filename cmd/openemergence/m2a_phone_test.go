package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// TestM2APhoneLayoutStructure: GOAL.md "How a person uses it" — on a page
// narrower than 700 CSS pixels the map fills the width at top, the controls
// (Pause/Play, speed, Rain, Save) sit in one row under it, then the selected
// villager, then the event feed; no zooming or sideways scrolling; every
// button at least 44 CSS pixels tall; the page carries a viewport meta
// (width=device-width, initial-scale=1). Reference data: GOAL.md (this
// project's spec), pinned as exact strings below.
func TestM2APhoneLayoutStructure(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	page := string(body)

	// GOAL: "The page has a `viewport` meta tag
	// (`width=device-width, initial-scale=1`)."
	const viewport = `<meta name="viewport" content="width=device-width, initial-scale=1">`
	if !strings.Contains(page, viewport) {
		t.Errorf("page lacks the viewport meta %q", viewport)
	}

	// GOAL: "a page narrower than 700 CSS pixels" gets the phone layout —
	// a max-width: 699px media query.
	const mq = "@media (max-width: 699px)"
	i := strings.Index(page, mq)
	if i < 0 {
		t.Fatalf("page lacks the phone media query %q", mq)
	}
	css := page[i:] // through the rest of <style>, which holds the query's rules
	for _, want := range []string{
		"flex-direction: column", // map above the panel: map fills the width at top
		"#controls",              // the controls wrapped for one row
		"flex-direction: row",    // Pause/Play + speed + Rain + Save in one row
		"min-height: 44px",       // GOAL: every button at least 44 CSS px tall
	} {
		if !strings.Contains(css, want) {
			t.Errorf("phone media query lacks %q", want)
		}
	}

	// GOAL order: map at top, controls row under it, then the selected
	// villager, then the event feed.
	controls := strings.Index(page, `<div id="controls">`)
	if controls < 0 {
		t.Fatal("controls are not wrapped in <div id=\"controls\"> (one row on phone)")
	}
	controlsEnd := controls + strings.Index(page[controls:], "</div>")
	for _, id := range []string{`id="pause"`, `id="speed"`, `id="rain"`, `id="save"`} {
		if !strings.Contains(page[controls:controlsEnd], id) {
			t.Errorf("%s is not inside <div id=\"controls\">", id)
		}
	}
	mapAt := strings.Index(page, `<div id="mapwrap">`)
	selAt := strings.Index(page, `id="sel"`)
	feedAt := strings.Index(page, `id="feed"`)
	if !(mapAt < controls && controls < selAt && selAt < feedAt) {
		t.Errorf("phone order wrong: map@%d controls@%d sel@%d feed@%d", mapAt, controls, selAt, feedAt)
	}
}
