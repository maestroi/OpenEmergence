package sim

import "testing"

// TestWritingBuildersLearnWhenArchiveStands — builders who worked on an
// archive site before the writer got there still learn to write when the
// archive stands with a writer having built on it: the site's work is
// done beside a writer, even if not in the same six ticks.
func TestWritingBuildersLearnWhenArchiveStands(t *testing.T) {
	w := hamlet(t, 20, 0)
	w.Rules().Set("writing", 1)
	w.Rules().Set("town", 1)
	w.tick = 1
	bi := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "archive", X: 40, Y: 40})
	// Early builder: works alone, then leaves, before any writer builds.
	early := &w.villagers[1]
	early.X, early.Y = 39, 40
	for n := 0; n < 10; n++ {
		w.execute(1, Decision{Action: "build", Source: "stub"})
	}
	early.X, early.Y = 59, 60
	// Writer: builds once.
	writer := &w.villagers[0]
	writer.CanWrite = true
	writer.X, writer.Y = 42, 40
	w.execute(0, Decision{Action: "build", Source: "stub"})
	// Late builder: finishes the site.
	late := &w.villagers[2]
	late.X, late.Y = 39, 41
	for n := 0; n < 20 && !w.buildings[bi].Done; n++ {
		w.execute(2, Decision{Action: "build", Source: "stub"})
	}
	if !w.buildings[bi].Done {
		t.Fatalf("the archive never stood: work %d", w.buildings[bi].Work)
	}
	if !w.villagers[1].CanWrite {
		t.Error("the early builder, who worked on the site before the writer arrived, did not learn to write")
	}
	if !w.villagers[2].CanWrite {
		t.Error("the late builder, who worked on the site after the writer, did not learn to write")
	}
}
