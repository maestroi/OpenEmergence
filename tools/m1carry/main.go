// Command m1carry tracks each villager's CarryFish high-water mark and
// deposit outcomes on the stub seed-1 run — why the Fish column never moves.
// Usage: go run ./tools/m1carry [ticks]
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
	maxFish := map[string]int{}
	for t := 0; t < ticks; t++ {
		w.Tick()
		for _, v := range w.Villagers() {
			if v.Dead {
				continue
			}
			if v.CarryFish > maxFish[v.Name] {
				maxFish[v.Name] = v.CarryFish
			}
		}
	}
	for n, m := range maxFish {
		if m > 0 {
			fmt.Printf("%s maxCarryFish=%d\n", n, m)
		}
	}
	fmt.Printf("end fish=%d\n", w.VillageStock().Fish)
}
