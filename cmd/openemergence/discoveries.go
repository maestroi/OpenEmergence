package main

import (
	"net/http"
	"strconv"
	"sync"
)

// Discoveries for the page. GET /api/discoveries is what the village has
// found, with the day and season of each finding. It is for watching
// only, so it sits beside /api/life, not under /api/admin: anybody who
// can watch the village can open it, also on a watch-only server or one
// with an admin password.
//
// A finding that has not happened yet is sent with a hint only: no
// name, no key, no line on what it gives. The hint says what kind of
// trouble or growth leads there, never the thing itself.

type discoveryJSON struct {
	Key         string `json:"key,omitempty"`
	Name        string `json:"name,omitempty"`
	Found       bool   `json:"found"`
	When        string `json:"when,omitempty"`
	Day         int    `json:"day,omitempty"`
	Season      string `json:"season,omitempty"`
	BeforeDay   int    `json:"before_day,omitempty"`
	Description string `json:"description,omitempty"`
	Hint        string `json:"hint,omitempty"`
}

type discoveriesJSON struct {
	Village     string          `json:"village"`
	Tick        int             `json:"tick"`
	Found       int             `json:"found"`
	Possible    int             `json:"possible"`
	Discoveries []discoveryJSON `json:"discoveries"`
}

func registerDiscoveries(mux *http.ServeMux, box *worldBox, mu *sync.Mutex) {
	mux.HandleFunc("/api/discoveries", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(rw, "GET only", http.StatusMethodNotAllowed)
			return
		}
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		w := box.get()
		out := discoveriesJSON{Village: w.Lives().Village, Tick: w.CurrentTick(), Discoveries: []discoveryJSON{}}
		for _, d := range w.Discoveries() {
			if !d.Possible && !d.Found {
				continue // it cannot happen here: not in the list at all
			}
			if d.Found {
				out.Found++
				j := discoveryJSON{Key: d.Key, Name: d.Name, Found: true, Description: d.Description, Day: d.Day, Season: d.Season, BeforeDay: d.BeforeDay}
				switch {
				case d.BeforeDay > 0:
					j.When = "before day " + strconv.Itoa(d.BeforeDay)
				case d.Season != "":
					j.When = "Day " + strconv.Itoa(d.Day) + ", " + d.Season
				default:
					j.When = "Day " + strconv.Itoa(d.Day)
				}
				out.Discoveries = append(out.Discoveries, j)
			} else {
				out.Possible++
				out.Discoveries = append(out.Discoveries, discoveryJSON{Found: false, Hint: d.Hint})
			}
		}
		out.Possible += out.Found // possible counts the found ones too
		writeJSON(rw, out)
	})
}
