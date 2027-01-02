package llm

// People (sim/people.go) in both brains: what somebody likes and is
// good at counts, but never more than food.

import (
	"fmt"
	"slices"

	"openemergence/internal/sim"
)

// favourite is the job a villager takes because it likes it, "" when the village
// is short of food: of the jobs it likes well one that misses hands, else the
// first one on its list that has work and isn't full.
func favourite(v sim.ChoiceView, want map[string]int, build bool, good int) string {
	if v.Reserve < good {
		return ""
	}
	for _, missing := range []bool{true, false} {
		for k, job := range v.Tastes {
			if job == v.Failed || !slices.Contains(v.Options, job) {
				continue
			}
			likes := k < likesWell
			if missing && likes && v.Jobs[job] < want[job] {
				return job
			}
			// Fisher is uncapped while no site stands open: with a
			// site open it takes its cap like the others, or whoever
			// likes fishing before building takes the job every
			// morning and the site stands ready with no builder at
			// all. A mere lack (v.Lacks, with no site yet) is not a
			// site: capping on build, which also covers lacks,
			// capped fisher on most days and changed every village.
			if !missing && hasWork(v, job, build, likes) && (job == "fisher" && v.Site == "" || v.Jobs[job] < max(want[job], v.Adults/8)) {
				return job
			}
		}
	}
	return ""
}

const likesWell = 4 // so many jobs at the top of its list a villager likes well

// hasWork reports whether there is anything to do in a job. With a full store,
// whoever likes it well still cuts stone, and plants trees while there are stumps.
func hasWork(v sim.ChoiceView, job string, build, likes bool) bool {
	switch job {
	case "farmer":
		return v.Ripe+v.Bare > 0
	case "forager":
		return v.Berries > 0
	case "woodcutter":
		return v.WoodRoom > 0 || likes && v.Stumps > 0
	case "quarrier":
		return v.StoneRoom > 0 || likes
	case "builder":
		return build
	case "hauler":
		return build && v.Wood+v.Stone > 0
	case "toolmaker":
		return v.ToolsWanted
	}
	return true
}

// bent is what liking a job and being good at it adds to the score of a job.
func bent(v sim.ChoiceView, job string) int {
	n := 3 * v.Skills[job]
	if len(v.Tastes) > 0 && v.Tastes[0] == job {
		n += 8
	}
	return n
}

// levelWords are the words for the levels in a job.
var levelWords = []string{"", "beginning", "fair", "good", "very good", "master"}

// selfLine tells the model what it is like, in a few words; "" without shifts.
func selfLine(v sim.ChoiceView) string {
	if len(v.Tastes) == 0 {
		return ""
	}
	line := ""
	if v.Nature != "" {
		line = " You are " + v.Nature + "."
	}
	best, most := "", 0
	for _, job := range v.Tastes {
		if n := v.Skills[job]; n > most {
			best, most = job, n
		}
	}
	if best != "" {
		line += fmt.Sprintf(" You are a %s %s.", levelWords[most], best)
	}
	return line + " Work you like best: " + v.Tastes[0] + "."
}
