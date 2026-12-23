package main

import (
	"strings"
	"testing"

	"openemergence"
)

// goal-5 M2b (GOAL "World"): the admin panel's World section acts on the
// live village from the browser — buttons for food/wood/stone/fish, add a
// villager, feed the selected villager and rain, each fetching the
// /api/admin/* endpoint (GOAL "How a person uses it": a person adds food,
// adds a villager and rains from the panel). Red until web/index.html wires
// the controls; the placeholder note must be gone.

func readWorldPage(t *testing.T) string {
	t.Helper()
	b, err := openemergence.Web.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestG5M2bWorldControlsOnPage(t *testing.T) {
	page := readWorldPage(t)
	for _, id := range []string{
		"admin-add-food", "admin-add-wood", "admin-add-stone", "admin-add-fish",
		"admin-villager-add", "admin-villager-feed", "admin-rain",
		"admin-world-note",
	} {
		if !strings.Contains(page, `id="`+id+`"`) {
			t.Errorf("the World section lacks the control %s", id)
		}
	}
	for _, ep := range []string{"/api/admin/storehouse", "/api/admin/villager", "/api/admin/rain"} {
		if !strings.Contains(page, ep) {
			t.Errorf("the page never fetches %s", ep)
		}
	}
	if strings.Contains(page, "world-actions milestone") {
		t.Error("the World section still carries the world-actions placeholder note")
	}
}
