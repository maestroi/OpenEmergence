package sim

import "strconv"

// Discoveries: what the village has found, and when. It is only for whoever
// watches. The first building of a kind and every new stage are already
// written down in the book of life stories (lives.go); this keeps the
// earliest one of each, in its own list, so a finding stays found even
// when the book's news is trimmed, and when the building has gone.
//
// Like the book it comes from, it is in the save and not in the state
// hash: nothing in the world may read it.

type FoundEntry struct {
	Key  string `json:"key"`
	Tick int    `json:"tick"` // -1: it stood there when the book began
}

// Discovery is one of the thirteen things a village can find.
type Discovery struct {
	Key         string
	Name        string
	Hint        string // for what is not found yet: no name of the thing
	Found       bool
	Tick        int // the tick it was found, -1 when that is not known
	Day         int // the day it was found, counted from day 1; 0 when not known
	Season      string
	BeforeDay   int // when Tick is -1: it was found before this day
	Possible    bool
	Description string // found only: one line on what it gives the village
}

// discoveryCatalog is the thirteen discoveries, in the order the page lists
// them. The storehouse stands from the first day, so it is not one.
var discoveryCatalog = []struct {
	key, name, hint, description string
}{
	{"house", "House", "People need a bed.", "Room for 4."},
	{"farm_plot", "Farm plot", "Food from the wild isn't enough.", "Eight more field squares."},
	{"fishing_hut", "Fishing hut", "Somebody might propose a way to catch more fish by the water.", "Faster fishing nearby."},
	{"quarry_pit", "Quarry pit", "The loose rocks are running out.", ""},
	{"well", "Well", "After a fire, somebody might have an idea.", ""},
	{"stone_village", "Stone village", "The village is growing: more people, homes and full stores.", "Stone houses, big storehouses and henhouses."},
	{"henhouse", "Henhouse", "A grown village keeps animals.", "Hens lay eggs for the village."},
	{"town", "Town", "A village that keeps growing its stores.", "A workshop, and tools for the village."},
	{"workshop", "Workshop", "A grown village makes tools.", "Makes tools from wood and stone."},
	{"archive", "Archive", "After a loss, somebody might keep what the village knows.", "Books keep what nobody living knows any more."},
	{"school", "School", "Children want to learn more than their parents can show them.", "Children learn to write here, and then a job."},
	{"stone_paths", "Stone paths", "The busiest worn paths might last longer.", "Stone paths never fade and are faster to walk."},
	{"bridges", "Bridges", "The water makes some ways long.", "People cross the water, and land opens on the far side."},
}

// Discoveries lists the thirteen discoveries, the found ones with their day.
// A found one stays in the list whatever the rules are now; only what
// could not happen is left out of Possible.
func (w *World) Discoveries() []Discovery {
	found := map[string]FoundEntry{}
	for _, f := range w.lives.Found {
		if _, ok := found[f.Key]; !ok {
			found[f.Key] = f
		}
	}
	out := make([]Discovery, 0, len(discoveryCatalog))
	for _, c := range discoveryCatalog {
		d := Discovery{Key: c.key, Name: c.name, Hint: c.hint, Possible: w.discoveryPossible(c.key)}
		if f, ok := found[c.key]; ok {
			d.Found, d.Tick, d.Description = true, f.Tick, c.description
			switch c.key {
			case "quarry_pit":
				d.Description = "Stone, every " + strconv.Itoa(w.Rule("pit_work")) + " ticks."
			case "well":
				d.Description = "Water to put out fires; fields within " + strconv.Itoa(WellRange) + " steps grow " + strconv.Itoa(w.Rule("well_growth")) + "% faster outside winter."
			}
			if f.Tick >= 0 {
				d.Day = f.Tick/DayTicks + 1
				d.Season = w.SeasonOn(f.Tick / DayTicks).Name
			} else {
				before := w.lives.From
				if before <= 0 {
					before = w.tick
				}
				d.BeforeDay = before/DayTicks + 1
			}
		}
		out = append(out, d)
	}
	return out
}

// discoveryPossible reports whether the village could still find this one
// under the rules as they are now. A finding already made stays found
// whatever this says.
func (w *World) discoveryPossible(key string) bool {
	switch key {
	case "house", "farm_plot", "fishing_hut":
		return true
	case "quarry_pit", "workshop", "town":
		return w.townOn()
	case "stone_village":
		return w.evolveOn()
	case "henhouse":
		return w.natureOn()
	case "well":
		return w.disastersOn()
	case "archive":
		return w.writingOn() && w.townOn()
	case "school":
		return w.schoolOn() && w.townOn()
	case "stone_paths":
		return w.stonePathsOn()
	case "bridges":
		return w.bridgesOn()
	}
	return false
}

// discoveryKeyForNews maps a news entry of the book to a discovery key.
func discoveryKeyForNews(e LifeEvent) (string, bool) {
	switch e.Kind {
	case VillageStage:
		switch e.What {
		case stages[1].name:
			return "stone_village", true
		case stages[2].name:
			return "town", true
		}
	case VillageHas:
		switch e.What {
		case "house", "stone house":
			return "house", true
		case "farm plot":
			return "farm_plot", true
		case "fishing hut":
			return "fishing_hut", true
		case "quarry pit":
			return "quarry_pit", true
		case "workshop":
			return "workshop", true
		case "henhouse":
			return "henhouse", true
		case "well":
			return "well", true
		case "archive":
			return "archive", true
		case "school":
			return "school", true
		}
	}
	return "", false
}

// recordFound writes down the first finding of a kind; later ones are
// the same finding.
func (w *World) recordFound(key string, tick int) {
	for _, f := range w.lives.Found {
		if f.Key == key {
			return
		}
	}
	w.lives.Found = append(w.lives.Found, FoundEntry{Key: key, Tick: tick})
}

// seedFound builds the finding list for a book that has none yet: the
// earliest news first, then what already stands, which was found before
// the book began, and the stage the village is already at. A save from
// before life stories existed is told this way.
func (w *World) seedFound() {
	if len(w.lives.Found) > 0 {
		return
	}
	for _, e := range w.lives.News {
		if key, ok := discoveryKeyForNews(e); ok {
			w.recordFound(key, e.Tick)
		}
	}
	for _, b := range w.buildings {
		if !b.Done {
			continue
		}
		if key, ok := discoveryKeyForNews(LifeEvent{Kind: VillageHas, What: b.name()}); ok {
			w.recordFound(key, -1)
		}
	}
	if w.stage >= 1 {
		w.recordFound("stone_village", -1)
	}
	if w.stage >= 2 {
		w.recordFound("town", -1)
	}
}
