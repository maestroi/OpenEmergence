package tune

import (
	"math"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func parse(t *testing.T, doc string) *Targets {
	t.Helper()
	ts, err := Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func one(t *testing.T, target string) (*Targets, *Target) {
	t.Helper()
	ts := parse(t, `{"days": 60, "maps": [64], "targets": [`+target+`]}`)
	return ts, &ts.Targets[0]
}

func TestParseNamesWhatIsWrong(t *testing.T) {
	ok := `{"name": "a", "measure": "people", "day": 10, "min": 1}`
	for doc, want := range map[string]string{
		`{"days": 10, "maps": [64], "targets": []}`:                                                                       "no targets",
		`{"days": 10, "maps": [65], "targets": [` + ok + `]}`:                                                             "65",
		`{"days": 9, "maps": [64], "targets": [` + ok + `]}`:                                                              "day 10",
		`{"days": 10, "maps": [64], "targetz": []}`:                                                                       "targetz",
		`{"days": 10, "maps": [64], "targets": [` + ok + `], "rules": {"no_rule": [1, 2]}}`:                               "no_rule",
		`{"days": 10, "maps": [64], "targets": [` + ok + `], "rules": {"carry_cap": [1, 200]}}`:                           "1..50",
		`{"days": 10, "maps": [64], "targets": [{"name": "a", "measure": "luck", "min": 1}]}`:                             "luck",
		`{"days": 10, "maps": [64], "targets": [{"name": "a", "measure": "jobs.wizard", "min": 1}]}`:                      "jobs.wizard",
		`{"days": 10, "maps": [64], "targets": [{"name": "a", "measure": "stage_day.moon base", "min": 1}]}`:              "moon base",
		`{"days": 10, "maps": [64], "targets": [{"name": "a", "measure": "people", "day": 5}]}`:                           "min or max",
		`{"days": 10, "maps": [64], "targets": [{"name": "a", "measure": "people", "day": 5, "min": 3, "max": 2}]}`:       "min",
		`{"days": 10, "maps": [64], "targets": [{"name": "a", "measure": "people", "at": "noon", "min": 3}]}`:             "noon",
		`{"days": 10, "maps": [64], "targets": [{"name": "a", "measure": "people", "day": 5, "min": 3, "villages": 80}]}`: "villages",
		`{"days": 10, "maps": [64], "targets": [` + ok + `,` + ok + `]}`:                                                  "twice",
	} {
		if _, err := Parse([]byte(doc)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\n got %v, want an error with %q", doc, err, want)
		}
	}
}

// aVillage lives 60 days: 10 days of each season, winter from day 31.
func aVillage() *Played {
	p := &Played{Stages: map[string]int{"wooden camp": 1, "stone village": 44}}
	for i := range 60 {
		names := []string{"spring", "summer", "autumn", "winter"}
		p.Days = append(p.Days, sim.DayStat{
			Day: i, Population: 20 + i, FoodDays: 10 * i, Births: 1,
			Season: sim.Season{Name: names[i/10%4], Day: i%10 + 1, Of: 10},
			Jobs:   map[string]int{"fisher": 10, "farmer": 9, "builder": 1, "hauler": 0, "none": 30},
			Deaths: []sim.Death{{Cause: "starved"}, {Cause: "old age"}},
			Stock:  sim.Village{Wood: 7},
		})
	}
	return p
}

func TestValueReadsWhatTheTargetAsks(t *testing.T) {
	for target, want := range map[string]float64{
		`{"name": "a", "measure": "people", "day": 1, "min": 1}`:                       20,
		`{"name": "a", "measure": "people", "day": 60, "min": 1}`:                      79,
		`{"name": "a", "measure": "people", "from": 11, "to": 13, "min": 1}`:           31,
		`{"name": "a", "measure": "people", "min": 1}`:                                 49.5, // all days
		`{"name": "a", "measure": "food_days", "at": "last day of winter", "min": 1}`:  39,
		`{"name": "a", "measure": "food_days", "at": "first day of spring", "min": 1}`: 20, // days 0 and 40
		`{"name": "a", "measure": "births", "min": 1}`:                                 60, // counts add up
		`{"name": "a", "measure": "starved", "from": 1, "to": 10, "min": 1}`:           10,
		`{"name": "a", "measure": "deaths", "from": 1, "to": 10, "min": 1}`:            20,
		`{"name": "a", "measure": "jobs", "day": 1, "min": 1}`:                         3, // the builder is 1 of 20 at work
		`{"name": "a", "measure": "jobs.farmer", "day": 1, "min": 1}`:                  9,
		`{"name": "a", "measure": "stock.wood", "day": 1, "min": 1}`:                   7,
		`{"name": "a", "measure": "stage_day.stone village", "min": 1}`:                44,
	} {
		ts, tg := one(t, target)
		if got, ok := tg.value(aVillage(), ts.Days); !ok || math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: got %v %v, want %v", target, got, ok, want)
		}
	}
}

func TestAStageThatNeverCameIsLate(t *testing.T) {
	ts, tg := one(t, `{"name": "a", "measure": "stage_day.stone village", "min": 40, "max": 50}`)
	p := aVillage()
	delete(p.Stages, "stone village")
	if v, ok := tg.value(p, ts.Days); !ok || v != 61 {
		t.Errorf("got %v %v, want the day after the last", v, ok)
	}
}

// A village that died out can't be right about its people or its food, only
// about what was over and done.
func TestADeadVillageIsOutOfRange(t *testing.T) {
	p := aVillage()
	p.Days = p.Days[:50]
	p.Days[49].Population = 0
	for target, want := range map[string]bool{
		`{"name": "a", "measure": "people", "day": 60, "max": 90}`:                     false,
		`{"name": "a", "measure": "people", "day": 45, "max": 90}`:                     true,
		`{"name": "a", "measure": "food_days", "at": "last day of winter", "max": 90}`: false,
		`{"name": "a", "measure": "stage_day.stone village", "max": 50}`:               true,
		`{"name": "a", "measure": "starved", "max": 50}`:                               true,
	} {
		ts, tg := one(t, target)
		if v, ok := tg.value(p, ts.Days); ok != want {
			t.Errorf("%s: got %v %v, want %v", target, v, ok, want)
		}
	}
}

func some(v ...float64) []float64 { return v }

func TestScoreIsOneExactlyWhenTheTargetIsMet(t *testing.T) {
	_, tg := one(t, `{"name": "a", "measure": "people", "day": 1, "min": 10, "max": 20, "villages": 0.75}`)
	met := tg.judge(some(10, 15, 20, 500))
	if met.Score != 1 || !met.Met || met.In != 3 || met.Of != 4 {
		t.Errorf("3 of 4 are within, 0.75 are asked: %+v", met)
	}
	near, far, none := tg.judge(some(15, 15, 21, 21)), tg.judge(some(15, 15, 60, 60)), tg.judge(some(15, 15, out, out))
	if near.Met || near.Score >= 1 || near.Score <= far.Score || far.Score <= none.Score || none.Score <= 0 {
		t.Errorf("the nearer to the range the better: %v %v %v", near.Score, far.Score, none.Score)
	}
}

func TestSpreadComparesTheLiving(t *testing.T) {
	_, tg := one(t, `{"name": "a", "measure": "people", "day": 1, "spread": true, "min": 8}`)
	alike := tg.judge(some(50, 51, 52, 51, 50, out, out))
	if alike.Met || alike.Value > 2 {
		t.Errorf("villages that died out don't make the others differ: %+v", alike)
	}
	if v := tg.judge(some(20, 30, 40, 50, 60)); !v.Met || v.Value != 32 {
		t.Errorf("the middle 80%% of 20..60 lie 32 apart: %+v", v)
	}
	if v := tg.judge(some(out, out)); v.Met || v.Score >= 0.5 {
		t.Errorf("nobody lives: %+v", v)
	}
}

func TestSureGrowsWithTheNumberOfVillages(t *testing.T) {
	_, tg := one(t, `{"name": "a", "measure": "people", "day": 1, "min": 1, "villages": 0.9}`)
	of := func(in, all int) float64 {
		v := make([]float64, all)
		for i := range v {
			if i >= in {
				v[i] = out
			} else {
				v[i] = 5
			}
		}
		return tg.judge(v).Sure
	}
	if got := of(20, 20); math.Abs(got-(1-math.Pow(0.9, 21))) > 1e-9 {
		t.Errorf("20 of 20: %v", got)
	}
	if a, b, c := of(5, 5), of(20, 20), of(60, 60); !(a < 0.5 && a < b && b < c && c > 0.99) {
		t.Errorf("5, 20 and 60 good villages: %v %v %v", a, b, c)
	}
	if got := of(10, 20); got > 0.001 {
		t.Errorf("10 of 20 is surely not 90%%: %v", got)
	}
	r := tg.judge(append(make([]float64, 0), 5, 5, 5, 5, 5, 5, 5, 5, 5, out))
	if !(r.Lo > 0.5 && r.Lo < 0.9 && r.Hi > 0.9 && r.Hi < 1) {
		t.Errorf("9 of 10 can be anything from 60 to 98%%: %+v", r)
	}
}

func TestScoreOfAllTargetsUsesWeightsAndEveryMap(t *testing.T) {
	ts := parse(t, `{"days": 10, "maps": [64, 128], "targets": [
		{"name": "a", "measure": "people", "day": 1, "min": 1, "villages": 1, "weight": 3},
		{"name": "b", "measure": "people", "day": 2, "min": 1, "villages": 1}]}`)
	v := []Village{{1, 64}, {1, 128}}
	good, bad := Run{Values: some(1, 1), Lived: 1}, Run{Values: some(out, 1), Lived: 1}
	if s := ts.Judge(v, []Run{good, good}); s.Score != 1 || !s.Met() {
		t.Errorf("all is well: %+v", s)
	}
	if s := ts.Judge(v, []Run{good, bad}); math.Abs(s.Score-(1-3.0/8)) > 1e-9 || s.Met() {
		t.Errorf("target a, 3 of the 4 weights, fails on one of two maps: %+v", s.Score)
	}
}
