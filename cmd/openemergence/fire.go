package main

// goal-9 M1 (GOAL "How a person uses it"): the admin's fire button.
// POST /api/admin/fire takes the same body as /api/admin/building — an empty
// one means any building that can catch fire — answers 400 with the reason in
// plain words when the fire is refused, and needs the login like the rain (the
// admin gate wraps the whole /api/admin tree). M2 gives the page its button.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"openemergence/internal/sim"
)

// fireLine is one fire's line in the run's report (goal-9 M9, GOAL "How a
// person uses it": the day, the building, the cause, how long it burned,
// what was lost and who died) — the day it ended, in the report's own
// counting. A fire still burning at the end of the run says `still burning`
// in place of what was lost.
func fireLine(r sim.FireRecord, still bool) string {
	lost := "lost nothing"
	if still {
		lost = "still burning"
	} else if len(r.Lost) > 0 || r.Goods > 0 {
		var parts []string
		if len(r.Lost) > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", len(r.Lost), strings.Join(r.Lost, ", ")))
		}
		if r.Goods > 0 {
			parts = append(parts, fmt.Sprintf("%d goods", r.Goods))
		}
		lost = "lost " + strings.Join(parts, " and ")
	}
	died := "nobody died"
	if len(r.Died) > 0 {
		died = "died " + strings.Join(r.Died, ", ")
	}
	return fmt.Sprintf("fire: day %d, %s at (%d, %d), %s, burned %d ticks, %s, %s",
		(r.End-1)/sim.DayTicks+1, r.Building, r.X, r.Y, r.Cause, r.End-r.Start, lost, died)
}

func registerFire(mux *http.ServeMux, box *worldBox, mu *sync.Mutex) {
	mux.HandleFunc("/api/admin/fire", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		w := box.get()
		var body struct {
			X *int `json:"x"`
			Y *int `json:"y"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(rw, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		i := -1 // an empty body means any building
		if body.X != nil && body.Y != nil {
			// by its place on the map: the list may have changed since the page saw it
			i = slices.IndexFunc(w.Buildings(), func(b sim.Building) bool { return b.X == *body.X && b.Y == *body.Y })
			if i < 0 {
				http.Error(rw, "no such building", http.StatusBadRequest)
				return
			}
		}
		if err := w.AdminFire(i); err != nil {
			http.Error(rw, err.Error(), http.StatusBadRequest)
			return
		}
		if i < 0 { // the world's dice picked the building; name that one (M2 fix: i was -1 and Name panicked)
			i = slices.IndexFunc(w.Buildings(), func(b sim.Building) bool { return b.Burn > 0 })
		}
		w.LogAdmin("a fire at the "+w.Name(i), "started from the panel")
		writeJSON(rw, map[string]any{"ok": true})
	})
}
