package sim

// M6 hash coverage (PLAN M6 item): the per-tick hash covers the decision
// log, so a tampered decision — even an all-idle one, the M6 yardstick's
// fake answers idle to every ask — prints `tick N differs` (the save's
// hashes pin it); and GOAL L52: the state hash covers memories and
// relationship scores.

import "testing"

// TestM6HashCoversDecisionLog: an all-idle save replays clean; shifting one
// idle decision to another tick must not replay clean either.
func TestM6HashCoversDecisionLog(t *testing.T) {
	w := NewWorld(7)
	w.SetRule("shifts", 0) // T3a (recorded: the replay rebuilds the world from its defaults): the default world lives by thriving (shifts on); this test pins the ask-driven world
	b := newScriptBrain()
	for _, v := range w.Villagers() {
		b.script(v.Name,
			Decision{Action: "idle", Reason: "model said so"},
			Decision{Action: "idle", Reason: "model said so"},
			Decision{Action: "idle", Reason: "model said so"})
	}
	w.SetBrain(b)
	for i := 0; i < 40; i++ {
		w.Tick()
	}
	doc := w.Snapshot()
	if len(doc.Decisions) < 2 {
		t.Fatalf("test world recorded too few decisions: %d", len(doc.Decisions))
	}
	if res := ReplaySave(doc); res.Err != nil || !res.OK {
		t.Fatalf("clean save must replay ok, got %+v", res)
	}
	doc.Decisions[0].Tick++
	res := ReplaySave(doc)
	if res.Err != nil {
		t.Fatalf("replay error: %v", res.Err)
	}
	if res.OK {
		t.Fatal("tampered decision must not replay ok (the hash must cover the decision log)")
	}
}

// TestM6StateHashCoversMemoriesAndRelations: GOAL L52 — "Saves, metrics and
// the state hash cover memories and relationship scores."
func TestM6StateHashCoversMemoriesAndRelations(t *testing.T) {
	doc := NewWorld(5).Snapshot()
	base, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	h0 := base.StateHash()

	withMem := doc
	withMem.Memories = append(append([]SaveMemory(nil), doc.Memories...),
		SaveMemory{Villager: doc.Villagers[0].Name, Tick: 1, Kind: "ate",
			Text: "ate a berry", Other: "", BushX: -1, BushY: -1})
	wm, err := LoadSave(withMem)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if wm.StateHash() == h0 {
		t.Fatal("state hash must cover memories (GOAL L52)")
	}

	withRel := doc
	rs := append([]SaveRelation(nil), doc.Relations...)
	if len(rs) == 0 {
		t.Fatal("save must carry relation pairs")
	}
	rs[0].Score += 7
	withRel.Relations = rs
	wr, err := LoadSave(withRel)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if wr.StateHash() == h0 {
		t.Fatal("state hash must cover relationship scores (GOAL L52)")
	}
}
