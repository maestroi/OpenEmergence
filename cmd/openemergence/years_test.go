package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// shortLives is a world in which people live for 48 days or so, after so many
// days: long enough for deaths of old age, cleared graves and children in the
// places of the dead.
func shortLives(t *testing.T, days int) *sim.World {
	t.Helper()
	// Seed 6: with the couple housing fix, seeds 1, 2, 4, 5, 7
	// and 8 have no small child left by day 33 (their children
	// grew up before any other was born), so the day-33 state
	// below is seed 6's — same short lives, same assertions.
	w := sim.NewWorld(6)
	if err := w.SetRule("spread_day", 0); err != nil { // pinning the unspread day's births and deaths
		t.Fatal(err)
	}
	w.SetRule("own_plans", 0)
	if err := w.SetRule("life_days", 48); err != nil {
		t.Fatal(err)
	}
	w.SetBrain(llm.NewStub(6))
	for i := 0; i < days*sim.DayTicks; i++ {
		w.Tick()
	}
	return w
}

func TestYearsState(t *testing.T) {
	w := shortLives(t, 33)
	st := stateOf(w, nil)
	if s := st.Season; s == nil || s.Name != "winter" || s.Text != "winter, day 4 of 10, year 1" {
		t.Errorf("on day 34 the season is %+v", st.Season)
	}
	if st.Village.FoodDays == nil {
		t.Error("the village doesn't say how many days of food it has")
	}
	if n := len(w.Deaths()); n < 5 || st.Village.Deaths != n {
		t.Errorf("the page counts %d deaths, %d people died", st.Village.Deaths, n)
	}
	for _, d := range st.Deaths {
		if d.Age == nil || *d.Age < 12 || *d.Age > 56 {
			t.Errorf("%s died of %s at the age %v", d.Name, d.Cause, d.Age)
		}
	}
	gone, graves, old, children := 0, 0, 0, 0
	for i := range w.Villagers() {
		if w.Gone(i) {
			gone++
		}
	}
	if gone == 0 {
		t.Fatal("no grave was cleared yet, so the test shows nothing")
	}
	if len(st.Villagers) != len(w.Villagers())-gone {
		t.Errorf("the page gets %d people of %d places, %d of them free", len(st.Villagers), len(w.Villagers()), gone)
	}
	for _, v := range st.Villagers {
		if v.Action == "grave" { // the dead don't grow older
			if graves++; v.Age != nil || v.Old {
				t.Errorf("%s is dead and has the age %v, old %t", v.Name, *v.Age, v.Old)
			}
			continue
		}
		if v.Name == "" || v.Age == nil || *v.Age != w.Age(v.ID) || v.Old != w.Old(v.ID) {
			t.Errorf("place %d: %q, age %v, old %t", v.ID, v.Name, v.Age, v.Old)
		}
		if v.Old {
			old++
		}
		if v.IsChild {
			children++
		}
	}
	if old == 0 || children == 0 || graves == 0 {
		t.Errorf("%d old people, %d children and %d graves", old, children, graves)
	}
}

// Without shifts the page gets what it always got.
func TestYearsOffState(t *testing.T) {
	w := sim.NewWorld(1)
	if err := w.SetRule("shifts", 0); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(stateOf(w, nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"season"`, `"age"`, `"old"`, `"food_days"`, `"decline"`} {
		if strings.Contains(string(b), key) {
			t.Errorf("without the rule the state has %s", key)
		}
	}
}

// runWith is what `run` prints with these rules, and its metrics.
func runWith(t *testing.T, ticks, rules string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	file, metrics := filepath.Join(dir, "rules.json"), filepath.Join(dir, "metrics.json")
	if err := os.WriteFile(file, []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if code := runTo(&out, []string{"--ticks", ticks, "--rules", file, "--metrics", metrics}); code != 0 {
		t.Fatalf("run ended with %d", code)
	}
	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), string(b)
}

func TestYearsReport(t *testing.T) {
	out, metrics := runWith(t, "4752", `{"rules":[{"name":"life_days","value":48}]}`) // 33 days
	for _, want := range []string{
		`(?m)^day 1: spring, day 1 of 10, year 1\. 20 people, food for \d+\.\d days, born 0, died 0$`,
		`(?m)^day 31: winter, day 1 of 10, year 1\. \d+ people, food for \d+\.\d days, born \d+, died \d+$`,
		`(?m)^Winter begins: nothing grows for 10 days\.`,
		`(?m)^\S+: died \(old age, \d+ days old`,
		`(?m)^\S+ is grown up and starts to work\.$`,
	} {
		if !regexp.MustCompile(want).MatchString(out) {
			t.Errorf("the report has no line like %s", want)
		}
	}
	for _, want := range []string{`"season": "winter"`, `"year": 1`, `"age": \d+`, `"children": [1-9]`, `"old": [1-9]`, `"couples": [1-9]`} {
		if !regexp.MustCompile(want).MatchString(metrics) {
			t.Errorf("the metrics have no %s", want)
		}
	}
}

// A village that has died out: the last line but two says why.
func TestYearsReportOfTheEnd(t *testing.T) {
	out, _ := runWith(t, "5760", `{"rules":[{"name":"life_days","value":12},{"name":"child_days","value":12}]}`)
	if !regexp.MustCompile(`(?m)^The village died out on day \d+\. .* old age`).MatchString(out) {
		t.Errorf("the report doesn't say why the village died out; it ends with\n%s", out[max(0, len(out)-600):])
	}
}

func TestYearsOffReport(t *testing.T) {
	out, metrics := runWith(t, "2880", `{"rules":[{"name":"shifts","value":0}]}`)
	if regexp.MustCompile(`(?m)^day \d+:`).MatchString(out) || strings.Contains(out, "grown up") {
		t.Error("without the rule the report tells of days or of growing up")
	}
	for _, key := range []string{`"season"`, `"year"`, `"age"`, `"old"`, `"children"`, `"couples"`} {
		if strings.Contains(metrics, key) {
			t.Errorf("without the rule the metrics have %s", key)
		}
	}
}

// A year with a model as brain (a fake server here): nobody is asked more than
// ten times a day, every question about work says what time of the year it is,
// how long until winter, how long the food lasts and how old the villager is,
// and the save replays without the model.
func TestYearsQuestions(t *testing.T) {
	name, gap := regexp.MustCompile(`You are (\S+): `), regexp.MustCompile(`- (\w+): [^\n]*hands missing`)
	tells := map[string]*regexp.Regexp{
		"spring": regexp.MustCompile(`(?s)You are \d+ days old\..*stock food for [\d.]+ days.*It is spring\. Winter comes in \d+ days and lasts 10`),
		"summer": regexp.MustCompile(`(?s)You are \d+ days old\..*stock food for [\d.]+ days.*It is summer\. Winter comes in \d+ days and lasts 10`),
		"autumn": regexp.MustCompile(`(?s)You are \d+ days old\..*stock food for [\d.]+ days.*It is autumn\. Winter comes in \d+ days and lasts 10`),
		"winter": regexp.MustCompile(`(?s)You are \d+ days old\..*stock food for [\d.]+ days.*It is winter for \d+ more days`),
	}
	var mu sync.Mutex
	season, today, silent := "", map[string]int{}, ""
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []struct{ Content string } }
		json.NewDecoder(r.Body).Decode(&body)
		prompt, do := body.Messages[len(body.Messages)-1].Content, "fisher"
		if m := gap.FindStringSubmatch(prompt); m != nil {
			do = m[1]
		}
		if strings.Contains(prompt, "It is evening") {
			do = "company"
		}
		mu.Lock()
		if m := name.FindStringSubmatch(prompt); m != nil {
			today[m[1]]++
		}
		if !tells[season].MatchString(prompt) && silent == "" {
			silent = season + ":\n" + prompt
		}
		mu.Unlock()
		json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": `{"do":"` + do + `","why":"needed"}`}}}})
	}))
	defer srv.Close()
	w := sim.NewWorld(1)
	w.SetRule("own_plans", 0) // the fake server only answers job and evening asks
	w.SetBrain(llm.NewHTTP(srv.URL+"/v1", "m"))
	most, asked, days := 0, 0, 0
	for range 45 {
		for range sim.DayTicks {
			w.Tick()
			mu.Lock()
			season = w.Season().Name
			mu.Unlock()
		}
		mu.Lock()
		for _, n := range today {
			most, asked = max(most, n), asked+n
		}
		days += w.Survivors()
		today = map[string]int{}
		mu.Unlock()
	}
	if silent != "" {
		t.Errorf("a question that doesn't say it all, in %s", silent)
	}
	t.Logf("%d questions, %.1f for a villager on an average day and %d at most; %d people on day 45", asked, float64(asked)/float64(days), most, w.Survivors())
	if most > 10 || asked < 1000 {
		t.Errorf("%d questions, up to %d for one villager on one day; want 10 at most", asked, most)
	}
	if res := sim.ReplaySave(w.Snapshot()); !res.OK {
		t.Errorf("the replay differs at tick %d (%v)", res.DifferTick, res.Err)
	}
}
