package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// The phone toolbar sits above the map and the inspector opens below it.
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
		"flex-direction: column", // drawer below the map
		"#controls",              // the controls wrapped for one row
		"flex-direction: row",    // playback and zoom row
		"min-height: 44px",       // GOAL: every button at least 44 CSS px tall
	} {
		if !strings.Contains(css, want) {
			t.Errorf("phone media query lacks %q", want)
		}
	}

	controls := strings.Index(page, `<div id="controls">`)
	menu := strings.Index(page, `<details id="more">`)
	mapAt := strings.Index(page, `<div id="mapwrap">`)
	panel := strings.Index(page, `<aside id="panel"`)
	if !(0 <= controls && controls < menu && menu < mapAt && mapAt < panel) {
		t.Fatal("expected toolbar with secondary menu above map, followed by inspector")
	}
	for _, id := range []string{"pause", "speed", "fit", "zoomIn", "zoomOut"} {
		if !strings.Contains(page[controls:menu], `id="`+id+`"`) {
			t.Errorf("missing toolbar control %s", id)
		}
	}
	for _, id := range []string{"rain", "save"} {
		if !strings.Contains(page[menu:mapAt], `id="`+id+`"`) {
			t.Errorf("missing secondary action %s", id)
		}
	}
	for _, id := range []string{"sel", "feed", "eventsTab", "personTab", "close"} {
		if !strings.Contains(page[panel:], `id="`+id+`"`) {
			t.Errorf("missing inspector element %s", id)
		}
	}
}
