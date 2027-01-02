package llm

import (
	"slices"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// woodsman is a morning of somebody who loves cutting wood.
func woodsman() sim.ChoiceView {
	v := morning()
	v.Nature, v.Skills = "strong, shy", map[string]int{"woodcutter": 4}
	v.Tastes = []string{"woodcutter", "quarrier", "builder", "fisher", "farmer", "forager", "hauler", "toolmaker"}
	return v
}

// The favourite job is a preference: people follow it when there is food, take
// the next one they like when it is full, and get food when food is short.
func TestStubFavouriteJob(t *testing.T) {
	do := func(change func(v *sim.ChoiceView)) string {
		v := woodsman()
		v.Reserve = 60
		change(&v)
		c, err := NewStub(1).Choose(v)
		if err != nil {
			t.Fatal(err)
		}
		return c.Do
	}
	if got := do(func(v *sim.ChoiceView) {}); got != "woodcutter" {
		t.Errorf("with plenty of food a woodcutter at heart goes %s", got)
	}
	if got := do(func(v *sim.ChoiceView) { v.Failed = "woodcutter" }); got != "quarrier" {
		t.Errorf("when that work ran out it goes %s, not to the next it likes", got)
	}
	full := func(v *sim.ChoiceView) {
		v.Wood, v.Stone = 200, 100
		v.Jobs = map[string]int{"woodcutter": 9, "quarrier": 9}
	}
	if got := do(full); got != "fisher" {
		t.Errorf("when both are full it goes %s", got)
	}
	for reserve := range 15 {
		v := woodsman()
		v.Reserve = reserve
		jobs := everybody(t, v, 40)
		if food := jobs["farmer"] + jobs["forager"] + jobs["fisher"]; food != 40 {
			t.Errorf("with food for %d tenths of a day %d of 40 get food: %v", reserve, food, jobs)
		}
	}
}

// Fisher is capped only while a site stands open, so a site does not
// stand ready with no builder; a mere lack, with no site yet, leaves
// fisher uncapped like before. Capping on build (site or lack) capped
// fisher on most days and changed every village's play.
func TestStubFisherCappedOnlyWhileSiteOpen(t *testing.T) {
	do := func(change func(v *sim.ChoiceView)) string {
		v := morning()
		v.Reserve = 60
		v.Adults = 20
		v.Tastes = []string{"fisher", "builder", "farmer", "forager", "woodcutter", "quarrier", "hauler", "toolmaker"}
		// Every want is already taken (farmer 1, forager 4, builder
		// 2+20/12 = 3, hauler 1+20/16 = 2, woodcutter and quarrier
		// left/3 each): only the second pass of favourite can
		// answer, and it must not hand the person back to fisher
		// while a site is open.
		v.Jobs = map[string]int{"fisher": 10, "farmer": 1, "forager": 4, "builder": 3, "hauler": 2, "woodcutter": 3, "quarrier": 2}
		change(&v)
		c, err := NewStub(1).Choose(v)
		if err != nil {
			t.Fatal(err)
		}
		return c.Do
	}
	if got := do(func(v *sim.ChoiceView) { v.Site = "house" }); got == "fisher" {
		t.Errorf("with a site open a fisher at heart goes %s, want another job", got)
	}
	if got := do(func(v *sim.ChoiceView) { v.Lacks = "house" }); got != "fisher" {
		t.Errorf("with only a lack and no site a fisher at heart goes %s, want fisher", got)
	}
}

// The prompt says in a few words what somebody is like, and full jobs are off the
// list but still allowed. Without shifts it is the prompt it was.
func TestPeoplePrompt(t *testing.T) {
	v := woodsman()
	v.Jobs = map[string]int{"forager": 9}
	p := choicePrompt(v)
	for _, want := range []string{
		"You are strong, shy. You are a very good woodcutter. Work you like best: woodcutter.",
		"Already full, but nobody stops you: forager.", "Not needed now, but nobody stops you: woodcutter", "- farmer: work for", "- fisher: room for all",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the prompt lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "- forager:") {
		t.Errorf("a full job is on the list:\n%s", p)
	}
	if !strings.Contains(p[strings.Index(p, "Actions:"):], "forager") || !slices.Contains(v.Options, "forager") {
		t.Error("a full job is not allowed any more")
	}
	v.Nature, v.Tastes, v.Skills = "", nil, nil
	if p := choicePrompt(v); strings.Contains(p, "like best") || strings.Contains(p, "Already full") || !strings.Contains(p, "- forager:") {
		t.Errorf("without the rule the prompt changed:\n%s", p)
	}
}
