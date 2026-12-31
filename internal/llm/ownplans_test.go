package llm

import (
	"slices"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestStubPlanChoicePicksAnOffer(t *testing.T) {
	v := sim.ChoiceView{
		Name: "Mira", Slot: "plan", Tick: 1440,
		Options: []string{"trade:builder", "closer:Ada", "no plan"},
		Candidates: []sim.OwnPlanCandidate{
			{Kind: "trade", Job: "builder", Level: 0, Target: 1},
			{Kind: "closer", Other: "Ada", Score: 12},
		},
		Tastes: []string{"builder", "farmer"}, Charisma: 7,
	}
	got, err := NewStub(1).Choose(v)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(v.Options, got.Do) {
		t.Errorf("stub answered %q, not on offer %v", got.Do, v.Options)
	}
	if got.Source != "stub" || got.Why == "" {
		t.Errorf("plan answer needs a source and a why: %+v", got)
	}
	// With nothing on offer, the stub chooses no plan.
	got, err = NewStub(1).Choose(sim.ChoiceView{Name: "Mira", Slot: "plan", Options: []string{"no plan"}})
	if err != nil || got.Do != "no plan" {
		t.Errorf("empty offer: got %+v, err %v", got, err)
	}
}

func TestChoicePromptCarriesThePlan(t *testing.T) {
	v := morning()
	v.Plan = sim.PlanView{Kind: "trade", Job: "builder", Level: 1, Target: 2, Day: 3, Why: "likes building"}
	if p := choicePrompt(v); !strings.Contains(p, "Your plan: become a fair builder (level 1 of 2), day 3") {
		t.Errorf("morning prompt lacks the plan line:\n%s", p)
	}
	v.Slot, v.Options, v.Plan = "evening", sim.EveningChoices, sim.PlanView{Kind: "closer", Other: "Ada", Score: 12, Day: 2}
	if p := choicePrompt(v); !strings.Contains(p, "get closer to Ada") || !strings.Contains(p, "Your plan is to get closer to Ada") {
		t.Errorf("evening prompt lacks the closer plan:\n%s", p)
	}
}

func TestPlanPromptNamesTheCandidates(t *testing.T) {
	v := sim.ChoiceView{
		Name: "Mira", Personality: "quiet", Slot: "plan", Tick: 1440,
		Options:    []string{"trade:builder", "closer:Ada", "no plan"},
		Candidates: []sim.OwnPlanCandidate{{Kind: "trade", Job: "builder", Level: 0, Target: 1}, {Kind: "closer", Other: "Ada", Score: 12}},
		Tastes:     []string{"builder"}, Hunger: 30, Energy: 90, Health: 100, Reserve: 90,
	}
	p := planPrompt(v)
	for _, want := range []string{"trade:builder", "closer:Ada", "no plan", "levelWords"} {
		if want == "levelWords" {
			continue
		}
		if !strings.Contains(p, want) {
			t.Errorf("plan prompt lacks %q:\n%s", want, p)
		}
	}
}
