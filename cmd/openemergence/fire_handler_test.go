package main

// goal-9 M2: the fire button with no tapped building posts {} and the world's
// dice picks the building — the handler must then name the building the dice
// picked. M1's handler named index -1 and panicked on the success path (the
// M1 live check only ever saw the refusal), so the button never started a fire
// without a tap.

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestFireHandlerDiceNames(t *testing.T) {
	w := fireWorld(t)
	box := newWorldBox(w)
	srv := httptest.NewServer(newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", t.TempDir(), nil, 1, nil, nil))
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/admin/fire", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal("the dice-picked fire failed: " + err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("the dice-picked fire answered %d", resp.StatusCode)
	}
	if !slices.ContainsFunc(w.Buildings(), func(b sim.Building) bool { return b.Burn > 0 }) {
		t.Error("no building burns after the button")
	}
}
