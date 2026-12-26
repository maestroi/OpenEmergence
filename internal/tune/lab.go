package tune

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sync"

	"openemergence/internal/sim"
)

// Setting is a set of rules by what is different from today's.
type Setting map[string]int

func (s Setting) String() string {
	text := ""
	for _, name := range names(s) {
		text += fmt.Sprintf(" %s=%d", name, s[name])
	}
	if text == "" {
		return "today's rules"
	}
	return text[1:]
}

// Lab plays villages under other rules and remembers every run.
type Lab struct {
	Targets *Targets
	Rules   []sim.Rule // every rule of the game; Value is today's
	Jobs    int        // villages side by side
	Play    func(ctx context.Context, v Village, rules map[string]int) (Run, error)
	Say     func(format string, args ...any) // progress
	Spent   int                              // the runs asked for, also those that were known

	keep  func(s Setting, v Village, r Run) error // for every run that is played (Remember)
	close func() error
	mu    sync.Mutex
	known map[string]Run
	asked map[string]bool
	idle  map[string]bool // rules that do nothing (Tune)
}

// NewLab is a lab for the real game.
func NewLab(ts *Targets, rules []sim.Rule, jobs int) *Lab {
	l := &Lab{Targets: ts, Rules: rules, Jobs: jobs, known: map[string]Run{}, asked: map[string]bool{}}
	l.Say = func(string, ...any) {}
	l.Play = func(ctx context.Context, v Village, rules map[string]int) (Run, error) {
		p, err := Play(ctx, v, rules, ts.Days)
		if err != nil {
			return Run{}, err
		}
		return ts.Read(p), nil
	}
	return l
}

func (l *Lab) rule(name string) *sim.Rule {
	return &l.Rules[slices.IndexFunc(l.Rules, func(r sim.Rule) bool { return r.Name == name })]
}

func (l *Lab) value(s Setting, name string) int {
	if v, ok := s[name]; ok {
		return v
	}
	return l.rule(name).Value
}

// with is s with one more number changed; back at today's it is no change.
func (l *Lab) with(s Setting, name string, value int) Setting {
	n := Setting{name: value}
	for k, v := range s {
		if k != name {
			n[k] = v
		}
	}
	if value == l.rule(name).Value {
		delete(n, name)
	}
	return n
}

func runKey(s Setting, v Village) string { return s.String() + " " + v.String() }

// Runs plays every setting on every village, except what is known already.
func (l *Lab) Runs(ctx context.Context, settings []Setting, villages []Village) ([][]Run, error) {
	type todo struct {
		key     string
		setting Setting
		village Village
		err     error
	}
	var list []*todo
	keys, queued := make([][]string, len(settings)), map[string]bool{}
	for i, s := range settings {
		plain := Setting{}
		for name, v := range s {
			plain = l.with(plain, name, v)
		}
		for _, v := range villages {
			key := runKey(plain, v)
			keys[i] = append(keys[i], key)
			if !l.asked[key] {
				l.asked[key] = true
				l.Spent++
			}
			if _, ok := l.known[key]; !ok && !queued[key] {
				queued[key] = true
				list = append(list, &todo{key: key, setting: plain, village: v})
			}
		}
	}
	// the big maps first, or the last of them keeps everybody waiting
	slices.SortStableFunc(list, func(a, b *todo) int { return b.village.Size - a.village.Size })
	SideBySide(l.Jobs, len(list), func(i int) {
		t := list[i]
		if t.err = ctx.Err(); t.err != nil {
			return
		}
		rules := map[string]int{}
		for _, r := range l.Rules {
			rules[r.Name] = l.value(t.setting, r.Name)
		}
		var r Run
		if r, t.err = l.Play(ctx, t.village, rules); t.err != nil {
			return
		}
		l.mu.Lock()
		defer l.mu.Unlock()
		l.known[t.key] = r
		if l.keep != nil {
			t.err = l.keep(t.setting, t.village, r)
		}
	})
	for _, t := range list {
		if t.err != nil {
			return nil, t.err
		}
	}
	rows := make([][]Run, len(settings))
	for i := range keys {
		for _, key := range keys[i] {
			rows[i] = append(rows[i], l.known[key])
		}
	}
	return rows, nil
}

// octaves is where a value lies on a scale on which doubling is always one step:
// from 10 to 20 is as far as from 100 to 200. That way no rule needs a word about
// what a big change of it is.
func (l *Lab) octaves(name string, v int) float64 {
	return math.Log2(float64(v + l.zero(name)))
}

func (l *Lab) zero(name string) int { return max(0, 1-l.rule(name).Min) }

// step moves a value by so many octaves within the range of its rule, and by at
// least 1 if the range allows it.
func (l *Lab) step(name string, v int, by float64) int {
	r := l.rule(name)
	n := int(math.Round(math.Exp2(l.octaves(name, v)+by))) - l.zero(name)
	if n == v && by > 0 {
		n++
	} else if n == v && by < 0 {
		n--
	}
	return max(min(v, r.Min), min(max(v, r.Max), n))
}

// halfway is the step from a value to the middle between it and an end of the
// range, 0 when it is at that end.
func (l *Lab) halfway(name string, v, end int) float64 {
	return (l.octaves(name, end) - l.octaves(name, v)) / 2
}
