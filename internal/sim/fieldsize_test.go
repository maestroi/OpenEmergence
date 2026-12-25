package sim

import "testing"

// A loaded village with farm plots goes on like one that was never saved: it
// once took its first field for bigger, and built somewhere else.
func TestLoadKeepsFieldSize(t *testing.T) {
	for _, scale := range []float64{0.5, 1, 2} {
		w := NewWorldScaled(1, 20, scale)
		for i := 0; i < 24; i++ { // three farm plots
			w.field = append(w.field, FieldTile{X: 40 + i%8, Y: 50 + i/8})
		}
		loaded, err := LoadSave(w.Snapshot())
		if err != nil {
			t.Fatal(err)
		}
		if loaded.fieldSize != w.fieldSize {
			t.Errorf("scale %v: the field is %d squares wide after loading, was %d", scale, loaded.fieldSize, w.fieldSize)
		}
	}
}
