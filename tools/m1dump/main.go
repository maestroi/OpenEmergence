// Command m1dump is the M1 death-state probe: runs the stub world and, at
// each death, dumps the consultant's next-experiment fields — hunger, health,
// carry, sleeping, storehouse food, distance to the nearest storehouse tile,
// nearest berry bush with berries and its distance, and the last decisions.
// Usage: go run ./tools/m1dump [seed] [ticks]
package main

import (
	"fmt"
	"os"
	"strconv"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func main() {
	seed := int64(1)
	ticks := 4320
	if len(os.Args) > 2 {
		seed, _ = strconv.ParseInt(os.Args[1], 10, 64)
		ticks, _ = strconv.Atoi(os.Args[2])
	}
	w := sim.NewWorld(seed)
	w.SetBrain(llm.NewStub(seed))
	seen := 0
	for t := 0; t < ticks; t++ {
		w.Tick()
		deaths := w.Deaths()
		for ; seen < len(deaths); seen++ {
			d := deaths[seen]
			if d.Cause != "starved" {
				continue
			}
			var v sim.Villager
			for _, vv := range w.Villagers() {
				if vv.Name == d.Name {
					v = vv
				}
			}
			st := w.VillageStock()
			fmt.Printf("DEATH %s day %d tick %d: hunger=%d health=%d carry=%d fish=%d sleeping=%v action=%q job=%q home=%d | village food=%d fish=%d wood=%d stone=%d\n",
				d.Name, d.Tick/144, d.Tick, v.Hunger, v.Health, v.Carry, v.CarryFish, v.Sleeping, v.Action, v.Job, v.Home, st.Food, st.Fish, st.Wood, st.Stone)
			for _, r := range w.Recent(v.ID) {
				fmt.Printf("  recent: tick=%d action=%q target=%q reason=%q\n", r.Tick, r.Action, r.Target, r.Reason)
			}
			// nearest bush with berries and nearest water
			bestB, bestBD := -1, 1<<30
			for i, b := range w.Bushes() {
				if b.Berries <= 0 {
					continue
				}
				dist := abs(b.X-v.X) + abs(b.Y-v.Y)
				if dist < bestBD {
					bestBD, bestB = dist, i
				}
			}
			if bestB >= 0 {
				b := w.Bushes()[bestB]
				fmt.Printf("  nearest bush: idx=%d at (%d,%d) berries=%d manhattan=%d\n", bestB, b.X, b.Y, b.Berries, bestBD)
			} else {
				fmt.Printf("  nearest bush: NONE with berries\n")
			}
			bestWD := 1 << 30
			for i, tl := range w.Tiles() {
				if tl == sim.Water {
					x, y := i%64, i/64
					dist := abs(x-v.X) + abs(y-v.Y)
					if dist < bestWD {
						bestWD = dist
					}
				}
			}
			fmt.Printf("  nearest water manhattan=%d\n", bestWD)
		}
	}
	fmt.Printf("done: survivors=%d deaths=%d\n", w.Survivors(), len(w.Deaths()))
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
