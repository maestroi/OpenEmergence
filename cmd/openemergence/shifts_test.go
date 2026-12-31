package main

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

const thrivingRules = "../../rules/thriving.json"

func thrivingWorld(t *testing.T, seed int64) *sim.World {
	t.Helper()
	w := sim.NewWorld(seed)
	if err := applyRulesFile(thrivingRules, w); err != nil {
		t.Fatal(err)
	}
	return w
}

// Five villages of the committed rules file, 30 days with the built-in brain:
// nobody is lost and every village grows.
func TestThrivingRules(t *testing.T) {
	for seed := int64(1); seed <= 5; seed++ {
		w := thrivingWorld(t, seed)
		w.SetBrain(llm.NewStub(seed))
		stepRun(w, 30*sim.DayTicks, -1, nil)
		perDay := float64(w.AskCounts()["decision"]) / 30 / float64(w.Survivors())
		if w.Survivors() < 25 || len(w.Deaths()) > 1 || w.Births() < 5 || perDay > 3 {
			t.Errorf("seed %d: %d people, %d deaths, %d births, %.1f choices each a day; want 25 or more, at most 1, 5 or more, at most 3",
				seed, w.Survivors(), len(w.Deaths()), w.Births(), perDay)
		}
	}
}

// randomBrain picks any option, whatever the village needs.
type randomBrain struct {
	*llm.Stub
	r *rand.Rand
}

func (b randomBrain) Choose(v sim.ChoiceView) (sim.Choice, error) {
	return sim.Choice{Do: v.Options[b.r.Intn(len(v.Options))], Source: "stub"}, nil
}

// Choices matter: the engine keeps people fed whatever they choose, but twenty
// villages that choose at random end with at most three quarters of the people.
// (Over 100 seeds it is 73%; five are too few to tell that from 75%.) With the
// rule years growth slows down before day 30 and choices tell in the winter.
func TestChoicesMatter(t *testing.T) {
	people := func(random bool, years, days int) (n int) {
		left := make(chan int)
		for seed := int64(1); seed <= 20; seed++ {
			w := thrivingWorld(t, seed)
			if err := w.SetRule("years", years); err != nil {
				t.Fatal(err)
			}
			if err := w.SetRule("town", 0); err != nil { // the comparison pins the world before the town rule (M5)
				t.Fatal(err)
			}
			if err := w.SetRule("nature", 0); err != nil { // and before the nature rule (goal-8 M5)
				t.Fatal(err)
			}
			if err := w.SetRule("people", years); err != nil { // the old world of years 0 is from before people too
				t.Fatal(err)
			}
			if err := w.SetRule("tidy", 0); err != nil { // and from before the rule tidy
				t.Fatal(err)
			}
			w.RulesFromBefore("care")
			if w.SetBrain(llm.NewStub(seed)); random {
				w.SetBrain(randomBrain{llm.NewStub(seed), rand.New(rand.NewSource(seed))})
			}
			go func() {
				stepRun(w, days*sim.DayTicks, -1, nil)
				left <- w.Survivors()
			}()
		}
		for range 20 {
			n += <-left
		}
		return n
	}
	for years, days := range []int{30, 45} {
		if chosen, random := people(false, years, days), people(true, years, days); random*4 > chosen*3 {
			t.Errorf("years %d, day %d: %d people with choices by need, %d with random ones; want at most three quarters", years, days, chosen, random)
		}
	}
}

// A run with shifts prints choices and families, and its save replays.
func TestShiftRunReplays(t *testing.T) {
	dir := t.TempDir()
	save := filepath.Join(dir, "s.json")
	// The thriving rules plus day_talk 0: this run pins the families and
	// choices of the world before day talk.
	raw, err := os.ReadFile(thrivingRules)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Rules []json.RawMessage `json:"rules"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc.Rules = append(doc.Rules, json.RawMessage(`{"name": "day_talk", "value": 0}`))
	rules := filepath.Join(dir, "thriving-day-talk-off.json")
	if b, err := json.Marshal(doc); err != nil {
		t.Fatal(err)
	} else if err := os.WriteFile(rules, b, 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := captureRun(t, "--seed", "3", "--ticks", "1800", "--rules", rules, "--save", save)
	if code != 0 {
		t.Fatalf("run exited %d", code)
	}
	for _, want := range []string{": farmer (the village needs it) (stub)", ": company (the day's work is done) (stub)", " are a couple\n", " have a child: ", "house finished"} {
		if !strings.Contains(out, want) {
			t.Errorf("the run never prints %q", want)
		}
	}
	if n := strings.Count(out, "\n"); n > 1800 {
		t.Errorf("the run prints %d lines for 1800 ticks: every work tick got one", n)
	}
	var buf bytes.Buffer
	if code := replay([]string{save}, &buf); code != 0 || !strings.Contains(buf.String(), "replay ok") {
		t.Errorf("replay exited %d: %s", code, buf.String())
	}
}

// Behind serve the model answers in the background: the clock goes on, the
// answers are applied when they land, one villager can keep the built-in
// brain, and the save still replays.
func TestShiftsBehindServe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []struct{ Content string } }
		json.NewDecoder(r.Body).Decode(&body)
		do := "fisher"
		if strings.Contains(body.Messages[1].Content, "It is evening") {
			do = "company"
		}
		time.Sleep(3 * time.Millisecond)
		json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": `{"do":"` + do + `","why":"as I like"}`}}}})
	}))
	defer srv.Close()
	c := llm.NewHTTP(srv.URL+"/v1", "m")
	c.Parallel = 4
	tracker := newAskTracker()
	w := thrivingWorld(t, 1)
	w.SetRule("own_plans", 0) // the fake server only answers job and evening asks
	panel := newBrainPanel(llm.NewStub(1), c, tracker)
	panel.set("stub", "Mira")
	w.SetBrain(panel)
	thinking := false
	for i := 0; i < 2*sim.DayTicks; i++ {
		w.Tick()
		for _, v := range stateOf(w, tracker).Villagers {
			thinking = thinking || v.Thinking
		}
		time.Sleep(time.Millisecond)
	}
	bySource := map[string]int{}
	for _, d := range w.Decisions() {
		bySource[d.Source]++
		if (d.Villager == "Mira") != (d.Source == "stub") {
			t.Fatalf("%s's choice came from %q", d.Villager, d.Source)
		}
	}
	if bySource["model"] < 60 || bySource["stub"] < 3 || bySource["fallback"] > 0 || !thinking {
		t.Errorf("choices by source %v, thinking seen %v; want about 76 from the model, 4 built-in, no fallback", bySource, thinking)
	}
	if res := sim.ReplaySave(w.Snapshot()); !res.OK {
		t.Errorf("replay differs at tick %d (%v)", res.DifferTick, res.Err)
	}
}

// Asked in the same minute, villagers still spread over the work: each prompt
// counts what the others who are still thinking will probably do. Without it
// everybody read "nobody farms" and became a farmer.
func TestAskedTogetherTheySpread(t *testing.T) {
	missing := regexp.MustCompile(`- (\w+): [^\n]*hands missing`)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []struct{ Content string } }
		json.NewDecoder(r.Body).Decode(&body)
		do := "fisher"
		if m := missing.FindStringSubmatch(body.Messages[1].Content); m != nil {
			do = m[1]
		}
		time.Sleep(80 * time.Millisecond) // everybody is asked before the first answer
		json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": `{"do":"` + do + `","why":"needed"}`}}}})
	}))
	defer srv.Close()
	c := llm.NewHTTP(srv.URL+"/v1", "m")
	c.Parallel = 48
	w := thrivingWorld(t, 1)
	w.SetBrain(newBrainPanel(llm.NewStub(1), c, newAskTracker()))
	jobs, asked := map[string]int{}, 0
	for i := 0; i < 90 && asked < 20; i++ {
		w.Tick()
		if i >= 45 {
			time.Sleep(10 * time.Millisecond)
		}
		asked = len(w.Decisions())
	}
	for _, d := range w.Decisions()[:min(20, asked)] {
		jobs[d.Action]++
	}
	if asked < 20 || jobs["farmer"] > 8 || len(jobs) < 3 {
		t.Errorf("%d answers, first jobs %v; want 20, at most 8 farmers for a field of 16 even from a model that takes the first gap, and 3 kinds of work", asked, jobs)
	}
}

// The page gets every villager's living relatives.
func TestStateShowsFamily(t *testing.T) {
	w := thrivingWorld(t, 3)
	w.SetBrain(llm.NewStub(3))
	stepRun(w, 15*sim.DayTicks, -1, nil)
	partners, children := 0, 0
	st := stateOf(w, nil)
	for _, v := range st.Villagers {
		f := strings.Join(v.Family, ", ")
		partners += strings.Count(f, "(partner)")
		children += strings.Count(f, "(child)")
	}
	if partners < 4 || children < 2 {
		t.Errorf("%d partners and %d children on the page after 15 days", partners, children)
	}
	if feed := strings.Join(st.Feed, "\n"); strings.Contains(feed, "couple (") {
		t.Errorf("a new couple reads like an action:\n%s", feed)
	}
}
