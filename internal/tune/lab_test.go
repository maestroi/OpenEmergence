package tune

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"openemergence/internal/sim"
)

// toy is a game of a few rules that nobody ever heard of. People depend on
// growth and comfort, which are best at 40 and 8; luck does nothing at all.
func toy(t *testing.T, growth, comfort int) *Lab {
	t.Helper()
	l := NewLab(parse(t, `{"days": 100, "maps": [64], "targets": [
		{"name": "enough people", "measure": "people", "day": 100, "min": 80, "villages": 0.8},
		{"name": "a full store", "measure": "food_days", "day": 100, "min": 5, "max": 15, "villages": 0.8}]}`), []sim.Rule{
		{Name: "growth", Default: 40, Min: 1, Max: 200, Value: growth},
		{Name: "comfort", Default: 8, Min: 0, Max: 50, Value: comfort},
		{Name: "luck", Default: 10, Min: 1, Max: 100, Value: 10},
		{Name: "charm", Default: 10, Min: 1, Max: 100, Value: 10},
		{Name: "moon", Default: 1, Min: 0, Max: 1, Value: 1},
	}, 4)
	l.Play = func(_ context.Context, v Village, r map[string]int) (Run, error) {
		rng := rand.New(rand.NewPCG(uint64(v.Seed), uint64(r["growth"]*1000+r["comfort"])))
		off := func(name string, best float64) float64 {
			x := l.octaves(name, r[name]) - l.octaves(name, int(best))
			return x * x
		}
		people := 100 - 25*off("growth", 40) - 12*off("comfort", 8) + 6*rng.NormFloat64()
		if r["moon"] == 0 {
			people = 0
		}
		return Run{Values: []float64{max(0, people), float64(r["growth"])/4 + rng.Float64()}, Lived: 1}, nil
	}
	return l
}

func seeds(from, to int64, sizes ...int) (v []Village) {
	for _, size := range sizes {
		for s := from; s <= to; s++ {
			v = append(v, Village{s, size})
		}
	}
	return v
}

func TestRunsKeepsWhatItKnows(t *testing.T) {
	l, n := toy(t, 40, 8), atomic.Int32{}
	play := l.Play
	l.Play = func(ctx context.Context, v Village, r map[string]int) (Run, error) {
		n.Add(1)
		return play(ctx, v, r)
	}
	a, err := l.Runs(context.Background(), []Setting{nil, {"growth": 20}}, seeds(1, 5, 64))
	if err != nil {
		t.Fatal(err)
	}
	// the same numbers as today's written out are the same setting
	b, _ := l.Runs(context.Background(), []Setting{{"growth": 20}, {"growth": 40}}, seeds(1, 7, 64))
	if n.Load() != 14 || l.Spent != 14 {
		t.Errorf("played %d and counted %d, want 14", n.Load(), l.Spent)
	}
	if a[0][3].Values[0] != b[1][3].Values[0] || a[1][3].Values[0] != b[0][3].Values[0] {
		t.Error("another answer the second time")
	}
}

func TestRunsStopsWithAnError(t *testing.T) {
	l := toy(t, 40, 8)
	play := l.Play
	l.Play = func(ctx context.Context, v Village, r map[string]int) (Run, error) {
		if v.Seed == 3 {
			return Run{}, errors.New("no such village")
		}
		return play(ctx, v, r)
	}
	if _, err := l.Runs(context.Background(), []Setting{nil}, seeds(1, 5, 64)); err == nil || !strings.Contains(err.Error(), "no such village") {
		t.Errorf("got %v", err)
	}
}

func TestStepStaysInRangeAndAlwaysMoves(t *testing.T) {
	l := toy(t, 40, 8)
	for _, c := range []struct {
		rule string
		from int
		by   float64
		want int
	}{
		{"growth", 40, 1, 80}, {"growth", 40, -1, 20}, {"growth", 150, 1, 200}, {"growth", 200, 1, 200},
		{"growth", 1, 0.2, 2}, {"comfort", 0, 0.3, 1}, {"comfort", 1, -0.3, 0}, {"moon", 1, -1, 0},
	} {
		if got := l.step(c.rule, c.from, c.by); got != c.want {
			t.Errorf("%s from %d by %v: %d, want %d", c.rule, c.from, c.by, got, c.want)
		}
	}
}

func TestEffectsFindTheRulesThatMatter(t *testing.T) {
	l := toy(t, 40, 8)
	es, err := l.Effects(context.Background(), seeds(1, 10, 64), l.Rules, false)
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, e := range es {
		order = append(order, e.Rule.Name)
	}
	if len(es) != 5 || !slices.Contains(order[:2], "growth") || !slices.Contains(order[:2], "moon") {
		t.Fatalf("the most important first: %v", order)
	}
	for _, e := range es {
		people := false
		for _, m := range e.Moves {
			people = people || m.Clear[0]
		}
		if want := e.Rule.Name == "growth" || e.Rule.Name == "comfort" || e.Rule.Name == "moon"; people != want {
			t.Errorf("%s moves the people: %v, want %v", e.Rule.Name, people, want)
		}
	}
	text := EffectsText(l.Targets, es)
	if !strings.Contains(text, "growth") || !strings.Contains(text, "Nothing clear: ") || !strings.Contains(text, "luck") {
		t.Errorf("the table:\n%s", text)
	}
}

func TestFurthestNamesTheWorstVillageAndWhy(t *testing.T) {
	l := toy(t, 40, 8)
	v := seeds(1, 3, 64)
	runs := []Run{{Values: []float64{90, 7}, Lived: 1}, {Values: []float64{out, out}, Lived: 0.5}, {Values: []float64{70, 7}, Lived: 1}}
	lines := l.Targets.Furthest(v, runs, 5)
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "seed 2 on map 64: died out on day 50") || !strings.Contains(lines[1], "enough people 70") {
		t.Errorf("got %q", lines)
	}
}

func TestResultTextSaysHowSure(t *testing.T) {
	l := toy(t, 40, 8)
	v := seeds(1, 20, 64)
	runs, _ := l.Runs(context.Background(), []Setting{nil}, v)
	text := l.Targets.Judge(v, runs[0]).Text()
	for _, want := range []string{"enough people", "people on day 100: 80 or more, in 80% of villages", "20 of 20", "met", "99%"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
}

func cutFile(t *testing.T, path string, bytes int64) {
	t.Helper()
	info, err := os.Stat(path)
	if err == nil {
		err = os.Truncate(path, info.Size()-bytes)
	}
	if err != nil {
		t.Fatal(err)
	}
}
