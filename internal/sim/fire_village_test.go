package sim_test

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestFireOffIsTheOldGame pins the game as it was before fire: seeds 1-3 play
// 60 days with the built-in brain to these states. It sets `disasters` 0
// explicitly: M14 gave a new world `disasters` 2, and this pin describes the
// world from before fires (GOAL "Conventions").
func TestFireOffIsTheOldGame(t *testing.T) {
	// Recorded on the untouched tree (HEAD before any fire code), 60 days.
	for i, want := range [3]uint64{0x4d0f00b421e6d2c7, 0x3948a4b39374a97a, 0xe833aae57290c444} {
		t.Run(fmt.Sprintf("seed%d", i+1), func(t *testing.T) {
			t.Parallel()
			w := peopled(t, int64(i+1), 64, map[string]int{"disasters": 0, "tidy": 0, "writing": 0, "land": 0, "care": 0, "real_names": 0, "go_home": 0, "life_days": 120, "child_days": 12}) // the old game: no disasters, no tidy, no writing
			if ticks(w, 60*sim.DayTicks); w.StateHash() != want {
				t.Errorf("state %016x, was %016x", w.StateHash(), want)
			}
		})
	}
}

// goal9Rules are the rules this goal added; a document without them is a world
// from before the goal.
var goal9Rules = []string{
	"disasters", "fire", "fire_burn", "fire_buckets", "fire_near", "fire_chance",
	"fire_safe_days", "fire_spread", "ruin_days", "fire_deaths", "idea_chance",
	"well_people", "well_growth",
}

// TestFireOldVillages: a new world has `disasters` 2 (M14); an old document —
// a snapshot with the goal-9 rules removed, or a save of the releases 0.8.0 and
// 0.9.0 — loads with 0 and stays the old game (GOAL outcome 8), also with
// rules/thriving.json; switched on there a fire comes, and switched off in the
// middle of one all is whole; the toggles and new harsh worlds replay exactly.
func TestFireOldVillages(t *testing.T) {
	t.Run("newWorldHasTwo", func(t *testing.T) {
		if got := sim.NewWorld(1).Rule("disasters"); got != 2 {
			t.Errorf("a new world has disasters %d, want 2", got)
		}
		if got := peopled(t, 1, 64, nil).Rule("disasters"); got != 2 {
			t.Errorf("a new world with its own rules has disasters %d, want 2", got)
		}
	})

	t.Run("strippedSnapshotIsTheOldGame", func(t *testing.T) {
		doc := roundTrip(t, peopled(t, 1, 64, nil).Snapshot())
		kept := doc.Rules[:0:0]
		for _, r := range doc.Rules {
			if !slicesContains(goal9Rules, r.Name) {
				kept = append(kept, r)
			}
		}
		doc.Rules = kept
		w := load(t, doc)
		if got := w.Rule("disasters"); got != 0 {
			t.Fatalf("the stripped snapshot loaded with disasters %d, want 0", got)
		}
		ticks(w, 1440)
		twin := peopled(t, 1, 64, map[string]int{"disasters": 0})
		ticks(twin, 1440)
		if w.StateHash() != twin.StateHash() {
			t.Errorf("the stripped snapshot went on as %016x, the old game as %016x", w.StateHash(), twin.StateHash())
		}
	})

	for version, want := range map[string]uint64{"0.8.0": 0x34735d97adb03fe8, "0.9.0": 0xa8fd7ae27a077be4} {
		t.Run(version, func(t *testing.T) {
			doc := loadOldRelease(t, version)
			w := load(t, doc)
			w.SetSafetyNet(true)
			if got := w.Rule("disasters"); got != 0 {
				t.Fatalf("%s: loaded with disasters %d, want 0", version, got)
			}
			ticks(w, 1440)
			if w.StateHash() != want {
				t.Errorf("%s: state %016x after 1440 more ticks, was %016x", version, w.StateHash(), want)
			}
			// With rules/thriving.json the world is the same one with fire 0:
			// thriving.json names no disasters, so no fire can strike.
			thriving := thrivingRules(t)
			a := load(t, doc)
			a.SetSafetyNet(true)
			for name, v := range thriving {
				if err := a.SetRule(name, v); err != nil {
					t.Fatal(err)
				}
			}
			b := load(t, doc)
			b.SetSafetyNet(true)
			for name, v := range thriving {
				if err := b.SetRule(name, v); err != nil {
					t.Fatal(err)
				}
			}
			if err := b.SetRule("fire", 0); err != nil {
				t.Fatal(err)
			}
			ticks(a, 1440)
			ticks(b, 1440)
			if a.StateHash() != b.StateHash() {
				t.Errorf("%s: with thriving %016x, with fire 0 %016x", version, a.StateHash(), b.StateHash())
			}
			// Switched on there, a fire comes on one of the next days.
			c := load(t, doc)
			c.SetSafetyNet(true)
			if err := c.AdminSetRule("disasters", 2); err != nil {
				t.Fatal(err)
			}
			if err := c.AdminSetRule("fire_chance", 1000); err != nil {
				t.Fatal(err)
			}
			ticks(c, 15*sim.DayTicks)
			if _, burning := c.BurningFire(); !burning && len(c.Fires()) == 0 {
				t.Errorf("%s: with disasters 2 and fire_chance 1000 no fire came in 15 days", version)
			}
		})
	}

	t.Run("switchedOffWhole", func(t *testing.T) {
		w := peopled(t, 5, 64, map[string]int{"fire_chance": 0, "land": 0, "care": 0, "real_names": 0, "go_home": 0, "life_days": 120, "child_days": 12}) // no natural fire while we set the stage
		ticks(w, 30*sim.DayTicks)                                                                                                                         // a village with houses to burn
		w.AdminSetRule("disasters", 3)
		w.AdminSetRule("fire_deaths", 100)
		houses := []int{}
		for i, b := range w.Snapshot().Buildings {
			if b.Kind == "house" && b.Done {
				houses = append(houses, i)
			}
		}
		if len(houses) == 0 {
			t.Fatal("no house to burn")
		}
		night := func() {
			for (w.CurrentTick()%sim.DayTicks)/6 < 22 {
				w.Tick()
			}
		}
		trapped := false
		for h := 0; h < len(houses) && !trapped; h++ {
			night()
			for i := 0; i < 300; i++ { // a resident of the house asleep, so it can be trapped
				awake := true
				for _, v := range w.Snapshot().Villagers {
					if v.Home != nil && *v.Home == houses[h] && v.Sleeping && !v.Dead && !v.IsChild {
						awake = false
						break
					}
				}
				if !awake {
					break
				}
				w.Tick()
			}
			if err := w.AdminFire(houses[h]); err != nil {
				continue
			}
			w.Tick()
			f, burning := w.BurningFire() // the helpers pour fast: read the fire now
			if !burning {
				continue
			}
			for i := 0; i < 4 && burning; i++ { // a helper takes up a bucket
				if hasBucket(w) {
					break
				}
				w.Tick()
				if g, ok := w.BurningFire(); !ok {
					burning = false
					break
				} else {
					f = g
				}
			}
			if burning && f.Trapped != "" && hasBucket(w) {
				trapped = true
				break
			}
			if err := w.AdminSetRule("fire", 0); err != nil { // try another night
				t.Fatal(err)
			}
			w.Tick()
			if err := w.AdminSetRule("fire", 1); err != nil {
				t.Fatal(err)
			}
		}
		if !trapped {
			t.Fatal("no fire with a helper's bucket and somebody trapped came")
		}
		alive := 0
		for _, v := range w.Snapshot().Villagers {
			if !v.Dead {
				alive++
			}
		}
		if err := w.AdminSetRule("disasters", 0); err != nil {
			t.Fatal(err)
		}
		w.Tick()
		if _, burning := w.BurningFire(); burning {
			t.Error("the fire went on with disasters 0")
		}
		doc := w.Snapshot()
		for _, b := range doc.Buildings {
			if b.Burn != 0 || b.Wet != 0 || b.Ruined != 0 {
				t.Errorf("the %s at (%d, %d) was not left whole", b.Kind, b.X, b.Y)
			}
		}
		for _, v := range doc.Villagers {
			if v.Bucket || v.Fights {
				t.Errorf("%s still fights the fire that is out", v.Name)
			}
		}
		now := 0
		for _, v := range doc.Villagers {
			if !v.Dead {
				now++
			}
		}
		if now != alive {
			t.Errorf("%d alive before the fire went out, %d after", alive, now)
		}
		ticks(w, 10*sim.DayTicks) // and the village lives on
	})

	t.Run("toggleReplay", func(t *testing.T) {
		w := peopled(t, 4, 64, nil)
		for range 5 { // on and off five times in one fire season (30 of the 40 days)
			if err := w.AdminSetRule("disasters", 3); err != nil {
				t.Fatal(err)
			}
			ticks(w, 4*sim.DayTicks)
			if err := w.AdminSetRule("disasters", 0); err != nil {
				t.Fatal(err)
			}
			ticks(w, 2*sim.DayTicks)
		}
		if r := sim.ReplaySave(roundTrip(t, w.Snapshot())); !r.OK {
			t.Errorf("the toggled village replays differently at tick %d (%v)", r.DifferTick, r.Err)
		}
	})

	for seed := 1; seed <= 3; seed++ {
		t.Run(fmt.Sprintf("seed%dLevel3", seed), func(t *testing.T) {
			w := peopled(t, int64(seed), 64, map[string]int{"disasters": 3})
			ticks(w, 100*sim.DayTicks)
			if r := sim.ReplaySave(roundTrip(t, w.Snapshot())); !r.OK {
				t.Errorf("seed %d replays differently at tick %d (%v)", seed, r.DifferTick, r.Err)
			}
		})
	}
}

// loadOldRelease reads a release's save document.
func loadOldRelease(t *testing.T, version string) sim.SaveDoc {
	t.Helper()
	f, err := os.Open("testdata/save-" + version + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var doc sim.SaveDoc
	if err := json.NewDecoder(z).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// thrivingRules reads the game's own rules file rules/thriving.json.
func thrivingRules(t *testing.T) map[string]int {
	t.Helper()
	b, err := os.ReadFile("../../rules/thriving.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Rules []struct {
			Name  string `json:"name"`
			Value int    `json:"value"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for _, r := range doc.Rules {
		out[r.Name] = r.Value
	}
	return out
}

// hasBucket reports whether a living villager carries a bucket.
func hasBucket(w *sim.World) bool {
	for _, v := range w.Snapshot().Villagers {
		if !v.Dead && v.Bucket {
			return true
		}
	}
	return false
}

// slicesContains reports whether s holds name.
func slicesContains(s []string, name string) bool {
	for _, x := range s {
		if x == name {
			return true
		}
	}
	return false
}

// countStub is the counting fake brain (as TestYearsQuestions in
// cmd/openemergence/years_test.go, which counts the prompts of a fake server):
// it counts every ask per villager and hands it on to the built-in stub, the
// brain the `run` checks play with — a one-job fake keeps no houses standing,
// and then nothing burns. The stub answers through Decide, Choose and Plan
// (the engine asks whichever the world's flow needs), so all three count.
type countStub struct {
	*llm.Stub
	mu    sync.Mutex
	today map[string]int
}

// Decide counts the ask, then answers as the stub does.
func (c *countStub) Decide(v sim.VillagerView) (sim.Decision, error) {
	c.mu.Lock()
	c.today[v.Name]++
	c.mu.Unlock()
	return c.Stub.Decide(v)
}

// Choose counts the ask, then answers as the stub does.
func (c *countStub) Choose(v sim.ChoiceView) (sim.Choice, error) {
	c.mu.Lock()
	c.today[v.Name]++
	c.mu.Unlock()
	return c.Stub.Choose(v)
}

// Plan counts the ask, then answers as the stub does.
func (c *countStub) Plan(v sim.VillagerView) (sim.Plan, error) {
	c.mu.Lock()
	c.today[v.Name]++
	c.mu.Unlock()
	return c.Stub.Plan(v)
}

// TestFireQuestions is GOAL outcome 10 with the fires on: 60 days at level 3
// with a counting fake brain — no villager is asked more than 10 times a day,
// the asks really happen and fires really strike (the test is not about a
// quiet village), and the save replays exactly.
func TestFireQuestions(t *testing.T) {
	b := &countStub{Stub: llm.NewStub(1), today: map[string]int{}}
	w := peopled(t, 1, 64, map[string]int{"disasters": 3})
	w.SetBrain(b)
	asked, most := 0, 0
	for range 60 {
		ticks(w, sim.DayTicks)
		b.mu.Lock()
		for _, n := range b.today {
			asked += n
			most = max(most, n)
		}
		b.today = map[string]int{}
		b.mu.Unlock()
	}
	if len(w.Fires()) == 0 {
		t.Error("no fire struck in 60 days at level 3, so the test shows nothing about fires")
	}
	if asked < 100 {
		t.Errorf("only %d questions in 60 days, the counting never ran", asked)
	}
	if most > 10 {
		t.Errorf("%d questions for one villager on one day, want 10 at most (GOAL outcome 10)", most)
	}
	t.Logf("%d questions, %d at most for one villager on one day, %d fires in 60 days", asked, most, len(w.Fires()))
	if r := sim.ReplaySave(roundTrip(t, w.Snapshot())); !r.OK {
		t.Errorf("the replay differs at tick %d (%v)", r.DifferTick, r.Err)
	}
}
