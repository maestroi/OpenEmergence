package llm

import (
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// hands lets n adults choose one after the other and counts the jobs.
func hands(v sim.ChoiceView, n int) map[string]int {
	v.Jobs, v.Adults, v.Slot = map[string]int{}, n, "morning"
	for i := 0; i < n; i++ {
		v.Name = strings.Repeat("x", i+1)
		c, _ := (&Stub{}).Choose(v)
		v.Jobs[c.Do]++
	}
	return v.Jobs
}

func TestStubWorksForWinter(t *testing.T) {
	v := sim.ChoiceView{Reserve: 60, Cap: 1500, Tiles: 64, Berries: 40, Wood: 50, Stone: 50, Pop: 40, Season: "spring", Winter: 25, WinterDays: 10}
	food := func(j map[string]int) int { return j["farmer"] + j["forager"] + j["fisher"] }
	spring := food(hands(v, 30))
	v.Season, v.Winter = "autumn", 5
	if autumn := food(hands(v, 30)); autumn <= spring {
		t.Errorf("%d of 30 bring in food in autumn, %d in spring", autumn, spring)
	}
	v.Reserve = 100 // enough for the winter
	if autumn := food(hands(v, 30)); autumn != spring {
		t.Errorf("%d of 30 bring in food with enough in store, %d in spring", autumn, spring)
	}
	v.Season, v.Winter, v.WinterDays, v.Reserve, v.Lacks = "winter", 0, 6, 30, "house"
	if j := hands(v, 30); j["builder"]+j["woodcutter"]+j["quarrier"]+j["farmer"] > 0 {
		t.Errorf("in a winter that is longer than the food lasts: %v", j)
	}
	v.Reserve = 70
	if j := hands(v, 30); j["builder"] == 0 || j["farmer"] > 0 {
		t.Errorf("in a winter with enough food: %v", j)
	}
}

func TestPromptTellsTheSeason(t *testing.T) {
	v := sim.ChoiceView{Name: "Ana", Slot: "morning", Options: sim.ShiftJobs, Reserve: 45, Pop: 20, Season: "autumn", Winter: 5, WinterDays: 10, Age: 33, NearestFoodDist: -1}
	for _, want := range []string{"33 days old", "It is autumn. Winter comes in 5 days and lasts 10", "food for 4.5 days"} {
		if got := choicePrompt(v); !strings.Contains(got, want) {
			t.Errorf("the prompt misses %q:\n%s", want, got)
		}
	}
	v.Season, v.Winter, v.WinterDays = "winter", 0, 7
	if got := choicePrompt(v); !strings.Contains(got, "It is winter for 7 more days") {
		t.Errorf("in winter:\n%s", got)
	}
	for _, untrue := range []string{"bushes refill", "best food per walk", "steady food"} {
		if got := choicePrompt(v); strings.Contains(got, untrue) {
			t.Errorf("in winter the prompt still says %q:\n%s", untrue, got)
		}
	}
	v.Season, v.WinterDays, v.Age = "", 0, -1
	if got := choicePrompt(v); strings.Contains(got, "inter") || strings.Contains(got, "days old") {
		t.Errorf("without the rule:\n%s", got)
	}
}
