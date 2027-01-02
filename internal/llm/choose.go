package llm

// Choices (sim/shift.go): what a villager does today and this evening. The
// built-in brain weighs what the village lacks; the model gets a short prompt
// and must answer with one of the options.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"openemergence/internal/sim"
)

// ChoiceMaxTokens is enough for {"do": …, "why": …}.
const ChoiceMaxTokens = 80

// Why the built-in brain takes a job.
const (
	lovesWork    = "loves the work, and there is food enough"
	villageNeeds = "the village needs it"
)

// Food reserves in tenths of a day.
const (
	reserveEmpty = 3 // work on tonight
	reserveShort = 8 // building waits
	reserveGood  = 20
)

// Choose picks the job where the most hands are missing, with a small bent of
// the villager's own; the evening is for company unless the store is empty.
func (s *Stub) Choose(v sim.ChoiceView) (sim.Choice, error) {
	if v.Slot == "plan" {
		// A plan is a wish: pick the candidate it likes best — a trade
		// it likes, the person it is nearest to becoming friends
		// with, teaching, or living near somebody it loves. "no plan"
		// only when nothing is on offer.
		if len(v.Candidates) == 0 {
			return sim.Choice{Do: "no plan", Why: "nothing to wish for", Source: "stub"}, nil
		}
		best, most := v.Candidates[0], -1<<30
		for _, c := range v.Candidates {
			score := int(nameHash(v.Name+c.Kind+c.Job+c.Other)%7) - 3
			switch c.Kind {
			case "trade":
				score += 20 - 3*slices.Index(v.Tastes, c.Job) + (c.Target-c.Level)*4
			case "closer":
				score += c.Score + (v.Charisma-5)*2
			case "teacher":
				if c.Level >= 1 {
					score += 18
					if v.TeacherWanted {
						score += 8
					}
				} else {
					score += 10 // learning to write first is a longer wish
				}
			case "near":
				score += min(c.Score, 10)
				if c.Rel != "close friend" {
					score += 14 // family before friends
				} else {
					score += 5
				}
			}
			if score > most {
				best, most = c, score
			}
		}
		return sim.Choice{Do: ownPlanOption(best), Why: stubPlanWhy(v, best), Source: "stub"}, nil
	}
	if v.Slot == "invent" {
		return stubInvent(v), nil
	}
	if v.Slot == "react" {
		// Closer people go more often, and sociable ones more often
		// than shy ones. A small draw from the name and the event
		// keeps it a choice, not a rule.
		score := v.React.Feeling/2 + (v.Charisma-5)*3
		if v.React.Close {
			score += 10
		}
		score += int(nameHash(v.Name+fmt.Sprint(v.React.Tick))%41) - 20
		if score >= 21 {
			return sim.Choice{Do: "go there", Why: "wants to be there", Source: "stub"}, nil
		}
		return sim.Choice{Do: "carry on", Why: "the work waits", Source: "stub"}, nil
	}
	if v.Slot == "evening" {
		if v.Reserve < reserveEmpty {
			return sim.Choice{Do: "work on", Why: "the store is nearly empty", Source: "stub"}, nil
		}
		if v.Plan.Kind == "closer" {
			return sim.Choice{Do: "company", Why: "wants to spend the evening with " + v.Plan.Other, Source: "stub"}, nil
		}
		return sim.Choice{Do: "company", Why: "the day's work is done", Source: "stub"}, nil
	}
	want, left := map[string]int{}, v.Adults
	put := func(job string, n int) {
		n = min(n, left)
		want[job] += n
		left -= n
	}
	build, good, quarry := v.Site != "" || v.Lacks != "", reserveGood, reserveGood
	switch v.Season {
	case "winter": // the fields rest; with too little food until spring everybody looks for more
		if v.Reserve < 10*v.WinterDays {
			build = false
		}
		good = max(good, 10*v.WinterDays)
		quarry = good
		put("farmer", (v.Ripe+v.Bare+15)/16)
	case "summer", "autumn": // work ahead
		good = max(good, 10*v.WinterDays)
		fallthrough
	default:
		put("farmer", max(1, (v.Tiles+15)/16))
	}
	if v.Reserve < reserveShort {
		put("forager", min(8, v.Berries/8+1))
	} else {
		put("forager", min(4, v.Berries/8+1))
	}
	builders, haulers := 2+v.Adults/12, 1+v.Adults/16
	if v.Task != "" {
		builders, haulers = taskBuilders, taskHaulers
	}
	if build {
		put("builder", builders)
	}
	if build && (v.Wood > 0 || v.Stone > 0) { // a site wants what the store holds
		put("hauler", haulers)
	}
	if v.Reserve < 15 {
		put("fisher", left/2)
	}
	if v.Wood < 20 && build {
		put("woodcutter", 1+left/4)
	}
	if v.Stone < 10 && build {
		put("quarrier", 1+left/4)
	}
	if v.Reserve >= good && v.Wood < v.Cap/5 { // well fed: spare hands stock up for the next house
		put("woodcutter", left/3)
	}
	if v.Reserve >= quarry && v.Stone < v.Cap/10 { // stone is far away and holds up all building: also before winter
		put("quarrier", left/3)
	}
	if v.ToolsWanted { // goal-7 M3, GOAL "The new job": one toolmaker while tools are short
		put("toolmaker", 1)
	}
	fav := favourite(v, want, build, good)
	foodFav := fav == "farmer" || fav == "forager" || fav == "fisher"
	if v.Plan.Kind == "teacher" && v.CanWrite && v.TeacherWanted && v.Failed != "teacher" && slices.Contains(v.Options, "teacher") && v.Reserve >= reserveShort && v.Jobs["teacher"] == 0 && (v.SchoolDist < 0 || v.SchoolDist <= sim.SchoolReach) {
		// A teacher plan steers the morning to the school when the
		// village can spare a hand; hunger and the village's lack
		// still come first. Unlike the ordinary teacher pick below,
		// a plan holder is not held back by an old writer living
		// nearer the school: the wish is to teach, and any writer
		// at the door teaches the morning.
		return sim.Choice{Do: "teacher", Why: "teaches the children in the morning", Source: "stub"}, nil
	}
	if v.Plan.Kind == "teacher" && v.Plan.Level < 1 && !foodFav && v.Reserve >= reserveShort && v.Failed != "builder" && slices.Contains(v.Options, "builder") && (v.Site == "archive" || v.Lacks == "archive") {
		// Learning to write is the first step: build on the archive
		// site beside a writer — but never pull somebody off a
		// food job to do it.
		return sim.Choice{Do: "builder", Why: "learns to write building the archive", Source: "stub"}, nil
	}
	if v.TeacherWanted && v.CanWrite && v.Failed != "teacher" && slices.Contains(v.Options, "teacher") && v.Jobs["teacher"] == 0 && (v.SchoolDist < 0 || v.SchoolDist <= sim.SchoolReach) && (v.Old || !v.NearWriter) {
		// school: somebody teaches whenever there are pupils, an old
		// person first — a writer too far from the school does not walk
		// there and miss the morning, and a young writer waits while an
		// old writer within reach of the school lives.
		return sim.Choice{Do: "teacher", Why: "teaches the children in the morning", Source: "stub"}, nil
	}
	if v.Plan.Kind == "trade" && v.Reserve >= 40 && (fav == "" && v.Reserve >= good || fav == v.Plan.Job || !foodFav) && v.Failed != v.Plan.Job && slices.Contains(v.Options, v.Plan.Job) && v.Jobs[v.Plan.Job] <= max(1, v.Adults/8) {
		// A trade plan steers the morning unless the holder's
		// favourite is a food job: it never pulls somebody off
		// farmer, forager or fisher, and hunger comes first.
		return sim.Choice{Do: v.Plan.Job, Why: "working toward becoming a " + levelWords[min(v.Plan.Target, len(levelWords)-1)] + " " + v.Plan.Job, Source: "stub"}, nil
	}
	if fav != "" {
		return sim.Choice{Do: fav, Why: lovesWork, Source: "stub"}, nil
	}
	put("forager", left/2)
	put("fisher", left)
	best, most := "", 0
	for _, job := range sim.ShiftJobs {
		if job == v.Failed {
			continue
		}
		if (job == "toolmaker" || noPlace(v, job)) && !slices.Contains(v.Options, job) { // not on offer: never answer it
			continue
		}
		score := -50
		if want[job] > 0 {
			score = 10 * (want[job] - v.Jobs[job])
		}
		score += int(nameHash(v.Name+job)%8) + bent(v, job)
		if best == "" || score > most {
			best, most = job, score
		}
	}
	return sim.Choice{Do: best, Why: villageNeeds, Source: "stub"}, nil
}

const choiceSystem = `You are one villager in a small village. You choose what to do with your day; your body eats, sleeps and carries by itself.
Jobs: farmer (grows crops, best food while there are field tiles), forager (berries, fast food), fisher (fish, slow but never runs out), woodcutter (wood), quarrier (stone), builder (raises farm plots, storehouses and houses; fetches what the site needs), hauler (carries the site's materials from the storehouse).
A village needs food first, then homes. When a job has enough hands, another job helps more. Follow your own nature too.
Reply with JSON only: {"do": one of the actions, "why": "under 10 words, in your own voice"}`

// Choose asks the model. An answer that is late, broken or not on offer
// becomes the built-in choice, marked and counted as a failure.
const reactSystem = `You are one villager in a small village. Something has happened to someone close to you. You choose whether to go there or carry on with your work.
Reply with JSON only: {"do": one of the actions, "why": "under 10 words, in your own voice"}`

const planSystem = `You are one villager in a small village. You make a plan of your own that lasts for days, or choose no plan. A plan is a wish, not an order: hunger, small children and what the village lacks come first.
Reply with JSON only: {"do": one of the actions, "why": "under 10 words, why you want it, not the wish itself, in your own voice"}`

// HTTPClient.Choose for a plan: the model chooses from what it knows of
// itself — character, work, family, friends and what is on its mind.
func (c *HTTPClient) Choose(v sim.ChoiceView) (sim.Choice, error) {
	if v.Slot == "plan" {
		var reply struct {
			Do  string `json:"do"`
			Why string `json:"why"`
		}
		content, err := c.chatAfterTalk(planSystem, planPrompt(v), ChoiceMaxTokens, true, false, v.Options...)
		if err == nil {
			if json.Unmarshal([]byte(content), &reply) != nil {
				err = errors.New("invalid JSON reply")
			} else if !slices.Contains(v.Options, reply.Do) {
				err = fmt.Errorf("%q is not an option", reply.Do)
			}
		}
		if err == nil {
			return sim.Choice{Do: reply.Do, Why: reply.Why, Source: "model"}, nil
		}
		fb, _ := (&Stub{}).Choose(v)
		fb.Source = "fallback"
		atomic.AddInt64(&c.failed, 1)
		logFailure(v.Name, err)
		fb.Why = plainFailure(v.Name) + " fallback: " + fb.Why
		return fb, nil
	}
	if v.Slot == "invent" {
		return c.chooseInvent(v), nil
	}
	if v.Slot == "react" {
		var reply struct {
			Do  string `json:"do"`
			Why string `json:"why"`
		}
		content, err := c.chatAfterTalk(reactSystem, reactPrompt(v), ChoiceMaxTokens, true, false, v.Options...)
		if err == nil {
			if json.Unmarshal([]byte(content), &reply) != nil {
				err = errors.New("invalid JSON reply")
			} else if !slices.Contains(v.Options, reply.Do) {
				err = fmt.Errorf("%q is not an option", reply.Do)
			}
		}
		if err == nil {
			return sim.Choice{Do: reply.Do, Why: reply.Why, Source: "model"}, nil
		}
		fb, _ := (&Stub{}).Choose(v)
		fb.Source = "fallback"
		atomic.AddInt64(&c.failed, 1)
		logFailure(v.Name, err)
		fb.Why = plainFailure(v.Name) + " fallback: " + fb.Why
		return fb, nil
	}
	tokens := ChoiceMaxTokens
	if c.MaxTokens > 0 || c.Think {
		tokens = c.decisionMaxTokens()
	}
	var reply struct {
		Do  string `json:"do"`
		Why string `json:"why"`
	}
	// How to spend the evening can wait a moment: everybody chooses at the same
	// time, just when people begin to talk (talk.go).
	content, err := c.chatAfterTalk(choiceSystem, choicePrompt(v), tokens, true, v.Slot == "evening", v.Options...)
	if err == nil {
		if json.Unmarshal([]byte(content), &reply) != nil {
			err = errors.New("invalid JSON reply")
		} else if !slices.Contains(v.Options, reply.Do) {
			err = fmt.Errorf("%q is not an option", reply.Do)
		}
	}
	if err == nil {
		return sim.Choice{Do: reply.Do, Why: reply.Why, Source: "model"}, nil
	}
	fb, _ := (&Stub{}).Choose(v)
	fb.Source = "fallback"
	if errors.Is(err, ErrNoFreeSlot) {
		fb.Why = "no free slot, fallback: " + fb.Why
	} else {
		atomic.AddInt64(&c.failed, 1)
		logFailure(v.Name, err)
		fb.Why = plainFailure(v.Name) + " fallback: " + fb.Why
		if errors.Is(err, context.DeadlineExceeded) {
			fb.Why += " (timed out)"
		}
	}
	return fb, nil
}

// reactPrompt tells what happened, to whom, how the villager feels
// about that person, its character and its work — and, like
// choicePrompt, its age, how long the stock food lasts, and the
// season and how long until winter, when the years rule says them.
func reactPrompt(v sim.ChoiceView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are %s: %s.", v.Name, v.Personality)
	if v.Season != "" && v.Age >= 0 {
		fmt.Fprintf(&b, " You are %d days old.", v.Age)
	}
	if v.Nature != "" {
		fmt.Fprintf(&b, " You are %s.", v.Nature)
	}
	if v.Last != "" {
		fmt.Fprintf(&b, " Your work today is %s.", v.Last)
	}
	switch v.React.Kind {
	case "birth":
		fmt.Fprintf(&b, " %s had a child: %s.", v.React.Other, v.React.Subject)
	case "death":
		fmt.Fprintf(&b, " %s died.", v.React.Subject)
	case "fire":
		fmt.Fprintf(&b, " The %s at %s burned down.", v.React.Subject, v.React.Other)
	}
	switch {
	case v.React.Close:
		b.WriteString(" That person is family to you.")
	case v.React.Feeling >= sim.FriendAt:
		b.WriteString(" That person is a good friend of yours.")
	case v.React.Feeling > 0:
		b.WriteString(" You like that person.")
	case v.React.Feeling < 0:
		b.WriteString(" You do not care much for that person.")
	}
	fmt.Fprintf(&b, " Hunger %d, energy %d, health %d (of 100).", v.Hunger, v.Energy, v.Health)
	fmt.Fprintf(&b, " The village has stock food for %s days.", days(v.Reserve))
	switch {
	case v.Season == "winter":
		fmt.Fprintf(&b, " It is winter for %d more days: nothing grows, fishing is slow, and the food in store has to last.", v.WinterDays)
	case v.Season != "" && v.Winter > 0:
		fmt.Fprintf(&b, " It is %s. Winter comes in %d days and lasts %d: then nothing grows, and the village lives on the food in store.", v.Season, v.Winter, v.WinterDays)
	case v.Season != "":
		fmt.Fprintf(&b, " It is %s.", v.Season)
	}
	b.WriteString(" Go there, or carry on with your work? Standing with the others takes an hour.")
	fmt.Fprintf(&b, " Actions: %s.", strings.Join(v.Options, ", "))
	return b.String()
}

// planPrompt tells what plans are on offer and what the villager knows
// of itself, its work, its family, its friends and its mind.
func planPrompt(v sim.ChoiceView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are %s: %s.", v.Name, v.Personality)
	if v.Season != "" && v.Age >= 0 {
		fmt.Fprintf(&b, " You are %d days old.", v.Age)
	}
	b.WriteString(selfLine(v))
	if v.Last != "" {
		fmt.Fprintf(&b, " Your work lately is %s.", v.Last)
	}
	if v.Partner != "" {
		fmt.Fprintf(&b, " Your partner is %s.", v.Partner)
	}
	if len(v.Friends) > 0 {
		fmt.Fprintf(&b, " Friends: %s.", strings.Join(v.Friends[:min(3, len(v.Friends))], ", "))
	}
	if v.Mind != "" {
		fmt.Fprintf(&b, " On your mind: %s.", v.Mind)
	}
	b.WriteString(" Plans on offer:")
	for _, c := range v.Candidates {
		switch c.Kind {
		case "trade":
			fmt.Fprintf(&b, " %s: get better at %s, from %s to %s.", ownPlanOption(c), c.Job, levelWords[c.Level], levelWords[c.Target])
		case "closer":
			fmt.Fprintf(&b, " %s: get closer to %s, friendship %d of %d.", ownPlanOption(c), c.Other, c.Score, sim.FriendAt)
		case "teacher":
			if c.Level >= 1 {
				fmt.Fprintf(&b, " %s: become the teacher, teach at the school in the morning.", ownPlanOption(c))
			} else {
				fmt.Fprintf(&b, " %s: learn to write first, then become the teacher.", ownPlanOption(c))
			}
		case "near":
			fmt.Fprintf(&b, " %s: live near your %s %s, %d squares from %s's home.", ownPlanOption(c), c.Rel, c.Other, c.Score, c.Other)
		}
	}
	b.WriteString(" You may also choose no plan. Plans last for days and are a wish, not an order.")
	fmt.Fprintf(&b, " Hunger %d, energy %d, health %d (of 100).", v.Hunger, v.Energy, v.Health)
	fmt.Fprintf(&b, " The village has stock food for %s days.", days(v.Reserve))
	fmt.Fprintf(&b, " Actions: %s.", strings.Join(v.Options, ", "))
	return b.String()
}

// stubPlanWhy is the built-in brain's reason for a plan, read off
// what the view knows of the person: a job it likes, the children
// who need a teacher, a person on its mind, or family it is far
// from. It never repeats the wish itself — the panel line states
// the wish, and this is the why.
func stubPlanWhy(v sim.ChoiceView, c sim.OwnPlanCandidate) string {
	switch c.Kind {
	case "trade":
		if slices.Index(v.Tastes, c.Job) < 4 {
			return "likes " + c.Job
		}
		if v.Skills[c.Job] >= 2 {
			return "is good at " + c.Job
		}
		return "has a bent for " + c.Job
	case "closer":
		if c.Score >= 15 {
			return "likes " + c.Other + " a lot"
		}
		return "has met " + c.Other
	case "teacher":
		if c.Level < 1 {
			return "the children need a teacher who can write"
		}
		if v.Pupils > 0 {
			return "the children need a teacher"
		}
		return "likes the children"
	case "near":
		if strings.HasSuffix(v.Mind, " died") {
			return "just lost " + strings.TrimSuffix(v.Mind, " died")
		}
		if c.Rel != "" && c.Rel != "close friend" {
			return "misses its " + c.Rel
		}
		return "is close to " + c.Other
	}
	return ""
}

// ownPlanOption words a candidate the way the choices name it.
func ownPlanOption(c sim.OwnPlanCandidate) string {
	switch c.Kind {
	case "trade":
		return "trade:" + c.Job
	case "near":
		return "near:" + c.Other
	case "teacher":
		return "teach" // the plan answer; the morning job answer is "teacher"
	}
	return "closer:" + c.Other
}

// days writes tenths of a day as days.
func days(tenths int) string { return fmt.Sprintf("%d.%d", tenths/10, tenths%10) }

// choicePrompt tells a villager how it and the village are doing and what it
// can choose. The wording was measured with Qwen 3.5 9B
// (docs/GOAL-6-SIMULATION-REVIEW.md, 4.4): small models follow "hands
// missing" and "can wait", so those have to be true.
func choicePrompt(v sim.ChoiceView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are %s: %s.", v.Name, v.Personality)
	if v.Season != "" && v.Age >= 0 {
		fmt.Fprintf(&b, " You are %d days old.", v.Age)
	}
	if v.Caring > 0 { // sim/care.go
		fmt.Fprintf(&b, " You look after %d small children, so you get about %d%% of a day's work done.", v.Caring, v.Works)
	} else if v.Works > 0 && v.Works < 100 {
		fmt.Fprintf(&b, " You are old and get about %d%% of a day's work done.", v.Works)
	}
	b.WriteString(selfLine(v))
	if v.Last != "" {
		fmt.Fprintf(&b, " Last you worked as %s.", v.Last)
	}
	if !v.Home {
		b.WriteString(" You sleep outside.")
	}
	fmt.Fprintf(&b, " Hunger %d, energy %d, health %d (of 100).\n", v.Hunger, v.Energy, v.Health)
	// GOAL.md "What comes first for an AI" keeps goal 5's list for the live
	// prompt: the food it carries and the nearest food it knows of, with the
	// distance, plus the village's stock (below) and what it may do (at the
	// end, the Actions line).
	fmt.Fprintf(&b, " Carry: %d food in hand.", v.Carry)
	if v.NearestFoodDist >= 0 {
		fmt.Fprintf(&b, " Nearest food: %s at %d,%d — distance %d steps.\n", v.NearestFood, v.NearestFoodX, v.NearestFoodY, v.NearestFoodDist)
	} else {
		b.WriteString(" Nearest food: none known.\n")
	}
	state := "plenty"
	switch {
	case v.Reserve < 5:
		state = "almost none, danger"
	case v.Reserve < 12:
		state = "low"
	case v.Reserve < 25:
		state = "enough for now"
	}
	fmt.Fprintf(&b, "Village: %d people, stock food for %s days (%s), wood %d, stone %d, store %d%% full. %d adults without a bed.\n",
		v.Pop, days(v.Reserve), state, v.Wood, v.Stone, 100*(v.Cap-v.Free)/max(1, v.Cap), v.Outside)
	switch {
	case v.Season == "winter":
		fmt.Fprintf(&b, "It is winter for %d more days: nothing grows, fishing is slow, and the food in store has to last.\n", v.WinterDays)
	case v.Season != "" && v.Winter > 0:
		fmt.Fprintf(&b, "It is %s. Winter comes in %d days and lasts %d: then nothing grows, and the village lives on the food in store.\n", v.Season, v.Winter, v.WinterDays)
	case v.Season != "":
		fmt.Fprintf(&b, "It is %s.\n", v.Season)
	}
	fmt.Fprintf(&b, "Field: %d tiles, %d ripe, %d bare. Berries on bushes: %d.\n", v.Tiles, v.Ripe, v.Bare, v.Berries)
	if v.Site != "" {
		fmt.Fprintf(&b, "Being built: %s, still needs %d wood, %d stone and builders.\n", v.Site, v.SiteWood, v.SiteStone)
	} else if v.Lacks != "" {
		fmt.Fprintf(&b, "Nothing is being built. The village lacks a %s.\n", v.Lacks)
	}
	if v.Slot == "evening" {
		var others []string
		for _, job := range sim.ShiftJobs {
			if job == "toolmaker" && !v.ToolsWanted { // goal-7 M3: one more line, and nothing else
				continue
			}
			others = append(others, fmt.Sprintf("%s %d", job, v.Jobs[job]))
		}
		if v.TeacherOn { // school: the teacher counts with the others
			others = append(others, fmt.Sprintf("teacher %d", v.Jobs["teacher"]))
		}
		fmt.Fprintf(&b, "Others today: %s.\n", strings.Join(others, ", "))
	} else {
		jobLines(&b, v)
	}
	if len(v.Friends) > 0 {
		fmt.Fprintf(&b, "Friends: %s.\n", strings.Join(v.Friends[:min(3, len(v.Friends))], ", "))
	}
	if v.Mind != "" {
		fmt.Fprintf(&b, "On your mind: %s.\n", v.Mind)
	}
	if v.Plan.Kind != "" {
		// One short line, as the plan is a wish, not an order.
		switch v.Plan.Kind {
		case "trade":
			fmt.Fprintf(&b, "Your plan: become a %s %s (level %d of %d), day %d of your plan.\n", levelWords[min(v.Plan.Target, len(levelWords)-1)], v.Plan.Job, v.Plan.Level, v.Plan.Target, v.Plan.Day)
		case "closer":
			fmt.Fprintf(&b, "Your plan: get closer to %s (friendship %d of %d), day %d of your plan.\n", v.Plan.Other, v.Plan.Score, sim.FriendAt, v.Plan.Day)
		case "teacher":
			if v.Plan.Level < 1 {
				fmt.Fprintf(&b, "Your plan: become the teacher — first learn to write, day %d of your plan.\n", v.Plan.Day)
			} else {
				fmt.Fprintf(&b, "Your plan: become the teacher at the school, day %d of your plan.\n", v.Plan.Day)
			}
		case "near":
			if v.Plan.Dist >= 0 {
				fmt.Fprintf(&b, "Your plan: live near your %s %s (%d squares from %s's home), day %d of your plan.\n", v.Plan.Rel, v.Plan.Other, v.Plan.Dist, v.Plan.Other, v.Plan.Day)
			} else {
				fmt.Fprintf(&b, "Your plan: live near your %s %s, day %d of your plan.\n", v.Plan.Rel, v.Plan.Other, v.Plan.Day)
			}
		}
	}
	switch v.Slot {
	case "evening":
		eveningLines(&b, v)
	case "again":
		fmt.Fprintf(&b, "There is nothing left to do as %s now. What instead?", v.Failed)
	default:
		b.WriteString("It is morning. What will you work as today?")
	}
	fmt.Fprintf(&b, " Actions: %s.", strings.Join(v.Options, ", "))
	return b.String()
}

// Hands for a site that is a building that stands already (evolve.go).
// That work has time, and the more people walk to it, the less a move saves.
const (
	taskBuilders = 2
	taskHaulers  = 1
)

// noPlace reports whether a job has a limit (sizes.go) and no place left.
func noPlace(v sim.ChoiceView, job string) bool {
	n, limited := v.Places[job]
	return limited && v.Jobs[job] >= n
}

// handsFor is how many people each job can use now. The lake has room for all.
func handsFor(v sim.ChoiceView) map[string]int {
	hands := map[string]int{"farmer": (v.Ripe + v.Bare + 9) / 10, "forager": v.Berries / 10}
	if v.Site != "" || v.Lacks != "" {
		builders, haulers := 3, 2
		if v.Task != "" {
			builders, haulers = taskBuilders, taskHaulers
		}
		hands["builder"] = builders
		if v.Wood < 20 {
			hands["woodcutter"] = 2
		}
		if v.Stone < 10 {
			hands["quarrier"] = 1
		}
		if v.Wood > 0 || v.Stone > 0 {
			hands["hauler"] = haulers
		}
	}
	if v.Reserve >= reserveGood {
		if v.Wood < v.Cap/5 {
			hands["woodcutter"] = 3
		}
		if v.Stone < v.Cap/10 {
			hands["quarrier"] = 2
		}
	}
	if v.ToolsWanted { // goal-7 M3: one toolmaker while tools are wanted
		hands["toolmaker"] = 1
	}
	if v.TeacherOn { // school: one teacher while a school stands
		hands["teacher"] = 1
	}
	return hands
}

// NeededJob is the job that misses the largest share of its hands: the best
// guess for a villager whose answer is still on its way.
func NeededJob(v sim.ChoiceView) string {
	hands, best, most := handsFor(v), "fisher", 0
	for _, job := range sim.ShiftJobs {
		building := job == "builder" || job == "woodcutter" || job == "quarrier" || job == "hauler"
		if n := hands[job]; n > 0 && !noPlace(v, job) && !(building && v.Reserve < reserveShort) {
			if gap := 100 * (n - v.Jobs[job]) / n; gap > most {
				best, most = job, gap
			}
		}
	}
	return best
}

// jobLines lists the jobs with how many hands each can use and has.
func jobLines(b *strings.Builder, v sim.ChoiceView) {
	short, hands := v.Reserve < reserveShort, handsFor(v)
	farm, forage, fish := "best food per walk while tiles are ripe or bare", "quick food, but bushes refill slowly", "steady food, the lake never runs out"
	if v.Season == "winter" {
		farm, forage, fish = "ripe tiles still give food, but nothing grows before spring", "no new berries before spring", "the only new food, but it takes much longer than in summer"
	}
	b.WriteString("Work today, and who already does it:\n")
	jobs := []struct{ job, note string }{
		{"farmer", farm},
		{"forager", forage},
		{"fisher", fish},
		{"woodcutter", "wood for building"},
		{"quarrier", "stone for building"},
		{"builder", "farm plots for more food, storehouses, homes"},
		{"hauler", "carries the site's materials from the store"},
	}
	if v.ToolsWanted { // goal-7 M3, PLAN M3: one more line for the job and nothing else
		jobs = append(jobs, struct{ job, note string }{"toolmaker", "makes tools in the workshop from wood and stone"})
	}
	if v.TeacherOn && slices.Contains(v.Options, "teacher") { // school: one more line, only when on offer
		jobs = append(jobs, struct{ job, note string }{"teacher", "teaches the older children from 8:00 to noon, then harvests or picks berries"})
	}
	var full, idle []string
	for _, j := range jobs {
		n, at := hands[j.job], v.Jobs[j.job]
		if noPlace(v, j.job) { // not on offer
			fmt.Fprintf(b, "- %s: all %d places taken\n", j.job, v.Places[j.job])
			continue
		}
		food := j.job == "farmer" || j.job == "forager" || j.job == "fisher"
		if len(v.Tastes) > 0 && at >= n && j.job != "fisher" && (food || !short) { // people: off the list, but still allowed
			if n > 0 {
				full = append(full, j.job)
			} else {
				idle = append(idle, j.job)
			}
			continue
		}
		var say string
		switch {
		case !food && short:
			say = fmt.Sprintf("can wait until there is food for a day, %d at it", at)
		case j.job == "fisher" && short:
			say = fmt.Sprintf("hands missing, room for all, %d at it", at)
		case j.job == "fisher":
			say = fmt.Sprintf("room for all, %d at it", at)
		case n == 0:
			say = fmt.Sprintf("no work now, %d at it", at)
		case at >= n:
			say = fmt.Sprintf("work for %d, %d at it, enough hands", n, at)
		default:
			say = fmt.Sprintf("work for %d, %d at it, hands missing", n, at)
		}
		fmt.Fprintf(b, "- %s: %s. %s\n", j.job, say, j.note)
	}
	if len(full) > 0 {
		fmt.Fprintf(b, "Already full, but nobody stops you: %s.\n", strings.Join(full, ", "))
	}
	if len(idle) > 0 {
		fmt.Fprintf(b, "Not needed now, but nobody stops you: %s.\n", strings.Join(idle, ", "))
	}
}

// eveningLines says what company, rest and more work lead to. Told only their
// names, a small model works through every evening and nobody has a family.
func eveningLines(b *strings.Builder, v sim.ChoiceView) {
	b.WriteString("It is evening. The working day is over; what do you do until bedtime? " +
		"Everybody is a bit tired now. You sleep from 22:00 and wake up fresh, whatever you choose.\n")
	b.WriteString("- company: sit and talk with others. Talking turns people into friends. Two close friends become a couple, get a home together and can have children. ")
	if v.Plan.Kind == "closer" {
		fmt.Fprintf(b, "Your plan is to get closer to %s: company, and talking to %s, helps it along. ", v.Plan.Other, v.Plan.Other)
	}
	if v.Plan.Kind == "near" {
		fmt.Fprintf(b, "Your plan is to live near %s: company, and talking to %s, helps it along. ", v.Plan.Other, v.Plan.Other)
	}
	switch {
	case v.Partner != "" && v.Children > 0:
		fmt.Fprintf(b, "Your partner is %s and you have %d young children.\n", v.Partner, v.Children)
	case v.Partner != "":
		fmt.Fprintf(b, "Your partner is %s; no young children now.\n", v.Partner)
	case v.Closest != "":
		fmt.Fprintf(b, "You have no partner. Closest to you is %s, %d of the %d it takes.\n", v.Closest, v.ClosestAt, sim.BirthScoreMin)
	default:
		b.WriteString("You have no partner and no close friend yet.\n")
	}
	b.WriteString("- rest: stay alone at home.\n")
	if v.Reserve < reserveEmpty {
		b.WriteString("- work on: keep working. The store is nearly empty, so more food tonight would help.\n")
	} else {
		fmt.Fprintf(b, "- work on: keep working. Nobody needs it tonight: there is food for %s days, and work goes on in the morning.\n", days(v.Reserve))
	}
}
