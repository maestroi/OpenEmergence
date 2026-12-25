package tune

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func plan(runs int) Plan {
	p := Plan{Runs: runs, Seed: 1}
	for s := range int64(20) {
		p.Seeds, p.Final = append(p.Seeds, s+1), append(p.Final, s+1001)
	}
	return p
}

func tuned(t *testing.T, l *Lab, p Plan) *Report {
	t.Helper()
	r, err := l.Tune(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestTuneRepairsWhatIsBrokenAndNoMore(t *testing.T) {
	r := tuned(t, toy(t, 4, 45), plan(600))
	if !r.After.Met() || !r.Holds() {
		t.Errorf("not repaired:\n%s", r.Text())
	}
	if len(r.Setting) != 2 || r.Setting["growth"] == 0 || r.Setting["comfort"] == 0 {
		t.Errorf("two rules were broken, changed: %v", r.Setting)
	}
	for _, want := range []string{"growth", "comfort", "enough people", "What changed", "What got worse", "Which rules matter"} {
		if !strings.Contains(r.Text(), want) {
			t.Errorf("the report has no %q:\n%s", want, r.Text())
		}
	}
}

func TestTuneLeavesAGoodGameAlone(t *testing.T) {
	r := tuned(t, toy(t, 40, 8), plan(500))
	if len(r.Setting) != 0 || !strings.Contains(r.Text(), "Nothing to change") {
		t.Errorf("changed %v:\n%s", r.Setting, r.Text())
	}
}

func withTarget(t *testing.T, l *Lab, target string) *Lab {
	t.Helper()
	_, tg := one(t, target)
	l.Targets.Targets = append(l.Targets.Targets, *tg)
	play := l.Play
	l.Play = func(ctx context.Context, v Village, r map[string]int) (Run, error) {
		run, err := play(ctx, v, r)
		if tg.Measure == "people" {
			run.Values = append(run.Values, run.Values[0])
		} else {
			run.Values = append(run.Values, run.Values[1])
		}
		return run, err
	}
	return l
}

func TestTuneSaysWhatNoNumberCanDo(t *testing.T) {
	l := withTarget(t, toy(t, 40, 8), `{"name": "a big city", "measure": "people", "day": 1, "min": 500}`)
	r := tuned(t, l, plan(800))
	if len(r.Missed) != 1 || r.Missed[0].Target.Name != "a big city" || r.Missed[0].Found || !r.Missed[0].Settled {
		t.Fatalf("missed: %+v", r.Missed)
	}
	if len(r.Setting) != 0 {
		t.Errorf("strange numbers for a target out of reach: %v", r.Setting)
	}
	if text := r.Text(); !strings.Contains(text, "a big city") || !strings.Contains(text, "misses a feature") {
		t.Errorf("the report doesn't say so:\n%s", text)
	}
}

func TestTuneTellsAConflictFromTheImpossible(t *testing.T) {
	// 30 days of food take a growth at which few people are left
	l := withTarget(t, toy(t, 40, 8), `{"name": "a mountain of food", "measure": "food_days", "day": 1, "min": 30, "weight": 0.5}`)
	r := tuned(t, l, plan(800))
	if len(r.Missed) != 1 || r.Missed[0].Target.Name != "a mountain of food" || !r.Missed[0].Found {
		t.Fatalf("missed: %+v", r.Missed)
	}
	if !slices.Contains(r.Missed[0].Costs, "enough people") {
		t.Errorf("it costs: %v", r.Missed[0].Costs)
	}
}

func TestTuneKeepsToTheRangesAndLeavesSwitchesAlone(t *testing.T) {
	l := toy(t, 4, 45)
	l.Targets.Rules = map[string][2]int{"comfort": {45, 45}, "growth": {4, 30}, "moon": {1, 1}}
	var mu sync.Mutex
	play := l.Play
	l.Play = func(ctx context.Context, v Village, r map[string]int) (Run, error) {
		mu.Lock()
		defer mu.Unlock()
		if r["comfort"] != 45 || r["growth"] > 30 || r["moon"] != 1 {
			t.Errorf("played %v", r)
		}
		return play(ctx, v, r)
	}
	tuned(t, l, plan(500))
}

// A number that is far off at the end of its range takes a leap: nothing near it
// is any better.
func TestTuneLeapsOutOfAHole(t *testing.T) {
	l := toy(t, 40, 8)
	l.rule("charm").Value = 100
	play := l.Play
	l.Play = func(ctx context.Context, v Village, r map[string]int) (Run, error) {
		run, err := play(ctx, v, r)
		if r["charm"] > 30 {
			run.Values[0] = 10
		}
		return run, err
	}
	if r := tuned(t, l, plan(500)); !r.After.Met() || len(r.Setting) != 1 {
		t.Errorf("changed %v:\n%s", r.Setting, r.Text())
	}
}

// Out of reach is only said after a search for that target alone got no nearer.
func TestTuneAdmitsThatItDoesNotKnow(t *testing.T) {
	l := withTarget(t, toy(t, 40, 8), `{"name": "a big city", "measure": "people", "day": 1, "min": 500}`)
	r := tuned(t, l, plan(400))
	if len(r.Missed) != 1 || r.Missed[0].Settled || strings.Contains(r.Text(), "misses a feature") || !strings.Contains(r.Text(), "too short") {
		t.Errorf("missed %+v:\n%s", r.Missed, r.Text())
	}
}

func TestASwitchMovesOnlyWhenItIsNamed(t *testing.T) {
	for named, want := range map[bool]bool{false: false, true: true} {
		l := toy(t, 40, 8)
		l.rule("moon").Value = 0 // nobody lives without a moon
		if named {
			l.Targets.Rules = map[string][2]int{"moon": {0, 1}}
		}
		r := tuned(t, l, plan(400))
		if _, moved := r.Setting["moon"]; moved != want {
			t.Errorf("named %v: %v", named, r.Setting)
		}
	}
}

func TestFinalVillagesAreNewAndPlayedOnce(t *testing.T) {
	l, p := toy(t, 4, 45), plan(500)
	var mu sync.Mutex
	last, before := map[string]int{}, 0
	play := l.Play
	l.Play = func(ctx context.Context, v Village, r map[string]int) (Run, error) {
		mu.Lock()
		if v.Seed > 1000 {
			last[runKey(r, v)]++
		} else {
			if before++; len(last) > 0 {
				t.Error("the search went on after the final villages")
			}
		}
		mu.Unlock()
		return play(ctx, v, r)
	}
	r := tuned(t, l, p)
	if len(last) != 40 || before > p.Runs || r.Runs != before {
		t.Errorf("%d final runs, want today's rules and the result on 20 villages; %d runs before, at most %d, reported %d", len(last), before, p.Runs, r.Runs)
	}
	for key, n := range last {
		if n > 1 {
			t.Errorf("%s was played %d times", key, n)
		}
	}
	p.Final[3] = 7
	if _, err := l.Tune(context.Background(), p); err == nil || !strings.Contains(err.Error(), "7") {
		t.Errorf("seed 7 is for tuning and for the end: %v", err)
	}
}

func TestStoppedAndContinuedIsTheSame(t *testing.T) {
	want := tuned(t, toy(t, 4, 45), plan(500)).Text()
	if again := tuned(t, toy(t, 4, 45), plan(500)).Text(); again != want {
		t.Fatalf("the same seed, another report:\n%s\n%s", want, again)
	}
	path := filepath.Join(t.TempDir(), "runs.jsonl")
	played := 0
	for _, stop := range []int{30, 333, 1 << 30} {
		ctx, cancel := context.WithCancel(context.Background())
		l := toy(t, 4, 45)
		if err := l.Remember(path, "the same search"); err != nil {
			t.Fatal(err)
		}
		var mu sync.Mutex
		play := l.Play
		l.Play = func(c context.Context, v Village, r map[string]int) (Run, error) {
			mu.Lock()
			defer mu.Unlock()
			if played++; played >= stop {
				cancel()
			}
			return play(c, v, r)
		}
		r, err := l.Tune(ctx, plan(500))
		if stop < 1<<30 {
			if err == nil || r == nil || !strings.Contains(r.Text(), "Not finished") {
				t.Fatalf("stopped after %d runs: %v", played, err)
			}
		} else if err != nil || r.Text() != want {
			t.Errorf("went on to another end: %v\n%s\nwant\n%s", err, r.Text(), want)
		}
		l.Close()
		cancel()
	}
	l := toy(t, 4, 45)
	if err := l.Remember(path, "another search"); err == nil {
		t.Error("took the runs of another search")
	}
}

func TestAHalfWrittenLineIsForgotten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runs.jsonl")
	l := toy(t, 40, 8)
	if err := l.Remember(path, "x"); err != nil {
		t.Fatal(err)
	}
	a, _ := l.Runs(context.Background(), []Setting{{"growth": 20}}, seeds(1, 3, 64))
	l.Close()
	cutFile(t, path, 10)
	l = toy(t, 40, 8)
	if err := l.Remember(path, "x"); err != nil {
		t.Fatal(err)
	}
	if len(l.known) != 2 {
		t.Errorf("knows %d runs, want 2", len(l.known))
	}
	b, err := l.Runs(context.Background(), []Setting{{"growth": 20}}, seeds(1, 3, 64))
	l.Close()
	if err != nil || a[0][2].Values[0] != b[0][2].Values[0] {
		t.Errorf("%v %v %v", err, a, b)
	}
	l = toy(t, 40, 8)
	if err := l.Remember(path, "x"); err != nil || len(l.known) != 3 {
		t.Errorf("%v, knows %d runs, want 3", err, len(l.known))
	}
	l.Close()
}

// Of two settings that do equally well the one wins that still does when its
// number moves by 20%.
func TestSturdyBeatsBrittle(t *testing.T) {
	l := toy(t, 40, 8)
	l.Play = func(_ context.Context, v Village, r map[string]int) (Run, error) {
		people := 50.0
		if r["luck"] == 40 || r["charm"] >= 25 && r["charm"] <= 60 {
			people = 90
		}
		return Run{Values: []float64{people, 10}, Lived: 1}, nil
	}
	s, err := l.search(context.Background(), plan(1000))
	if err != nil {
		t.Fatal(err)
	}
	brittle, sturdy := Setting{"luck": 40}, Setting{"charm": 40}
	if _, err := l.Runs(context.Background(), []Setting{brittle, sturdy}, s.all()); err != nil {
		t.Fatal(err)
	}
	s.full = []Setting{brittle, sturdy}
	got, err := s.sturdiest()
	if err != nil || got.String() != sturdy.String() {
		t.Errorf("picked %v, %v", got, err)
	}
}

// Today's rules have no number to move by 20%. A better setting that at worst
// falls back to their level must not lose to them for that, nor to a change that
// does nothing. One that kills everybody at 20% less does.
func TestTheWorstOfTwentyPercentIsNoVeto(t *testing.T) {
	for worst, want := range map[float64]string{50: "charm=40", 0: "today's rules"} {
		l := toy(t, 40, 8)
		l.Play = func(_ context.Context, v Village, r map[string]int) (Run, error) {
			switch {
			case r["charm"] >= 38:
				return Run{Values: []float64{90, 10}, Lived: 1}, nil
			case r["charm"] >= 20 && worst == 0:
				return Run{Values: []float64{0, out}, Lived: 0.1}, nil
			}
			return Run{Values: []float64{50, 10}, Lived: 1}, nil
		}
		s, err := l.search(context.Background(), plan(1000))
		if err != nil {
			t.Fatal(err)
		}
		s.full = []Setting{nil, {"luck": 12}, {"charm": 40}}
		if got, err := s.sturdiest(); err != nil || got.String() != want {
			t.Errorf("with %v people at worst it picked %v, %v, want %s", worst, got, err, want)
		}
	}
}

// A target that another setting meets at no cost is no conflict.
func TestTheReportCallsNothingAConflictThatIsNone(t *testing.T) {
	l := toy(t, 40, 8)
	r := tuned(t, l, plan(500))
	r.Missed = []Missed{{Target: &l.Targets.Targets[0], Nearest: Setting{"charm": 40}, Found: true, Result: r.TunedAfter}}
	text := r.Text()
	if strings.Contains(text, "in conflict") || !strings.Contains(text, "misses nothing else") {
		t.Errorf("%s", text)
	}
}

// Even if a target out of reach is what the person wants most, the rules aren't
// bent to get a little nearer to it.
func TestNothingIsBentForATargetOutOfReach(t *testing.T) {
	l := withTarget(t, toy(t, 40, 8), `{"name": "a mountain of food", "measure": "food_days", "day": 1, "min": 100, "weight": 50}`)
	r := tuned(t, l, plan(800))
	if len(r.Missed) != 1 || r.Missed[0].Found || len(r.Setting) != 0 {
		t.Errorf("changed %v, missed %+v", r.Setting, r.Missed)
	}
}

func TestTooFewRunsAreRefused(t *testing.T) {
	if _, err := toy(t, 40, 8).Tune(context.Background(), plan(100)); err == nil || !strings.Contains(err.Error(), "too few") {
		t.Errorf("got %v", err)
	}
}

func TestFewSmallChangesWin(t *testing.T) {
	l := toy(t, 40, 8)
	s, err := l.search(context.Background(), plan(500))
	if err != nil {
		t.Fatal(err)
	}
	same := Result{Score: 1, Sure: 1, Lived: 1}
	order := s.sorted([]Setting{{"growth": 160}, {"growth": 20, "luck": 20}, {"growth": 20}, nil}, []Result{same, same, same, same}, s.wanted)
	if want := "[today's rules growth=20 growth=160 growth=20 luck=20]"; fmt.Sprint(order) != want {
		t.Errorf("got %v, want %v", order, want)
	}
}

// A rule that changes nothing in any village is named. It is still tried now and
// then: here comfort does nothing for as long as nothing grows.
func TestARuleThatDoesNothingForNow(t *testing.T) {
	l := toy(t, 1, 45)
	play := l.Play
	l.Play = func(ctx context.Context, v Village, r map[string]int) (Run, error) {
		if r["growth"] < 15 {
			return Run{Values: []float64{out, out}, State: uint64(v.Seed*1000) + uint64(r["growth"]), Lived: float64(r["growth"]) / 50}, nil
		}
		run, err := play(ctx, v, r)
		run.State = uint64(v.Seed*1_000_000_000) + uint64(r["growth"]*1_000_000+r["comfort"]*1000+r["charm"])
		return run, err
	}
	r := tuned(t, l, plan(700))
	if !r.After.Met() || len(r.Setting) != 2 {
		t.Errorf("changed %v:\n%s", r.Setting, r.Text())
	}
	if text := r.Text(); !strings.Contains(text, "do nothing at all") {
		t.Errorf("the report doesn't name it:\n%s", text)
	}
}

// Whatever the result misses is explained, also when it is no longer the setting
// that the search for missed targets began with.
func TestEveryMissedTargetIsExplained(t *testing.T) {
	l := toy(t, 40, 8)
	s, err := l.search(context.Background(), plan(500))
	if err != nil {
		t.Fatal(err)
	}
	s.full = []Setting{nil, {"growth": 4}, {"growth": 60}}
	rs, err := s.judge([]Setting{{"growth": 4}}, s.all())
	if err != nil {
		t.Fatal(err)
	}
	list, err := s.explain(rs[0], map[string]bool{})
	if err != nil || len(list) != 2 || list[0].Target.Name != "enough people" || !list[0].Found || len(list[0].Nearest) != 0 {
		t.Errorf("%+v, %v", list, err)
	}
}

func TestPruneTakesBackWhatAddsNothing(t *testing.T) {
	l := toy(t, 4, 8)
	s, err := l.search(context.Background(), plan(1000))
	if err != nil {
		t.Fatal(err)
	}
	s.full = []Setting{{"growth": 40, "luck": 80, "charm": 3}}
	s.pool = s.full
	if err := s.prune(); err != nil {
		t.Fatal(err)
	}
	if elite, _, err := s.best(s.full, s.all(), s.wanted); err != nil || len(elite[0]) != 1 || elite[0]["growth"] == 0 {
		t.Errorf("left %v, %v", elite[0], err)
	}
}
