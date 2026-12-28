package main

import (
	"net/http"
	"strconv"
	"sync"

	"openemergence/internal/sim"
)

// Families for the page. GET /api/families is every family name of the
// village, the living first, biggest on top, then the ones that died
// out; GET /api/family-tree?family=ID is one family's tree, laid out
// generation by generation. Both are for watching only, so they sit
// beside /api/life, not under /api/admin: anybody who can watch the
// village can open them, also on a watch-only server or one with an
// admin password.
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

type treePersonJSON struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"` // "somebody" when the book has forgotten the person
	Generation  int      `json:"generation"`
	Alive       bool     `json:"alive"`
	Forgotten   bool     `json:"forgotten,omitempty"`
	Day         int      `json:"day"` // the day the person began in the book
	Parents     []int    `json:"parents,omitempty"`
	ParentNames []string `json:"parent_names,omitempty"` // aligned with parents
	Partners    []int    `json:"partners,omitempty"`
}

type familyTreeJSON struct {
	Village     string             `json:"village"`
	Tick        int                `json:"tick"`
	Day         int                `json:"day"`
	Family      familyJSON         `json:"family"`
	Generations [][]treePersonJSON `json:"generations"`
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
	mux.HandleFunc("/api/family-tree", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(rw, "GET only", http.StatusMethodNotAllowed)
			return
		}
		id, err := strconv.Atoi(r.URL.Query().Get("family"))
		if err != nil || id <= 0 {
			http.Error(rw, "family must be a number", http.StatusBadRequest)
			return
		}
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		w := box.get()
		tree, ok := w.FamilyTree(id)
		if !ok {
			http.Error(rw, "no such family", http.StatusNotFound)
			return
		}
		out := familyTreeJSON{Village: w.Lives().Village, Tick: w.CurrentTick(), Day: w.CurrentTick() / sim.DayTicks,
			Family:      familyJSON{ID: tree.ID, Name: tree.Name, Alive: tree.Alive, Ever: tree.Ever, SinceDay: tree.Since / sim.DayTicks, DiedOut: tree.DiedOut},
			Generations: [][]treePersonJSON{}}
		if tree.DiedOut {
			out.Family.LastDay, out.Family.LastName = tree.LastTick/sim.DayTicks, tree.LastName
		}
		for _, row := range tree.Generations {
			outRow := []treePersonJSON{}
			for _, n := range row {
				outRow = append(outRow, treePersonJSON{
					ID: n.ID, Name: n.Name, Generation: n.Generation, Alive: n.Alive, Forgotten: n.Forgotten,
					Day: n.Since / sim.DayTicks, Parents: n.Parents, ParentNames: n.ParentNames, Partners: n.Partners,
				})
			}
			out.Generations = append(out.Generations, outRow)
		}
		writeJSON(rw, out)
	})
}
