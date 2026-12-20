package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"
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
	mu     sync.Mutex
	paused bool
	speed  int // 1, 4 or 16
}

func (c *paceCtrl) current() (bool, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.paused, c.speed
}

func (c *paceCtrl) setPaused(p bool) {
	c.mu.Lock()
	c.paused = p
	c.mu.Unlock()
}

func (c *paceCtrl) setSpeed(s int) {
	c.mu.Lock()
	c.speed = s
	c.mu.Unlock()
}

// newHandlerLocked guards world reads with mu when non-nil, so the pacing
// loop in serve can step the world between requests without a torn read.
// savePath is where POST /api/save writes ("" → defaultSavePath). tracker
// (M5b) reports which villagers have a model reply in flight (nil: none).
func newHandlerLocked(w *sim.World, mu *sync.Mutex, ctrl *paceCtrl, savePath string, tracker *askTracker) http.Handler {
	web, err := fs.Sub(openemergence.Web, "web")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(web))
	mux.HandleFunc("/api/state", func(rw http.ResponseWriter, r *http.Request) {
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		rw.Header().Set("Content-Type", "application/json")
		json.NewEncoder(rw).Encode(stateOf(w, tracker))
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
		if err := writeSaveFile(p, w); err != nil {
			http.Error(rw, "save: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(rw, map[string]any{"path": p}) // GOAL.md L10: the page shows the path
	})
	mux.HandleFunc("/api/speed", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(rw, "POST only", http.StatusMethodNotAllowed)
			return
		}
		s, err := parseSpeed(r)
		if err != nil || (s != 1 && s != 4 && s != 16) {
			http.Error(rw, "speed must be 1, 4 or 16", http.StatusBadRequest)
			return
		}
		ctrl.setSpeed(s)
		writeJSON(rw, map[string]any{"speed": s})
	})
	return mux
}

// parseSpeed reads the speed out of the request body in any of the three
// encodings the contract allows: JSON {"speed":N}, form speed=N, bare N.
func parseSpeed(r *http.Request) (int, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<10))
	if err != nil {
		return 0, err
	}
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "{") {
		var v struct {
			Speed int `json:"speed"`
		}
		if err := json.Unmarshal(body, &v); err != nil {
			return 0, err
		}
		return v.Speed, nil
	}
	if vals, perr := url.ParseQuery(trimmed); perr == nil {
		if v := vals.Get("speed"); v != "" {
			return strconv.Atoi(v)
		}
	}
	return strconv.Atoi(trimmed)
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
func stepWorldPaced(mu *sync.Mutex, w *sim.World, base time.Duration, stop <-chan struct{}, ctrl *paceCtrl) {
	t := time.NewTicker(base)
	defer t.Stop()
	lastSpeed := 1
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if ctrl != nil {
				paused, speed := ctrl.current()
				if paused {
					continue
				}
				if speed != lastSpeed && speed > 0 {
					lastSpeed = speed
					t.Reset(base / time.Duration(speed))
				}
			}
			mu.Lock()
			w.Tick()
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
	Memories  []memoryJSON   `json:"memories"`  // M4a: newest first, ≤20 (GOAL.md L9)
	Relations []relationJSON `json:"relations"` // M4b: friends/rivals with scores (GOAL.md L9, PLAN contract)
	Plan      planJSON       `json:"plan"`      // M2a: today's day plan with the current step (GOAL "Day plan")
}

// planStepJSON is one step of a villager's day plan (M2a, GOAL "Day plan
// reply"): an allowed action, its target and why.
type planStepJSON struct {
	Action string `json:"action"`
	Target string `json:"target"`
	Why    string `json:"why"`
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
	X    int  `json:"x"`
	Y    int  `json:"y"`
	Ripe bool `json:"ripe"`
}

type stateJSON struct {
	Seed      int64          `json:"seed"`
	Tick      int            `json:"tick"`
	Day       int            `json:"day"`
	Time      string         `json:"time"`
	Rain      bool           `json:"rain"`
	Tiles     []int          `json:"tiles"`
	Bushes    []bushJSON     `json:"bushes"`
	Field     []fieldJSON    `json:"field"`
	Villagers []villagerJSON `json:"villagers"`
	Deaths    []deathJSON    `json:"deaths"` // M5 (GOAL outcome 6): deaths stay listed; empty while nobody died
	Feed      []string       `json:"feed"`
	Model     modelJSON      `json:"model"` // M2a: the model panel's state
}

// deathJSON is one listed death (M5, GOAL outcome 6).
type deathJSON struct {
	Name  string `json:"name"`
	Tick  int    `json:"tick"`
	Cause string `json:"cause"`
}

func stateOf(w *sim.World, tracker *askTracker) stateJSON {
	tick := w.CurrentTick()
	minutes := (tick % sim.DayTicks) * 10
	st := stateJSON{
		Seed:   w.Seed(),
		Tick:   tick,
		Day:    tick / sim.DayTicks,
		Time:   fmt.Sprintf("%02d:%02d", minutes/60, minutes%60),
		Rain:   w.IsRaining(), // GOAL.md L9: the page shows when it rains
		Tiles:  w.Tiles(),
		Feed:   []string{},
		Deaths: []deathJSON{}, // M5: the deaths[] list is always there, empty while nobody died
	}
	for _, d := range w.Deaths() { // M5 (GOAL outcome 6): deaths stay listed
		st.Deaths = append(st.Deaths, deathJSON{Name: d.Name, Tick: d.Tick, Cause: d.Cause})
	}
	for _, b := range w.Bushes() {
		st.Bushes = append(st.Bushes, bushJSON{X: b.X, Y: b.Y, Berries: b.Berries})
	}
	for _, f := range w.Field() { // the 16 farm field tiles (GOAL.md L25)
		st.Field = append(st.Field, fieldJSON{X: f.X, Y: f.Y, Ripe: f.Ripe()})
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
	}
	for i, v := range w.Villagers() {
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
		st.Villagers = append(st.Villagers, villagerJSON{
			ID: v.ID, Name: v.Name, X: v.X, Y: v.Y,
			Hunger: v.Hunger, Energy: v.Energy, Health: v.Health,
			Carry: v.Carry, Action: v.Action, Last: last,
			Thinking:  tracker != nil && tracker.waiting(v.Name),
			Memories:  memoriesOf(w, i),
			Relations: relationsOf(w, i),
			Plan:      plan,
		})
	}
	for _, e := range w.Feed() {
		// GOAL.md L7/L10: the feed shows the latest decisions with their
		// reasons and where each came from — "Mira: gather berries (hungry)
		// (stub)" lines, the same shape the headless run prints. M1a (GOAL
		// "Day plan"): a plan ask prints `Mira plans: <goal> (mark)`.
		if e.Action == "plans" {
			st.Feed = append(st.Feed, fmt.Sprintf("%s plans: %s%s", e.Villager, e.Reason, llm.SourceMark(e.Source, e.Reason)))
			continue
		}
		if e.Action == "died" {
			// M5 (GOAL outcome 6): the feed says "Ana died: starved".
			st.Feed = append(st.Feed, fmt.Sprintf("%s died: %s", e.Villager, e.Reason))
			continue
		}
		st.Feed = append(st.Feed, fmt.Sprintf("%s: %s (%s)%s", e.Villager, e.Action, e.Reason, llm.SourceMark(e.Source, e.Reason)))
	}
	return st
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
