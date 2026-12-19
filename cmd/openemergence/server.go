package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"sync"
	"time"

	"openemergence"
	"openemergence/internal/sim"
)

// newHandler serves the embedded page and /api/state over w. World access is
// unguarded (tests, single-threaded use); serve uses newHandlerLocked.
func newHandler(w *sim.World) http.Handler { return newHandlerLocked(w, nil) }

// newHandlerLocked guards world reads with mu when non-nil, so the pacing
// loop in serve can step the world between requests without a torn read.
func newHandlerLocked(w *sim.World, mu *sync.Mutex) http.Handler {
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
		json.NewEncoder(rw).Encode(stateOf(w))
	})
	return mux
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
	ID     int    `json:"id"`
	Name   string `json:"name"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Hunger int    `json:"hunger"`
	Energy int    `json:"energy"`
	Health int    `json:"health"`
	Carry  int    `json:"carry"`
	Action string `json:"action"`
	Last   []any  `json:"last"`
}

// bushJSON is one berry bush's position and berries (GOAL.md L25), so the
// page can draw bushes on the map (M3b).
type bushJSON struct {
	X       int `json:"x"`
	Y       int `json:"y"`
	Berries int `json:"berries"`
}

type feedJSON struct {
	Tick     int    `json:"tick"`
	Villager string `json:"villager"`
	Action   string `json:"action"`
	Reason   string `json:"reason"`
}

type stateJSON struct {
	Seed      int64          `json:"seed"`
	Tick      int            `json:"tick"`
	Day       int            `json:"day"`
	Time      string         `json:"time"`
	Rain      bool           `json:"rain"`
	Tiles     []int          `json:"tiles"`
	Bushes    []bushJSON     `json:"bushes"`
	Villagers []villagerJSON `json:"villagers"`
	Feed      []feedJSON     `json:"feed"`
}

func stateOf(w *sim.World) stateJSON {
	tick := w.CurrentTick()
	minutes := (tick % sim.DayTicks) * 10
	st := stateJSON{
		Seed:  w.Seed(),
		Tick:  tick,
		Day:   tick / sim.DayTicks,
		Time:  fmt.Sprintf("%02d:%02d", minutes/60, minutes%60),
		Tiles: w.Tiles(),
		Feed:  []feedJSON{},
	}
	for _, b := range w.Bushes() {
		st.Bushes = append(st.Bushes, bushJSON{X: b.X, Y: b.Y, Berries: b.Berries})
	}
	for _, v := range w.Villagers() {
		st.Villagers = append(st.Villagers, villagerJSON{
			ID: v.ID, Name: v.Name, X: v.X, Y: v.Y,
			Hunger: v.Hunger, Energy: v.Energy, Health: v.Health,
			Carry: v.Carry, Action: v.Action, Last: []any{},
		})
	}
	for _, e := range w.Feed() {
		st.Feed = append(st.Feed, feedJSON{Tick: e.Tick, Villager: e.Villager, Action: e.Action, Reason: e.Reason})
	}
	return st
}
