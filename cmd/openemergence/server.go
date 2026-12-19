package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"

	"openemergence"
	"openemergence/internal/sim"
)

func newHandler(w *sim.World) http.Handler {
	web, err := fs.Sub(openemergence.Web, "web")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(web))
	mux.HandleFunc("/api/state", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		json.NewEncoder(rw).Encode(stateOf(w))
	})
	return mux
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
