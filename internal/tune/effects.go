package tune

import (
	"cmp"
	"context"
	"math"
	"slices"

	"openemergence/internal/sim"
)

// Effect is what one rule does to the targets when it alone is moved, once down
// and once up.
type Effect struct {
	Rule   sim.Rule
	Moves  []Move
	Weight float64 // how much it moves, for the order
	Idle   bool    // every village ended in the very same state: the rule did nothing
}

// Move is one other value of a rule. Clear and Typical go by the verdicts of
// Result; Clear says that chance alone hardly does this.
type Move struct {
	Value  int
	Result Result
	Clear  []bool
}

// Effects moves every one of the rules alone: to about half and double, or with
// far halfway to either end of its range, counted in octaves. The most important
// rules come first.
func (l *Lab) Effects(ctx context.Context, villages []Village, rules []sim.Rule, far bool) ([]Effect, error) {
	settings, es := []Setting{nil}, []Effect{}
	for _, r := range rules {
		e := Effect{Rule: r}
		down, up := -1.0, 1.0
		if far {
			down, up = l.halfway(r.Name, r.Value, r.Min), l.halfway(r.Name, r.Value, r.Max)
		}
		for _, by := range []float64{down, up} {
			if v := l.step(r.Name, r.Value, by); v != r.Value {
				settings = append(settings, Setting{r.Name: v})
				e.Moves = append(e.Moves, Move{Value: v})
			}
		}
		es = append(es, e)
	}
	runs, err := l.Runs(ctx, settings, villages)
	if err != nil {
		return nil, err
	}
	today, k := l.Targets.Judge(villages, runs[0]), 1
	for i := range es {
		es[i].Idle = len(es[i].Moves) > 0
		for j := range es[i].Moves {
			m := &es[i].Moves[j]
			for n, r := range runs[k] {
				if r.State == 0 || r.State != runs[0][n].State {
					es[i].Idle = false
				}
			}
			m.Result = l.Targets.Judge(villages, runs[k])
			k++
			for q, v := range m.Result.Verdicts {
				by, clear := v.moved(today.Verdicts[q])
				if m.Clear = append(m.Clear, clear); clear {
					es[i].Weight += v.Target.Weight * by
				}
			}
		}
	}
	slices.SortStableFunc(es, func(a, b Effect) int { return cmp.Compare(b.Weight, a.Weight) })
	return es, nil
}

// moved compares a verdict with that of the same villages under other rules: by
// how much of the range the values moved, 1 at most, and whether that is clear.
func (v Verdict) moved(old Verdict) (by float64, clear bool) {
	t := v.Target
	width := 1.0
	switch {
	case t.Min != nil && t.Max != nil:
		width = *t.Max - *t.Min
	case t.Min != nil:
		width = *t.Min
	default:
		width = *t.Max
	}
	if t.Spread { // both intervals say where it would be 9 times in 10
		return min(1, math.Abs(v.Value-old.Value)/max(width, 0.5)), v.Lo > old.Hi || v.Hi < old.Lo
	}
	n, sum, squares := float64(len(v.Villages)), 0.0, 0.0
	for i := range v.Villages {
		d := max(0, v.Villages[i]) - max(0, old.Villages[i]) // the same village: only the rules differ
		sum, squares = sum+d, squares+d*d
	}
	mean := sum / n
	by = min(1, math.Abs(mean)/max(width, 0.5))
	if n < 3 || mean == 0 {
		return by, false
	}
	// Student's t. There are hundreds of these comparisons, so this lets only 1 in
	// 200 through by chance; the line fits the table of t for that to 1%.
	noise := math.Sqrt(max(0, squares/n-mean*mean) / (n - 1))
	return by, math.Abs(mean) > noise*(2.8+6.5/max(0.4, n-2.6))
}
