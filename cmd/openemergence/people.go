package main

import (
	"cmp"
	"slices"

	"openemergence/internal/sim"
)

// personJSON is what the panel shows of the rule `people`.
type personJSON struct {
	Stats  []statJSON  `json:"stats"`
	Levels []levelJSON `json:"levels"` // the best first
	Likes  string      `json:"likes"`
}

type statJSON struct {
	Name  string `json:"name"`
	Value int    `json:"value"` // 1 to 10
}

type levelJSON struct {
	Job   string `json:"job"`
	Level int    `json:"level"` // 1 to 5
}

// personOf is nil without the rule and for the dead.
func personOf(w *sim.World, i int) *personJSON {
	p, ok := w.Person(i)
	if !ok || w.Villagers()[i].Dead {
		return nil
	}
	out := &personJSON{Likes: p.Likes, Levels: []levelJSON{}}
	for k, name := range sim.StatNames {
		out.Stats = append(out.Stats, statJSON{name, p.Stats[k]})
	}
	for job, n := range w.Skills(i) {
		out.Levels = append(out.Levels, levelJSON{job, n})
	}
	slices.SortFunc(out.Levels, func(a, b levelJSON) int {
		return cmp.Or(b.Level-a.Level, cmp.Compare(a.Job, b.Job))
	})
	return out
}
