package llm

import (
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// teacherView is a morning view for a writer near the school, with the
// school on offer.
func teacherView(on, wanted bool) sim.ChoiceView {
	v := sim.ChoiceView{
		Name: "Ada", Personality: "calm", Slot: "morning",
		Options: sim.ShiftJobs, Tick: 40, Hunger: 10, Energy: 100, Health: 100,
		Home: true, Pop: 45, Adults: 45, Food: 600, Wood: 80, Stone: 60,
		Free: 100, Cap: 300, Reserve: 46, Tiles: 20, Berries: 40,
		CanWrite: true, Pupils: 5, SchoolDist: 5,
		TeacherOn: on, TeacherWanted: wanted,
		Jobs: map[string]int{},
	}
	if on {
		v.Options = append(append([]string{}, sim.ShiftJobs...), "teacher")
	}
	return v
}

func TestTeacherChoice(t *testing.T) {
	// --- the prompt has one teacher line while the job is on offer ---
	on := choicePrompt(teacherView(true, true))
	if !strings.Contains(on, "- teacher:") || strings.Count(on, "- teacher:") != 1 {
		t.Fatal("the prompt does not have exactly one teacher line while it is on offer")
	}
	off := choicePrompt(teacherView(false, false))
	if strings.Contains(off, "teacher") {
		t.Fatal("the prompt mentions the teacher although no school stands")
	}
	// On offer as a job but not in this villager's options: no line.
	noOffer := teacherView(true, true)
	noOffer.Options = sim.ShiftJobs
	if strings.Contains(choicePrompt(noOffer), "- teacher:") {
		t.Fatal("the prompt has a teacher line although the job is not on offer")
	}

	// --- handsFor asks for 1 teacher while a school stands ---
	if n := handsFor(teacherView(true, true))["teacher"]; n != 1 {
		t.Fatalf("handsFor asks %d teachers, want 1", n)
	}
	if n := handsFor(teacherView(false, false))["teacher"]; n != 0 {
		t.Fatalf("handsFor asks %d teachers without a school, want 0", n)
	}

	// --- the stub sends somebody whenever there are pupils ---
	chooses := func(v sim.ChoiceView) bool {
		c, err := NewStub(1).Choose(v)
		if err != nil {
			t.Fatal(err)
		}
		return c.Do == "teacher"
	}
	if !chooses(teacherView(true, true)) {
		t.Fatal("the stub sends nobody although the school has pupils")
	}
	if chooses(teacherView(true, false)) {
		t.Fatal("the stub sends a teacher although no pupils wait")
	}
	// An old writer goes first: a young writer waits while an old one is
	// within reach, but an old writer goes even when another old one is.
	young := teacherView(true, true)
	young.NearWriter = true
	if chooses(young) {
		t.Fatal("a young writer goes while an old writer is within reach")
	}
	old := teacherView(true, true)
	old.Old, old.NearWriter = true, true
	if !chooses(old) {
		t.Fatal("an old writer does not go first")
	}
	// A writer too far from the school does not walk there and miss it.
	far := teacherView(true, true)
	far.SchoolDist = 30
	if chooses(far) {
		t.Fatal("a far writer goes to teach and misses the morning")
	}
	// Nobody who cannot write, and not a second teacher.
	illiterate := teacherView(true, true)
	illiterate.CanWrite = false
	if chooses(illiterate) {
		t.Fatal("the stub sends somebody who cannot write")
	}
	taken := teacherView(true, true)
	taken.Jobs["teacher"] = 1
	if chooses(taken) {
		t.Fatal("the stub sends a second teacher")
	}
}
