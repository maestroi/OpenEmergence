package sim

import "time"

// For lives_test.go, which is outside the package because the stub brain is.

// TickTimed is a Tick that also says how long keepLives took in it: the tick is
// played, then its changes are written down once more from where the book was.
func (w *World) TickTimed() time.Duration {
	book, watch := *w.lives.copy(), w.watch
	watch.was = append([]was(nil), watch.was...)
	w.Tick()
	if watch.done != w.watch.done { // the map of kinds was changed in place
		return 0
	}
	w.lives, w.watch = book, watch
	start := time.Now()
	w.keepLives()
	return time.Since(start)
}

func (w *World) DropLives()                { w.lives = Lives{} }
func (l *Lives) ForgetOldForTest(keep int) { l.forgetOld(keep) }

// FamilyNameForTest is the name of a family by number, for families_test.go.
func (l *Lives) FamilyNameForTest(id int) string { return l.familyName(id) }

// Succeed clears the grave at place i and gives the place to a child of a and b
// with the same name, as a very long village could.
func (w *World) Succeed(i, a, b int) {
	name := w.villagers[i].Name
	w.villagers[i] = Villager{ID: i, Name: name, Hunger: 20, Energy: 80, Health: 100, Action: "idle", Job: "none",
		Home: -1, workTile: -1, planIdx: -1, IsChild: true, bornTick: w.tick,
		from: [2]string{w.villagers[a].Name, w.villagers[b].Name}}
	w.forget(i)
	w.keepLives()
}

// Kill lets villager i die in the next tick.
func (w *World) Kill(i int) { w.villagers[i].Health, w.villagers[i].Hunger = 1, 100 }
