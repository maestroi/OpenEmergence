package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// TestG5M1AdminPanelShows: goal-5 M1 (walking skeleton, ACCEPTANCE M1) —
// `serve` opens the page and the admin panel shows: an aside id="admin" with
// the sections admin-rules, admin-world, admin-brain, admin-saves (PLAN.md's
// M1 contract, the same ids checks/G5M1.sh greps). The panel is a side panel
// on desktop and a tab on phone (GOAL.md "a side panel on a desktop, a tab on
// a phone"): a toggle button carries the phone tab, and the phone media query
// hides the aside until the tab opens it. Red until the panel exists.
func TestG5M1AdminPanelShows(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/classic")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	page := string(body)

	if !strings.Contains(page, `<aside id="admin"`) {
		t.Fatal(`the page has no <aside id="admin"> — the admin panel does not show (ACCEPTANCE M1)`)
	}
	for _, id := range []string{"admin-rules", "admin-world", "admin-brain", "admin-saves"} {
		if !strings.Contains(page, `id="`+id+`"`) {
			t.Errorf("the admin panel lacks the section %s (PLAN M1)", id)
		}
	}

	// Phone tab: the toggle button exists and the phone media query hides the
	// aside by default (desktop keeps it as a side panel — no hidden rule
	// outside the phone query).
	if !strings.Contains(page, `id="adminToggle"`) {
		t.Error("the page has no admin toggle — no phone tab for the admin panel")
	}
	const mq = "@media (max-width: 699px)"
	i := strings.Index(page, mq)
	if i < 0 {
		t.Fatalf("page lacks the phone media query %q", mq)
	}
	css := page[i:]
	end := strings.Index(css, "</style>")
	if end >= 0 {
		css = css[:end]
	}
	if !strings.Contains(css, "#admin") || !strings.Contains(css, "display:none") {
		t.Error("the phone media query does not hide #admin — the phone tab has nothing to toggle")
	}
}
