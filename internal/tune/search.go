package tune

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"openemergence/internal/sim"
)

// What a change costs in score, so that a few small changes win from many big
// ones: a target of weight 1 in 10 that goes from missed to met is worth 0.1.
const (
	priceChange = 0.01  // for every number that isn't today's
	priceOctave = 0.005 // for every doubling or halving of one
	priceDeath  = 0.1   // when everybody is dead from the first day; tells bad from worse
)

// Plan is how to look for better rules.
type Plan struct {
	Seeds []int64 // the villages to tune on
	Final []int64 // the villages of the final check, played once at the end
	Runs  int     // about how many villages to play for tuning, never more
	Seed  uint64  // of the choices the search makes
}

// search is one Tune under way.
type search struct {
	*Lab
	ctx     context.Context
	plan    Plan
	rng     *rand.Rand
	rungs   [][]Village     // more and more of the villages; the last has them all
	pool    []Setting       // played on the second rung: the parents of new settings
	full    []Setting       // played on all of them
	seen    map[string]bool // settings that climb tried
	dropped map[string]bool // the targets out of reach
	effects []Effect
	today   Result // on the first rung, as the effects are
}

// goal is the weight of each target. Another goal than all of them asks what the
// rules can do for one alone.
type goal func(t *Target) float64

func (s *search) wanted(t *Target) float64 {
	if s.dropped[t.Name] {
		return 0
	}
	return t.Weight
}

// worth is what the search makes as high as it can. The score alone would be
// content with 16 of 20 villages when 80% is asked; the chance that it is met by
// all villages pulls it away from that edge.
func (s *search) worth(set Setting, r Result, g goal) float64 {
	sum, all := 0.0, 0.0
	for _, v := range r.Verdicts {
		w := g(v.Target)
		sum, all = sum+w*(0.7*v.Score+0.3*v.Sure), all+w
	}
	if all > 0 {
		sum /= all
	}
	return sum - priceDeath*(1-r.Lived) - s.price(set)
}

func (l *Lab) price(set Setting) (p float64) {
	for _, name := range names(set) { // in order, or the sum is not the same every time
		p += priceChange + priceOctave*l.far(name, set[name])
	}
	return p
}

// far is how many octaves a value is from today's.
func (l *Lab) far(name string, v int) float64 {
	return math.Abs(l.octaves(name, v) - l.octaves(name, l.rule(name).Value))
}

func (s *search) all() []Village { return s.rungs[len(s.rungs)-1] }

func (s *search) judge(sets []Setting, villages []Village) ([]Result, error) {
	runs, err := s.Runs(s.ctx, sets, villages)
	if err != nil {
		return nil, err
	}
	out := make([]Result, len(sets))
	for i := range sets {
		out[i] = s.Targets.Judge(villages, runs[i])
	}
	return out, nil
}

// isSwitch tells a rule that turns something on from a number.
func isSwitch(r sim.Rule) bool { return r.Min == 0 && r.Max == 1 }

// movable are the rules the search may change.
func (l *Lab) movable() (rules []sim.Rule) {
	for _, r := range l.Rules {
		if _, named := l.Targets.Rules[r.Name]; r.Min < r.Max && (named || !isSwitch(r)) {
			rules = append(rules, r)
		}
	}
	return rules
}

// search gets everything ready for the first round.
func (l *Lab) search(ctx context.Context, p Plan) (*search, error) {
	if len(p.Seeds) < 2 || len(p.Final) == 0 {
		return nil, errors.New("tuning takes at least 2 seeds, and other ones for the final check")
	}
	for _, seed := range p.Final {
		if slices.Contains(p.Seeds, seed) {
			return nil, fmt.Errorf("seed %d is for tuning and for the final check: that proves nothing", seed)
		}
	}
	rules := slices.Clone(l.Rules)
	for i := range rules {
		if r, ok := l.Targets.Rules[rules[i].Name]; ok {
			rules[i].Min, rules[i].Max = r[0], r[1]
		}
	}
	l.Rules, l.Spent, l.asked, l.idle = rules, 0, map[string]bool{}, map[string]bool{}
	s := &search{Lab: l, ctx: ctx, plan: p, rng: rand.New(rand.NewPCG(p.Seed, 2)), seen: map[string]bool{}, dropped: map[string]bool{}}

	// A hopeless setting shows on a few villages of the smallest map. How many is
	// a matter of the budget: moving every rule once may take a third of it.
	few := min(max(2, min(6, p.Runs*3/10/max(1, 2*len(l.movable())))), len(p.Seeds))
	half := max(few, len(p.Seeds)/2)
	first, others := l.Targets.Maps[:1], l.Targets.Maps[1:]
	some := Villages(first, p.Seeds[:few])
	more := append(Villages(first, p.Seeds[:half]), Villages(others, p.Seeds[:few])...)
	s.rungs = [][]Village{some, more, Villages(l.Targets.Maps, p.Seeds)}
	if least := len(s.all()) + 2*len(l.movable())*few + s.raceCost(perRound) + s.finish(nil); p.Runs < least {
		return nil, fmt.Errorf("%d runs are too few to try anything with %d rules and %d villages: it takes %d or more", p.Runs, len(l.movable()), len(s.all()), least)
	}
	return s, nil
}

// race plays the settings on more and more villages and drops the worse ones on
// the way: a quarter gets to the second rung and joins the pool, and the best of
// those plays the rest and joins full, if it can hold its own there.
func (s *search) race(sets []Setting, g goal) error {
	rs, err := s.judge(sets, s.rungs[0])
	if err != nil {
		return err
	}
	sets = s.sorted(sets, rs, g)
	sets = sets[:min(len(sets), max(2, len(sets)/4))]
	_, top, err := s.best(s.pool, s.rungs[1], g)
	if err != nil {
		return err
	}
	if rs, err = s.judge(sets, s.rungs[1]); err != nil {
		return err
	}
	for _, set := range sets {
		s.pool = join(s.pool, set)
	}
	sets, worth, err := s.best(sets, s.rungs[1], g)
	if err != nil || worth < top-0.01 {
		return err
	}
	if _, err = s.judge(sets[:1], s.all()); err == nil {
		s.full = join(s.full, sets[0])
	}
	return err
}

func join(sets []Setting, set Setting) []Setting {
	if slices.ContainsFunc(sets, func(o Setting) bool { return o.String() == set.String() }) {
		return sets
	}
	return append(sets, set)
}

// raceCost is about what a race of n settings plays.
func (s *search) raceCost(n int) int {
	a, b, c := len(s.rungs[0]), len(s.rungs[1]), len(s.rungs[2])
	return n*a + min(n, max(2, n/4))*(b-a) + (c - b)
}

// sorted puts the best first.
func (s *search) sorted(sets []Setting, rs []Result, g goal) []Setting {
	type row struct {
		set   Setting
		worth float64
	}
	rows := make([]row, len(sets))
	for i := range sets {
		rows[i] = row{sets[i], s.worth(sets[i], rs[i], g)}
	}
	slices.SortStableFunc(rows, func(a, b row) int { return cmp.Compare(b.worth, a.worth) })
	out := make([]Setting, len(sets))
	for i := range rows {
		out[i] = rows[i].set
	}
	return out
}

// best puts settings in order of what they are worth on some villages, and says
// what the first is worth.
func (s *search) best(sets []Setting, villages []Village, g goal) ([]Setting, float64, error) {
	rs, err := s.judge(sets, villages)
	if err != nil {
		return nil, 0, err
	}
	top := math.Inf(-1)
	for i := range rs {
		top = max(top, s.worth(sets[i], rs[i], g))
	}
	return s.sorted(sets, rs, g), top, nil
}

// move is one number that was tried alone.
type move struct {
	rule  string
	value int
}

// credits is what each move did for the goal when it was tried alone; only those
// that helped.
func (s *search) credits(g goal) map[move]float64 {
	credit, base := map[move]float64{}, s.worth(nil, s.today, g)
	for _, e := range s.effects {
		for _, m := range e.Moves {
			if d := s.worth(nil, m.Result, g) - base; d > 0.005 {
				credit[move{e.Rule.Name, m.Value}] = d
			}
		}
	}
	return credit
}

const perRound = 16 // settings in a round

// climb looks for better settings until so many runs are spent, or until as many
// rounds as it has patience for brought nothing better. Then it is settled. With
// first it is content with the first setting that meets all the goal is about.
func (s *search) climb(g goal, until, patience int, first bool) (settled bool, err error) {
	credit := s.credits(g)
	helped := byCredit(credit)
	var start []Setting // what helped alone, together
	for n := 2; n <= min(5, len(helped)); n++ {
		set := Setting{}
		for _, m := range helped[:n] {
			set = s.with(set, m.rule, m.value)
		}
		start = append(start, set)
	}
	top, dull := math.Inf(-1), 0
	for round := 1; ; round++ {
		elite, worth, err := s.best(s.full, s.all(), g)
		if err != nil {
			return false, err
		}
		rs, err := s.judge(elite[:1], s.all())
		if err != nil {
			return false, err
		}
		if first && !slices.ContainsFunc(rs[0].Verdicts, func(v Verdict) bool { return g(v.Target) > 0 && !v.Met }) {
			return true, nil
		}
		if worth > top+0.002 {
			top, dull = worth, 0
		} else if dull++; dull >= patience {
			return true, nil
		}
		result, _, err := s.best(s.full, s.all(), s.wanted)
		if err != nil {
			return false, err
		}
		if n := s.raceCost(perRound); s.Spent+n > until || !s.fits(n+s.finish(result[0])) {
			return false, nil
		}
		s.Say("%d of %d runs, best score so far %.2f: %v", s.Spent, s.plan.Runs, rs[0].Score, elite[0])
		var sets []Setting
		add := func(set Setting) {
			if key := set.String(); !s.seen[key] && len(set) > 0 && len(sets) < perRound {
				s.seen[key] = true
				sets = append(sets, set)
			}
		}
		if round == 1 {
			for _, m := range helped[:min(4, len(helped))] {
				add(Setting{m.rule: m.value})
			}
			for _, set := range start {
				add(set)
			}
		}
		parents, _, err := s.best(s.pool, s.rungs[1], g)
		if err != nil {
			return false, err
		}
		from := map[string]Setting{}
		for try := 0; try < 20*perRound; try++ {
			parent, child := s.child(parents, helped, credit)
			if _, ok := from[child.String()]; !ok {
				from[child.String()] = parent
			}
			add(child)
		}
		if len(sets) == 0 {
			return true, nil
		}
		if err := s.race(sets, g); err != nil {
			return false, err
		}
		if err := s.learn(sets, from, credit, g); err != nil {
			return false, err
		}
		helped = byCredit(credit)
	}
}

// learn gives credit to the numbers with which a setting did better than the one
// it was made from, and lets older credit fade: what helps a dying village is of
// no use to one that lives.
func (s *search) learn(sets []Setting, from map[string]Setting, credit map[move]float64, g goal) error {
	for m := range credit {
		if credit[m] *= 0.7; credit[m] < 0.005 {
			delete(credit, m)
		}
	}
	for _, set := range sets {
		parent, ok := from[set.String()]
		if !ok {
			continue
		}
		rs, err := s.judge([]Setting{set, parent}, s.rungs[0])
		if err != nil {
			return err
		}
		var changed []move
		for _, name := range names(set) {
			if set[name] != s.value(parent, name) {
				changed = append(changed, move{name, set[name]})
			}
		}
		if better := s.worth(set, rs[0], g) - s.worth(parent, rs[1], g); better > 0.005 {
			for _, m := range changed {
				credit[m] += better / float64(len(changed))
			}
		}
	}
	return nil
}

// byCredit lists the moves, best first.
func byCredit(credit map[move]float64) (list []move) {
	for m := range credit {
		list = append(list, m)
	}
	slices.SortFunc(list, func(a, b move) int {
		return cmp.Or(cmp.Compare(credit[b], credit[a]), cmp.Compare(a.rule, b.rule), cmp.Compare(a.value, b.value))
	})
	return list
}

// child is a new setting made from a good one: with one change taken back, with
// changes of another one, or with one to three numbers changed. A number that
// helped alone is tried more often, somewhere around where it helped; any other
// rule takes a step, or a leap to anywhere in its range.
func (s *search) child(parents []Setting, helped []move, credit map[move]float64) (parent, set Setting) {
	pick := func() Setting {
		i := 0
		for i < len(parents)-1 && s.rng.IntN(3) > 0 {
			i++
		}
		return parents[i]
	}
	parent = pick()
	set = parent
	switch dice := s.rng.Float64(); {
	case dice < 0.1 && len(set) > 1:
		changed := names(set)
		name := changed[s.rng.IntN(len(changed))]
		return parent, s.with(set, name, s.rule(name).Value)
	case dice < 0.25 && len(parents) > 1:
		other := pick()
		for _, name := range names(other) {
			if s.rng.IntN(2) == 0 {
				set = s.with(set, name, other[name])
			}
		}
		return parent, set
	}
	rules, sum := s.movable(), 0.0
	for _, m := range helped {
		sum += credit[m]
	}
	for n := 1 + s.rng.IntN(3); n > 0; n-- {
		r := rules[s.rng.IntN(len(rules))]
		if s.idle[r.Name] { // it may do something once others have changed, but seldom
			r = rules[s.rng.IntN(len(rules))]
		}
		value := s.value(set, r.Name)
		switch dice := s.rng.Float64(); {
		case sum > 0 && dice < 0.5:
			at, m := s.rng.Float64()*sum, move{}
			for _, m = range helped {
				if at -= credit[m]; at <= 0 {
					break
				}
			}
			r.Name, value = m.rule, s.step(m.rule, m.value, 2*s.rng.Float64()-1)
		case dice < 0.75:
			value = s.step(r.Name, value, 2*s.rng.Float64()-1)
		default:
			value = s.step(r.Name, r.Min, 2*s.halfway(r.Name, r.Min, r.Max)*s.rng.Float64())
		}
		set = s.with(set, r.Name, value)
	}
	return parent, set
}

// prune takes changes back one by one, then half, for as long as that makes the
// best setting better: what a change adds must be worth its price. It goes by the
// second rung, and the end result joins full if anything is left out.
func (s *search) prune() error {
	elite, _, err := s.best(s.full, s.all(), s.wanted)
	if err != nil {
		return err
	}
	set, most := elite[0], s.rungs[1]
	for _, whole := range []bool{true, false} {
		for again := true; again; {
			again = false
			sets := []Setting{set}
			for _, name := range names(set) {
				value := s.rule(name).Value
				if !whole {
					value = s.step(name, set[name], s.halfway(name, set[name], value))
				}
				sets = append(sets, s.with(set, name, value))
			}
			if !s.fits(len(sets)*len(most) + len(s.all())) {
				break
			}
			if sets, _, err = s.best(sets, most, s.wanted); err != nil {
				return err
			}
			if sets[0].String() != set.String() {
				set, again = sets[0], len(sets[0]) > 0
			}
		}
	}
	if set.String() != elite[0].String() {
		if _, err = s.judge([]Setting{set}, s.all()); err == nil {
			s.full = join(s.full, set)
		}
	}
	return err
}

// Shaken is a setting with one of its numbers moved by 20%.
type Shaken struct {
	Rule   string
	Value  int
	Result Result
}

// shaken moves every number that a setting changes by 20% down and up. A 1 or a
// 2 can't move by so little, and a switch not at all.
func (l *Lab) shaken(set Setting) (sets []Setting, list []Shaken) {
	for _, name := range names(set) {
		r := l.rule(name)
		for _, by := range []float64{-0.2, 0.2} {
			if v := max(r.Min, min(r.Max, set[name]+int(math.Round(by*float64(set[name]))))); v != set[name] {
				sets, list = append(sets, l.with(set, name, v)), append(list, Shaken{Rule: name, Value: v})
			}
		}
	}
	return sets, list
}

// shake says how well a setting does with each of its numbers moved by 20%, and
// what it loses by the worst of these. The average would favour changes that do
// nothing.
func (s *search) shake(set Setting) (list []Shaken, own Result, loss float64, err error) {
	sets, list := s.shaken(set)
	rs, err := s.judge(append(sets, set), s.rungs[1])
	if err != nil {
		return nil, Result{}, 0, err
	}
	own = rs[len(sets)]
	for i := range list {
		list[i].Result = rs[i]
		loss = max(loss, s.worth(set, own, s.wanted)-s.worth(set, rs[i], s.wanted))
	}
	return list, own, loss, nil
}

// sturdiest picks one of the three best settings: what it is worth as it is counts
// half, and what it is worth when 20% more or less hits it worst the other half.
// Not all, because today's rules have no number to move: they would win from a
// better setting that at worst falls back to their level.
func (s *search) sturdiest() (Setting, error) {
	elite, _, err := s.best(s.full, s.all(), s.wanted)
	if err != nil {
		return nil, err
	}
	pick, top := elite[0], math.Inf(-1)
	for _, set := range elite[:min(3, len(elite))] {
		if !s.fits(s.shakeCost(set) + max(s.reserve(set), s.reserve(pick))) {
			break
		}
		_, _, loss, err := s.shake(set)
		if err != nil {
			return nil, err
		}
		rs, err := s.judge([]Setting{set}, s.all())
		if err != nil {
			return nil, err
		}
		if worth := s.worth(set, rs[0], s.wanted) - loss/2; worth > top {
			pick, top = set, worth
		}
	}
	return pick, nil
}

// fits reports whether the plan leaves room for n more runs.
func (s *search) fits(n int) bool { return s.Spent+n <= s.plan.Runs }

func (s *search) shakeCost(set Setting) int { return (2*len(set) + 1) * len(s.rungs[1]) }

// reserve is what it takes to say why each change is there.
func (s *search) reserve(set Setting) int { return len(set) * len(s.rungs[1]) }

// finish is about what is still to be done with a setting: take back what can go,
// shake it, and say why the rest is there. The next round may find one with more
// changes, so there is always room for three.
func (s *search) finish(set Setting) int { return 5*max(3, len(set))*len(s.rungs[1]) + len(s.all()) }

// Tune looks for better rules and checks them on villages it never used. The
// report is there with an error as well: it has what was found until then.
func (l *Lab) Tune(ctx context.Context, p Plan) (*Report, error) {
	s, err := l.search(ctx, p)
	if err != nil {
		return nil, err
	}
	r := &Report{Lab: l, Plan: p}
	if err := s.run(r); err != nil {
		if len(s.full) > 0 { // what is known costs nothing
			s.ctx = context.WithoutCancel(ctx)
			if elite, _, e := s.best(s.full, s.all(), s.wanted); e == nil {
				r.Setting = elite[0]
			}
		}
		return r, err
	}
	return r, nil
}

func (s *search) run(r *Report) (err error) {
	r.Few, r.Some = len(s.rungs[0]), len(s.rungs[1])
	part := func(percent int) int { return s.plan.Runs * percent / 100 }

	s.pool, s.full = []Setting{nil}, []Setting{nil}
	s.seen[Setting(nil).String()] = true
	rs, err := s.judge([]Setting{nil}, s.all())
	if err != nil {
		return err
	}
	r.TunedBefore = rs[0]
	s.Say("today's rules score %.2f; moving each of %d rules on %d villages", rs[0].Score, len(s.movable()), len(s.rungs[0]))
	if s.effects, err = s.Effects(s.ctx, s.rungs[0], s.movable(), true); err != nil {
		return err
	}
	r.Effects = s.effects
	for _, e := range s.effects {
		s.idle[e.Rule.Name] = e.Idle
	}
	if rs, err = s.judge([]Setting{nil}, s.rungs[0]); err != nil {
		return err
	}
	s.today = rs[0]

	if _, err = s.climb(s.wanted, part(60), 2, false); err != nil {
		return err
	}
	settled, err := s.outOfReach(part(78))
	if err != nil {
		return err
	}
	// now without what is out of reach, from the best that is known
	if _, err = s.climb(s.wanted, part(78), 4, false); err != nil {
		return err
	}
	if err = s.prune(); err != nil {
		return err
	}
	if r.Setting, err = s.sturdiest(); err != nil {
		return err
	}
	if rs, err = s.judge([]Setting{r.Setting}, s.all()); err != nil {
		return err
	}
	r.TunedAfter = rs[0]
	if s.fits(s.reserve(r.Setting)) {
		var sets []Setting
		for _, name := range names(r.Setting) {
			sets = append(sets, s.with(r.Setting, name, s.rule(name).Value))
		}
		if r.Without, err = s.judge(sets, s.rungs[1]); err != nil {
			return err
		}
	}
	if rs, err = s.judge([]Setting{r.Setting}, s.rungs[1]); err != nil {
		return err
	}
	r.Unshaken = rs[0]
	if s.fits(s.shakeCost(r.Setting)) {
		if r.Shaken, _, _, err = s.shake(r.Setting); err != nil {
			return err
		}
	}
	if r.Missed, err = s.explain(r.TunedAfter, settled); err != nil {
		return err
	}

	r.Runs = s.Spent
	s.Say("%d runs; the final check on %d new villages", s.Spent, len(s.plan.Final)*len(s.Targets.Maps))
	r.Villages = Villages(s.Targets.Maps, s.plan.Final)
	runs, err := s.Runs(s.ctx, []Setting{nil, r.Setting}, r.Villages)
	if err != nil {
		return err
	}
	r.Before, r.After = s.Targets.Judge(r.Villages, runs[0]), s.Targets.Judge(r.Villages, runs[1])
	r.Done = true
	return nil
}

// met reports whether a target is met on every map.
func (r Result) met(t *Target) bool {
	return !slices.ContainsFunc(r.Verdicts, func(v Verdict) bool { return v.Target.Name == t.Name && !v.Met })
}

// Missed is a target that the result doesn't meet. Nearest is the setting that
// comes nearest when nothing else counts. Found: it meets the target, at the cost
// of others. Settled: a search for this target alone got no nearer any more.
// Without either nobody knows.
type Missed struct {
	Target         *Target
	Nearest        Setting
	Found, Settled bool
	Costs          []string // the targets that Nearest misses and the result meets
	Result         Result   // of Nearest
	Tried          int      // settings
}

// alone is the goal of one target.
func alone(t *Target) goal {
	return func(o *Target) float64 {
		if o.Name == t.Name {
			return 1
		}
		return 0
	}
}

// outOfReach takes every target that the best setting misses, and looks for
// rules that meet it whatever happens to the others. One that is settled without
// that is dropped, so that the search doesn't bend the game towards what can't be.
func (s *search) outOfReach(until int) (settled map[string]bool, err error) {
	settled = map[string]bool{}
	for i := range s.Targets.Targets {
		t := &s.Targets.Targets[i]
		elite, _, err := s.best(s.full, s.all(), s.wanted) // the search for another target may have helped
		if err != nil {
			return nil, err
		}
		rs, err := s.judge(elite[:1], s.all())
		if err != nil {
			return nil, err
		}
		if rs[0].met(t) {
			continue
		}
		missed := 0 // it and those after it
		for k := range s.Targets.Targets[i:] {
			if !rs[0].met(&s.Targets.Targets[i+k]) {
				missed++
			}
		}
		s.Say("%q is missed: looking for rules that meet it alone", t.Name)
		if settled[t.Name], err = s.climb(alone(t), s.Spent+(until-s.Spent)/missed, 2, true); err != nil {
			return nil, err
		}
		near, _, err := s.best(s.full, s.all(), alone(t))
		if err != nil {
			return nil, err
		}
		if rs, err = s.judge(near[:1], s.all()); err != nil {
			return nil, err
		}
		s.dropped[t.Name] = settled[t.Name] && !rs[0].met(t)
	}
	return settled, nil
}

// explain says of every target that the result misses why that is.
func (s *search) explain(result Result, settled map[string]bool) (list []Missed, err error) {
	for i := range s.Targets.Targets {
		t := &s.Targets.Targets[i]
		if result.met(t) {
			continue
		}
		near, _, err := s.best(s.full, s.all(), alone(t))
		if err != nil {
			return nil, err
		}
		rs, err := s.judge(near[:1], s.all())
		if err != nil {
			return nil, err
		}
		m := Missed{Target: t, Nearest: near[0], Result: rs[0], Found: rs[0].met(t), Settled: settled[t.Name], Tried: len(s.seen)}
		for k := range s.Targets.Targets {
			if o := &s.Targets.Targets[k]; result.met(o) && !rs[0].met(o) {
				m.Costs = append(m.Costs, o.Name)
			}
		}
		list = append(list, m)
	}
	return list, nil
}
