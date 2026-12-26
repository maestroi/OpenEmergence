package tune

import (
	"context"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
	"time"

	"openemergence/internal/sim"
)

// The proof for Tune, written down before the first line of the search. The
// built-in brain plays 100 days on maps of 64 with testdata/proof.json, five
// targets that the game meets as it is.
//
// Five games are broken on purpose (broken, below). Tune gets the broken rules as
// today's and is not told what was changed. It tunes on seeds 1-20 with at most
// 800 runs; then today's rules and its result play 40 villages that it picks
// itself and that nothing used before.
//
//  1. Repair: in at least four of the five, every target is met on the final
//     villages. Met is what the report calls met, sure or not: the share of
//     villages that the target asks for.
//  2. Better than chance: random search gets the runs that Tune used. It draws
//     settings with 1 to 4 rules changed, each to anywhere in its range, doubling
//     being the same step everywhere as for Tune; every setting plays 10 of the
//     same villages, and the best by the same measure wins. Tune beats it in a
//     case when its score on the final villages is more than 0.01 above the
//     average of three random searches, or within 0.01 with less changed. It
//     has to in at least four of the five.
//  3. It holds: on the final villages the score is at most 10% below that on
//     the tuning villages, in every case. If not, the report says so.
//  4. A target that can't be met: 100 people, where the limit is 60, on top of the
//     five and with the game as it is. The report names that one as out of reach
//     and no other, and since all else is well already, nothing is changed.
//  5. Luck: points 1 and 2 are judged by the search seed 1. Seeds 2 and 3 are
//     run as well and reported.
//  6. The game is the same: state hashes of 20 seeds on both maps, day 30 and day
//     120, equal those of main.
//
// By tests that always run: the same seed and settings give the same report,
// also when the search was stopped and continued; seeds for tuning and for the
// end never overlap; a rule nobody heard of takes part.
//
// Nothing here changes once the search is there. What misses is reported.
//
// Added later: the first version of the search failed. It repaired two of the
// five and called targets out of reach that random search did reach. The search
// was changed after seeing that, so the five above are no fair test of it any
// more, just like villages that were tuned on. So there is one more point:
//
//  7. Five other broken games, drawn at random (freshlyBroken), are played once,
//     when the search is final. The same rules as for the points 1 to 3.
//
// Added later still: point 7 was met (four of five), but the real run on today's
// game then showed a fault. The search threw its best find away, because at 20%
// less it was no better than today's rules. That was put right in sturdiest, so
// the search is another one again:
//
//  8. Points 1 to 3 are run again, and for point 7 the next five games are drawn
//     (TestProofFresh/5 to 9), which nothing used before.
var broken = []struct {
	name  string
	rules Setting
}{
	{"fields give little and berries hardly grow back", Setting{"harvest_food": 1, "berry_regrow_ticks": 144}},
	{"births hardly happen", Setting{"birth_gap_days": 60, "birth_reserve": 100}},
	{"stores hold next to nothing, and no food", Setting{"storehouse_cap": 30, "material_share": 90}},
	{"everybody is tired and carries little", Setting{"bed_energy_per_tick": 1, "energy_routine_at": 60, "carry_cap": 2}},
	{"long hard winters and thin meals", Setting{"winter_days": 20, "winter_fish": 50, "eat_relief": 20}},
}

// proofLab is a lab whose rules of today are the game's own but for the changes.
func proofLab(t *testing.T, changes Setting) *Lab {
	t.Helper()
	if os.Getenv("TUNE_PROOF") == "" {
		t.Skip("TUNE_PROOF=1 runs it")
	}
	data, err := os.ReadFile("testdata/proof.json")
	if err != nil {
		t.Fatal(err)
	}
	rs := sim.NewRuleset()
	for name, v := range changes {
		if err := rs.Set(name, v); err != nil {
			t.Fatal(err)
		}
	}
	jobs, _ := strconv.Atoi(os.Getenv("TUNE_JOBS"))
	l := NewLab(parse(t, string(data)), rs.List(), max(jobs, 1))
	begin := time.Now()
	l.Say = func(format string, a ...any) {
		t.Logf("%v "+format, append([]any{time.Since(begin).Round(time.Second)}, a...)...)
	}
	return l
}

// The start of the proof: the game as it is meets the targets and the broken
// ones don't. Seeds 1-40.
func TestProofStart(t *testing.T) {
	v := seeds(1, 40, 64)
	for i := -1; i < len(broken); i++ {
		name, changes := "the game as it is", Setting(nil)
		if i >= 0 {
			name, changes = broken[i].name, broken[i].rules
		}
		l := proofLab(t, changes)
		runs, err := l.Runs(context.Background(), []Setting{nil}, v)
		if err != nil {
			t.Fatal(err)
		}
		r := l.Targets.Judge(v, runs[0])
		t.Logf("%s: score %.2f\n%s", name, r.Score, r.Text())
		if r.Met() != (i < 0) {
			t.Errorf("%s: met is %v", name, r.Met())
		}
	}
}

const proofRuns = 800

func proofPlan(seed uint64, runs int) Plan {
	p := Plan{Runs: runs, Seed: seed}
	for s := int64(1); s <= 20; s++ {
		p.Seeds = append(p.Seeds, s)
	}
	for s := int64(1); s <= 40; s++ { // others for every search
		p.Final = append(p.Final, 1000*int64(seed)+1_000_000+s)
	}
	return p
}

// randomSearch is point 2: the best of settings drawn at random.
func randomSearch(l *Lab, p Plan) (Setting, error) {
	s, err := l.search(context.Background(), p)
	if err != nil {
		return nil, err
	}
	rng, rules := rand.New(rand.NewPCG(p.Seed, 99)), s.movable()
	sets := []Setting{nil}
	for (len(sets)+1)*10 <= p.Runs {
		set := Setting{}
		for n := 1 + rng.IntN(4); n > 0; n-- {
			r := rules[rng.IntN(len(rules))]
			lo, hi := l.octaves(r.Name, r.Min), l.octaves(r.Name, r.Max)
			set = l.with(set, r.Name, l.step(r.Name, r.Min, rng.Float64()*(hi-lo)))
		}
		sets = append(sets, set)
	}
	v := Villages(l.Targets.Maps, p.Seeds[:10])
	rs, err := s.judge(sets, v)
	if err != nil {
		return nil, err
	}
	return s.sorted(sets, rs, s.wanted)[0], nil
}

func (l *Lab) change(set Setting) (sum float64) {
	for name, v := range set {
		sum += l.far(name, v)
	}
	return sum
}

// Points 1, 2, 3 and 5. TUNE_PROOF=1 is the seed that counts, 2 and 3 are extra.
// Every case says RESULT; count them. The five can run as processes side by side
// (-run TestProofRepair/0), each with TUNE_JOBS villages at a time.
func TestProofRepair(t *testing.T) {
	for i, b := range broken {
		t.Run(strconv.Itoa(i), func(t *testing.T) { repair(t, b.name, b.rules) })
	}
}

// freshlyBroken draws games in which two or three rules, whichever, are at the
// lowest or the highest value they can have, and returns the n-th that misses a
// target by far: a score under 0.8 on seeds 1-20.
func freshlyBroken(t *testing.T, n int) Setting {
	l := proofLab(t, nil)
	rng, rules, v := rand.New(rand.NewPCG(20261225, 7)), l.movable(), seeds(1, 20, 64)
	for {
		set := Setting{}
		for k := 2 + rng.IntN(2); len(set) < k; {
			r := rules[rng.IntN(len(rules))]
			if value := []int{r.Min, r.Max}[rng.IntN(2)]; value != r.Value {
				set[r.Name] = value
			}
		}
		runs, err := l.Runs(context.Background(), []Setting{set}, v)
		if err != nil {
			t.Fatal(err)
		}
		if l.Targets.Judge(v, runs[0]).Score < 0.8 {
			if n--; n < 0 {
				return set
			}
		}
	}
}

// Points 7 (0 to 4) and 8 (5 to 9).
func TestProofFresh(t *testing.T) {
	for i := range 10 {
		t.Run(strconv.Itoa(i), func(t *testing.T) { repair(t, "fresh "+strconv.Itoa(i), freshlyBroken(t, i)) })
	}
}

func repair(t *testing.T, name string, rules Setting) {
	seed, _ := strconv.ParseUint(os.Getenv("TUNE_PROOF"), 10, 64)
	l := proofLab(t, rules)
	p := proofPlan(max(1, seed), proofRuns)
	r, err := l.Tune(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s: broken by %v\n%s", name, rules, r.Text())
	score, change := 0.0, 0.0
	for i := range uint64(3) {
		o := proofLab(t, rules)
		q := p
		q.Runs, q.Seed = r.Runs, p.Seed*10+i
		set, err := randomSearch(o, q)
		if err != nil {
			t.Fatal(err)
		}
		runs, err := o.Runs(context.Background(), []Setting{set}, r.Villages)
		if err != nil {
			t.Fatal(err)
		}
		got := o.Targets.Judge(r.Villages, runs[0])
		t.Logf("RANDOM %s: score %.3f, met %v, %v", name, got.Score, got.Met(), set)
		score, change = score+got.Score/3, change+o.change(set)/3
	}
	won := r.After.Score > score+0.01 || r.After.Score >= score-0.01 && l.change(r.Setting) < change
	t.Logf("RESULT %s: repaired %v, holds %v, better than random %v. Score %.3f (tuning %.3f) with %.1f octaves of change in %d runs, random %.3f with %.1f",
		name, r.After.Met(), r.Holds(), won, r.After.Score, r.TunedAfter.Score, l.change(r.Setting), r.Runs, score, change)
}

// Point 4.
func TestProofImpossible(t *testing.T) {
	l := proofLab(t, nil)
	hundred := 100.0
	l.Targets.Targets = append(l.Targets.Targets, Target{Name: "a hundred people", Measure: "people", Day: 100, From: 100, To: 100, Min: &hundred, Villages: 0.8, Weight: 2})
	r, err := l.Tune(context.Background(), proofPlan(1, proofRuns))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("\n%s", r.Text())
	if len(r.Missed) != 1 || r.Missed[0].Target.Name != "a hundred people" || r.Missed[0].Found || !r.Missed[0].Settled {
		t.Errorf("missed: %+v", r.Missed)
	}
	if len(r.Setting) != 0 {
		t.Errorf("strange numbers: %v", r.Setting)
	}
}
