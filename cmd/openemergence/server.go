package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"math"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"openemergence"
	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// newHandler serves the embedded page and /api/state over w. World access is
// unguarded (tests, single-threaded use); serve uses newHandlerLocked.
func newHandler(w *sim.World) http.Handler {
	return newHandlerLocked(w, nil, &paceCtrl{speed: 1}, "", nil)
}

// paceCtrl carries the page's Pause/Play/Speed controls (GOAL.md L7) to the
// pacing loop; its own mutex guards the two flags so the pace goroutine and
// the HTTP handlers never race on them.
type paceCtrl struct {
	mu       sync.Mutex
	paused   bool
	waiting  string        // why the village waits for its AI model, "" when it does not (model_watch.go)
	speed    int           // 1, 4 or 16
	auto     bool          // M6a (GOAL.md L6): the game chooses the day length
	fixedLen time.Duration // the fixed mode's 1× day length (serve's --day)
	dayLen   time.Duration // the current 1× day length; ≤0 → the 72s default
	dayMin   time.Duration // the auto floor (--day-min)
	dayMax   time.Duration // the auto ceiling (--day-max)
}

func (c *paceCtrl) current() (bool, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.paused, c.speed
}

// isAuto reports whether the game is choosing the day length (M6b: only then
// does the tuner retune it).
func (c *paceCtrl) isAuto() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.auto
}

// autoLen is the current auto day length (the floor when unset).
func (c *paceCtrl) autoLen() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	d := c.dayLen
	if d <= 0 {
		d = c.dayMin
	}
	if d <= 0 {
		d = defaultDayMin
	}
	return d
}

// autoBounds reports the tuner's floor and ceiling (unset → the defaults).
func (c *paceCtrl) autoBounds() (time.Duration, time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	lo, hi := c.dayMin, c.dayMax
	if lo <= 0 {
		lo = defaultDayMin
	}
	if hi <= 0 {
		hi = defaultDayMax
	}
	return lo, hi
}

// setAutoLen sets the auto day length from the tuner (M6b); it does nothing
// outside auto mode, so a fixed pace is never retuned.
func (c *paceCtrl) setAutoLen(d time.Duration) {
	c.mu.Lock()
	if c.auto {
		c.dayLen = d
	}
	c.mu.Unlock()
}

// hold sets why the village waits for its AI model ("" lets it go on) and
// returns what it was.
func (c *paceCtrl) hold(why string) (was string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	was, c.waiting = c.waiting, why
	return was
}

func (c *paceCtrl) waitingFor() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.waiting
}

func (c *paceCtrl) setPaused(p bool) {
	c.mu.Lock()
	c.paused = p
	c.mu.Unlock()
}

func (c *paceCtrl) setSpeed(s int) {
	c.mu.Lock()
	c.auto = false
	c.dayLen = c.fixedLen
	c.speed = s
	c.mu.Unlock()
}

// setAuto switches to the auto day length (M6a rung 1: the stub runs at
// --day-min; M6b tunes it against the model). The selector's auto choice
// replaces the 1×/4×/16× multiplier.
func (c *paceCtrl) setAuto() {
	c.mu.Lock()
	c.auto = true
	min := c.dayMin
	if min <= 0 {
		min = defaultDayMin
	}
	c.dayLen = min
	c.speed = 1
	c.mu.Unlock()
}

// paceOf reports the current pace for /api/state (M6a, GOAL.md L6: the
// panel shows it, e.g. `1 day = 4 min (auto)`).
func (c *paceCtrl) paceOf() paceJSON {
	c.mu.Lock()
	d, auto, speed := c.dayLen, c.auto, c.speed
	c.mu.Unlock()
	if d <= 0 {
		d = defaultDayLen
	}
	if speed <= 0 {
		speed = 1
	}
	// The panel shows the CURRENT pace (README: the speed selector changes
	// it — 16× at the 72 s default is 4.5 s per day), so report the day
	// length divided by the speed multiplier, rounded to a tenth of a
	// second (the auto tuner's +25% steps land on fractions like
	// 98.876953125 s; 4.5 and whole seconds survive untouched).
	secs := math.Round(d.Seconds()/float64(speed)*10) / 10
	return paceJSON{Mode: map[bool]string{true: "auto", false: "fixed"}[auto], DaySeconds: secs, Text: formatPace(secs, auto), Speed: speed}
}

// tickBase is the per-tick interval at 1× from the day length (GOAL.md L6:
// a 72s day is 2 ticks/s, so 72s/144 = 500ms); 0 → use the caller's base.
func (c *paceCtrl) tickBase() time.Duration {
	c.mu.Lock()
	d := c.dayLen
	c.mu.Unlock()
	if d <= 0 {
		return 0
	}
	return d / time.Duration(sim.DayTicks)
}

// newHandlerLocked guards world reads with mu when non-nil, so the pacing
// loop in serve can step the world between requests without a torn read.
// savePath is where POST /api/save writes ("" → defaultSavePath). tracker
// (M5b) reports which villagers have a model reply in flight (nil: none).
func newHandlerLocked(w *sim.World, mu *sync.Mutex, ctrl *paceCtrl, savePath string, tracker *askTracker) http.Handler {
	return newHandlerBox(newWorldBox(w), mu, ctrl, savePath, "", tracker, 1, nil, nil)
}

// newHandlerBox is newHandlerLocked over a swappable world (goal-5 M2c):
// savesDir is the named-saves directory ("" → defaultSavesDir()), rebrain
// wires a swapped world's brain (nil → a stub seeded with the new world) and
// scale is a new world's resource scale. panel is the Brain panel (goal-5
// M5b, GOAL.md L10): /api/admin/brain switches the village and one villager
// between stub and model, /api/state carries its numbers (nil → no switch).
func newHandlerBox(box *worldBox, mu *sync.Mutex, ctrl *paceCtrl, savePath, savesDir string, tracker *askTracker, scale float64, rebrain func(*sim.World), panel *brainPanel) http.Handler {
	web, err := fs.Sub(openemergence.Web, "web")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	// The page renders unlocked here (token stripped); the auth wraps above
	// the mux serve it locked when no session exists, so a raw {{OE_LOCK}}
	// never reaches a browser.
	files := http.FileServerFS(web)
	mux.HandleFunc("/3dassets/", serveModel)
	mux.Handle("/", http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if isPagePath(r) && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			serveOEPage(rw, r, "")
			return
		}
		rw.Header().Set("ETag", webTag()) // a browser asks each time, and gets a file again only from another build
		rw.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(rw, r)
	}))
	// M7a (GOAL outcome 5, PLAN contract "GET /healthz → 200 ok"): the
	// container health probe — a plain 200 ok, no world state, so a Swarm
	// healthcheck can tell a live serve from a dead one.
	mux.HandleFunc("/healthz", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
		rw.WriteHeader(http.StatusOK)
		io.WriteString(rw, "ok\n")
	})
	var sent sentStates
	mux.HandleFunc("/api/state", func(rw http.ResponseWriter, r *http.Request) {
		unlock := func() {}
		if mu != nil {
			mu.Lock()
			unlock = sync.OnceFunc(mu.Unlock)
			defer unlock()
		}
		w := box.get()
		st := stateOfPanel(w, tracker, panel)
		ground := &groundJSON{st.Tiles, st.Soil, st.Stony}
		if r.URL.Query().Get("map") == st.Map {
			st.Tiles, st.Soil, st.Stony, ground = nil, nil, nil, nil
		}
		if only := r.URL.Query().Get("detail"); only != "" {
			st.leaveOut(only)
		}
		st.Pace = paceOfCtrl(ctrl) // M6a (GOAL.md L6): the panel shows the pace
		if ctrl != nil {           // goal-6 pause-sync fix: the page starts synced to the server's pause
			st.Paused, _ = ctrl.current()
			st.Waiting = ctrl.waitingFor()
		}
		if r.URL.Query().Has("since") { // a page that looks again and again: lighter.go
			st.Tiles, st.Soil, st.Stony = nil, nil, nil
			body, err := json.Marshal(st)
			unlock() // the village goes on while the two states are compared
			if err != nil {
				http.Error(rw, err.Error(), http.StatusInternalServerError)
				return
			}
			rw.Header().Set("Cache-Control", "no-store")
			writeJSON(rw, sent.reply(r.URL.Query().Get("since"), fmt.Sprint(st.Seed, " ", st.Map), body, ground))
			return
		}
		writeJSON(rw, st)
	})
	// Page controls (GOAL.md L7, PLAN contract): pause the world, resume it,
	// or pick its speed. The speed body may be JSON {"speed":N}, a form field
	// speed=N or a bare N — checks/M3.sh tries them in that order.
	mux.HandleFunc("/api/pause", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		ctrl.setPaused(true)
		writeJSON(rw, map[string]any{"paused": true})
	})
	mux.HandleFunc("/api/play", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		ctrl.setPaused(false)
		writeJSON(rw, map[string]any{"paused": false})
	})
	mux.HandleFunc("/api/rain", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if mu != nil { // the pacing loop steps the world between requests
			mu.Lock()
			defer mu.Unlock()
		}
		w := box.get()
		w.Rain() // the god action (GOAL.md L9): rain for one game day
		writeJSON(rw, map[string]any{"rain": true})
	})
	mux.HandleFunc("/api/save", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if mu != nil { // the pacing loop steps the world between requests
			mu.Lock()
			defer mu.Unlock()
		}
		p := savePath
		if p == "" {
			p = defaultSavePath()
		}
		w := box.get()
		if err := writeSaveFile(p, w); err != nil {
			http.Error(rw, "save: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(rw, map[string]any{"path": p}) // GOAL.md L10: the page shows the path
	})
	// goal-5 M2a (GOAL "Rules"): the rules registry — every game number with
	// name, unit, default and allowed range, editable while the village runs;
	// a changed rule is marked and one reset puts them back. Every edit rides
	// the feed as an `admin: …` line (GOAL "How a person uses it").
	mux.HandleFunc("/api/admin/rules", func(rw http.ResponseWriter, r *http.Request) {
		if mu != nil { // the pacing loop steps the world between requests
			mu.Lock()
			defer mu.Unlock()
		}
		w := box.get()
		switch r.Method {
		case http.MethodGet:
			writeJSON(rw, map[string]any{"rules": w.Rules().List()})
		case http.MethodPost:
			var body struct {
				Name  string `json:"name"`
				Value int    `json:"value"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(rw, "bad json: "+err.Error(), http.StatusBadRequest)
				return
			}
			// goal-5 M2c: the edit rides the save and the replay (GOAL
			// "Admin changes are part of the save and the replay").
			if err := w.AdminSetRule(body.Name, body.Value); err != nil {
				http.Error(rw, err.Error(), http.StatusBadRequest) // names the rule and its bound
				return
			}
			w.LogAdmin(fmt.Sprintf("rule %s = %d", body.Name, body.Value), "set from the panel")
			writeJSON(rw, map[string]any{"ok": true})
		default:
			http.Error(rw, "GET or POST only", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/admin/rules/reset", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		w := box.get()
		w.AdminResetRules()
		w.LogAdmin("rules reset to defaults", "reset from the panel")
		writeJSON(rw, map[string]any{"ok": true})
	})
	// goal-5 M2b (GOAL "World"): the admin acts on the live village —
	// storehouse stock, a villager added or fed, rain. Every action rides
	// the feed as an `admin: …` line (GOAL "How a person uses it").
	mux.HandleFunc("/api/admin/storehouse", func(rw http.ResponseWriter, r *http.Request) {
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
			Kind   string `json:"kind"`
			Amount int    `json:"amount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(rw, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if body.Amount < 1 || body.Amount > 1000000 {
			http.Error(rw, "amount must be between 1 and 1000000", http.StatusBadRequest)
			return
		}
		if err := w.AdminAddStock(body.Kind, body.Amount); err != nil {
			http.Error(rw, err.Error(), http.StatusBadRequest)
			return
		}
		w.LogAdmin(fmt.Sprintf("added %d %s", body.Amount, body.Kind), "set from the panel")
		writeJSON(rw, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/admin/villager", func(rw http.ResponseWriter, r *http.Request) {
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
			Action string `json:"action"`
			ID     int    `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(rw, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		switch body.Action {
		case "add":
			v, err := w.AdminAddVillager()
			if err != nil {
				http.Error(rw, err.Error(), http.StatusInternalServerError)
				return
			}
			w.LogAdmin("added a villager: "+v.Name, "added from the panel")
			writeJSON(rw, map[string]any{"ok": true, "id": v.ID, "name": v.Name})
		case "feed":
			if body.ID < 0 || body.ID >= len(w.Villagers()) {
				http.Error(rw, fmt.Sprintf("no villager with id %d", body.ID), http.StatusBadRequest)
				return
			}
			name := w.Villagers()[body.ID].Name
			if err := w.AdminFeed(body.ID); err != nil {
				http.Error(rw, err.Error(), http.StatusBadRequest)
				return
			}
			w.LogAdmin("fed "+name, "fed from the panel")
			writeJSON(rw, map[string]any{"ok": true, "id": body.ID, "name": name})
		case "wake":
			if body.ID < 0 || body.ID >= len(w.Villagers()) {
				http.Error(rw, fmt.Sprintf("no villager with id %d", body.ID), http.StatusBadRequest)
				return
			}
			name := w.Villagers()[body.ID].Name
			if err := w.AdminWake(body.ID); err != nil {
				http.Error(rw, err.Error(), http.StatusBadRequest)
				return
			}
			w.LogAdmin("woken "+name, "woken from the panel")
			writeJSON(rw, map[string]any{"ok": true, "id": body.ID, "name": name})
		default:
			http.Error(rw, fmt.Sprintf("unknown villager action %q (add, feed, wake)", body.Action), http.StatusBadRequest)
		}
	})
	mux.HandleFunc("/api/admin/building", func(rw http.ResponseWriter, r *http.Request) {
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
			Action string `json:"action"`
			X      int    `json:"x"`
			Y      int    `json:"y"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(rw, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		do, ok := map[string]func(int) error{"upgrade": w.AdminUpgrade, "demolish": w.AdminDemolish}[body.Action]
		if !ok {
			http.Error(rw, "action must be upgrade or demolish", http.StatusBadRequest)
			return
		}
		// by its place on the map: the list may have changed since the page saw it
		i := slices.IndexFunc(w.Buildings(), func(b sim.Building) bool { return b.X == body.X && b.Y == body.Y })
		if err := do(i); err != nil {
			http.Error(rw, err.Error(), http.StatusBadRequest)
			return
		}
		w.LogAdmin(fmt.Sprintf("%s the %s", body.Action, w.Name(i)), "set from the panel")
		writeJSON(rw, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/admin/rain", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		w := box.get()
		w.Rain() // the god action (GOAL.md L9): rain for one game day
		w.MarkAdminTouched()
		w.LogAdmin("rain for one game day", "started from the panel")
		writeJSON(rw, map[string]any{"rain": true})
	})
	registerFire(mux, box, mu) // goal-9 M1: the fire button's handler
	registerWorldSaves(mux, box, mu, savesDir, scale, rebrain)
	registerTalk(mux, box, mu, panel) // talk.go
	registerLives(mux, box, mu)
	registerDiscoveries(mux, box, mu)
	registerFamilies(mux, box, mu)
	registerChronicle(mux, box, mu)
	// goal-5 M5b (GOAL.md L10 "Brain"): the admin switches the whole village
	// between stub and model while the village runs, or gives one selected
	// villager the other brain; the switch rides the feed like every admin
	// change.
	mux.HandleFunc("/api/admin/brain", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if panel == nil {
			http.Error(rw, "no brain panel on this server", http.StatusInternalServerError)
			return
		}
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		var body struct {
			Mode string `json:"mode"`
			ID   *int   `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(rw, "bad json: "+err.Error(), http.StatusBadRequest)
			return
		}
		if body.Mode != "model" && body.Mode != "stub" {
			http.Error(rw, `mode must be "model" or "stub"`, http.StatusBadRequest)
			return
		}
		if body.Mode == "model" && !panel.hasModel() {
			http.Error(rw, "serve has no model URL — nothing to switch to", http.StatusBadRequest)
			return
		}
		w := box.get()
		name := ""
		if body.ID != nil {
			found := false
			for _, v := range w.Villagers() {
				if v.ID == *body.ID {
					name, found = v.Name, true
					break
				}
			}
			if !found {
				http.Error(rw, fmt.Sprintf("no villager with id %d", *body.ID), http.StatusBadRequest)
				return
			}
		}
		panel.set(body.Mode, name)
		if name == "" {
			w.LogAdmin("brain: the whole village runs on the "+body.Mode, "switched from the panel")
		} else {
			w.LogAdmin("brain: "+name+" runs on the "+body.Mode, "switched from the panel")
		}
		writeJSON(rw, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/speed", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		tok, err := parseSpeedToken(r)
		if err != nil {
			http.Error(rw, "speed must be 1, 4, 16 or auto", http.StatusBadRequest)
			return
		}
		if tok == "auto" { // M6a (GOAL.md L6): the auto day-length choice
			ctrl.setAuto()
			writeJSON(rw, map[string]any{"speed": "auto", "pace": ctrl.paceOf()})
			return
		}
		s, err := strconv.Atoi(tok)
		if err != nil || (s != 1 && s != 4 && s != 16) {
			http.Error(rw, "speed must be 1, 4, 16 or auto", http.StatusBadRequest)
			return
		}
		ctrl.setSpeed(s)
		writeJSON(rw, map[string]any{"speed": s, "pace": ctrl.paceOf()})
	})
	return mux
}

// parseSpeedToken reads the speed out of the request body in any of the
// three encodings the contract allows: JSON {"speed":N|"auto"}, a form
// field speed=N|auto or a bare N|auto (checks/M3.sh tries them in that
// order); M6a adds the "auto" token beside the 1/4/16 multipliers.
func parseSpeedToken(r *http.Request) (string, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<10))
	if err != nil {
		return "", err
	}
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "{") {
		var v struct {
			Speed any `json:"speed"`
		}
		if err := json.Unmarshal(body, &v); err != nil {
			return "", err
		}
		switch s := v.Speed.(type) {
		case string:
			return s, nil
		case float64:
			return strconv.Itoa(int(s)), nil
		}
		return "", fmt.Errorf("no speed")
	}
	if vals, perr := url.ParseQuery(trimmed); perr == nil {
		if v := vals.Get("speed"); v != "" {
			return v, nil
		}
	}
	return trimmed, nil
}

func writeJSON(rw http.ResponseWriter, v any) {
	rw.Header().Set("Content-Type", "application/json")
	json.NewEncoder(rw).Encode(v)
}

// defaultSavePath is where POST /api/save writes when serve had no --load
// path to reuse: world-save.json next to wherever the server was started
// (GOAL.md L10: Save writes the world to a file; the page shows the path).
func defaultSavePath() string {
	p, err := filepath.Abs("world-save.json")
	if err != nil {
		return "world-save.json"
	}
	return p
}

// stepWorldPaced steps the world at base/speed until stop is closed, holding
// the world still while the page has it paused (GOAL.md L7: Pause/Play
// button, speed selector 1x/4x/16x; serve paces 2 ticks/s at 1x, so base is
// 500ms and 16x runs 32 ticks/s). mu serialises each step against handler
// reads so the world is never read mid-tick.
func stepWorldPaced(mu *sync.Mutex, box *worldBox, base time.Duration, stop <-chan struct{}, ctrl *paceCtrl, tracker *askTracker) {
	t := time.NewTicker(base)
	defer t.Stop()
	lastInterval := base
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if ctrl != nil {
				paused, speed := ctrl.current()
				if paused || ctrl.waitingFor() != "" {
					continue
				}
				interval := base
				if b := ctrl.tickBase(); b > 0 { // M6a: the day length sets 1×
					interval = b
				}
				if speed > 0 {
					interval /= time.Duration(speed)
				}
				if interval != lastInterval && interval > 0 {
					lastInterval = interval
					t.Reset(interval)
				}
			}
			mu.Lock()
			box.get().Tick()
			if tracker != nil { // "today" follows the world, not the page polls
				tracker.setDay(box.get().TickCount() / sim.DayTicks)
			}
			mu.Unlock()
		}
	}
}

// stepWorld steps the world every interval until stop is closed — serve's
// own pace (GOAL.md L23: 2 ticks a second at 1×, so 500ms). mu serialises
// each step against handler reads so the world is never read mid-tick.
func stepWorld(mu *sync.Mutex, w *sim.World, interval time.Duration, stop <-chan struct{}) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			mu.Lock()
			w.Tick()
			mu.Unlock()
		}
	}
}

type villagerJSON struct {
	ID        int            `json:"id"`
	Name      string         `json:"name"`
	X         int            `json:"x"`
	Y         int            `json:"y"`
	Hunger    int            `json:"hunger"`
	Energy    int            `json:"energy"`
	Health    int            `json:"health"`
	Carry     int            `json:"carry"`
	Action    string         `json:"action"`
	Thinking  bool           `json:"thinking"` // M5b: waiting a model reply — the panel says `thinking…` (GOAL.md L10)
	Last      []any          `json:"last"`
	Memories  []memoryJSON   `json:"memories"`        // M4a: newest first, ≤20 (GOAL.md L9)
	Relations []relationJSON `json:"relations"`       // M4b: friends/rivals with scores (GOAL.md L9, PLAN contract)
	Plan      planJSON       `json:"plan"`            // M2a: today's day plan with the current step (GOAL "Day plan")
	Focus     focusJSON      `json:"focus"`           // goal-6 M2a: what comes first for the villager now, in GOAL's words (GOAL "How a person uses it")
	Job       string         `json:"job"`             // goal-4 M1a: the villager's job ("none" until one is named, M2)
	IsChild   bool           `json:"is_child"`        // goal-4 M1a: false until births land (M1d/M5)
	Small     bool           `json:"small,omitempty"` // sim/care.go: a child that has to be looked after
	Care      []string       `json:"care,omitempty"`  // sim/care.go: the small children it looks after
	Home      *int           `json:"home"`            // goal-4 M1a: null until houses land (M1c) — a building index or null
	Family    []string       `json:"family"`          // living relatives: "Ana (partner)" (sim/household.go)
	// families (part 1): the name the villager carries, and its number —
	// the panel shows "Kaya Ashford" with Ashford as a button.
	FamilyName string `json:"family_name,omitempty"`
	FamilyID   int    `json:"family_id,omitempty"`
	// goal-7 M7 (GOAL "How a person uses it"): whether this villager has a
	// tool in hand — the panel says "has a tool".
	Tool bool `json:"tool"`
	// goal-9 M10 (GOAL "Knowledge"): what this villager knows — "well" once
	// thought of it in a fire; omitted when the list is empty.
	Knows []string `json:"knows,omitempty"`
	// writing: can write books in the archive.
	CanWrite bool `json:"can_write,omitempty"`
	// school: a child learning to write at home — who teaches it, and how
	// many days it has learned of how many it needs.
	HomeTeacher string `json:"home_teacher,omitempty"`
	WriteDays   int    `json:"write_days,omitempty"`
	WriteNeed   int    `json:"write_need,omitempty"`
	// school: a child at school — how far it is of the mornings to
	// learn to write, and the job it learns once it can write.
	School *schoolJSON `json:"school,omitempty"`
	// school: the teacher's pupils by name, for today's teacher only.
	Teaches []string `json:"teaches,omitempty"`
	// years: the age in days, and whether it is too old for children
	Age *int `json:"age,omitempty"`
	Old bool `json:"old,omitempty"`
	// people: stats, levels and favourite job
	Person *personJSON `json:"person,omitempty"`
	// spread_day: "an early bird" or "a late riser", when the person's
	// shift is far enough from the middle.
	Trait string `json:"trait,omitempty"`
	// day talk / reactions: the panel line for what is on the person's
	// mind ("Sad · its friend Per died yesterday"), when something
	// recent is, and the kind of event it is walking to or standing
	// with ("birth", "death" or "fire"), for the picture above it.
	Mind  string `json:"mind,omitempty"`
	React string `json:"react,omitempty"`
	// ownplans.go: the plan of their own, what it wants, why and how
	// far it is ("Wants to become a good builder · level 1 of 2 ·
	// day 3"), when the person has one.
	OwnPlan string `json:"own_plan,omitempty"`
	// inventions.go: the idea on its mind or the trial in hand.
	Trying string `json:"trying,omitempty"`
}

// madeJSON is something an invention put on the map, or a trial (sim.MadeView).
type madeJSON struct {
	Kind  string `json:"kind"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	By    string `json:"by"`
	Trial bool   `json:"trial,omitempty"`
	Full  bool   `json:"full,omitempty"`
	Young bool   `json:"young,omitempty"`
}

// schoolJSON is a child's progress at school (sim.SchoolLesson).
type schoolJSON struct {
	Days   int    `json:"days"`
	Need   int    `json:"need"`
	Learns string `json:"learns,omitempty"`
}

// planStepJSON is one step of a villager's day plan (M2a, GOAL "Day plan
// reply"): an allowed action, its target and why.
type planStepJSON struct {
	Action string `json:"action"`
	Target string `json:"target"`
	Why    string `json:"why"`
}

// focusJSON is a villager's focus line (goal-6 M2a, GOAL "How a person uses
// it"): the stub's current priority and its reason in GOAL's words — full
// for the selected panel, short (the priority alone) for the villager list.
type focusJSON struct {
	Full  string `json:"full"`
	Short string `json:"short"`
}

// planJSON is a villager's day plan (M2a, PLAN contract): the goal, the
// 3-6 steps and the index of the step being run (−1 when none).
type planJSON struct {
	Goal    string         `json:"goal"`
	Steps   []planStepJSON `json:"steps"`
	Current int            `json:"current"`
}

// sharesJSON is the last game day's decision shares (M2a/M4, GOAL "The
// model panel is honest": `model 82% · routine 12% · fallback 6%`).
type sharesJSON struct {
	Model    int `json:"model"`
	Routine  int `json:"routine"`
	Fallback int `json:"fallback"`
}

// modelJSON is the model panel's state (M2a/M4, PLAN contract): `mode` is
// "stub" with no model URL (the panel then says `stub`), else "model";
// open/waiting/avg_reply_ms are the live request numbers and shares are the
// last game day's decision shares.
type modelJSON struct {
	Mode       string     `json:"mode"`
	Open       int        `json:"open"`
	Waiting    int        `json:"waiting"`
	AvgReplyMS float64    `json:"avg_reply_ms"`
	Shares     sharesJSON `json:"shares"`
	Stats      AIStats    `json:"stats"`
	Today      AIStats    `json:"today"`
}

// relationJSON is one side of a pair's score (M4b): the other villager's
// name, the score, and whether this entry is a friend (≥30) or a rival
// (≤−30) (GOAL.md: "A score of 30 or more is a friend, −30 or less a rival").
type relationJSON struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
	Kind  string `json:"kind"`
}

// memoryJSON is one remembered event (M4a, GOAL.md "Memory"): the tick,
// the kind and the human-readable line the panel shows.
type memoryJSON struct {
	Tick int    `json:"tick"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// bushJSON is one berry bush's position and berries (GOAL.md L25), so the
// page can draw bushes on the map (M3b).
type bushJSON struct {
	X       int `json:"x"`
	Y       int `json:"y"`
	Berries int `json:"berries"`
}

type fieldJSON struct {
	Planted bool `json:"planted"`
	Growing bool `json:"growing"`
	X       int  `json:"x"`
	Y       int  `json:"y"`
	Ripe    bool `json:"ripe"`
	Roots   bool `json:"roots,omitempty"` // goal-8 M7: the crop is winter roots (PLAN M7)
}

type stateJSON struct {
	Version   string         `json:"version"`
	Seed      int64          `json:"seed"`
	Tick      int            `json:"tick"`
	Day       int            `json:"day"`
	Time      string         `json:"time"`
	Rain      bool           `json:"rain"`
	Paused    bool           `json:"paused"`            // goal-6 pause-sync fix: /api/state carries the server's pause so a fresh page starts synced
	Waiting   string         `json:"waiting,omitempty"` // why the village waits for its AI model (model_watch.go)
	Size      int            `json:"size"`              // squares on a side of the map
	Map       string         `json:"map"`               // names the tiles: they never change while a world lives
	Tiles     []int          `json:"tiles,omitempty"`   // left out for whoever asks with ?map= and has them
	Soil      []int          `json:"soil,omitempty"`    // land.go: squares of good soil and of stony ground; they go with the tiles
	Stony     []int          `json:"stony,omitempty"`
	Bushes    []bushJSON     `json:"bushes"`
	Field     []fieldJSON    `json:"field"`
	Saplings  []int          `json:"saplings,omitempty"` // goal-8 M7: the tiles that are a sapling (PLAN M7)
	Villagers []villagerJSON `json:"villagers"`
	Village   villageJSON    `json:"village"`   // goal-4 M1a: the village block the panel reads (GOAL "How a person uses it")
	Buildings []buildingJSON `json:"buildings"` // goal-4 M1a: the village's buildings (GOAL "Buildings")
	Deaths    []deathJSON    `json:"deaths"`    // M5 (GOAL outcome 6): deaths stay listed; empty while nobody died
	Feed      []string       `json:"feed"`
	Model     modelJSON      `json:"model"` // M2a: the model panel's state
	Brain     brainJSON      `json:"brain"` // goal-5 M5b (GOAL.md L10): the Brain panel's state
	Pace      paceJSON       `json:"pace"`  // M6a (GOAL.md L6): the current day-length pace
	// goal-5 M5b (GOAL.md L10): the brain's live numbers also sit at the root
	// (the item check's jq has() runs on the whole document).
	AvgReplyMS float64 `json:"avg_reply_ms"`
	Failures   int64   `json:"failures"`
	LastPrompt string  `json:"last_prompt"`
	LastAnswer string  `json:"last_answer"`
	// layout: the squares worn to a path
	Paths []int `json:"paths,omitempty"`
	// stonepaths.go: the squares paved with stone
	StonePaths []int      `json:"stone_paths,omitempty"`
	Inventions []madeJSON `json:"inventions,omitempty"`
	// bridges.go: the finished bridges, each as its squares in order
	Bridges [][]int `json:"bridges,omitempty"`
	// tidy: the graveyard, once the first death has found room for it
	Graveyard *sim.Graveyard `json:"graveyard,omitempty"`
	// years
	Season *seasonJSON `json:"season,omitempty"`
	// when each line of the feed happened
	FeedTicks []int `json:"feed_ticks"`
	// who talks with whom now (talk.go)
	Talks []talkJSON `json:"talks,omitempty"`
}

// brainJSON is the Brain panel's state (goal-5 M5b, GOAL.md L10): mode is the
// village's brain ("stub"/"model"), model the model's name, avg_reply_ms /
// failures / last_prompt / last_answer the live numbers, per_villager the
// individually assigned villagers keyed by their /api/state id.
type brainJSON struct {
	Mode        string            `json:"mode"`
	Model       string            `json:"model"`
	AvgReplyMS  float64           `json:"avg_reply_ms"`
	Failures    int64             `json:"failures"`
	LastPrompt  string            `json:"last_prompt"`
	LastAnswer  string            `json:"last_answer"`
	PerVillager map[string]string `json:"per_villager"`
}

// villageJSON is the top-level village block (PLAN contract, goal-4 M1a):
// the storehouse stock, the population with births and deaths so far, the
// villagers sleeping outside and the open construction sites with their
// progress (sites land with M1c; the panel itself is M3).
type villageJSON struct {
	Food            int        `json:"food"`
	Wood            int        `json:"wood"`
	Stone           int        `json:"stone"`
	Fish            int        `json:"fish"`
	Population      int        `json:"population"`
	Births          int        `json:"births"`
	Deaths          int        `json:"deaths"`
	SleepingOutside int        `json:"sleeping_outside"`
	Sites           []siteJSON `json:"sites"`
	Capacity        int        `json:"capacity"` // what the storehouses hold together
	Tools           int        `json:"tools"`    // goal-7 M7: the tools in store (GOAL "How a person uses it")
	Stage           *stageJSON `json:"stage,omitempty"`
	// years: how long the food in store lasts, and why a village that lost half
	// of its people did so
	FoodDays *float64 `json:"food_days,omitempty"`
	Decline  string   `json:"decline,omitempty"`
	// people: what the people here are like, and what that means for the village
	Character string `json:"character,omitempty"`
	// sizes: who works in each job and how many places it has; "of" is left out for a job without a limit
	Jobs []sim.JobPlace `json:"jobs,omitempty"`
}

// stageJSON is the village's stage (evolve.go), the next one and
// what is still missing for it.
type stageJSON struct {
	Name    string   `json:"name"`
	Next    string   `json:"next,omitempty"`
	Missing []string `json:"missing,omitempty"`
}

// siteJSON is one open construction site (PLAN contract; M1c fills progress
// and need — the list stays empty until then).
type siteJSON struct {
	Kind     string `json:"kind"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Progress int    `json:"progress"`
	Need     string `json:"need"`
	Name     string `json:"name"`
	Task     string `json:"task,omitempty"` // evolve: upgrade, move or demolish
	W        int    `json:"w,omitempty"`    // sizes: as in buildingJSON
	H        int    `json:"h,omitempty"`
}

// bookJSON is one book of an archive (writing): what it is about, who
// wrote it, on which day, and whether anybody living still knows it well.
type bookJSON struct {
	Subject string `json:"subject"`
	Author  string `json:"author"`
	Day     int    `json:"day"`
	Known   bool   `json:"known"`
}

// buildingJSON is one village building (PLAN contract, goal-4 M1a).
type buildingJSON struct {
	Kind string `json:"kind"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Done bool   `json:"done"`
	W    int    `json:"w,omitempty"` // sizes: the squares it covers, left out for the first store
	H    int    `json:"h,omitempty"`
	// layout: the squares at the door, and in one line why it stands there
	Doors []int  `json:"doors,omitempty"`
	Why   string `json:"why"`
	Name  string `json:"name"`
	Gives string `json:"gives"`          // what it is good for, in one short line
	Task  string `json:"task,omitempty"` // evolve: what is being done to it
	// goal-8 M7 (PLAN M7): the hens and the eggs lying ready of a henhouse
	Hens int `json:"hens,omitempty"`
	Eggs int `json:"eggs,omitempty"`
	// writing: the books kept in an archive, in the order written
	Books []bookJSON `json:"books,omitempty"`
	// goal-9 M2 (PLAN M2): the fire over a building and whether it burned
	// down. Burning is "smoke" or "flames" — never the tick count, or the
	// page redraws all the time.
	Burning string `json:"burning,omitempty"`
	Ruin    bool   `json:"ruin,omitempty"`
}

// leaveOut drops what only a person's own panel shows from everybody but the
// villager with this id: in a large village it is most of the answer, and the
// game page asks twice a second (/api/state?detail=ID, "none" for nobody).
func (st *stateJSON) leaveOut(id string) {
	for i := range st.Villagers {
		if v := &st.Villagers[i]; strconv.Itoa(v.ID) != id {
			v.Last, v.Memories, v.Relations, v.Plan = []any{}, []memoryJSON{}, []relationJSON{}, planJSON{Steps: []planStepJSON{}, Current: -1}
		}
	}
}

// paceOfCtrl reports ctrl's pace, defaulting to the fixed 72s day.
func paceOfCtrl(ctrl *paceCtrl) paceJSON {
	if ctrl == nil {
		return paceJSON{Mode: "fixed", DaySeconds: defaultDayLen.Seconds(), Text: formatPace(defaultDayLen.Seconds(), false)}
	}
	return ctrl.paceOf()
}

// deathJSON is one listed death (M5, GOAL outcome 6).
type deathJSON struct {
	Name  string `json:"name"`
	Tick  int    `json:"tick"`
	Cause string `json:"cause"`
	Age   *int   `json:"age,omitempty"` // years
}

// seasonJSON is the season (years.go). Text is how the page and the
// report say it.
type seasonJSON struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// focusOf is the villager's focus line for /api/state (goal-6 M2a, GOAL "How
// a person uses it"): the engine's Focus — the full line for the selected
// panel, the short (the priority alone) for the villager list.
func focusOf(w *sim.World, i int) focusJSON {
	f := w.Focus(i)
	return focusJSON{Full: f.Full, Short: f.Short}
}

func stateOf(w *sim.World, tracker *askTracker) stateJSON {
	tick := w.CurrentTick()
	minutes := (tick % sim.DayTicks) * 10
	tiles := w.Tiles()
	id := fnv.New64a()
	for _, t := range tiles {
		id.Write([]byte{byte(t)})
	}
	soil, stony := w.Soil(), w.Stony()
	fmt.Fprint(id, soil, stony)
	st := stateJSON{
		Version: strings.TrimSpace(openemergence.Version),
		Seed:    w.Seed(),
		Size:    w.Size(),
		Map:     fmt.Sprintf("%016x", id.Sum64()),
		Tick:    tick,
		Day:     tick / sim.DayTicks,
		Time:    fmt.Sprintf("%02d:%02d", minutes/60, minutes%60),
		Rain:    w.IsRaining(), // GOAL.md L9: the page shows when it rains
		Tiles:   tiles,
		Soil:    soil,
		Stony:   stony,
		Feed:    []string{},
		Deaths:  []deathJSON{}, // M5: the deaths[] list is always there, empty while nobody died
		// goal-4 M1a: the village block the panel reads — the storehouse
		// stock, the population with births and deaths so far, everyone
		// sleeping outside (no houses yet) and no open sites (M1c).
		Village:   villageJSON{Sites: []siteJSON{}},
		Buildings: []buildingJSON{},
		// goal-5 M5b: the brain block is always there (a serve without a
		// panel reports the stub village).
		Brain: brainJSON{Mode: "stub", PerVillager: map[string]string{}},
	}
	stock := w.VillageStock()
	pop := w.Survivors()
	st.Village.Food, st.Village.Wood = stock.Food, stock.Wood
	st.Village.Stone, st.Village.Fish = stock.Stone, stock.Fish
	st.Village.Tools = stock.Tools // goal-7 M7: the tools in store
	st.Village.Capacity = w.VillageCapacity()
	st.Village.Population = pop
	st.Village.Births = w.Births()      // goal-4 M1d: the children born so far (GOAL "Families and births")
	st.Village.Deaths = len(w.Deaths()) // the villagers list forgets the dead after a while
	sleepingOutside := 0
	for _, v := range w.Villagers() {
		if !v.Dead && v.Home < 0 {
			sleepingOutside++
		}
	}
	if s := w.Season(); s.Name != "" {
		st.Season = &seasonJSON{Name: s.Name, Text: s.String()}
		food := float64(w.FoodDays()) / 10
		st.Village.FoodDays, st.Village.Decline = &food, w.Decline()
	}
	st.Village.SleepingOutside = sleepingOutside
	st.Village.Character = w.Character()
	st.Village.Jobs = w.JobPlaces()
	if name, next, missing := w.Stage(); name != "" {
		st.Village.Stage = &stageJSON{Name: name, Next: next, Missing: missing}
	}
	st.Paths = w.Paths()
	st.StonePaths = w.StonePaths()
	for _, m := range w.Inventions() {
		st.Inventions = append(st.Inventions, madeJSON{m.Kind, m.X, m.Y, m.By, m.Trial, m.Full && m.Kind != sim.Ovens, m.Young})
	}
	st.Bridges = w.Bridges()
	st.Talks = talksOf(w)
	st.Saplings = w.Saplings() // goal-8 M7: the page draws the saplings where they stand
	if g, ok := w.Graveyard(); ok {
		st.Graveyard = &g
	}
	for i, b := range w.Buildings() {
		bj := buildingJSON{Kind: b.Kind, X: b.X, Y: b.Y, Done: b.Done, Doors: w.Doors(i), Why: w.Reason(i), Name: w.Name(i), Gives: w.Gives(i), Task: b.Task, Hens: b.Hens, Eggs: b.Eggs}
		bj.W, bj.H = w.SizeOf(i)
		for _, bk := range b.Books {
			bj.Books = append(bj.Books, bookJSON{Subject: bk.Subject, Author: bk.Author, Day: bk.Day, Known: w.SubjectKnown(bk.Subject)})
		}
		if b.Burn > 0 { // goal-9 M2: smoke up to FireSmokeTicks, then flames — never the count
			if b.Burn <= sim.FireSmokeTicks {
				bj.Burning = "smoke"
			} else {
				bj.Burning = "flames"
			}
		}
		bj.Ruin = b.Ruined > 0
		st.Buildings = append(st.Buildings, bj)
		if (!b.Done || b.Task != "") && b.Task != "ruin" { // goal-4 M1c: the open sites with their progress and need; goal-9 M1: a ruin is no site
			need := ""
			if b.WoodNeed > 0 || b.StoneNeed > 0 {
				need = fmt.Sprintf("wood %d, stone %d", b.WoodNeed, b.StoneNeed)
			}
			st.Village.Sites = append(st.Village.Sites, siteJSON{Kind: b.Kind, X: b.X, Y: b.Y, Progress: w.Progress(i), Need: need, Name: w.Name(i), Task: b.Task, W: bj.W, H: bj.H})
		}
	}
	deaths := w.Deaths()
	if st.Season != nil { // a village of many years has hundreds, and the page asks twice a second
		deaths = deaths[max(0, len(deaths)-50):]
	}
	for _, d := range deaths { // M5 (GOAL outcome 6): deaths stay listed
		st.Deaths = append(st.Deaths, deathJSON{Name: d.Name, Tick: d.Tick, Cause: d.Cause, Age: known(cmp.Or(d.Age, -1))})
	}
	for _, b := range w.Bushes() {
		st.Bushes = append(st.Bushes, bushJSON{X: b.X, Y: b.Y, Berries: b.Berries})
	}
	for _, f := range w.Field() { // the 16 farm field tiles (GOAL.md L25)
		st.Field = append(st.Field, fieldJSON{X: f.X, Y: f.Y, Planted: f.Planted, Growing: f.Planted && f.Growth >= sim.CropRipeTicks/3 && !f.Ripe(), Ripe: f.Ripe(), Roots: f.Roots})
	}
	shares := w.ModelShares()
	st.Model = modelJSON{
		Mode:   "stub",
		Shares: sharesJSON{Model: shares["model"], Routine: shares["routine"], Fallback: shares["fallback"]},
	}
	if tracker != nil {
		if tracker.isModel() {
			st.Model.Mode = "model"
		}
		st.Model.Open, st.Model.Waiting, st.Model.AvgReplyMS = tracker.snapshot()
		tracker.setDay(st.Day)
		st.Model.Stats, st.Model.Today = tracker.statsSnapshot()
	}
	everybody := w.Villagers()
	for i, v := range everybody {
		if w.Gone(i) {
			continue
		}
		age := w.Age(i)
		if v.Dead { // it doesn't grow older; the list of deaths has its age
			age = -1
		}
		last := []any{}
		for _, r := range w.Recent(i) {
			last = append(last, map[string]any{
				"tick": r.Tick, "action": r.Action, "target": r.Target,
				"say": r.Say, "reason": r.Reason,
			})
		}
		plan := planJSON{Steps: []planStepJSON{}, Current: -1}
		if p, cur := w.Plan(i); cur >= 0 {
			plan.Goal, plan.Current = p.Goal, cur
			for _, s := range p.Steps {
				plan.Steps = append(plan.Steps, planStepJSON{Action: s.Action, Target: s.Target, Why: s.Why})
			}
		}
		familyName, familyID := w.FamilyOf(i)
		var care []string
		kids, _ := w.Care(i)
		for _, k := range kids {
			care = append(care, everybody[k].Name)
		}
		homeTeacher, writeDays, writeNeed := "", 0, 0 // school: learning to write at home
		var school *schoolJSON
		if d, need, learns, ok := w.SchoolLesson(i); ok {
			// A child with a lesson shows the school way only: no
			// home_teacher, write_days or write_need beside it.
			school = &schoolJSON{Days: d, Need: need, Learns: learns}
		} else if n, d, need, ok := w.HomeTeacher(i); ok {
			homeTeacher, writeDays, writeNeed = n, d, need
		}
		teaches := w.SchoolPupils(i) // nil unless i is today's teacher
		mind, react := "", ""
		if m, ok := w.Mind(i); ok {
			mind = m.Panel
		}
		if k, ok := w.ReactKind(i); ok {
			react = k
		}
		st.Villagers = append(st.Villagers, villagerJSON{
			ID: v.ID, Name: v.Name, X: v.X, Y: v.Y,
			FamilyName: familyName, FamilyID: familyID,
			Hunger: v.Hunger, Energy: v.Energy, Health: v.Health,
			Carry: v.Carry, Action: v.Action, Last: last,
			Thinking:    tracker != nil && tracker.waiting(v.Name),
			Memories:    memoriesOf(w, i),
			Relations:   relationsOf(w, i),
			Plan:        plan,
			Focus:       focusOf(w, i),
			Job:         v.Job,
			Small:       w.Small(i),
			Care:        care,
			IsChild:     v.IsChild,  // goal-4 M1d: children are born (GOAL "Families and births")
			Tool:        v.Tool > 0, // goal-7 M7: the panel says "has a tool"
			Knows:       v.Knows,    // goal-9 M10: the panel says what the villager knows
			CanWrite:    v.CanWrite, // writing: the panel says it can write
			HomeTeacher: homeTeacher,
			WriteDays:   writeDays,
			WriteNeed:   writeNeed,
			School:      school,
			Teaches:     teaches,
			Home:        homeOf(v.Home),
			Family:      w.Family(i),
			Age:         known(age),
			Old:         age >= 0 && w.Old(i),
			Person:      personOf(w, i),
			Trait:       w.DayTrait(i),
			Mind:        mind,
			React:       react,
			OwnPlan:     w.OwnPlanLine(i),
			Trying:      w.TryLine(i),
		})
	}
	st.FeedTicks = []int{}
	for _, e := range w.Feed() {
		st.FeedTicks = append(st.FeedTicks, e.Tick)
		if e.Action == "died" {
			// M5 (GOAL outcome 6): the feed says "Ana died: starved".
			st.Feed = append(st.Feed, fmt.Sprintf("%s died: %s", e.Villager, e.Reason))
			continue
		}
		st.Feed = append(st.Feed, eventLine(e))
	}
	return st
}

// known is an age for the page, nil for -1: nobody has one, or nobody wrote it down.
func known(age int) *int {
	if age < 0 {
		return nil
	}
	return &age
}

// eventLine is a decision as the feed and the headless run print it, with its
// reason and where it came from (GOAL.md L7/L10): "Mira: gather berries
// (hungry) (stub)". A plan ask reads "Mira plans: <goal>", a birth "Ana and
// Oskar have a child: Lio", and what the village does "A house is now a stone house."
func eventLine(e sim.Event) string {
	switch mark := llm.SourceMark(e.Source, e.Reason); e.Action {
	case "plans":
		return fmt.Sprintf("%s plans: %s%s", e.Villager, e.Reason, mark)
	case "birth", "couple", "village":
		return e.Reason + mark
	default:
		return fmt.Sprintf("%s: %s (%s)%s", e.Villager, e.Action, e.Reason, mark)
	}
}

// stateOfPanel is stateOf with the Brain panel's block and numbers filled
// (goal-5 M5b, GOAL.md L10); a nil panel still carries every key.
func stateOfPanel(w *sim.World, tracker *askTracker, panel *brainPanel) stateJSON {
	st := stateOf(w, tracker)
	if panel != nil {
		model, avg, failures, lastPrompt, lastAnswer := panel.numbers()
		st.Brain = brainJSON{
			Mode: panel.villageMode(), Model: model, AvgReplyMS: avg, Failures: failures,
			LastPrompt: lastPrompt, LastAnswer: lastAnswer, PerVillager: panel.perVillager(w),
		}
		st.AvgReplyMS, st.Failures, st.LastPrompt, st.LastAnswer = avg, failures, lastPrompt, lastAnswer
	} else if tracker != nil {
		_, _, avg := tracker.snapshot()
		st.AvgReplyMS = avg
	}
	return st
}

// homeOf turns a villager's home index into the /api/state pointer (nil =
// sleeps outside, goal-4 M1c).
func homeOf(home int) *int {
	if home < 0 {
		return nil
	}
	h := home
	return &h
}

// memoriesOf lists villager i's memories newest first (M4a: GOAL.md L9 —
// the panel's memories are newest-first, ≤20, oldest dropped first).
func memoriesOf(w *sim.World, i int) []memoryJSON {
	mem := w.Memories(i)
	out := make([]memoryJSON, 0, len(mem))
	for _, m := range mem {
		out = append(out, memoryJSON{Tick: m.Tick, Kind: m.Kind, Text: m.Text})
	}
	return out
}

// relationsOf lists villager i's friends and rivals with their scores (M4b:
// GOAL.md L9 — the panel's friends and rivals; PLAN contract: per villager
// `relations`).
func relationsOf(w *sim.World, i int) []relationJSON {
	out := make([]relationJSON, 0)
	for _, r := range w.Friends(i) {
		out = append(out, relationJSON{Name: r.Name, Score: r.Score, Kind: "friend"})
	}
	for _, r := range w.Rivals(i) {
		out = append(out, relationJSON{Name: r.Name, Score: r.Score, Kind: "rival"})
	}
	return out
}
