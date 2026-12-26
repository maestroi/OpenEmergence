// Package tune balances the game by itself. A person writes down in a file what
// a good game is (Targets); Judge says how far villages are from that, and how
// sure that is with so many villages; Effects says which rules move what; and
// Tune looks for better numbers and proves them on villages it never used.
//
// Nothing here knows a rule by name: the rules come from sim's registry, so a
// new rule takes part from the day it is there.
package tune

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"openemergence/internal/sim"
)

// Targets is what a person wants of the game.
type Targets struct {
	Days    int      `json:"days"` // how long every village plays
	Maps    []int    `json:"maps"` // on which maps; a target has to be met on each
	Targets []Target `json:"targets"`
	// Rules narrows the range in which Tune may move a rule. The same number
	// twice holds the rule there. A switch (0 off, 1 on) is moved only when it
	// is named here.
	Rules map[string][2]int `json:"rules"`
}

// Target is one wish: the share Villages of all villages has Measure within Min
// and Max. With Spread it is about the villages together: that is how far apart
// the middle 80% of those that live are.
//
// Measure is taken on one Day, on the days From to To, or At "last day of
// winter" (any season, first or last). Without these it is the whole run. Of
// several days it is the average; births, deaths and starved add up.
type Target struct {
	Name     string   `json:"name"`
	Measure  string   `json:"measure"`
	Day      int      `json:"day"`
	From     int      `json:"from"`
	To       int      `json:"to"`
	At       string   `json:"at"`
	Min      *float64 `json:"min"`
	Max      *float64 `json:"max"`
	Villages float64  `json:"villages"` // 0.8 when it isn't given
	Spread   bool     `json:"spread"`
	Weight   float64  `json:"weight"` // 1 when it isn't given

	first  bool // At, taken apart
	season string
	never  float64 // the value of a stage that never came: the day after the last
}

// out is the value of a village that can't be right about a target any more.
// Every real value is 0 or more.
const out = -1.0

// Run is what one village did, as far as the targets ask: a value for each, or
// out, and the part of the days on which anybody lived. State is the hash of the
// village at the end: the same one under other rules means that they did nothing.
type Run struct {
	Values []float64 `json:"v"`
	Lived  float64   `json:"lived"`
	State  uint64    `json:"state"`
}

// Played is one village after its last day. One that died out has fewer days.
type Played struct {
	Days   []sim.DayStat
	Stages map[string]int // the day on which it reached each stage, from 1
	State  uint64
}

const stageDay = "stage_day."

// measures are the numbers of one day that need some working out. The counts of
// the day's row can be asked for directly: jobs.fisher, buildings.house,
// stock.stone, actions.eat, whatever the game has.
var measures = map[string]func(d *sim.DayStat) float64{
	"people":    func(d *sim.DayStat) float64 { return float64(d.Population) },
	"food_days": func(d *sim.DayStat) float64 { return float64(d.FoodDays) / 10 },
	"jobs":      jobsDone,
	"children":  func(d *sim.DayStat) float64 { return float64(d.Children) },
	"old":       func(d *sim.DayStat) float64 { return float64(d.Old) },
	"couples":   func(d *sim.DayStat) float64 { return float64(d.Couples) },
	"walked":    func(d *sim.DayStat) float64 { return float64(d.Walked) / float64(max(1, d.Population)) },
	"births":    func(d *sim.DayStat) float64 { return float64(d.Births) },
	"deaths":    func(d *sim.DayStat) float64 { return float64(len(d.Deaths)) },
	"starved":   starved,
}

var addUp = map[string]bool{"births": true, "deaths": true, "starved": true}

// jobsDone is the number of jobs that at least one in twenty of those who work
// have.
func jobsDone(d *sim.DayStat) (n float64) {
	all := 0
	for job, people := range d.Jobs {
		if job != "none" {
			all += people
		}
	}
	for job, people := range d.Jobs {
		if job != "none" && people > 0 && 20*people >= all {
			n++
		}
	}
	return n
}

func starved(d *sim.DayStat) (n float64) {
	for _, x := range d.Deaths {
		if x.Cause == "starved" {
			n++
		}
	}
	return n
}

// ofDay reads one measure of a day; false when the game has no such number.
func ofDay(d *sim.DayStat, measure string) (float64, bool) {
	if f := measures[measure]; f != nil {
		return f(d), true
	}
	group, name, _ := strings.Cut(measure, ".")
	stock := map[string]int{"food": d.Stock.Food, "wood": d.Stock.Wood, "stone": d.Stock.Stone, "fish": d.Stock.Fish}
	n, ok := map[string]map[string]int{"jobs": d.Jobs, "buildings": d.Buildings, "actions": d.Actions, "stock": stock}[group][name]
	return float64(n), ok
}

// names are the keys of a map in order: a map alone has a new order every time.
func names[V any](m map[string]V) (out []string) {
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Parse reads a targets file and says what is wrong with it.
func Parse(data []byte) (*Targets, error) {
	ts := &Targets{}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(ts); err != nil {
		return nil, err
	}
	if ts.Days < 1 {
		return nil, errors.New("days: at least 1")
	}
	if len(ts.Maps) == 0 {
		return nil, errors.New("maps: name at least one map size")
	}
	for _, size := range ts.Maps {
		if err := sim.CheckMapSize(size); err != nil {
			return nil, err
		}
	}
	slices.Sort(ts.Maps) // the small ones are the quick ones
	ts.Maps = slices.Compact(ts.Maps)
	if len(ts.Targets) == 0 {
		return nil, errors.New("no targets")
	}
	w := sim.NewWorld(1) // knows every job, building and action there is
	w.Tick()
	day := w.DayStats()[0]
	seen := map[string]bool{}
	for i := range ts.Targets {
		t := &ts.Targets[i]
		if t.Name == "" {
			t.Name = t.Measure
		}
		if err := t.check(ts.Days, &day); err != nil {
			return nil, fmt.Errorf("target %q: %v", t.Name, err)
		}
		if seen[t.Name] {
			return nil, fmt.Errorf("target %q is there twice", t.Name)
		}
		seen[t.Name] = true
	}
	for name, r := range ts.Rules {
		rs := sim.NewRuleset()
		if r[0] > r[1] {
			return nil, fmt.Errorf("rules: %s: %d is more than %d", name, r[0], r[1])
		}
		for _, v := range r {
			if err := rs.Set(name, v); err != nil {
				return nil, fmt.Errorf("rules: %v", err)
			}
		}
	}
	return ts, nil
}

func (t *Target) check(days int, day *sim.DayStat) error {
	if stage, ok := strings.CutPrefix(t.Measure, stageDay); ok {
		if !slices.Contains(sim.StageNames(), stage) {
			return fmt.Errorf("no stage %q, there are: %s", stage, strings.Join(sim.StageNames(), ", "))
		}
	} else if _, ok := ofDay(day, t.Measure); !ok {
		return fmt.Errorf("no measure %q, there are: %s, %s<stage>, jobs.<job>, buildings.<kind>, stock.<goods>, actions.<action>",
			t.Measure, strings.Join(names(measures), ", "), stageDay)
	}
	if t.Min == nil && t.Max == nil {
		return errors.New("give it a min or max")
	}
	if t.Min != nil && t.Max != nil && *t.Min > *t.Max {
		return errors.New("min is more than max")
	}
	t.never = float64(days + 1)
	if t.Villages == 0 {
		t.Villages = 0.8
	}
	if t.Villages < 0 || t.Villages > 1 {
		return errors.New("villages is a share, from 0 to 1")
	}
	if t.Weight == 0 {
		t.Weight = 1
	}
	if t.Weight < 0 {
		return errors.New("weight is more than 0")
	}
	if t.Day != 0 {
		t.From, t.To = t.Day, t.Day
	}
	if t.From == 0 {
		t.From = 1
	}
	if t.To == 0 {
		t.To = days
	}
	if t.From < 1 || t.To > days || t.From > t.To {
		return fmt.Errorf("day %d to day %d is not within the %d days of the run", t.From, t.To, days)
	}
	if t.At != "" {
		which, season, _ := strings.Cut(t.At, " day of ")
		if t.first, t.season = which == "first", season; season == "" || !t.first && which != "last" {
			return fmt.Errorf("at %q: write \"first day of spring\" or \"last day of winter\"", t.At)
		}
	}
	return nil
}

// value reads from a village what the target asks. It is false when the village
// can't be right about it: it died out before the days in question were over, or
// there was no such day.
func (t *Target) value(p *Played, days int) (float64, bool) {
	if stage, ok := strings.CutPrefix(t.Measure, stageDay); ok {
		if day, ok := p.Stages[stage]; ok {
			return float64(day), true
		}
		return t.never, true
	}
	lived := 0
	for lived < len(p.Days) && p.Days[lived].Population > 0 {
		lived++
	}
	if t.To > lived && !addUp[t.Measure] {
		return out, false
	}
	sum, n := 0.0, 0
	for i := t.From - 1; i < min(t.To, len(p.Days)); i++ {
		d := &p.Days[i]
		if t.At != "" && (d.Season.Name != t.season || t.first && d.Season.Day != 1 || !t.first && d.Season.Day != d.Season.Of) {
			continue
		}
		v, _ := ofDay(d, t.Measure)
		sum, n = sum+v, n+1
	}
	if n == 0 {
		return out, false
	}
	if !addUp[t.Measure] {
		sum /= float64(n)
	}
	return sum, true
}

// Read is all the targets want to know of a village.
func (ts *Targets) Read(p *Played) Run {
	r := Run{State: p.State}
	for i := range ts.Targets {
		v, _ := ts.Targets[i].value(p, ts.Days)
		r.Values = append(r.Values, v)
	}
	for _, d := range p.Days {
		if d.Population > 0 {
			r.Lived += 1 / float64(ts.Days)
		}
	}
	return r
}

// near is 1 for a value within the range. Outside it falls with the distance and
// never gets to 0, so that of two bad villages the better one can be told.
func (t *Target) near(v float64) float64 {
	off, width := 0.0, 0.0
	switch {
	case t.Min != nil && v < *t.Min:
		off = *t.Min - v
	case t.Max != nil && v > *t.Max:
		off = v - *t.Max
	}
	if v == out {
		return 0
	}
	if off == 0 {
		return 1
	}
	if t.Min != nil && t.Max != nil {
		width = (*t.Max - *t.Min) / 2
	} else if t.Min != nil {
		width = *t.Min / 2
	} else {
		width = *t.Max / 2
	}
	return 1 / (1 + off/max(width, 0.5))
}

// Verdict is how a group of villages does on one target.
type Verdict struct {
	Target   *Target
	Map      int
	In, Of   int     // villages within the range
	Value    float64 // the share within the range, or the spread
	Lo, Hi   float64 // where Value would be with all the villages there are, 9 times in 10
	Typical  float64 // the village in the middle; out when all died out
	Met      bool
	Score    float64 // 1 exactly when it is met
	Sure     float64 // the chance that it is met with all the villages there are
	Villages []float64
}

func (t *Target) judge(values []float64) Verdict {
	v := Verdict{Target: t, Of: len(values), Typical: out, Villages: values}
	var living []float64
	near := 0.0
	for _, x := range values {
		if x != out {
			living = append(living, x)
		}
		if n := t.near(x); n == 1 {
			v.In++
		} else {
			near += n
		}
	}
	slices.Sort(living)
	if len(living) > 0 {
		v.Typical = quantile(living, 0.5)
	}
	if t.Spread {
		v.Value = quantile(living, 0.9) - quantile(living, 0.1)
		v.Score = t.near(v.Value)
		v.Met = v.Score == 1
		v.Sure, v.Lo, v.Hi = t.resample(living)
		return v
	}
	v.Value = float64(v.In) / float64(max(1, v.Of))
	if v.Met = v.Value >= t.Villages-1e-9; v.Met {
		v.Score = 1
	} else {
		v.Score = (v.Value + (t.Villages-v.Value)*near/float64(v.Of-v.In)/2) / t.Villages
	}
	v.Sure = atLeast(t.Villages, v.In, v.Of)
	v.Lo, v.Hi = shareWith(0.95, v.In, v.Of), shareWith(0.05, v.In, v.Of)
	return v
}

// quantile reads sorted values, between two of them where it has to.
func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	at := q * float64(len(sorted)-1)
	i := min(int(at), max(0, len(sorted)-2))
	if len(sorted) == 1 {
		return sorted[0]
	}
	return sorted[i] + (at-float64(i))*(sorted[i+1]-sorted[i])
}

// atLeast is the chance that share or more of all villages are good when in of
// all were, knowing nothing before (Bayes with a flat prior).
func atLeast(share float64, in, all int) (p float64) {
	if share <= 0 || share >= 1 {
		if share <= 0 {
			return 1
		}
		return 0
	}
	term := math.Pow(1-share, float64(all+1)) // the binomial for 0 of all+1
	for k := 0; k <= in; k++ {
		p += term
		term *= float64(all+1-k) / float64(k+1) * share / (1 - share)
	}
	return min(1, p)
}

// shareWith is the share that all villages reach with chance p.
func shareWith(p float64, in, all int) float64 {
	lo, hi := 0.0, 1.0
	for range 30 {
		if mid := (lo + hi) / 2; atLeast(mid, in, all) > p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

// resample asks how the spread would be with other villages, by drawing from
// those there are again and again.
func (t *Target) resample(living []float64) (sure, lo, hi float64) {
	const times = 200
	if len(living) == 0 {
		return 0, 0, 0
	}
	rng := rand.New(rand.NewPCG(1, 1))
	all, one := make([]float64, times), make([]float64, len(living))
	for i := range all {
		for k := range one {
			one[k] = living[rng.IntN(len(living))]
		}
		slices.Sort(one)
		if all[i] = quantile(one, 0.9) - quantile(one, 0.1); t.near(all[i]) == 1 {
			sure += 1.0 / times
		}
	}
	slices.Sort(all)
	return sure, quantile(all, 0.05), quantile(all, 0.95)
}

// Result is how villages do on all targets, map by map.
type Result struct {
	Score    float64 // the weighted average, 1 when every target is met
	Sure     float64 // the same of the chances
	Lived    float64 // the average part of the days on which anybody lived
	Verdicts []Verdict
}

// Met reports whether every target is met on every map.
func (r Result) Met() bool {
	return !slices.ContainsFunc(r.Verdicts, func(v Verdict) bool { return !v.Met })
}

// Judge puts the runs of the villages together, target by target.
func (ts *Targets) Judge(villages []Village, runs []Run) (r Result) {
	all := 0.0
	for i := range ts.Targets {
		t := &ts.Targets[i]
		for _, size := range ts.Maps {
			var values []float64
			for k, v := range villages {
				if v.Size == size {
					values = append(values, runs[k].Values[i])
				}
			}
			if len(values) == 0 {
				continue
			}
			v := t.judge(values)
			v.Map = size
			r.Verdicts = append(r.Verdicts, v)
			r.Score, r.Sure, all = r.Score+t.Weight*v.Score, r.Sure+t.Weight*v.Sure, all+t.Weight
		}
	}
	for _, x := range runs {
		r.Lived += x.Lived / float64(len(runs))
	}
	if all > 0 {
		r.Score, r.Sure = r.Score/all, r.Sure/all
	}
	return r
}
