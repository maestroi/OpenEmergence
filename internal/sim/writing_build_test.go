package sim

import "testing"

// TestWritingIdeaHolderBuildsArchive — the person who had the idea of
// writing must help build the archive, beside the builders: CanWrite
// spreads to whoever works on the archive beside somebody who can, and
// if the idea holder never builds, nobody else ever learns. A writer
// whose day's job is farming, standing away from an open archive site,
// must therefore go build it, and a builder beside it must learn to
// write while the two work together.
func TestWritingIdeaHolderBuildsArchive(t *testing.T) {
	w := hamlet(t, 20, 2)
	w.Rules().Set("writing", 1)
	w.Rules().Set("town", 1)
	w.Rules().Set("years", 0)
	w.Rules().Set("fire_chance", 0)
	w.tick = 1
	bi := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "archive", X: 20, Y: 20}) // open site, materials ready
	writer := &w.villagers[0]
	writer.X, writer.Y = 30, 32
	writer.Hunger, writer.Energy = 0, 100
	writer.CanWrite = true
	writer.shift.Do = "farmer" // not a builder: only the archive work brings him
	writerName := writer.Name
	w.SetBrain(chooseFunc(func(v ChoiceView) Choice {
		if v.Slot == "evening" {
			return Choice{Do: "work on"}
		}
		if v.Name == writerName {
			return Choice{Do: "farmer"}
		}
		return Choice{Do: "builder"}
	}))
	learner := &w.villagers[1]
	learner.X, learner.Y = 19, 20 // beside the footprint
	learner.Hunger, learner.Energy = 0, 100
	learner.shift.Do = "builder"
	learner.CanWrite = false
	for n := 0; n < 300 && !w.buildings[bi].Done; n++ {
		w.Tick()
	}
	if !w.buildings[bi].Done {
		t.Fatal("the archive site never finished")
	}
	if !w.villagers[1].CanWrite {
		t.Error("the builder who worked on the archive beside the idea holder did not learn to write")
	}
}
