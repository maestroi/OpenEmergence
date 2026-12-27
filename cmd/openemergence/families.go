package main

import (
	"net/http"
	"sync"

	"openemergence/internal/sim"
)

// Families for the page. GET /api/families is every family name of the
// village, the living first, biggest on top, then the ones that died
// out. It is for watching only, so it sits beside /api/life, not under
// /api/admin: anybody who can watch the village can open it, also on a
// watch-only server or one with an admin password.
//
// A family is a name in the book of lives (internal/sim/families.go),
// not part of the world: reading the list changes nothing.

type familyJSON struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Alive    int    `json:"alive"`
	Ever     int    `json:"ever"`
	SinceDay int    `json:"since_day"` // the day the name began
	DiedOut  bool   `json:"died_out"`
	LastDay  int    `json:"last_day,omitempty"` // the day the last one died
	LastName string `json:"last_name,omitempty"`
}

type familiesJSON struct {
	Village  string       `json:"village"`
	Tick     int          `json:"tick"`
	Day      int          `json:"day"`
	Families []familyJSON `json:"families"`
}

func registerFamilies(mux *http.ServeMux, box *worldBox, mu *sync.Mutex) {
	mux.HandleFunc("/api/families", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(rw, "GET only", http.StatusMethodNotAllowed)
			return
		}
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		w := box.get()
		out := familiesJSON{Village: w.Lives().Village, Tick: w.CurrentTick(), Day: w.CurrentTick() / sim.DayTicks, Families: []familyJSON{}}
		for _, f := range w.Families() {
			j := familyJSON{ID: f.ID, Name: f.Name, Alive: f.Alive, Ever: f.Ever, SinceDay: f.Since / sim.DayTicks, DiedOut: f.DiedOut}
			if f.DiedOut {
				j.LastDay, j.LastName = f.LastTick/sim.DayTicks, f.LastName
			}
			out.Families = append(out.Families, j)
		}
		writeJSON(rw, out)
	})
}
