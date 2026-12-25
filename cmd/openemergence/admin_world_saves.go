package main

// goal-5 M2c (GOAL "World"/"Saves"): the panel's new world and named saves —
// POST /api/admin/world starts a world with a chosen seed, villager count and
// rules set; POST/GET /api/admin/saves save and list under a name;
// POST /api/admin/saves/load loads one back; GET
// /api/admin/saves/download?name= serves the save document. Every mutating
// action rides the feed as an `admin: …` line (GOAL "How a person uses it").
// cmd owns the file I/O; the snapshot and load are sim's.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// saveNameRE is a save's name: letters, digits, - and _, 1-64 long, no path
// separators (a save name never escapes the saves directory).
var saveNameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// registerWorldSaves wires the M2c endpoints onto mux. box is the swappable
// world; mu guards it when non-nil; savesDir is the named-saves directory
// ("" → defaultSavesDir()); rebrain wires the new world's brain (nil → a
// stub brain seeded with the new world). scale is the world's resource scale
// for a new world (serve's --resource-scale).
func registerWorldSaves(mux *http.ServeMux, box *worldBox, mu *sync.Mutex, savesDir string, scale float64, rebrain func(*sim.World)) {
	if savesDir == "" {
		savesDir = defaultSavesDir()
	}
	rebrainOrStub := func(w *sim.World) {
		if rebrain != nil {
			rebrain(w)
			return
		}
		w.SetBrain(llm.NewStub(w.Seed()))
	}
	mux.HandleFunc("/api/admin/world", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if mu != nil { // the pacing loop steps the world between requests
			mu.Lock()
			defer mu.Unlock()
		}
		var body struct {
			Seed      int64          `json:"seed"`
			Villagers int            `json:"villagers"`
			Size      int            `json:"size"` // squares on a side of the map; left out it is 64
			Rules     []sim.SaveRule `json:"rules"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(rw, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if body.Villagers < 1 || body.Villagers > 1000 {
			http.Error(rw, "villagers must be between 1 and 1000", http.StatusBadRequest)
			return
		}
		if body.Seed < 0 {
			http.Error(rw, "seed must not be negative", http.StatusBadRequest)
			return
		}
		if body.Size == 0 {
			body.Size = sim.DefaultMapSize
		}
		if err := sim.CheckMapSize(body.Size); err != nil {
			http.Error(rw, err.Error(), http.StatusBadRequest)
			return
		}
		seed := body.Seed
		if seed == 0 {
			seed = box.get().Seed() // no seed chosen: keep the current one
		}
		// The new world is built whole before the swap, so a refused rule
		// leaves the running world untouched.
		nw := sim.NewWorldSized(seed, body.Villagers, scale, body.Size)
		if box.rulesPath != "" {
			if err := applyRulesFile(box.rulesPath, nw); err != nil {
				http.Error(rw, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		for _, rl := range body.Rules {
			if err := nw.AdminSetRule(rl.Name, rl.Value); err != nil {
				http.Error(rw, err.Error(), http.StatusBadRequest) // names the rule and its bound
				return
			}
		}
		box.set(nw)
		rebrainOrStub(nw)
		nw.LogAdmin(fmt.Sprintf("new world: seed %d, %d villagers, map %dx%d", seed, body.Villagers, body.Size, body.Size), "started from the panel")
		writeJSON(rw, map[string]any{"ok": true, "seed": seed, "villagers": body.Villagers, "size": body.Size})
	})
	mux.HandleFunc("/api/admin/saves", func(rw http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			if mu != nil {
				mu.Lock()
				defer mu.Unlock()
			}
			var body struct {
				Name string `json:"name"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(rw, "bad json: "+err.Error(), http.StatusBadRequest)
				return
			}
			if !saveNameRE.MatchString(body.Name) {
				http.Error(rw, "save name must be 1-64 letters, digits, - or _", http.StatusBadRequest)
				return
			}
			if err := os.MkdirAll(savesDir, 0o755); err != nil {
				http.Error(rw, "saves: "+err.Error(), http.StatusInternalServerError)
				return
			}
			w := box.get()
			if err := writeSaveFile(filepath.Join(savesDir, body.Name+".json"), w); err != nil {
				http.Error(rw, "save: "+err.Error(), http.StatusInternalServerError)
				return
			}
			w.LogAdmin("saved world as "+body.Name, "saved from the panel")
			writeJSON(rw, map[string]any{"ok": true, "name": body.Name})
		case http.MethodGet:
			type entryJSON struct {
				Name string `json:"name"`
				Seed int64  `json:"seed"`
				Tick int    `json:"tick"`
			}
			list := []entryJSON{}
			if ents, err := os.ReadDir(savesDir); err == nil {
				for _, e := range ents {
					name := e.Name()
					if e.IsDir() || filepath.Ext(name) != ".json" {
						continue
					}
					base := name[:len(name)-len(".json")]
					if !saveNameRE.MatchString(base) {
						continue
					}
					ent := entryJSON{Name: base}
					if b, err := os.ReadFile(filepath.Join(savesDir, name)); err == nil {
						var doc struct {
							Seed int64 `json:"seed"`
							Tick int   `json:"tick"`
						}
						if json.Unmarshal(b, &doc) == nil {
							ent.Seed, ent.Tick = doc.Seed, doc.Tick
						}
					}
					list = append(list, ent)
				}
			}
			sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
			writeJSON(rw, list)
		default:
			http.Error(rw, "GET or POST only", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/admin/saves/download", func(rw http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if !saveNameRE.MatchString(name) {
			http.Error(rw, "save name must be 1-64 letters, digits, - or _", http.StatusBadRequest)
			return
		}
		b, err := os.ReadFile(filepath.Join(savesDir, name+".json"))
		if err != nil {
			http.Error(rw, fmt.Sprintf("no save named %s", name), http.StatusNotFound)
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		rw.Header().Set("Content-Disposition", "attachment; filename="+name+".json")
		rw.Write(b)
	})
	mux.HandleFunc("/api/admin/saves/load", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		var body struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(rw, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if !saveNameRE.MatchString(body.Name) {
			http.Error(rw, "save name must be 1-64 letters, digits, - or _", http.StatusBadRequest)
			return
		}
		b, err := os.ReadFile(filepath.Join(savesDir, body.Name+".json"))
		if err != nil {
			http.Error(rw, fmt.Sprintf("no save named %s", body.Name), http.StatusNotFound)
			return
		}
		var doc sim.SaveDoc
		if err := json.Unmarshal(b, &doc); err != nil {
			http.Error(rw, "save: "+err.Error(), http.StatusBadRequest)
			return
		}
		nw, err := sim.LoadSave(doc)
		if err != nil {
			http.Error(rw, "save: "+err.Error(), http.StatusBadRequest)
			return
		}
		box.set(nw)
		rebrainOrStub(nw)
		nw.LogAdmin("loaded world "+body.Name, "loaded from the panel")
		writeJSON(rw, map[string]any{"ok": true, "name": body.Name})
	})
}

// defaultSavesDir is where named saves go when serve had no --saves: saves/
// next to where the server was started (goal-5 M2c; gitignored).
func defaultSavesDir() string {
	p, err := filepath.Abs("saves")
	if err != nil {
		return "saves"
	}
	return p
}
