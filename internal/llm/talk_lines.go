package llm

// What two villagers can talk about, each subject with the fact the model is
// told and with built-in lines that say the same. A subject is on the list only
// when it is true (sim/talk.go).

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"

	"openemergence/internal/sim"
)

// subject is something to talk about.
type subject struct {
	about string
	by    int        // which of the two brings it up
	says  [][]string // built-in ways to say it; the two take turns
	sad   bool       // somebody close died
}

func ago(days int) string {
	switch days {
	case 0:
		return "today"
	case 1:
		return "yesterday"
	}
	return fmt.Sprintf("%d days ago", days)
}

// jobTalk is what somebody says about a day in each job, and what the other
// can ask.
var jobTalk = map[string][]string{
	"farmer":     {"My back knows every row of that field.", "I had my hands in the soil all day.", "The field never says it is done with you."},
	"forager":    {"I was out for berries. My fingers are still red.", "Berries again. The thorns won today.", "I know which bush to go to, and I won't tell you."},
	"fisher":     {"I looked at the water all day. It looked back.", "Fishing is mostly waiting. I don't mind.", "I still smell of fish, I know."},
	"woodcutter": {"My arms are heavy from the axe.", "I hear the axe even now that it's quiet.", "I have splinters in places I won't name."},
	"quarrier":   {"Stone all day. It doesn't get lighter.", "There is stone dust in my hair, isn't there?", "The rock was stubborn. So was I."},
	"builder":    {"I built all day. My hands still think they hold a hammer.", "Building is lifting, and then lifting again.", "I like to see a wall stand that wasn't there."},
	"hauler":     {"I carried things from one end to the other.", "If it was heavy, I carried it.", "I know that path in my sleep by now."},
	"toolmaker":  {"Making tools is slow work. I like slow work.", "A handle has to sit just right. People don't see that.", "My eyes are tired from the small work."},
}

var jobReplies = [][]string{
	{"You wouldn't want to swap, though.", "Ask me again in the morning."},
	{"And tomorrow the same?", "We'll see how I wake up."},
	{"You look it, too.", "Thank you. Very kind."},
	{"Sit down, then. It can wait until tomorrow.", "I am sitting. This is me sitting."},
	{"Better you than me.", "That's what I tell everybody about your work."},
	{"Did anybody say thank you?", "You could be the first."},
}

// dayJobTalk is what somebody says about the work they are doing now,
// in the day, and what the other can ask.
var dayJobTalk = map[string][]string{
	"farmer":     {"My hands are in the soil today.", "The rows are patient. I am not.", "I know which square is thirsty."},
	"forager":    {"The bushes are generous this way.", "I am picking as I walk. Slowly.", "My fingers know the thorns by now."},
	"fisher":     {"The water is calm today.", "Fishing is mostly waiting, and I am good at waiting.", "I am listening for the water more than looking at it."},
	"woodcutter": {"The axe is warm in my hands.", "This tree is standing for a reason, but I am listening.", "I am counting my strokes, badly."},
	"quarrier":   {"The stone gives in slowly.", "My arms remember yesterday, and today too.", "This rock is stubborn. So am I."},
	"builder":    {"The wall is going up square by square.", "I am lifting, and then lifting again.", "I like a wall that stands where I put it."},
	"hauler":     {"I am carrying things to where they belong.", "If it is heavy, I am carrying it.", "I know this path well."},
	"toolmaker":  {"The small work takes patience.", "A handle has to sit just right.", "I am making one thing at a time, properly."},
	"teacher":    {"The little ones are busy this morning.", "Teaching is listening, mostly.", "I am keeping the lesson going."},
}

// mindSubjects puts what is on a person's mind first: a birth, a
// death or a fire heard of in the last three days. The `told` map
// keeps the later birth/death lists from saying it again.
func mindSubjects(v sim.TalkView, told map[string]bool) (heavy []subject) {
	for i, p := range v.Pair {
		if !p.MindSet {
			continue
		}
		key := "mind:" + p.Mind.About
		if told[key] {
			continue
		}
		told[key] = true
		if p.Mind.Sad { // the dead's name, so the grief list does not say it again
			told[strings.Fields(p.Mind.About)[0]] = true
		} else if _, child, ok := strings.Cut(p.Mind.About, ": "); ok {
			told[child] = true
		}
		var says [][]string
		switch {
		case p.Mind.Sad:
			says = [][]string{
				{"I keep thinking of it.", "I know. You don't have to talk about it.", "I want to, though."},
				{"It is quiet without them.", "Do you want to be alone?", "No. Stay a while."},
				{"I'm not ready to talk about it.", "Then we'll just stand here."}}
		case strings.Contains(p.Mind.About, "had a child"):
			says = [][]string{
				{"I still can't believe it.", "Does the little one let you sleep?", "What is sleep?"},
				{"Have you seen the little one? So small.", "You can't stop smiling, do you know that?", "I don't want to stop."}}
		default:
			says = [][]string{
				{"Did you hear? " + p.Mind.About + ".", "I have. You're late with your news."},
				{p.Mind.About + ".", "I heard. What do you make of it?", "I'm still thinking about it."}}
		}
		heavy = append(heavy, subject{about: p.Mind.About + ".", by: i, says: says, sad: p.Mind.Sad})
	}
	return heavy
}

// daySubjects lists what the two can talk about by day: first what
// weighs on them, then the work, the weather and the hour. No evening
// words, and nothing says the work is done.
func daySubjects(v sim.TalkView) (heavy, light []subject) {
	told := map[string]bool{}
	heavy = append(heavy, mindSubjects(v, told)...)
	hard := func(by int, about string, says ...[]string) {
		heavy = append(heavy, subject{about: about, by: by, says: says})
	}
	soft := func(by int, about string, says ...[]string) {
		light = append(light, subject{about: about, by: by, says: says})
	}
	couple := v.Tie == "couple"
	for i, p := range v.Pair {
		for _, k := range p.Lost {
			if told[k.Name] {
				continue
			}
			told[k.Name] = true
			grief := subject{sad: true, by: i, about: fmt.Sprintf("%s, %s's %s, died %s.", k.Name, p.Name, k.As, ago(k.Days)), says: [][]string{
				{"I keep thinking of " + k.Name + ".", "I know. You don't have to talk about it.", "I want to, though."},
				{"It is quiet without " + k.Name + ".", "Do you want to be alone?", "No. Stay a while."},
				{"I wanted to tell " + k.Name + " something today. Then I remembered.", "Tell me instead."},
				{"Nobody says my name the way " + k.Name + " did.", "How did it sound?"},
				{"I'm not ready to talk about " + k.Name + ".", "Then we'll just stand here."},
				{"Do you still think of " + k.Name + "?", "More than I say.", "Then I'm not the only one."},
				{"I was angry with " + k.Name + " today, for not being here.", "That's allowed."}}}
			if k.Days <= 1 || k.As != "friend" && k.Days <= 3 {
				heavy = append(heavy, grief)
			} else {
				light = append(light, grief)
			}
		}
		for _, k := range p.Born {
			if told[k.Name] {
				continue
			}
			told[k.Name] = true
			whose := p.Name + "'s"
			if couple {
				whose = "their own"
			}
			says := [][]string{
				{"I still can't believe " + k.Name + " is here.", "Does the little one let you sleep?", "What is sleep?"},
				{"Have you seen " + k.Name + "? So small.", "You can't stop smiling, do you know that?", "I don't want to stop."},
				{"Ask me about " + k.Name + ".", "You'd tell me anyway.", "That's true."},
				{"I'm a parent now. Does it show?", "Your shirt is on the wrong way round. It shows."},
				{"I want to do everything right for " + k.Name + ".", "Nobody does. It works out anyway."},
				{"Do you think " + k.Name + " looks like me?", "The little one can still grow out of it."},
				{k.Name + " held my finger, and I couldn't move.", "So that's how small somebody has to be to stop you."},
				{"Since " + k.Name + " is here I'm happy and worried all the time.", "Then you're doing it right."}}
			if len(p.Children) > 1 {
				says = append(slices.DeleteFunc(says, func(s []string) bool { return strings.HasPrefix(s[0], "I'm a parent") }),
					[]string{"With " + k.Name + " there are " + fmt.Sprint(len(p.Children)) + " little ones now.", "Do you still know all their names?", "Most of the time."})
			}
			if couple {
				says = [][]string{
					{k.Name + " has your stubborn face.", "Then the rest must come from you.", "Poor child."},
					{"Are we any good at this, with " + k.Name + "?", "Ask me in ten years."},
					{"I like it when you hum to " + k.Name + ".", "You weren't supposed to hear that."},
					{"What do we tell " + k.Name + " about us one day?", "That you talked first, and I gave in."}}
			}
			bring := soft
			if k.Days <= 1 {
				bring = hard
			}
			bring(i, fmt.Sprintf("%s, %s child, was born %s.", k.Name, whose, ago(k.Days)), says...)
		}
	}
	switch {
	case v.Food < 5:
		hard(0, "The village has almost no food in store. That is dangerous.",
			[]string{"There is almost nothing left in the store.", "I saw. I try not to count."},
			[]string{"Did you look in the store?", "I did. I wish I hadn't."})
	case v.Food < 12:
		soft(1, "The food in store is low.",
			[]string{"The store looks thin to me.", "Then we both know what to do today."},
			[]string{"I don't like how the store looks.", "You never like how the store looks.", "This time I'm right."})
	case v.Food >= 40:
		soft(0, "There is plenty of food in store.",
			[]string{"At least nobody goes hungry today.", "Don't say it too loudly."},
			[]string{"There is enough to eat for a while.", "Then why do you still look worried?", "Habit."})
	}
	switch {
	case v.Season == "winter":
		soft(0, "It is winter: nothing grows, and the village lives on what is in store and on fish.",
			[]string{"I'm tired of winter.", "It isn't tired of us."},
			[]string{"My feet haven't been warm today.", "Then come and stand here."})
	case v.Winter > 0 && v.Winter <= 6:
		soft(1, "Winter comes in "+plural(v.Winter, "day")+".",
			[]string{"Winter is nearly here. Are you ready?", "Nobody is ever ready.", "That's no answer."},
			[]string{"Only " + plural(v.Winter, "day") + " and it's winter.", "You count the days?", "Somebody has to."})
	case v.Season == "spring":
		soft(1, "It is spring.", []string{"I like this time of the year.", "You say that in every season.", "In spring I mean it."},
			[]string{"In spring I always want to begin something new.", "You haven't finished the old things yet."})
	case v.Season == "summer":
		soft(0, "It is summer.", []string{"Summer days are the best thing we have.", "That and a full store."},
			[]string{"I don't want this day to end. It is summer.", "Then stay a while. Nobody is chasing you."})
	case v.Season == "autumn":
		soft(0, "It is autumn.", []string{"The light is getting short.", "More time to sleep, then.", "You'd find time to sleep in summer too."})
	}
	if v.Rain {
		soft(1, "It is raining.", []string{"You're dripping.", "It's raining. What's your excuse?"},
			[]string{"Listen to that rain.", "I'd rather listen to it from inside."})
	} else if v.Day {
		soft(0, "The sky is clear today.", []string{"Good light for work.", "It is. The work goes on."})
	}
	if v.Site != "" {
		soft(0, "The village is building a "+v.Site+".",
			[]string{"Have you seen the new " + v.Site + "?", "It isn't finished yet.", "I know. I like it already."},
			[]string{"What do you think of the " + v.Site + " they're building?", "Ask me when it stands."})
	}
	for _, line := range v.News {
		name := ""
		for n := range told {
			if strings.Contains(line, n) {
				name = n
			}
		}
		if name == "" && !strings.Contains(line, v.Pair[0].Name) && !strings.Contains(line, v.Pair[1].Name) {
			soft(int(v.Lot>>8%2), "News in the village: "+line+".",
				[]string{"Have you heard? " + upper(line) + ".", "I have. You're late with your news."},
				[]string{upper(line) + ".", "I heard. What do you make of it?", "I'm still thinking about it."})
			break
		}
	}
	for i, p := range v.Pair {
		o := v.Pair[1-i]
		if p.Outside {
			soft(i, p.Name+" has no bed and sleeps outside.",
				[]string{"No roof of my own again.", "You need a roof.", "Tell that to the builders."})
		}
		if p.Hungry {
			soft(i, p.Name+" is hungry.", []string{"I could eat a whole bush, leaves and all.", "Then go and eat something. Not my bush."})
		}
		if p.Tired {
			soft(i, p.Name+" is very tired.", []string{"If I close my eyes, wake me.", "I'll let you snore.", "I don't snore."},
				[]string{"I'm so tired that I forgot what I wanted to say.", "Then it can't have been about me."},
				[]string{"Don't make me stand up again today.", "Who would dare?"})
		}
		if p.Before != "" {
			soft(i, fmt.Sprintf("%s worked as %s before, and works as %s now.", p.Name, p.Before, p.Job),
				[]string{"I was a " + p.Before + " before this.", "And which is better?", "The one I'm not doing."},
				[]string{"Do you think I was a better " + p.Before + "?", "Than " + p.Job + "? Let me think. Yes."},
				[]string{"Some days I miss being a " + p.Before + ".", "Which days?", "The ones with work in them."},
				[]string{"From " + p.Before + " to " + p.Job + ". My arms don't know what they are any more.", "Ask your arms tomorrow. They'll have an opinion."})
		}
		if len(p.Children) > 0 && len(p.Born) == 0 && !told[p.Children[0]] {
			kid := p.Children[0]
			told[kid] = true
			soft(i, kid+" is a child of "+p.Name+".",
				[]string{kid + " has more questions than I have answers.", "Then say you don't know.", "To a child? Never."},
				[]string{kid + " grows faster than I can look.", "They all do."})
		}
		for _, m := range p.Memories {
			from, ok := strings.CutPrefix(m, "received food from ")
			if !ok || told["food"] {
				continue
			}
			told["food"] = true
			if from == o.Name {
				soft(i, o.Name+" gave "+p.Name+" food in the last days.",
					[]string{"You gave me food when I had none. I don't forget that.", "Eat, and don't talk about it."})
			} else {
				soft(i, from+" gave "+p.Name+" food in the last days.",
					[]string{from + " gave me food when I had none.", "Then you owe " + from + " a good word.", "That was it, just now."})
			}
		}
	}
	planSubjects(v, soft)
	return heavy, light
}

// planSubjects is what a plan of their own comes up in talk: the holder
// says what it wants, and the other asks how it is going. The lines use
// only the plan's own numbers (sim/talk.go), and name the other person
// of the plan — "you" only when that person is the one it talks to.
func planSubjects(v sim.TalkView, soft func(by int, about string, says ...[]string)) {
	for i, p := range v.Pair {
		if !p.PlanSet {
			continue
		}
		o := v.Pair[1-i]
		toPartner := p.PlanOther != "" && p.PlanOther == o.Name
		var says [][]string
		switch p.Plan {
		case "trade":
			says = [][]string{
				{"I want to become a " + levelWords[min(p.PlanTarget, len(levelWords)-1)] + " " + p.PlanJob + ".", "How is it going?"},
				{"My plan is to become a " + levelWords[min(p.PlanTarget, len(levelWords)-1)] + " " + p.PlanJob + ". I am at level " + fmt.Sprint(p.PlanLevel) + " of " + fmt.Sprint(p.PlanTarget) + ".", "That is a fair aim. Keep at it."},
				{"I want to get better at " + p.PlanJob + ".", "And why that one?"},
			}
		case "teacher":
			if p.PlanLevel < 1 {
				says = [][]string{
					{"I want to become the teacher, and first to learn to write.", "First things first, then."},
					{"My plan is to become the teacher. I cannot write yet.", "Then learn to write first."},
					{"I want to teach one day, but I cannot write yet.", "Write first, then teach."},
				}
			} else {
				says = [][]string{
					{"I want to become the teacher.", "How is it going?"},
					{"My plan is to become the teacher at the school.", "The little ones would like you."},
					{"I want to teach at the school.", "And when do you teach?"},
				}
			}
		case "near":
			if toPartner {
				says = [][]string{
					{"I want to live near you.", "That would be good."},
					{"My plan is to live near you. Our homes are " + fmt.Sprint(p.PlanDist) + " squares apart.", "Far, is it?"},
					{"I want our homes to be closer together.", "I would like that too."},
				}
			} else {
				says = [][]string{
					{"I want to live near " + p.PlanOther + ", my " + p.PlanRel + ".", "How far are you from " + p.PlanOther + "?"},
					{"My plan is to live near " + p.PlanOther + ". The homes are " + fmt.Sprint(p.PlanDist) + " squares apart.", "A long way. Good luck."},
					{"I want to move nearer to " + p.PlanOther + ".", "Why them?"},
				}
			}
		case "closer":
			if toPartner {
				says = [][]string{
					{"I want to get closer to you.", "That is kind of you."},
					{"My plan is to get closer to you. I am at " + fmt.Sprint(p.PlanScore) + " of " + fmt.Sprint(sim.FriendAt) + " toward being friends.", "And I want the same."},
					{"I want us to be friends.", "Then talk to me more."},
				}
			} else {
				says = [][]string{
					{"I want to get closer to " + p.PlanOther + ".", "Why " + p.PlanOther + "?"},
					{"My plan is to get closer to " + p.PlanOther + ". I am at " + fmt.Sprint(p.PlanScore) + " of " + fmt.Sprint(sim.FriendAt) + " toward being friends.", "You talk to " + p.PlanOther + ", then."},
					{"I want to be friends with " + p.PlanOther + ".", "Good. Go and say so."},
				}
			}
		}
		if len(says) > 0 {
			soft(i, planAbout(p)+".", says...)
		}
	}
}

// planAbout is the subject's one-line fact for a plan, as talkFacts says it.
func planAbout(p sim.TalkPerson) string {
	switch p.Plan {
	case "trade":
		return fmt.Sprintf("%s wants to become a %s %s, level %d of %d", p.Name, levelWords[min(p.PlanTarget, len(levelWords)-1)], p.PlanJob, p.PlanLevel, p.PlanTarget)
	case "teacher":
		if p.PlanLevel < 1 {
			return p.Name + " wants to become the teacher, and first to learn to write"
		}
		return p.Name + " wants to become the teacher"
	case "near":
		return fmt.Sprintf("%s wants to live near %s, its %s, %d squares away", p.Name, p.PlanOther, p.PlanRel, p.PlanDist)
	case "closer":
		return fmt.Sprintf("%s wants to get closer to %s, at %d of %d", p.Name, p.PlanOther, p.PlanScore, sim.FriendAt)
	}
	return p.Name + " has a plan"
}

// subjects lists what the two can talk about: first what weighs on them, which
// they never leave out, then the rest.
func subjects(v sim.TalkView) (heavy, light []subject) {
	if v.Day {
		return daySubjects(v)
	}
	hard := func(by int, about string, says ...[]string) {
		heavy = append(heavy, subject{about: about, by: by, says: says})
	}
	soft := func(by int, about string, says ...[]string) {
		light = append(light, subject{about: about, by: by, says: says})
	}
	couple := v.Tie == "couple"
	told := map[string]bool{} // a loss or a birth that both have is one subject
	heavy = append(heavy, mindSubjects(v, told)...)
	for i, p := range v.Pair {
		for _, k := range p.Lost {
			if told[k.Name] {
				continue
			}
			told[k.Name] = true
			grief := subject{sad: true, by: i, about: fmt.Sprintf("%s, %s's %s, died %s.", k.Name, p.Name, k.As, ago(k.Days)), says: [][]string{
				{"I keep thinking of " + k.Name + ".", "I know. You don't have to talk about it.", "I want to, though."},
				{"It is quiet without " + k.Name + ".", "Do you want to be alone?", "No. Stay a while."},
				{k.Name + " would have laughed at us tonight.", "Tell me about it, if you like."},
				{"I wanted to tell " + k.Name + " something today. Then I remembered.", "Tell me instead."},
				{"Nobody says my name the way " + k.Name + " did.", "How did it sound?"},
				{"I'm not ready to talk about " + k.Name + ".", "Then we'll just sit here."},
				{"Do you still think of " + k.Name + "?", "More than I say.", "Then I'm not the only one."},
				{"I was angry with " + k.Name + " today, for not being here.", "That's allowed."}}}
			// The first days it is all they can talk about, longer within a family.
			// Then it is one subject among others.
			if k.Days <= 1 || k.As != "friend" && k.Days <= 3 {
				heavy = append(heavy, grief)
			} else {
				light = append(light, grief)
			}
		}
		for _, k := range p.Born {
			if told[k.Name] {
				continue
			}
			told[k.Name] = true
			whose := p.Name + "'s"
			if couple {
				whose = "their own"
			}
			says := [][]string{
				{"I still can't believe " + k.Name + " is here.", "Does the little one let you sleep?", "What is sleep?"},
				{"Have you seen " + k.Name + "? So small.", "You can't stop smiling, do you know that?", "I don't want to stop."},
				{"Ask me about " + k.Name + ".", "You'd tell me anyway.", "That's true."},
				{"I'm a parent now. Does it show?", "Your shirt is on the wrong way round. It shows."},
				{"I want to do everything right for " + k.Name + ".", "Nobody does. It works out anyway."},
				{"Do you think " + k.Name + " looks like me?", "The little one can still grow out of it."},
				{k.Name + " held my finger, and I couldn't move.", "So that's how small somebody has to be to stop you."},
				{"Since " + k.Name + " is here I'm happy and worried all day long.", "Then you're doing it right."}}
			if len(p.Children) > 1 {
				says = append(slices.DeleteFunc(says, func(s []string) bool { return strings.HasPrefix(s[0], "I'm a parent") }),
					[]string{"With " + k.Name + " there are " + fmt.Sprint(len(p.Children)) + " little ones now.", "Do you still know all their names?", "Most evenings."})
			}
			if couple {
				says = [][]string{
					{k.Name + " has your stubborn face.", "Then the rest must come from you.", "Poor child."},
					{"If " + k.Name + " wakes up tonight, it's your turn.", "Who says so?", "I do. Just now."},
					{"Are we any good at this, with " + k.Name + "?", "Ask me in ten years."},
					{"I like it when you hum to " + k.Name + ".", "You weren't supposed to hear that."},
					{"What do we tell " + k.Name + " about us one day?", "That you talked first, and I gave in."}}
			}
			bring := soft
			if k.Days <= 1 {
				bring = hard
			}
			bring(i, fmt.Sprintf("%s, %s child, was born %s.", k.Name, whose, ago(k.Days)), says...)
		}
	}
	switch {
	case v.Food < 5:
		hard(0, "The village has almost no food in store. That is dangerous.",
			[]string{"There is almost nothing left in the store.", "I saw. I try not to count."},
			[]string{"Did you look in the store?", "I did. I wish I hadn't."})
	case v.Food < 12:
		soft(1, "The food in store is low.",
			[]string{"The store looks thin to me.", "Then we both know what to do tomorrow."},
			[]string{"I don't like how the store looks.", "You never like how the store looks.", "This time I'm right."})
	case v.Food >= 40:
		soft(0, "There is plenty of food in store.",
			[]string{"At least nobody goes to bed hungry.", "Don't say it too loudly."},
			[]string{"There is enough to eat for a while.", "Then why do you still look worried?", "Habit."})
	}
	switch {
	case v.Season == "winter":
		soft(0, "It is winter: nothing grows, and the village lives on what is in store and on fish.",
			[]string{"I'm tired of winter.", "It isn't tired of us."},
			[]string{"My feet haven't been warm all day.", "Then come and stand here."})
	case v.Winter > 0 && v.Winter <= 6:
		soft(1, "Winter comes in "+plural(v.Winter, "day")+".",
			[]string{"Winter is nearly here. Are you ready?", "Nobody is ever ready.", "That's no answer."},
			[]string{"Only " + plural(v.Winter, "day") + " and it's winter.", "You count the days?", "Somebody has to."})
	case v.Season == "spring":
		soft(1, "It is spring.", []string{"I like this time of the year.", "You say that in every season.", "In spring I mean it."},
			[]string{"In spring I always want to begin something new.", "You haven't finished the old things yet."})
	case v.Season == "summer":
		soft(0, "It is summer.", []string{"Summer evenings are the best thing we have.", "That and supper."},
			[]string{"I don't want to go in yet. It's summer.", "Then stay. Nobody is chasing you."})
	case v.Season == "autumn":
		soft(0, "It is autumn.", []string{"The evenings are getting short.", "More time to sleep, then.", "You'd find time to sleep in summer too."})
	}
	if v.Rain {
		soft(1, "It is raining.", []string{"You're dripping.", "It's raining. What's your excuse?"},
			[]string{"Listen to that rain.", "I'd rather listen to it from inside."})
	}
	if v.Site != "" {
		soft(0, "The village is building a "+v.Site+".",
			[]string{"Have you seen the new " + v.Site + "?", "It isn't finished yet.", "I know. I like it already."},
			[]string{"What do you think of the " + v.Site + " they're building?", "Ask me when it stands."})
	}
	for _, line := range v.News {
		name := ""
		for n := range told {
			if strings.Contains(line, n) {
				name = n
			}
		}
		if name == "" && !strings.Contains(line, v.Pair[0].Name) && !strings.Contains(line, v.Pair[1].Name) {
			soft(int(v.Lot>>8%2), "News in the village: "+line+".",
				[]string{"Have you heard? " + upper(line) + ".", "I have. You're late with your news."},
				[]string{upper(line) + ".", "I heard. What do you make of it?", "I'm still thinking about it."})
			break
		}
	}
	for i, p := range v.Pair {
		o := v.Pair[1-i]
		if p.Outside {
			soft(i, p.Name+" has no bed and sleeps outside.",
				[]string{"Another night under the sky for me.", "You need a roof.", "Tell that to the builders."})
		}
		if p.Hungry {
			soft(i, p.Name+" is hungry.", []string{"I could eat a whole bush, leaves and all.", "Then go and eat something. Not my bush."})
		}
		if p.Tired {
			soft(i, p.Name+" is very tired.", []string{"If I close my eyes, wake me.", "I'll let you snore.", "I don't snore."},
				[]string{"I'm so tired that I forgot what I wanted to say.", "Then it can't have been about me."},
				[]string{"Don't make me stand up again today.", "Who would dare?"})
		}
		if p.Before != "" {
			soft(i, fmt.Sprintf("%s worked as %s before, and works as %s now.", p.Name, p.Before, p.Job),
				[]string{"I was a " + p.Before + " before this.", "And which is better?", "The one I'm not doing."},
				[]string{"Do you think I was a better " + p.Before + "?", "Than " + p.Job + "? Let me think. Yes."},
				[]string{"Some days I miss being a " + p.Before + ".", "Which days?", "The ones with work in them."},
				[]string{"From " + p.Before + " to " + p.Job + ". My arms don't know what they are any more.", "Ask your arms tomorrow. They'll have an opinion."})
		}
		if len(p.Children) > 0 && len(p.Born) == 0 && !told[p.Children[0]] {
			kid := p.Children[0]
			told[kid] = true
			soft(i, kid+" is a child of "+p.Name+".",
				[]string{kid + " has more questions than I have answers.", "Then say you don't know.", "To a child? Never."},
				[]string{kid + " grows faster than I can look.", "They all do."})
		}
		for _, m := range p.Memories {
			from, ok := strings.CutPrefix(m, "received food from ")
			if !ok || told["food"] {
				continue
			}
			told["food"] = true
			if from == o.Name {
				soft(i, o.Name+" gave "+p.Name+" food in the last days.",
					[]string{"You gave me food when I had none. I don't forget that.", "Eat, and don't talk about it."})
			} else {
				soft(i, from+" gave "+p.Name+" food in the last days.",
					[]string{from + " gave me food when I had none.", "Then you owe " + from + " a good word.", "That was it, just now."})
			}
		}
	}
	planSubjects(v, soft)
	return heavy, light
}

func plural(n int, what string) string {
	if n == 1 {
		return "one " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

func upper(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// The subject of everybody's evening: the day's work. By day it is
// the work they are doing now, in the present tense.
func workTalk(v sim.TalkView, i int) subject {
	p := v.Pair[i]
	about := p.Name + " worked as " + p.Job + " today."
	table := jobTalk
	if v.Day {
		about = p.Name + " is working as " + p.Job + " now."
		table = dayJobTalk
	}
	s := subject{about: about, by: i}
	for k, line := range table[p.Job] {
		r := jobReplies[(int(v.Lot>>16%97)+k)%len(jobReplies)]
		s.says = append(s.says, append([]string{line}, r...))
	}
	return s
}

// voices say for each personality (sim's list of traits) how somebody talks, and
// what only such a person says.
var voices = map[string]struct {
	how   [2]string // the second is for when both are like that
	moves []string  // how such a person takes what somebody says
	says  [][]string
}{
	"curious about the field": {[2]string{"asks questions and wants to know how things work", "sceptical, wants proof"}, []string{"asks why the other feels that way", "wants to know what the other would change", "asks how the other can be so sure"}, [][]string{{"Why do the rows on the edge grow slower?", "I never looked.", "You never looked?"}}},
	"loves berries":           {[2]string{"warm and greedy, thinks of food first", "generous and homely, fusses over people"}, []string{"asks if the other has eaten", "would settle it over supper", "is kind about it, and hungry"}, [][]string{{"Do you know what I'd like now? Berries.", "You'd like berries in your sleep."}}},
	"sleeps early":            {[2]string{"sleepy, short sentences, wants to go to bed", "dry, unhurried, short sentences"}, []string{"is too sleepy for this and says so", "agrees, to get to bed sooner", "asks if it can wait until tomorrow"}, [][]string{{"Is it late yet?", "The sun has only just gone.", "Late enough for me."}}},
	"chatters to anyone":      {[2]string{"chatty, jumps from one thing to the next", "gossips and exaggerates how they feel"}, []string{"asks two things at once", "says too much and notices it", "wants to hear all of it"}, [][]string{{"So, tell me everything.", "There is nothing to tell.", "Then I'll start."}}},
	"watches the rain":        {[2]string{"dreamy and slow, notices small things", "gloomy but kind"}, []string{"says quietly what is good about it", "takes a moment, then says something gentle", "would like to just sit here for a while"}, [][]string{{"Look at the sky for a moment.", "What am I looking for?", "Nothing. Just look."}}},
	"quiet and steady":        {[2]string{"calm, very few words, practical", "blunt, says the plain truth"}, []string{"answers in four words at most", "says bluntly what they think", "offers a hand, without any fuss"}, [][]string{{"Good evening.", "Is that all you say?", "It was good, so I said it."}}},
	"first to harvest":        {[2]string{"impatient, proud and competitive", "bossy, tells others what to do"}, []string{"boasts a little", "tells the other what to do about it", "makes it a contest between the two"}, [][]string{{"I was up before you this morning.", "Nobody asked you to race.", "And still I won."}}},
	"naps in the sun":         {[2]string{"lazy, cheerful, makes jokes", "easy-going, shrugs things off"}, []string{"jokes about their own laziness", "would rather do nothing about it, together", "shrugs it off cheerfully"}, [][]string{{"I found a very good place to lie down.", "And your work?", "It didn't fit there."}}},
	"counts every bush":       {[2]string{"exact and worried, says how things really are", "careful, plans ahead, a bit stiff"}, []string{"worries whether it will be all right", "wants it done properly", "finds the other far too careless"}, [][]string{{"I counted the bushes again.", "Did one walk away?", "You laugh. Somebody has to count."}}},
	"hums while walking":      {[2]string{"light-hearted, teases", "playful, never quite serious"}, []string{"teases the other about how they said that", "laughs at themselves", "can't stay serious"}, [][]string{{"You're humming my song.", "It was mine first."}}},
}

var openers = map[bool][]string{
	true:  {"There you are.", "Sit with me for a while.", "You look like you want to say something.", "Good, a friendly face."},
	false: {"Oh. It's you.", "Is there no other place to stand?", "Go on, say it.", "You again."},
}

var closers = map[bool][][]string{
	true: {{"It's good to talk to you."}, {"Same place tomorrow?", "If you bring better stories."}, {"You always make me laugh."},
		{"Stay a little longer.", "A little, then."}, {"I'm glad I ran into you."}},
	false: {{"You always have to be right.", "Only when I am."}, {"Let's leave it there."}, {"Well. Good night, then."},
		{"You don't listen.", "I do. That's the trouble."}, {"I'll talk to somebody else tomorrow."}},
}

var comfort = [][]string{{"Thank you for sitting with me."}, {"Come, we'll sit here for a while."}, {"You're not alone with it."}}
var coupleClosers = [][]string{{"Let's go home.", "In a moment. It's nice here."}, {"Give me your hand. It's cold."}, {"I'd still pick you."}}

// dayClosers end a day talk: no good night, and the work goes on.
var dayClosers = map[bool][][]string{
	true: {{"It's good to talk to you."}, {"Same place tomorrow?", "If you bring better stories."}, {"You always make me laugh."},
		{"Stay a little longer.", "A little, then."}, {"I'm glad I ran into you."}},
	false: {{"You always have to be right.", "Only when I am."}, {"Let's leave it there."},
		{"You don't listen.", "I do. That's the trouble."}, {"I'll talk to somebody else tomorrow."}},
}

var dayCoupleClosers = [][]string{{"See you at the store.", "In a little while."}, {"Give me your hand. It is still warm."}, {"I'd still pick you."}}

// talkSubjects are the subjects of conversation v in the order in which they
// come up, never none. sad: they begin with somebody close who died.
func talkSubjects(v sim.TalkView, rng *rand.Rand) (all []subject, sad bool) {
	heavy, light := subjects(v)
	for i, p := range v.Pair {
		if p.Job != "" {
			light = append(light, workTalk(v, i))
		}
		if !v.Day { // the personality lines are evening talk
			if says := voices[p.Personality].says; len(says) > 0 {
				light = append(light, subject{about: p.Name + " feels like talking.", by: i, says: says})
			}
		}
	}
	rng.Shuffle(len(light), func(i, j int) { light[i], light[j] = light[j], light[i] })
	all = append(heavy, light...)
	if len(all) == 0 {
		if v.Day {
			all = []subject{{about: "It is a quiet day.", says: [][]string{{"Quiet day.", "It is. I like it."}}}}
		} else {
			all = []subject{{about: "It is a quiet evening.", says: [][]string{{"Quiet evening.", "It is. I like it."}}}}
		}
	}
	return all, all[0].sad
}

// BuiltInTalk writes conversation v without a model, the same one every time.
func BuiltInTalk(v sim.TalkView) []TalkLine {
	rng := rand.New(rand.NewSource(int64(v.Lot)))
	picks, sad := talkSubjects(v, rng)

	var out []TalkLine
	who := 0
	say := func(lines []string) {
		for _, words := range lines {
			out = append(out, TalkLine{v.Pair[who].Name, words})
			who = 1 - who
		}
	}
	one := func(ways [][]string) []string { return ways[rng.Intn(len(ways))] }
	last := closers[v.Closer]
	if v.Day {
		last = dayClosers[v.Closer]
	}
	if v.Tie == "couple" && v.Closer {
		if v.Day {
			last = append(slices.Clone(last), dayCoupleClosers...)
		} else {
			last = append(slices.Clone(last), coupleClosers...)
		}
	}
	who = picks[0].by
	if !sad && len(picks[0].says[0]) < 3 && rng.Intn(2) == 0 {
		who = 1 - who
		say([]string{openers[v.Closer][rng.Intn(4)]})
	}
	say(one(picks[0].says))
	if sad {
		last = comfort
	} else {
		for _, s := range picks[1:] { // a second subject, by whoever has the turn
			if says := one(s.says); !s.sad && s.by == who && len(out)+len(says) < talkMax {
				say(says)
				break
			}
		}
	}
	if end := one(last); len(out)+len(end) <= talkMax {
		say(end)
	}
	if len(out) < talkMin {
		if v.Day {
			say([]string{"See you later."})
		} else {
			say([]string{"Good night."})
		}
	}
	return out
}
