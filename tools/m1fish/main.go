// Command m1fish tracks the storehouse Fish column tick by tick on the
// stub seed-1 run and prints every change with the acting villagers' last
// actions — where deposited fish go. Usage: go run ./tools/m1fish [ticks]
package main

import (
	"fmt"
	"os"
	"strconv"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func main() {
	ticks := 4320
	if len(os.Args) > 1 {
		ticks, _ = strconv.Atoi(os.Args[1])
	}
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	prev := w.VillageStock().Fish
	for t := 0; t < ticks; t++ {
		w.Tick()
		fish := w.VillageStock().Fish
		if fish != prev {
			fmt.Printf("tick %d (day %d): fish %d -> %d\n", t, t/sim.DayTicks, prev, fish)
			for _, v := range w.Villagers() {
				if v.Dead || v.Action != "deposit" && v.Action != "eat" && v.Action != "take" {
					continue
				}
				fmt.Printf("   %s action=%q carry=%d fish-carry=%d hunger=%d job=%s\n", v.Name, v.Action, v.Carry, v.CarryFish, v.Hunger, v.Job)
			}
			prev = fish
		}
	}
	fmt.Printf("end: fish=%d food=%d\n", w.VillageStock().Fish, w.VillageStock().Food)
}
