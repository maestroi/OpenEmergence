package sim

import "testing"

// TestWritingBuildSpreadSticks — once somebody who can write has worked on
// an archive site, a builder who works on the same site learns to write,
// even if the writer has since walked away: the site itself carries that a
// writer has built on it, not a six-tick window beside them.
func TestWritingBuildSpreadSticks(t *testing.T) {
	w := hamlet(t, 20, 0)
	w.Rules().Set("writing", 1)
	w.Rules().Set("town", 1)
	w.tick = 1
	w.buildings = append(w.buildings, Building{Kind: "archive", X: 40, Y: 40})
	writer := &w.villagers[0]
	writer.CanWrite = true
	learner := &w.villagers[1]
	learner.X, learner.Y = 39, 40 // beside the 2x2 footprint
	learner.CanWrite = false
	for n := 0; n < 10; n++ {
		w.execute(1, Decision{Action: "build", Source: "stub"})
	}
	if learner.CanWrite {
		t.Fatal("the builder learned before any writer worked on the site")
	}
	writer.X, writer.Y = 42, 40 // beside the footprint too
	w.execute(0, Decision{Action: "build", Source: "stub"})
	writer.X, writer.Y = 59, 60 // the writer walks away
	w.execute(1, Decision{Action: "build", Source: "stub"})
	if !learner.CanWrite {
		t.Error("the builder who worked on the site after a writer did not learn to write")
	}
}
