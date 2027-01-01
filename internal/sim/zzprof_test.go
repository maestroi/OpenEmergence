package sim_test

import (
	"testing"

	"openemergence/internal/sim"
)

func TestZZProfOn(t *testing.T) { profArm(t, true) }
func TestZZProfOff(t *testing.T) { profArm(t, false) }
func profArm(t *testing.T, on bool) {
	for _, on := range []bool{on} {
		r := map[string]int{}
		if !on {
			r["own_plans"] = 0
		}
		w := peopled(t, 1, 64, r)
		w.SetSafetyNet(true)
		for day := 0; day < 300; day++ {
			ticks(w, sim.DayTicks)
		}
		t.Logf("on=%v pop=%d", on, w.Survivors())
	}
}
