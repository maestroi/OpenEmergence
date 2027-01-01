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

// The built-in brain's "why" for a plan is a reason, not the wish
// restated: the panel line already states the wish.
func TestStubPlanWhyIsAReasonNotTheWish(t *testing.T) {
	cases := []struct {
		name  string
		view  sim.ChoiceView
		not   []string
		anyOf []string
	}{
		{
			name: "trade liked",
			view: sim.ChoiceView{Name: "Mira", Slot: "plan", Tick: 1440,
				Options:    []string{"trade:builder", "no plan"},
				Candidates: []sim.OwnPlanCandidate{{Kind: "trade", Job: "builder", Level: 0, Target: 1}},
				Tastes:     []string{"builder", "farmer"}},
			not:   []string{"wants to become a beginning builder"},
			anyOf: []string{"likes builder", "good at builder", "bent for builder"},
		},
		{
			name: "teacher who can write",
			view: sim.ChoiceView{Name: "Mira", Slot: "plan", Tick: 1440,
				Options:    []string{"teach", "no plan"},
				Candidates: []sim.OwnPlanCandidate{{Kind: "teacher", Level: 1, Target: 1}},
				Pupils:     3},
			not:   []string{"wants to become the teacher"},
			anyOf: []string{"children need a teacher", "likes the children"},
		},
		{
			name: "teacher learning to write",
			view: sim.ChoiceView{Name: "Mira", Slot: "plan", Tick: 1440,
				Options:    []string{"teach", "no plan"},
				Candidates: []sim.OwnPlanCandidate{{Kind: "teacher", Level: 0, Target: 1}},
				Pupils:     3},
			not:   []string{"wants to learn to write, then become the teacher", "wants to become the teacher"},
			anyOf: []string{"children need a teacher who can write", "likes the children"},
		},
		{
			name: "near after a loss",
			view: sim.ChoiceView{Name: "Freya", Slot: "plan", Tick: 1440,
				Options:    []string{"near:Ana", "no plan"},
				Candidates: []sim.OwnPlanCandidate{{Kind: "near", Other: "Ana", Rel: "parent", Score: 19}},
				Mind:       "Per died"},
			not:   []string{"wants to live near Ana"},
			anyOf: []string{"just lost Per"},
		},
		{
			name: "near family",
			view: sim.ChoiceView{Name: "Freya", Slot: "plan", Tick: 1440,
				Options:    []string{"near:Ana", "no plan"},
				Candidates: []sim.OwnPlanCandidate{{Kind: "near", Other: "Ana", Rel: "parent", Score: 19}}},
			not:   []string{"wants to live near Ana"},
			anyOf: []string{"misses its parent", "is close to Ana"},
		},
		{
			name: "closer",
			view: sim.ChoiceView{Name: "Mira", Slot: "plan", Tick: 1440,
				Options:    []string{"closer:Ada", "no plan"},
				Candidates: []sim.OwnPlanCandidate{{Kind: "closer", Other: "Ada", Score: 12}},
				Charisma:   7},
			not:   []string{"wants to get closer to Ada"},
			anyOf: []string{"has met Ada", "likes Ada"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewStub(1).Choose(tc.view)
			if err != nil {
				t.Fatal(err)
			}
			if got.Why == "" {
				t.Fatalf("plan answer has no why: %+v", got)
			}
			for _, bad := range tc.not {
				if strings.Contains(strings.ToLower(got.Why), bad) {
					t.Errorf("why %q restates the wish (%q)", got.Why, bad)
				}
			}
			ok := false
			for _, want := range tc.anyOf {
				if strings.Contains(got.Why, want) {
					ok = true
				}
			}
			if !ok {
				t.Errorf("why %q, want one of %v", got.Why, tc.anyOf)
			}
		})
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
