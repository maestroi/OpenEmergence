package sim_test

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// peopled is a new world with the game's own rules and the built-in brain.
func peopled(t *testing.T, seed int64, size int, rules map[string]int) *sim.World {
	t.Helper()
	w := sim.NewWorldSized(seed, 20, 1, size)
	for name, v := range rules {
		if err := w.SetRule(name, v); err != nil {
			t.Fatal(err)
		}
	}
	w.SetBrain(llm.NewStub(seed))
	return w
}

// load plays on from a document that has been through a file.
func load(t *testing.T, doc sim.SaveDoc) *sim.World {
	t.Helper()
	w, err := sim.LoadSave(roundTrip(t, doc))
	if err != nil {
		t.Fatal(err)
	}
	w.SetBrain(llm.NewStub(w.Seed()))
	return w
}

// The states of origin/main (0c041f1) after 30 days with its own rules.
func TestPeopleOffIsTheOldGame(t *testing.T) {
	for size, want := range map[int][3]uint64{
		64:  {0x758d5fe5586cd8af, 0xb762cdfaeca323a7, 0x00aaaf7335758923},
		128: {0xa6f0053b1b82f1e6, 0xc526381a88941bf2, 0xa0b002b40b9833ee},
	} {
		for i, want := range want {
			t.Run(fmt.Sprintf("%d-seed%d", size, i+1), func(t *testing.T) {
				t.Parallel()
				w := peopled(t, int64(i+1), size, map[string]int{"people": 0, "nature": 0, "disasters": 0, "tidy": 0, "writing": 0, "land": 0, "care": 0, "real_names": 0, "go_home": 0, "life_days": 120, "child_days": 12}) // from before all of them
				w.SetSafetyNet(true)
				if ticks(w, month); w.StateHash() != want {
					t.Errorf("state %016x, was %016x", w.StateHash(), want)
				}
				for _, v := range w.Snapshot().Villagers {
					if v.Person != nil {
						t.Fatalf("%s has stats without the rule", v.Name)
					}
				}
			})
		}
	}
}

// Saves written by the releases 0.8.0 and 0.9.0 (seed 5, tick 2000) replay, go on
// as they did in those releases, and take the rule when somebody switches it on.
func TestPeopleOldReleases(t *testing.T) {
	for version, want := range map[string]uint64{"0.8.0": 0x34735d97adb03fe8, "0.9.0": 0xa8fd7ae27a077be4} {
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
		if r := sim.ReplaySave(doc); !r.OK {
			t.Errorf("%s: replay differs at tick %d (%v)", version, r.DifferTick, r.Err)
		}
		w := load(t, doc)
		w.SetSafetyNet(true)
		if w.Rule("people") != 0 || w.AdminTouched() {
			t.Errorf("%s: people %d, touched by an admin %v; want neither", version, w.Rule("people"), w.AdminTouched())
		}
		if ticks(w, 1440); w.StateHash() != want {
			t.Errorf("%s: state %016x after 1440 more ticks, was %016x", version, w.StateHash(), want)
		}
		w.AdminSetRule("people", 1)
		ticks(w, 1440)
		for i, v := range w.Villagers() {
			if _, ok := w.Person(i); !ok && !v.Dead {
				t.Errorf("%s: %s is nobody after the rule came on", version, v.Name)
			}
		}
		if r := sim.ReplaySave(roundTrip(t, w.Snapshot())); !r.OK {
			t.Errorf("%s: with the rule switched on the replay differs at tick %d (%v)", version, r.DifferTick, r.Err)
		}
	}
}

// A village saved at any moment, also halfway through a piece of work, goes on
// like one that was never saved, and it replays.
func TestPeopleSaves(t *testing.T) {
	w := peopled(t, 2, 64, nil)
	ticks(w, 8*sim.DayTicks+50)
	halfway := 0
	for range 12 {
		ticks(w, 7)
		doc := w.Snapshot()
		if slices.ContainsFunc(doc.Villagers, func(v sim.SaveVillager) bool {
			return (v.FishWork > 0 || v.WorkKind != "") && v.Person.Spare > 0
		}) {
			halfway++
		}
		a, b := load(t, doc), load(t, doc)
		ticks(a, 200)
		ticks(b, 100)
		b = load(t, b.Snapshot())
		ticks(b, 100)
		if a.StateHash() != b.StateHash() {
			t.Fatalf("saved at tick %d: another village", doc.Tick)
		}
	}
	if halfway < 5 {
		t.Errorf("only %d of 12 saves were halfway through a job", halfway)
	}
	loaded := load(t, w.Snapshot())
	for range 30 * 10 {
		w.Tick()
		loaded.Tick()
		if w.StateHash() != loaded.StateHash() {
			t.Fatalf("tick %d: the loaded village differs from the one that was never saved", w.CurrentTick())
		}
	}
	if r := sim.ReplaySave(roundTrip(t, w.Snapshot())); !r.OK {
		t.Errorf("replay differs at tick %d (%v)", r.DifferTick, r.Err)
	}
}

// Switched on in an old village, off and on again: everybody has stats at once,
// children look like their parents, and what people are stays while it is off.
func TestPeopleSwitchedOnLate(t *testing.T) {
	w := peopled(t, 3, 64, map[string]int{"people": 0})
	ticks(w, 60*sim.DayTicks)
	w.AdminSetRule("people", 1)
	ticks(w, sim.DayTicks)
	alike(t, w)
	was := map[string][4]int{}
	for i, v := range w.Villagers() {
		if p, ok := w.Person(i); ok {
			was[v.Name] = p.Stats
		}
	}
	w.AdminSetRule("people", 0)
	ticks(w, 100)
	w = load(t, w.Snapshot())
	w.AdminSetRule("people", 1)
	ticks(w, 20*sim.DayTicks)
	for i, v := range w.Villagers() {
		p, ok := w.Person(i)
		if old, knew := was[v.Name]; ok && knew && old != p.Stats {
			t.Errorf("%s changed from %v to %v", v.Name, old, p.Stats)
		}
	}
	if w.Survivors() < 20 {
		t.Errorf("only %d people are left", w.Survivors())
	}
}

// alike checks that everybody has stats from 1 to 10, and that no child is more
// than 2 off the average of two living parents.
func alike(t *testing.T, w *sim.World) {
	t.Helper()
	children := 0
	for i, v := range w.Villagers() {
		if v.Dead {
			continue
		}
		p, ok := w.Person(i)
		if !ok || slices.Min(p.Stats[:]) < 1 || slices.Max(p.Stats[:]) > 10 {
			t.Fatalf("%s has the stats %v", v.Name, p.Stats)
		}
		a, b := w.Shift(i).Parents[0]-1, w.Shift(i).Parents[1]-1
		if a < 0 || b < 0 || w.Gone(a) || w.Gone(b) {
			continue
		}
		pa, pb := w.Villagers()[a], w.Villagers()[b]
		if pa.Dead || pb.Dead {
			continue
		}
		children++
		qa, _ := w.Person(a)
		qb, _ := w.Person(b)
		for s := range p.Stats {
			if off := 2*p.Stats[s] - qa.Stats[s] - qb.Stats[s]; off < -4 || off > 4 {
				t.Errorf("%s has %s %d, its parents %d and %d", v.Name, sim.StatNames[s], p.Stats[s], qa.Stats[s], qb.Stats[s])
			}
		}
	}
	if children == 0 {
		t.Fatal("no child with both parents, so the test shows nothing")
	}
}

// A newborn has stats and a wish from its first tick but knows nothing; when it
// has grown up it has learned something from others, never more than level 2.
func TestPeopleChildren(t *testing.T) {
	w := peopled(t, 4, 64, map[string]int{"nature": 0, "care": 0, "real_names": 0, "go_home": 0, "life_days": 120, "child_days": 12})
	seen, learned := map[string]bool{}, 0
	was := map[string]bool{}
	for range 45 * sim.DayTicks {
		w.Tick()
		for i, v := range w.Villagers() {
			if v.Dead {
				continue
			}
			if v.IsChild && !seen[v.Name] {
				seen[v.Name] = true
				if p, ok := w.Person(i); !ok || p.Work != [8]int{} || p.Likes == "" {
					t.Fatalf("%s is born as %+v", v.Name, p)
				}
			}
			if was[v.Name] && !v.IsChild { // grown up just now
				for job, n := range w.Skills(i) {
					learned++
					if n > 2 {
						t.Errorf("%s grew up as a %s of level %d", v.Name, job, n)
					}
				}
			}
			was[v.Name] = v.IsChild
		}
	}
	alike(t, w)
	if len(seen) < 10 || learned < 3 {
		t.Errorf("%d children, %d things learned", len(seen), learned)
	}
}

// When the last one who knows a job dies, the feed says so, the knowledge is
// gone, and the village lives on.
func TestPeopleLastSkilledDies(t *testing.T) {
	w := peopled(t, 1, 64, nil)
	ticks(w, 20*sim.DayTicks)
	doc := roundTrip(t, w.Snapshot())
	name := ""
	const quarrier = 4 // its place in ShiftJobs
	for i := range doc.Villagers {
		v := &doc.Villagers[i]
		v.Person.Work[quarrier] = 0
		if name == "" && !v.Dead && !v.IsChild {
			name, v.Health, v.Hunger = v.Name, 1, 95 // dies in the next tick
			v.Person.Work = [8]int{quarrier: 700}
			v.Job, v.Path = "none", nil
		}
	}
	w = load(t, doc)
	ticks(w, 1)
	said := false
	for _, e := range w.Feed() {
		said = said || strings.Contains(e.Reason, name+" was the last skilled quarrier")
	}
	if !said {
		t.Error("the feed doesn't say that the last skilled quarrier died")
	}
	for i, v := range w.Villagers() {
		if !v.Dead && w.Skills(i)["quarrier"] > 0 {
			t.Errorf("%s knows quarrying from nobody", v.Name)
		}
	}
	if ticks(w, 40*sim.DayTicks); w.Survivors() < 20 {
		t.Errorf("only %d people are left", w.Survivors())
	}
}

// A higher level and a better stat give more work in the same time, and a level
// stays when somebody takes another job.
func TestPeopleSkillIsFaster(t *testing.T) {
	stone := func(stat, work int) int {
		w := peopled(t, 1, 64, map[string]int{"years": 0, "town": 0, "level_work": 100})
		ticks(w, 1)
		doc := roundTrip(t, w.Snapshot())
		doc.Rocks, doc.Bushes, doc.Hashes, doc.States = map[int]int{}, nil, nil, nil
		for i := range doc.Villagers {
			v := &doc.Villagers[i]
			if v.Dead = i > 0; !v.Dead {
				v.Hunger, v.Energy, v.Carry, v.Job = 0, 100, 0, "quarrier"
				v.Person = &sim.Person{Stats: [4]int{stat, 5, 5, 5}, Work: [8]int{4: work}, Likes: "quarrier"}
				v.Shift = &sim.ShiftState{Do: "quarrier"}
				doc.Rocks[(v.Y-1)*64+v.X] = 1000
			}
		}
		doc.Tick = 50 // the morning
		w = load(t, doc)
		w.SetBrain(nil)
		ticks(w, 32)
		v := w.Snapshot().Villagers[0]
		if n := w.Skills(0)["quarrier"]; n < min(5, work/2500*5) {
			t.Errorf("level %d after more work", n)
		}
		return v.Person.Work[4] - work
	}
	weak, strong, master := stone(1, 0), stone(10, 0), stone(1, 2500)
	if weak <= 0 || strong <= weak || master <= strong {
		t.Errorf("work done in 32 ticks: %d by a weak beginner, %d by a strong one, %d by a master", weak, strong, master)
	}
}

// The same seed gives the same people, and another seed other ones.
func TestPeopleFromTheSeed(t *testing.T) {
	of := func(seed int64) (out [][4]int) {
		w := peopled(t, seed, 64, nil)
		ticks(w, 1)
		for i := range w.Villagers() {
			p, _ := w.Person(i)
			out = append(out, p.Stats)
		}
		return out
	}
	if a, b := of(7), of(7); !slices.Equal(a, b) {
		t.Error("one seed gives two villages")
	}
	if a, b := of(7), of(8); slices.Equal(a, b) {
		t.Error("two seeds give the same people")
	}
}

// With a full store a woodcutter fells nothing and replants the stumps, which is
// woodcutter's work; with every stump planted it leaves the job. With room in the
// store, and without the rule nature, it fells.
func TestPeopleFullStorePlants(t *testing.T) {
	run := func(wood, nature int) (chopped, bare, learned int, do string) {
		w := peopled(t, 1, 64, map[string]int{"nature": nature, "years": 0})
		ticks(w, 1)
		doc := roundTrip(t, w.Snapshot())
		doc.Bushes, doc.Hashes, doc.States = nil, nil, nil
		doc.Village.Food, doc.Village.Wood, doc.Village.Stone = 0, wood, 0
		doc.Stumps, doc.Saplings = map[int]int{}, nil
		doc.Tick = 50 // the morning
		for i := range doc.Villagers {
			v := &doc.Villagers[i]
			if v.Dead = i > 0; !v.Dead {
				v.Hunger, v.Energy, v.Carry, v.CarryWood = 0, 100, 0, 0
				v.Shift = &sim.ShiftState{Do: "woodcutter"}
				for tile, n := (v.Y-1)*64+v.X, 0; n < 2; tile, n = tile+2, n+1 {
					doc.Tiles[tile], doc.Stumps[tile] = sim.Tree, 100000
				}
			}
		}
		w = load(t, doc)
		w.SetBrain(nil)
		ticks(w, 40)
		after := w.Snapshot()
		return len(after.Stumps) - 2, 2 - len(after.Saplings), after.Villagers[0].Person.Work[3], after.Villagers[0].Shift.Failed
	}
	if chopped, bare, learned, failed := run(10000, 1); chopped != 0 || bare != 0 || learned == 0 || failed != "woodcutter" {
		t.Errorf("full store: %d trees felled, %d stumps bare, %d learned, out of work as %q", chopped, bare, learned, failed)
	}
	if chopped, _, _, _ := run(0, 1); chopped == 0 {
		t.Error("nobody fells for an empty store")
	}
	if chopped, bare, _, _ := run(10000, 0); chopped == 0 || bare != 2 {
		t.Errorf("without nature: %d trees felled, %d stumps bare", chopped, bare)
	}
}
