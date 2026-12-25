package main

import (
	"encoding/json"
	"fmt"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// The panel counts and lists the dead of a loaded village too.
func TestDeathsSurviveASave(t *testing.T) {
	w := sim.NewWorldScaled(6, 20, 0.5) // a scarce world of the older engine
	pinOldWorld(t, w)
	w.SetBrain(llm.NewStub(6))
	for i := 0; i < 30*sim.DayTicks && len(w.Deaths()) < 2; i++ {
		w.Tick()
	}
	before := stateOf(w, nil)
	if before.Village.Deaths < 2 || len(before.Deaths) != before.Village.Deaths {
		t.Fatalf("the test needs two deaths, got %d and %v", before.Village.Deaths, before.Deaths)
	}
	load := func(doc sim.SaveDoc) stateJSON {
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		var back sim.SaveDoc
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatal(err)
		}
		loaded, err := sim.LoadSave(back)
		if err != nil {
			t.Fatal(err)
		}
		return stateOf(loaded, nil)
	}
	doc := w.Snapshot()
	if st := load(doc); st.Village.Deaths != before.Village.Deaths || fmt.Sprint(st.Deaths) != fmt.Sprint(before.Deaths) {
		t.Errorf("after loading: %d deaths, %v; want %d, %v", st.Village.Deaths, st.Deaths, before.Village.Deaths, before.Deaths)
	}
	doc.Deaths = nil // a save from before the list was in it
	if st := load(doc); st.Village.Deaths != before.Village.Deaths {
		t.Errorf("after loading an older save: %d deaths, want %d", st.Village.Deaths, before.Village.Deaths)
	}
}
