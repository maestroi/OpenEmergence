// Command m1ledger tracks the storehouse ledger per game day on the stub
// seed-1 run: food/fish in (deposits) and out (storehouse meals, takes),
// with the eating villagers' jobs — where the buffer goes. Usage:
// go run ./tools/m1ledger [ticks]
package main

import (
	"fmt"
	"os"
	"strconv"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// dayFlow is one game day's storehouse flows: food and fish in (deposits,
// banked catches, crops) and out (storehouse meals, takes, eaten carry).
type dayFlow struct{ fd, fo, fi, fio int }

// flows accumulates per-tick stock snapshots into per-game-day in/out flows.
// snaps[0] is the stock before tick 0; the delta at snaps index i (the change
// during tick i-1) lands in day (i-1)/ticksPerDay — the tool's original
// attribution (tick t → day t/DayTicks). Pinned by main_test.go.
func flows(snaps []sim.Village, ticksPerDay int) []dayFlow {
	if len(snaps) == 0 {
		return nil
	}
	days := make([]dayFlow, (len(snaps)-1)/ticksPerDay+1)
	for i := 1; i < len(snaps); i++ {
		prev, st := snaps[i-1], snaps[i]
		d := (i - 1) / ticksPerDay
		if st.Fish > prev.Fish {
			days[d].fi += st.Fish - prev.Fish
		}
		if st.Fish < prev.Fish {
			days[d].fio += prev.Fish - st.Fish
		}
		if st.Food > prev.Food {
			days[d].fd += st.Food - prev.Food
		}
		if st.Food < prev.Food {
			days[d].fo += prev.Food - st.Food
		}
	}
	return days
}

func main() {
	ticks := 4320
	if len(os.Args) > 1 {
		ticks, _ = strconv.Atoi(os.Args[1])
	}
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	snaps := []sim.Village{w.VillageStock()}
	for t := 0; t < ticks; t++ {
		w.Tick()
		snaps = append(snaps, w.VillageStock())
	}
	for d, x := range flows(snaps, sim.DayTicks) {
		if d > ticks/sim.DayTicks {
			break
		}
		if x.fd+x.fo+x.fi+x.fio > 0 {
			fmt.Printf("day %2d: food +%-3d -%-3d | fish +%-3d -%-3d\n", d, x.fd, x.fo, x.fi, x.fio)
		}
	}
}
