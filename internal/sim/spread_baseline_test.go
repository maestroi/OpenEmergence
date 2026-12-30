package sim_test

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

type recBrain struct {
	*llm.Stub
	asks map[int]int
}

func (r *recBrain) Choose(v sim.ChoiceView) (sim.Choice, error) {
	r.asks[v.Tick]++
	return r.Stub.Choose(v)
}

// Temporary baseline: seeds 1-12, 200 days, spread on/off.
func TestSpreadBaseline(t *testing.T) {
	for _, on := range []int{0, 1} {
		for seed := int64(1); seed <= 12; seed++ {
			w := sim.NewWorldSized(seed, 20, 1, 64)
			if err := w.SetRule("spread_day", on); err != nil {
				t.Fatal(err)
			}
			b := &recBrain{Stub: llm.NewStub(seed), asks: map[int]int{}}
			w.SetBrain(b)
			hungryTicks := 0
			for tick := 0; tick < 28800; tick++ {
				w.Tick()
				for _, v := range w.Villagers() {
					if !v.Dead && v.Hunger > 90 {
						hungryTicks++
					}
				}
			}
			maxAsks := 0
			for _, n := range b.asks {
				if n > maxAsks {
					maxAsks = n
				}
			}
			ds := w.DayStats()
			last := ds[len(ds)-1]
			stageDay := map[string]int{}
			for _, d := range ds {
				if _, ok := stageDay[d.Stage]; !ok {
					stageDay[d.Stage] = d.Day
				}
			}
			t.Logf("spread=%d seed=%d deaths=%d survivors=%d hungryTicks=%d maxAsks=%d stockFood=%d stages=%v", on, seed, len(w.Deaths()), w.Survivors(), hungryTicks, maxAsks, last.Stock.Food, stageDay)
		}
	}
}
