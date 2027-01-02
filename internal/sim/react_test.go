package sim

import (
	"fmt"
	"slices"
	"testing"
)

// reactGo answers every reaction with `go there` and takes the first
// offered job (some jobs have only a couple of places).
func reactGo(job string) chooseFunc {
	return func(v ChoiceView) Choice {
		switch v.Slot {
		case "react":
			return Choice{Do: "go there", Why: "wants to be there", Source: "stub"}
		case "evening":
			return Choice{Do: "work on"}
		}
		return Choice{Do: v.Options[0]}
	}
}

// A death is heard by its family and its friends (at most six, closest
// first), they walk to the grave, stand together, and the family likes
// a visitor better for coming.
func TestReactDeathGoesToGrave(t *testing.T) {
	w := shiftWorld(t, 6, 60, reactGo("farmer"))
	w.villagers[1].shift.Partner, w.villagers[2].shift.Partner = 3, 1 // 1 and 2 are a couple
	w.adjustRelation(1, 0, 50)
	w.adjustRelation(0, 1, 50)
	w.adjustRelation(2, 0, 50)
	w.adjustRelation(0, 2, 50)
	before := w.Relation(2, 1)
	w.noteDeath(0)
	if len(w.reactPending) != 1 || len(w.reactPending[0].Left) != 2 {
		t.Fatalf("pending = %+v, want one event with two candidates", w.reactPending)
	}
	stood := false
	for range 20 {
		w.Tick()
		if w.villagers[1].reactActive && w.villagers[1].reactArrived {
			stood = true
		}
		if w.villagers[1].reactActive || w.villagers[2].reactActive {
			// a visitor is walking to the grave, not back to work
			if w.villagers[1].reactActive && w.villagers[1].shift.Do != "farmer" {
				t.Errorf("visitor 1 lost its job: %q", w.villagers[1].shift.Do)
			}
		}
		if !w.villagers[1].reactActive && !w.villagers[2].reactActive && w.tick > 65 {
			break
		}
	}
	if !stood {
		t.Fatal("no visitor arrived at the grave")
	}
	if got := w.Relation(2, 1); got != before+reactGain {
		t.Errorf("family liking of the visitor = %d, want %d", got, before+reactGain)
	}
	if mind, ok := w.Mind(1); !ok || mind.About != w.villagers[0].Name+" died" {
		t.Errorf("mind = %+v, ok %v, want the death on the mind", mind, ok)
	}
	if len(w.reactPending) != 0 {
		t.Errorf("pending not drained: %+v", w.reactPending)
	}
}

// A birth is heard by the parents' friends: they go to the home and
// stand there, and a parent likes a visitor better for coming.
func TestReactBirthGoesHome(t *testing.T) {
	w := shiftWorld(t, 5, 60, reactGo("farmer"))
	w.adjustRelation(2, 0, 40)
	w.adjustRelation(0, 2, 40)
	w.adjustRelation(2, 1, 40)
	before := w.Relation(0, 2)
	w.birth(0, 0, 1) // a child in building 0
	if len(w.reactPending) != 1 {
		t.Fatalf("pending = %+v, want one birth", w.reactPending)
	}
	stood := false
	for range 30 {
		w.Tick()
		if w.villagers[2].reactActive && w.villagers[2].reactArrived {
			stood = true
		}
	}
	if !stood {
		t.Fatal("the friend never stood at the parents' home")
	}
	if got := w.Relation(0, 2); got < before+reactGain-2 || got > before+reactGain+3 {
		t.Errorf("parent liking of the visitor = %d, want about %d", got, before+reactGain)
	}
}

// A burned building is heard by the friends of who lived there.
func TestReactFireGoesToBurnedBuilding(t *testing.T) {
	w := shiftWorld(t, 5, 60, reactGo("farmer"))
	w.villagers[1].Home = 0 // lives in building 0
	w.adjustRelation(2, 1, 45)
	w.adjustRelation(1, 2, 45)
	before := w.Relation(1, 2)
	w.noteFire(0)
	if len(w.reactPending) != 1 || len(w.reactPending[0].Left) != 1 {
		t.Fatalf("pending = %+v, want one event with the friend only", w.reactPending)
	}
	stood := false
	for range 30 {
		w.Tick()
		if w.villagers[2].reactActive && w.villagers[2].reactArrived {
			stood = true
		}
	}
	if !stood {
		t.Fatal("the friend never stood at the burned building")
	}
	if got := w.Relation(1, 2); got < before+reactGain-2 || got > before+reactGain+3 {
		t.Errorf("resident liking of the visitor = %d, want about %d", got, before+reactGain)
	}
}

// A visitor from far away still reaches a burned building: its door
// squares are blocked for a ruin, so the walk goes to the square
// around the footprint instead.
func TestReactFireFarAwayGoesToRuin(t *testing.T) {
	w := shiftWorld(t, 5, 60, reactGo("farmer"))
	w.villagers[1].Home = 0      // lives in building 0
	w.buildings[0].Task = "ruin" // as ruin leaves it: the door is blocked
	w.adjustRelation(2, 1, 45)
	w.adjustRelation(1, 2, 45)
	w.noteFire(0)
	farAway(t, w, 2, 20)
	stood := false
	for range 60 {
		w.Tick()
		if w.villagers[2].reactActive && w.villagers[2].reactArrived {
			stood = true
			break
		}
	}
	if !stood {
		t.Fatal("the friend never stood at the burned building from far away")
	}
}

// First things first: a very hungry person, a sleeper and a water
// carrier are not asked while it lasts.
func TestReactExclusions(t *testing.T) {
	w := shiftWorld(t, 7, 60, reactGo("farmer"))
	for _, c := range []int{1, 2, 3} {
		w.adjustRelation(c, 0, 50)
		w.adjustRelation(0, c, 50)
	}
	w.villagers[1].Hunger = 95
	w.villagers[2].Sleeping, w.villagers[2].Energy = true, 40
	w.villagers[3].bucket = true
	w.noteDeath(0)
	for range 5 {
		w.Tick()
	}
	for _, c := range []int{1, 2, 3} {
		if w.villagers[c].reactAsk.ID != 0 || w.villagers[c].reactNeed {
			t.Errorf("excluded candidate %d was asked", c)
		}
	}
	w.villagers[1].Hunger = 0
	w.villagers[2].Sleeping = false
	w.villagers[3].bucket = false
	asked := false
	for range 5 {
		w.Tick()
		if w.villagers[1].reactActive || w.villagers[2].reactActive || w.villagers[3].reactActive {
			asked = true
		}
	}
	if !asked {
		t.Fatal("no candidate was asked once the exclusions lifted")
	}
}

// A burned house is heard by the friends of who lived there, even
// though ruin clears their home first: noteFire runs before that.
func TestReactFireRuinFindsResidents(t *testing.T) {
	w := hamlet(t, 20, 0)
	w.SetRule("day_talk", 1)
	house := -1
	for i, b := range w.buildings {
		if b.Kind == "house" && b.Done {
			house = i
			break
		}
	}
	if house < 0 {
		t.Skip("no finished house")
	}
	resident := -1
	for i, v := range w.villagers {
		if v.Home == house && !v.Dead && !v.IsChild {
			resident = i
			break
		}
	}
	if resident < 0 {
		t.Skip("nobody lives in the house")
	}
	friend := -1
	for i := range w.villagers {
		if i != resident && w.villagers[i].Home != house && !w.villagers[i].Dead && !w.villagers[i].IsChild {
			friend = i
			break
		}
	}
	w.adjustRelation(friend, resident, 50)
	w.adjustRelation(resident, friend, 50)
	w.fire = &Fire{Homes: 0} // not a dead end: the house really burns down
	w.ruin(house)
	if len(w.reactPending) != 1 {
		t.Fatalf("pending = %+v, want one fire event", w.reactPending)
	}
	ev := w.reactPending[0].Event
	if !slices.Contains(ev.Residents, resident) {
		t.Errorf("residents = %v, want %d (who lived there) among them", ev.Residents, resident)
	}
	if !slices.Contains(w.reactPending[0].Left, friend) {
		t.Errorf("candidates = %v, want the resident's friend %d", w.reactPending[0].Left, friend)
	}
}

// A save taken while a visitor stands with the others carries the
// trip; the loaded world keeps the hash and goes on as the saved one.
func TestReactSavesMidTrip(t *testing.T) {
	w := shiftWorld(t, 5, 60, reactGo("farmer"))
	w.adjustRelation(1, 0, 50)
	w.adjustRelation(0, 1, 50)
	w.noteDeath(0)
	for range 3 {
		w.Tick()
	}
	if !w.villagers[1].reactActive || !w.villagers[1].reactArrived {
		t.Fatalf("visitor not standing: active %v arrived %v", w.villagers[1].reactActive, w.villagers[1].reactArrived)
	}
	doc := w.Snapshot()
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	loaded.SetBrain(reactGo("farmer"))
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("the loaded world does not carry the hash it was saved with")
	}
	for range 30 {
		w.Tick()
		loaded.Tick()
		if loaded.StateHash() != w.StateHash() {
			t.Fatalf("tick %d: the loaded world went its own way", w.tick)
		}
	}
}

// A run with a reaction replays exactly: an admin fire is a recorded
// god action, so the replay burns the same building and the same
// people hear of it.
func TestReactReplays(t *testing.T) {
	w := NewWorld(1)
	w.SetBrain(chooseFunc(func(v ChoiceView) Choice {
		switch v.Slot {
		case "react":
			return Choice{Do: "go there", Why: "wants to be there", Source: "stub"}
		case "evening":
			return Choice{Do: "work on"}
		}
		return Choice{Do: v.Options[(v.Tick+len(v.Name))%len(v.Options)]}
	}))
	for range 6000 {
		w.Tick()
	}
	// So many buckets the fire burns down before it is put out. Both
	// changes are recorded god actions, so the replay strikes the
	// same building and hears of it the same way.
	if err := w.AdminSetRule("fire_buckets", 200); err != nil {
		t.Fatal(err)
	}
	house := -1
	for i, b := range w.buildings {
		if b.Kind != "house" || !b.Done {
			continue
		}
		for _, v := range w.villagers {
			if v.Home == i && !v.Dead {
				house = i
				break
			}
		}
		if house >= 0 {
			break
		}
	}
	if house < 0 {
		t.Skip("no finished house")
	}
	if err := w.AdminFire(house); err != nil {
		t.Skipf("house cannot catch fire: %v", err)
	}
	for range 600 {
		w.Tick()
	}
	reacted := false
	for _, d := range w.Decisions() {
		if d.Action == "go there" || d.Action == "carry on" {
			reacted = true
		}
	}
	if !reacted {
		t.Fatal("no reaction was asked in the run")
	}
	if res := ReplaySave(w.Snapshot()); !res.OK {
		t.Fatalf("replay differs at tick %d (%v)", res.DifferTick, res.Err)
	}
}

// A job choice and a reaction due at the same time: the job is asked
// first, and the reaction second, in the same tick's passes.
func TestReactJobBeforeReaction(t *testing.T) {
	w := shiftWorld(t, 4, 60, reactGo("farmer"))
	w.adjustRelation(1, 0, 50)
	w.adjustRelation(0, 1, 50)
	w.noteDeath(0)
	if len(w.reactPending) != 1 {
		t.Fatalf("pending = %+v, want the death", w.reactPending)
	}
	v := &w.villagers[1]
	v.shift.Need, v.shift.Slot = true, "morning"
	v.reactNeed, v.reactAsk = true, w.reactPending[0].Event
	w.choices()
	dec := w.Decisions()
	if len(dec) != 2 || dec[0].Villager != v.Name || dec[1].Villager != v.Name {
		t.Fatalf("decisions = %+v, want the job and the reaction for %s", dec, v.Name)
	}
	if dec[0].Action == "go there" || dec[0].Action == "carry on" {
		t.Errorf("first decision %q is the reaction, want the job first", dec[0].Action)
	}
	if dec[1].Action != "go there" {
		t.Errorf("second decision %q, want go there", dec[1].Action)
	}
	if v.shift.Do == "" || v.shift.Need {
		t.Errorf("job not answered: do %q need %v", v.shift.Do, v.shift.Need)
	}
	if !v.reactActive {
		t.Errorf("reaction not taken after its answer")
	}
}

// A save taken while a visitor is still walking to the grave carries
// the walk; the loaded world keeps the hash and goes on as the saved one.
func TestReactSavesMidWalk(t *testing.T) {
	w := shiftWorld(t, 5, 60, reactGo("farmer"))
	w.adjustRelation(1, 0, 50)
	w.adjustRelation(0, 1, 50)
	w.noteDeath(0)
	farAway(t, w, 1, 20) // far from the store, so the walk lasts
	midWalk := false
	for range 10 {
		w.Tick()
		v := &w.villagers[1]
		if v.reactActive && !v.reactArrived && len(v.path) > 0 {
			midWalk = true
			break
		}
	}
	if !midWalk {
		t.Fatal("never caught the visitor mid-walk")
	}
	doc := w.Snapshot()
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	loaded.SetBrain(reactGo("farmer"))
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("the loaded world does not carry the hash it was saved with")
	}
	for range 30 {
		w.Tick()
		loaded.Tick()
		if loaded.StateHash() != w.StateHash() {
			t.Fatalf("tick %d: the loaded world went its own way", w.tick)
		}
	}
}

// A visitor who sets out is said in one feed line, with the event.
func TestReactFeedLine(t *testing.T) {
	w := shiftWorld(t, 4, 60, reactGo("farmer"))
	w.adjustRelation(1, 0, 50)
	w.adjustRelation(0, 1, 50)
	w.noteDeath(0)
	for range 10 {
		w.Tick()
		if w.villagers[1].reactActive {
			break
		}
	}
	if !w.villagers[1].reactActive {
		t.Fatal("visitor never set out")
	}
	want := w.villagers[1].Name + " goes to the grave of " + w.villagers[0].Name + "."
	for _, e := range w.feed {
		if e.Reason == want {
			return
		}
	}
	t.Errorf("feed has no %q: %+v", want, w.feed)
}

// The parents are not asked, but the birth stays on their minds for
// react_days days, and the fire stays on the residents' minds.
func TestReactAffectedKeepItOnMind(t *testing.T) {
	w := shiftWorld(t, 5, 60, reactGo("farmer"))
	w.adjustRelation(2, 0, 40)
	w.adjustRelation(0, 2, 40)
	w.adjustRelation(2, 1, 40)
	w.birth(0, 0, 1)
	for _, p := range []int{0, 1} {
		mind, ok := w.Mind(p)
		if !ok || mind.About != w.villagers[0].Name+" and "+w.villagers[1].Name+" had a child: "+w.villagers[5].Name {
			t.Errorf("parent %d mind = %+v, ok %v, want the birth", p, mind, ok)
		}
	}
	w.tick += 3 * DayTicks
	if _, ok := w.Mind(0); ok {
		t.Error("the birth is still on a parent's mind after react_days days")
	}

	f := shiftWorld(t, 5, 60, reactGo("farmer"))
	f.villagers[1].Home = 0
	f.adjustRelation(2, 1, 45)
	f.noteFire(0)
	if mind, ok := f.Mind(1); !ok || mind.About != "the "+f.buildings[0].Kind+" at ("+fmt.Sprint(f.buildings[0].X)+", "+fmt.Sprint(f.buildings[0].Y)+") burned down" {
		t.Errorf("resident mind = %+v, ok %v, want the fire", mind, ok)
	}
}

// A carer whose duty falls due, and a teacher or older child in the
// school morning, are not asked.
func TestReactExcludedCarerAndSchoolMorning(t *testing.T) {
	cw, kid := family(t)
	if len(w_careKids(cw, 0)) == 0 {
		t.Fatalf("family helper: grandparent looks after no small child")
	}
	_ = kid
	cw.villagers[0].person.Spare = -100
	if !cw.reactExcluded(0, Reaction{}) {
		t.Error("a carer at the duty line was not excluded")
	}
	// Spare at the duty line is what excludes: above it, the tick works.
	cw.villagers[0].person.Spare = 0
	if cw.reactExcluded(0, Reaction{}) {
		t.Error("a carer above the duty line was excluded")
	}

	w := shiftWorld(t, 5, 60, reactGo("farmer"))
	w.buildings = append(w.buildings, Building{Kind: "school", Done: true, X: 10, Y: 10})
	w.villagers[2].wasTeacher = true
	if !w.reactExcluded(2, Reaction{}) {
		t.Error("the teacher in the school morning was not excluded")
	}
	w.villagers[3].IsChild, w.villagers[3].bornTick = true, w.tick-100*DayTicks
	if !w.reactExcluded(3, Reaction{}) {
		t.Error("an older child in the school morning was not excluded")
	}
	w.tick = 100 // after schoolMorningEnd (72)
	if w.reactExcluded(2, Reaction{}) || w.reactExcluded(3, Reaction{}) {
		t.Error("a teacher or older child was still excluded after the morning")
	}
}

func w_careKids(w *World, i int) []int { kids, _ := w.Care(i); return kids }

// The panel line says the mood, who it concerns and when: a friend's
// death yesterday, a birth today, a fire two days ago.
func TestReactMindPanelLine(t *testing.T) {
	w := shiftWorld(t, 6, 60, reactGo("farmer"))
	w.adjustRelation(1, 0, 50)
	w.adjustRelation(0, 1, 50)
	w.noteDeath(0)
	ticks(w, 2) // the pending step puts it on the friend's mind
	if mind, ok := w.Mind(1); !ok || mind.Panel != "Sad · its friend "+w.villagers[0].Name+" died today" || mind.Kind != "death" {
		t.Errorf("friend death panel = %+v, ok %v", mind, ok)
	}
	w.tick += DayTicks
	if mind, ok := w.Mind(1); !ok || mind.Panel != "Sad · its friend "+w.villagers[0].Name+" died yesterday" {
		t.Errorf("friend death panel next day = %+v, ok %v", mind, ok)
	}
	w.tick += DayTicks
	if mind, ok := w.Mind(1); !ok || mind.Panel != "Sad · its friend "+w.villagers[0].Name+" died 2 days ago" {
		t.Errorf("friend death panel two days on = %+v, ok %v", mind, ok)
	}

	b := shiftWorld(t, 5, 60, reactGo("farmer"))
	b.adjustRelation(2, 0, 40)
	b.adjustRelation(0, 2, 40)
	b.adjustRelation(2, 1, 40)
	b.birth(0, 0, 1)
	ticks(b, 2) // the pending step puts it on the friend's mind
	if mind, ok := b.Mind(2); !ok || mind.Panel != "Happy · "+b.villagers[0].Name+" and "+b.villagers[1].Name+" had a child today" || mind.Kind != "birth" {
		t.Errorf("birth panel = %+v, ok %v", mind, ok)
	}

	f := shiftWorld(t, 5, 60, reactGo("farmer"))
	f.villagers[1].Home = 0
	f.adjustRelation(2, 1, 45)
	f.noteFire(0)
	want := "Sad · the " + f.buildings[0].Kind + " at (" + fmt.Sprint(f.buildings[0].X) + ", " + fmt.Sprint(f.buildings[0].Y) + ") burned down today"
	if mind, ok := f.Mind(1); !ok || mind.Panel != want || mind.Kind != "fire" {
		t.Errorf("fire panel = %+v, ok %v, want %q", mind, ok, want)
	}
	// A stranger has no mind line at all, and nobody reacts with no trip.
	if _, ok := w.Mind(5); ok {
		t.Error("a stranger has a mind line")
	}
	if _, ok := w.ReactKind(4); ok {
		t.Error("a villager with no trip reports a reaction kind")
	}
	w.villagers[4].reactActive, w.villagers[4].reactTrip = true, Reaction{Kind: "death"}
	if k, ok := w.ReactKind(4); !ok || k != "death" {
		t.Errorf("ReactKind = %q, %v, want death", k, ok)
	}
}

// Conversations put what is on a person's mind first.
func TestReactMindLeadsTalk(t *testing.T) {
	w := shiftWorld(t, 4, 60, reactGo("farmer"))
	w.adjustRelation(1, 0, 50)
	w.adjustRelation(0, 1, 50)
	w.noteDeath(0)
	for range 3 {
		w.Tick()
	}
	if mind, ok := w.Mind(1); !ok || !mind.Sad {
		t.Fatalf("mind = %+v, ok %v", mind, ok)
	}
	tv := w.TalkView(Talk{A: 1, B: 2, Since: w.tick, Day: true})
	if !tv.Pair[0].MindSet || tv.Pair[0].Mind.About != w.villagers[0].Name+" died" {
		t.Errorf("TalkView mind = %+v, want the death", tv.Pair[0].Mind)
	}
}

// Somebody who dies on the way to a grave reacts no more.
func TestTheDeadDoNotReact(t *testing.T) {
	w := NewWorld(1)
	w.villagers[0].reactActive, w.villagers[0].reactTrip.Kind = true, "death"
	if _, ok := w.ReactKind(0); !ok {
		t.Fatal("a living visitor does not react")
	}
	w.villagers[0].Dead = true
	if k, ok := w.ReactKind(0); ok {
		t.Errorf("a dead villager reacts to a %s", k)
	}
}
