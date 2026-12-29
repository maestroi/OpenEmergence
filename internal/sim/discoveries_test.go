package sim_test

import (
	"strings"
	"testing"

	"openemergence/internal/llm"

	"openemergence/internal/sim"
)

func discoveryByKey(t *testing.T, w *sim.World, key string) sim.Discovery {
	t.Helper()
	for _, d := range w.Discoveries() {
		if d.Key == key {
			return d
		}
	}
	t.Fatalf("no discovery %q in %+v", key, w.Discoveries())
	return sim.Discovery{}
}

func playDays(w *sim.World, days int) {
	for range days * sim.DayTicks {
		w.Tick()
	}
}

// TestDiscoveriesSeed1Day100 is GOAL outcome 1: seed 1, stub, default
// rules, on day 100 eight discoveries with the days the goal names, and
// the fishing hut not found.
func TestDiscoveriesSeed1Day100(t *testing.T) {
	w := stubVillage(1)
	w.SetRule("land", 0)       // the days are from before land
	w.SetRule("care", 0)       // and long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	playDays(w, 100)
	want := map[string]int{
		"house": 3, "farm_plot": 8, "stone_village": 38, "town": 39,
		"henhouse": 39, "quarry_pit": 39, "workshop": 40, "well": 75,
	}
	found, possible := 0, 0
	for _, d := range w.Discoveries() {
		if d.Possible {
			possible++
		}
		if !d.Found {
			if d.Key != "fishing_hut" && d.Key != "archive" {
				t.Errorf("%s not found, want day %d", d.Key, want[d.Key])
			}
			if d.Hint == "" {
				t.Errorf("%s unfound with no hint", d.Key)
			}
			continue
		}
		found++
		if d.Day != want[d.Key] {
			t.Errorf("%s found day %d, want %d", d.Key, d.Day, want[d.Key])
		}
		if d.Description == "" {
			t.Errorf("%s found with no line on what it gives", d.Key)
		}
	}
	if found != 8 || possible != 10 {
		t.Errorf("found %d of possible %d, want 8 of 10", found, possible)
	}
	if d := discoveryByKey(t, w, "archive"); d.Found || d.Hint == "" {
		t.Errorf("archive: found by day 100 or no hint, want unfound with a hint: %+v", d)
	}
	if d := discoveryByKey(t, w, "fishing_hut"); d.Found || d.Hint == "" {
		t.Errorf("fishing hut: %+v", d)
	}
}

// TestDiscoveryHintsNameNothing: a hint for what is not found yet names
// no discovery at all, found or not.
func TestDiscoveryHintsNameNothing(t *testing.T) {
	w := sim.NewWorld(1)
	var names []string
	for _, d := range w.Discoveries() {
		names = append(names, d.Name)
		if d.Found {
			t.Fatalf("a fresh village has found %s", d.Name)
		}
	}
	for _, d := range w.Discoveries() {
		for _, name := range names {
			if strings.Contains(strings.ToLower(d.Hint), strings.ToLower(name)) {
				t.Errorf("the hint for %s names %s: %q", d.Key, name, d.Hint)
			}
		}
	}
}

// TestDiscoveriesRulesGate is GOAL outcome 4: only what can happen is
// possible, and what was found before a rule went off stays found.
func TestDiscoveriesRulesGate(t *testing.T) {
	w := stubVillage(1)
	possibleKeys := func(w *sim.World) map[string]bool {
		out := map[string]bool{}
		for _, d := range w.Discoveries() {
			out[d.Key] = d.Possible
		}
		return out
	}
	p := possibleKeys(w)
	for _, k := range []string{"house", "farm_plot", "fishing_hut", "quarry_pit", "well", "stone_village", "henhouse", "town", "workshop"} {
		if !p[k] {
			t.Errorf("default rules: %s not possible", k)
		}
	}
	w.Rules().Set("town", 0)
	p = possibleKeys(w)
	for _, k := range []string{"quarry_pit", "workshop", "town"} {
		if p[k] {
			t.Errorf("town 0: %s still possible", k)
		}
	}
	if !p["stone_village"] || !p["henhouse"] {
		t.Errorf("town 0: stone village or henhouse dropped: %v", p)
	}
	w.Rules().Set("town", 1)
	w.Rules().Set("nature", 0)
	if possibleKeys(w)["henhouse"] {
		t.Error("nature 0: henhouse still possible")
	}
	w.Rules().Set("nature", 1)
	w.Rules().Set("evolve", 0)
	p = possibleKeys(w)
	for _, k := range []string{"stone_village", "town", "well", "henhouse", "quarry_pit", "workshop"} {
		if p[k] {
			t.Errorf("evolve 0: %s still possible", k)
		}
	}
	for _, k := range []string{"house", "farm_plot", "fishing_hut"} {
		if !p[k] {
			t.Errorf("evolve 0: %s dropped", k)
		}
	}
	// Found before the switch stays found.
	w2 := stubVillage(1)
	playDays(w2, 10)
	if d := discoveryByKey(t, w2, "house"); !d.Found || d.Day != 3 {
		t.Fatalf("house: %+v", d)
	}
	w2.Rules().Set("evolve", 0)
	if d := discoveryByKey(t, w2, "house"); !d.Found || d.Day != 3 {
		t.Errorf("house lost after evolve went off: %+v", d)
	}
}

// TestDiscoveriesFromBefore is GOAL outcome 5: a save from before life
// stories existed loads, what stood there counts as found before a day,
// and findings after the load get a real day.
func TestDiscoveriesFromBefore(t *testing.T) {
	w := stubVillage(5)
	playDays(w, 40)
	doc := w.Snapshot()
	if len(doc.Lives.News) == 0 {
		t.Fatal("the played village has no news to lose")
	}
	doc.Lives = nil // a save from before the book existed
	old, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	old.SetBrain(llm.NewStub(5))
	for _, key := range []string{"house", "farm_plot"} {
		if d := discoveryByKey(t, old, key); !d.Found || d.Tick != -1 || d.BeforeDay != 41 {
			t.Errorf("%s from an old save: %+v, want found before day 41", key, d)
		}
	}
}

// TestDiscoveriesSurviveSaveAndLoss is GOAL outcome 3: found stays found
// with its day after a save and load, when the building has been taken
// away, and in a village of hundreds of days.
func TestDiscoveriesSurviveSaveAndLoss(t *testing.T) {
	w := stubVillage(1)
	playDays(w, 10)
	doc := w.Snapshot()
	back, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if d := discoveryByKey(t, back, "house"); !d.Found || d.Day != 3 {
		t.Errorf("after load: %+v", d)
	}
	// The house is taken away: the finding stays.
	doc.Buildings = doc.Buildings[:1] // the storehouse only
	gone, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if d := discoveryByKey(t, gone, "house"); !d.Found || d.Day != 3 {
		t.Errorf("after the house is gone: %+v", d)
	}
	long := stubVillage(1)
	playDays(long, 200)
	if d := discoveryByKey(t, long, "house"); !d.Found || d.Day != 3 {
		t.Errorf("on day 200: %+v", d)
	}
	// Reading the list changes nothing in the world.
	before := long.StateHash()
	_ = long.Discoveries()
	if long.StateHash() != before {
		t.Error("reading the discoveries changed the state hash")
	}
}
