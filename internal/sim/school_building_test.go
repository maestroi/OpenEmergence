package sim

import (
	"slices"
	"testing"
)

// schoolTownWorld is a town (stage 2) with food, stores and homes enough
// for lacks() to reach the archive and the school, a writer alive and no
// archive or school yet.
func schoolTownWorld(t *testing.T) *World {
	t.Helper()
	w := NewWorld(1)
	w.SetBrain(always("none"))
	w.calendar = calendar{Year: 1, Ages: true}
	w.village = Village{Food: 500, Wood: 500, Stone: 500}
	w.Rules().Set("hunger_per_tick", 0)
	w.stage = 2
	w.villagers = w.villagers[:5]
	for i := range w.villagers {
		v := &w.villagers[i]
		v.Hunger, v.Energy, v.Health = 0, 100, 100
		v.person.Stats = [4]int{5, 5, 5, 5}
	}
	feedFields(w)
	for k := range 4 {
		w.buildings = append(w.buildings, Building{Kind: "storehouse", X: 10 + k*8, Y: 10, Done: true})
	}
	for k := range 2 {
		w.buildings = append(w.buildings, Building{Kind: "house", X: 10 + k*8, Y: 20, Done: true})
	}
	for i := range w.villagers {
		w.villagers[i].Home = 4 + i%2 // the two houses
	}
	w.villagers[0].CanWrite = true
	w.villagers[0].bornTick = -100 * DayTicks
	return w
}

func TestSchoolSpecAndRules(t *testing.T) {
	wood, stone, work, ok := BuildingSpec("school")
	if !ok || wood != 24 || stone != 10 || work != 40 {
		t.Fatalf("school spec %d/%d/%d (ok %v), want 24/10/40", wood, stone, work, ok)
	}
	if fw, fh, ok := BuildingSpan("school"); !ok || fw != 4 || fh != 3 {
		t.Fatalf("school footprint %dx%d (ok %v), want 4x3", fw, fh, ok)
	}
	w := NewWorld(1)
	if got := w.specFor("school"); got.wood != 24 || got.stone != 10 || got.work != 40 || got.fw != 4 || got.fh != 3 {
		t.Fatalf("specFor(school) %+v, want the rules' 24/10/40, 4x3", got)
	}
	if err := w.SetRule("school_wood", 30); err != nil {
		t.Fatal(err)
	}
	if got := w.specFor("school"); got.wood != 30 {
		t.Fatalf("specFor(school) wood %d after school_wood 30, want 30", got.wood)
	}
	if !slices.Contains(JobNames, "teacher") {
		t.Fatal("JobNames has no teacher")
	}
	if got := w.Rule("school_mornings"); got != 10 {
		t.Fatalf("school_mornings %d, want 10", got)
	}
	if got := w.Rule("school_morning_days"); got != 3 {
		t.Fatalf("school_morning_days %d, want 3", got)
	}
	if got := w.Rule("school_children"); got != 4 {
		t.Fatalf("school_children %d, want 4", got)
	}
}

func TestSchoolWanted(t *testing.T) {
	w := schoolTownWorld(t)
	if w.wantsSchool() {
		t.Fatal("a village with no archive wants a school")
	}
	w.buildings = append(w.buildings, Building{Kind: "archive", X: 30, Y: 10, Done: true})
	if w.wantsSchool() {
		t.Fatal("a village with no children wants a school")
	}
	for k := 1; k < 5; k++ { // four children; villager 0 stays the grown writer
		w.villagers[k].IsChild = true
		w.villagers[k].bornTick = -50 * DayTicks
	}
	if !w.wantsSchool() {
		t.Fatal("archive, a writer and four children: the village wants no school")
	}
	// A child who can write is not a grown writer.
	w.villagers[0].CanWrite = false
	if w.wantsSchool() {
		t.Fatal("a village with no grown writer wants a school")
	}
	w.villagers[0].CanWrite = true
	// A begun school is already wanted, so no second one.
	w.buildings = append(w.buildings, Building{Kind: "school", X: 40, Y: 10, Task: "build"})
	if w.wantsSchool() {
		t.Fatal("a begun school is wanted again")
	}
	// A finished school stands: wanted no more.
	w.buildings[len(w.buildings)-1].Done = true
	if w.wantsSchool() {
		t.Fatal("a standing school is wanted again")
	}
	// A burned school is a ruin: wanted again.
	w.buildings[len(w.buildings)-1].Task = "ruin"
	if !w.wantsSchool() {
		t.Fatal("a burned school is not wanted again")
	}
}

func TestSchoolLacksAfterArchive(t *testing.T) {
	w := schoolTownWorld(t)
	if got := w.lacks(); got != "archive" {
		t.Fatalf("lacks() %q, want archive (a town with a writer)", got)
	}
	w.buildings = append(w.buildings, Building{Kind: "archive", X: 30, Y: 10, Done: true})
	for k := 1; k < 5; k++ { // four children; villager 0 stays the grown writer
		w.villagers[k].IsChild = true
		w.villagers[k].bornTick = -50 * DayTicks
	}
	if got := w.lacks(); got != "school" {
		t.Fatalf("lacks() %q, want school after the archive", got)
	}
	w.buildings = append(w.buildings, Building{Kind: "school", X: 40, Y: 10, Done: true})
	if got := w.lacks(); got == "school" {
		t.Fatal("lacks() names the school once it stands")
	}
	if got := w.Gives(len(w.buildings) - 1); got == "" {
		t.Fatal("the school gives nothing in the page state")
	}
}

func TestTeacherGating(t *testing.T) {
	w := schoolTownWorld(t)
	if w.teacherOn() {
		t.Fatal("teacherOn with no school standing")
	}
	if n, limited := w.places("teacher"); n != 0 || limited {
		t.Fatalf("places(teacher) %d/%v with no school, want 0/false", n, limited)
	}
	if slices.Contains(w.slotOptions("morning"), "teacher") {
		t.Fatal("teacher is on offer with no school standing")
	}
	if w.allowed("school") {
		t.Fatal("a school is allowed with no archive")
	}
	if reason := w.proposeReason("school", 20, 20); reason == "" {
		t.Fatal("proposing a school with no archive is not refused")
	}

	w.buildings = append(w.buildings, Building{Kind: "archive", X: 30, Y: 10, Done: true})
	for k := 1; k < 5; k++ {
		w.villagers[k].IsChild = true
		w.villagers[k].bornTick = -50 * DayTicks
	}
	if !w.allowed("school") {
		t.Fatal("a school is not allowed once the village wants one")
	}
	w.buildings = append(w.buildings, Building{Kind: "school", X: 40, Y: 10, Done: true})
	if w.allowed("school") {
		t.Fatal("a school is allowed once it stands")
	}
	if !w.teacherOn() {
		t.Fatal("teacherOn with a school standing")
	}
	if n, limited := w.places("teacher"); n != 1 || !limited {
		t.Fatalf("places(teacher) %d/%v, want 1/true", n, limited)
	}
	if got := w.placesOf()["teacher"]; got != 1 {
		t.Fatalf("placesOf[teacher] %d, want 1", got)
	}
	if !slices.Contains(w.slotOptions("morning"), "teacher") {
		t.Fatal("teacher is not on offer with a school standing")
	}
	// Only somebody who can write may take it.
	w.villagers[0].CanWrite = false
	if slices.Contains(w.offeredJobs(0, "morning"), "teacher") {
		t.Fatal("teacher is offered to somebody who cannot write")
	}
	w.villagers[0].CanWrite = true
	if !slices.Contains(w.offeredJobs(0, "morning"), "teacher") {
		t.Fatal("teacher is not offered to somebody who can write")
	}
	if reason := w.proposeReason("school", 20, 20); reason != "a school already stands" {
		t.Fatalf("proposeReason %q, want a school already stands", reason)
	}
	// A burned school: the teacher job goes, and the school is wanted again.
	w.buildings[len(w.buildings)-1].Task = "ruin"
	w.buildings[len(w.buildings)-1].Burn = 1
	if w.teacherOn() {
		t.Fatal("teacherOn with a burned school")
	}
}
