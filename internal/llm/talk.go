package llm

// Conversations (sim/talk.go): the words of two villagers who talk, for whoever
// watches. The game has decided what is true and how the talk went; the model,
// or the built-in lines, only say it. No answer comes back into the world.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"time"
	"unicode"

	"openemergence/internal/sim"
)

// TalkLine is one line of a conversation.
type TalkLine struct {
	Who   string `json:"who"`
	Words string `json:"words"`
}

// A conversation has so many lines, and a line at most so many characters.
const (
	talkMin, talkMax = 3, 6
	talkChars        = 140
	talkTokens       = 400 // what the model writes at most
	talkTries        = 5   // a small model now and then says something that is not so
)

const talkSystemEvening = `Two villagers talk in the evening and somebody listens in. They have begun already. You write how it goes on, one line for each step you get.
Rules:
- Stay with what they are talking about. They say what they think, feel and want, and what they think of each other. They never tell of anything that happened, was seen, found, caught, made or eaten, and bring in no weather, places, animals, things, numbers or people that are not in the text you get.
- The two are very different people. Everybody talks in their own way in every line: if the names were left out, one could still tell them apart.
- Each line is a clear answer to the line before it, and a listener understands at once why it is said. Never the same thought twice.
- Real talk of people who know each other well: one or two short whole sentences, 5 to 18 words, plain words that mean what they say. Dry humour is good. No poetry, no riddles, no comparisons.
- Nobody says "he" or "she" about a person: say the name or "they".
Two examples about other people, to show the tone:
Ruta: The little one is here, and I haven't slept.
Pim: You look it. Shall I hold them so you can lie down?
Ruta: You? You hold a spoon as if it could bite.
Pim: Then teach me. I have the whole evening.

Oren: You left me alone with all that wood.
Tilla: I was right beside you. You just never look up.
Oren: Because one of us was working.
Tilla: Good night, Oren. Talk to the wood.
Reply with JSON only: {"lines": [{"who": name, "words": what that one says}, ...]}`

const talkSystemDay = `Two villagers talk during the day, at work, at rest or at the storehouse, and somebody listens in. They have begun already. You write how it goes on, one line for each step you get. Their work is not done: they go on with it when they part.
Rules:
- Stay with what they are talking about, and with the work they do now, the weather and the time of day you are told. They say what they think, feel and want, and what they think of each other. They never tell of anything that happened, was seen, found, caught, made or eaten, and bring in no weather, places, animals, things, numbers or people that are not in the text you get.
- It is day, not evening: nobody says it is evening, night, or that the work is done, and nobody says good night.
- The two are very different people. Everybody talks in their own way in every line: if the names were left out, one could still tell them apart.
- Each line is a clear answer to the line before it, and a listener understands at once why it is said. Never the same thought twice.
- Real talk of people who know each other well: one or two short whole sentences, 5 to 18 words, plain words that mean what they say. Dry humour is good. No poetry, no riddles, no comparisons.
- Nobody says "he" or "she" about a person: say the name or "they".
Two examples about other people, to show the tone:
Ruta: My hands are full today, but I am here.
Pim: You are always here. That is your trouble.
Ruta: And you always walk off mid-sentence.
Pim: Then I shall stay. For one more sentence.

Oren: The stone is heavy this morning.
Tilla: It was heavy yesterday too. It is stubborn.
Oren: So am I, and we are making progress.
Tilla: Slowly. But progress.
Reply with JSON only: {"lines": [{"who": name, "words": what that one says}, ...]}`

// talkSystem is the prompt for the time of day the conversation began.
func talkSystem(v sim.TalkView) string {
	if v.Day {
		return talkSystemDay
	}
	return talkSystemEvening
}

// Talk asks the model for conversation v. What it writes is checked, and asked
// for again when it says something that is not so. A request waits for a free slot
// behind all decisions but the choice for the evening, and gives the slot back
// when a decision needs it; ctx ends it all.
func (c *HTTPClient) Talk(ctx context.Context, v sim.TalkView) ([]TalkLine, error) {
	c.speak(1)
	defer c.speak(-1)
	steps := talkPlan(v)
	var begun []TalkLine
	for _, s := range steps[:talkBegun] {
		begun = append(begun, TalkLine{v.Pair[s.who].Name, s.do})
	}
	prompt := talkPrompt(v, steps)
	var last error
	for range talkTries {
		content, err := c.askBehind(ctx, talkSystem(v), prompt, 0.7, talkFormat(v, steps[talkBegun:]))
		if err != nil {
			return nil, err
		}
		more, err := readTalk(content, v, begun)
		if err == nil {
			return append(begun, more...), nil
		}
		var word notSo
		if errors.As(err, &word) { // or it says the same thing again
			prompt += fmt.Sprintf("Do not write %q.\n", string(word))
		}
		last = err
	}
	return nil, last
}

// talkFirst is how long the choice for the evening waits for conversations at most.
const talkFirst = 8 * time.Second

// patience is talkFirst, or less when requests have little time.
func (c *HTTPClient) patience() time.Duration {
	if c.Timeout <= 0 {
		return talkFirst
	}
	return min(talkFirst, c.Timeout/3)
}

// speak counts the conversations somebody waits for.
func (c *HTTPClient) speak(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.speaking += n
	if c.cond != nil {
		c.cond.Broadcast()
	}
}

// notSo is a word that says something that is not so.
type notSo string

func (w notSo) Error() string { return fmt.Sprintf("%q is not so", string(w)) }

// askBehind is a request that lets every decision go first.
func (c *HTTPClient) askBehind(ctx context.Context, system, user string, heat float64, schema map[string]any) (string, error) {
	req := map[string]any{
		"model":           c.Model,
		"messages":        []map[string]string{{"role": "system", "content": system}, {"role": "user", "content": user}},
		"response_format": map[string]any{"type": "json_object", "schema": schema},
		"max_tokens":      talkTokens,
		"temperature":     heat,
	}
	if !c.Think {
		req["chat_template_kwargs"] = map[string]any{"enable_thinking": false}
	} else {
		req["max_tokens"] = max(c.MaxTokens, 4*talkTokens)
	}
	body, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	for {
		mine, release, err := c.talkSlot(ctx)
		if err != nil {
			return "", err
		}
		content, usage, err := c.send(mine, body)
		if c.Reporter != nil {
			c.Reporter.Requested(err != nil && !errors.Is(err, ErrNoFreeSlot), usage.Prompt, usage.Completion)
		}
		stopped := mine.Err() != nil && ctx.Err() == nil // a decision took the slot: wait for another
		release()
		if err == nil || !stopped {
			return content, err
		}
	}
}

// object is the JSON schema of an object with these two properties.
func object(name1 string, one any, name2 string, two any) map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{name1: one, name2: two}, "required": []string{name1, name2}}
}

// talkSlot waits until nobody else wants a slot and takes it. The context it
// returns ends when a decision needs the slot.
func (c *HTTPClient) talkSlot(ctx context.Context) (context.Context, func(), error) {
	mine, stop := context.WithCancel(ctx)
	if c.Parallel <= 0 {
		return mine, stop, nil
	}
	for {
		c.mu.Lock()
		if c.used < c.Parallel && c.waiting == 0 {
			c.used++
			if c.talks == nil {
				c.talks = map[context.Context]func(){}
			}
			c.talks[mine] = stop
			c.mu.Unlock()
			return mine, func() {
				c.mu.Lock()
				c.used--
				delete(c.talks, mine)
				if c.cond != nil {
					c.cond.Broadcast()
				}
				c.mu.Unlock()
				stop()
			}, nil
		}
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			stop()
			return nil, nil, ctx.Err()
		case <-time.After(50 * time.Millisecond): // ponytail: polls, a sync.Cond has no deadline
		}
	}
}

// stopTalk ends one conversation that is being written, for a decision or a plan
// that waits. The caller holds c.mu.
func (c *HTTPClient) stopTalk() {
	for mine, stop := range c.talks {
		delete(c.talks, mine)
		stop()
		return
	}
}

// talkFormat forces the shape of the answer: one line for each step, by whose
// turn it is.
func talkFormat(v sim.TalkView, steps []talkStep) map[string]any {
	var items []any
	for _, s := range steps {
		items = append(items, object("who", map[string]any{"type": "string", "enum": []string{v.Pair[s.who].Name}},
			"words", map[string]any{"type": "string", "maxLength": talkChars}))
	}
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{"lines": map[string]any{"type": "array", "prefixItems": items, "minItems": len(items), "maxItems": len(items)}},
		"required":   []string{"lines"},
	}
}

// readTalk checks what the model answers to the lines that are said already.
func readTalk(content string, v sim.TalkView, begun []TalkLine) ([]TalkLine, error) {
	var reply struct{ Lines []TalkLine }
	if json.Unmarshal([]byte(content), &reply) != nil {
		return nil, errors.New("invalid JSON reply")
	}
	if n := len(reply.Lines); n < 1 || n > talkMax-talkBegun {
		return nil, fmt.Errorf("%d lines", n)
	}
	said := map[string]bool{}
	for _, l := range begun {
		said[l.Words] = true
	}
	for i := range reply.Lines {
		l := &reply.Lines[i]
		l.Words = strings.Join(strings.Fields(l.Words), " ")
		if l.Who != v.Pair[0].Name && l.Who != v.Pair[1].Name {
			return nil, fmt.Errorf("%q is not one of the two", l.Who)
		}
		if l.Words == "" || len([]rune(l.Words)) > talkChars {
			return nil, errors.New("a line is empty or too long")
		}
		if said[l.Words] {
			return nil, errors.New("a line is said twice")
		}
		said[l.Words] = true
		if word := unfounded(l.Words, v); word != "" {
			return nil, notSo(word)
		}
	}
	return reply.Lines, nil
}

// talkStep is one line of a conversation and what it does; the first one is
// said word for word.
type talkStep struct {
	who int
	do  string
}

// talkPlan lays out a conversation: what comes up, how the other takes it and
// how it ends. A small model that has to think all that up by itself invents
// half a village, and lets both people talk alike.
func talkPlan(v sim.TalkView) []talkStep {
	rng := rand.New(rand.NewSource(int64(v.Lot)))
	all, sad := talkSubjects(v, rng)
	pick := func(from []string) string { return from[rng.Intn(len(from))] }
	takes, ends := takesWell, endsWell
	if sad {
		takes, ends = takesSad, endsSad
	} else if !v.Closer {
		takes, ends = takesBadly, endsBadly
	}
	own := func(who int) string { // by its personality
		if moves := voices[v.Pair[who].Personality].moves; !sad && len(moves) > 0 {
			return pick(moves)
		}
		return pick(takes)
	}
	a, b := all[0].by, 1-all[0].by
	said := all[0].says[rng.Intn(len(all[0].says))]
	steps := []talkStep{{a, said[0]}, {b, said[1]}, {a, own(a)}, {b, own(b)}}
	if rng.Intn(2) == 0 {
		steps = append(steps, talkStep{a, pick(takes)})
		b = a
		a = 1 - b
		return append(steps, talkStep{a, pick(ends)})
	}
	return append(steps, talkStep{a, pick(ends)})
}

// talkBegun is how many lines of a plan are said word for word.
const talkBegun = 2

var (
	takesWell  = []string{"says honestly how they feel about it", "gives a dry, joking answer", "doesn't agree and says why", "asks what the other really thinks", "says what they would wish for"}
	takesBadly = []string{"finds that nothing to talk about", "says the other always complains", "disagrees, sharply", "takes it as a reproach", "says the other has no idea"}
	takesSad   = []string{"asks how the other is holding up", "misses them too and says so plainly", "doesn't know what to say, and says that"}
	endsWell   = []string{"ends it warmly, in their own way", "has the last word, with a dry joke", "says what they like about the other, as if it were a complaint", "is glad to have company and lets it show"}
	endsBadly  = []string{"has had enough and says so", "ends it coldly", "wants the last word and takes it"}
	endsSad    = []string{"offers to stay a while", "says something kind and simple"}
)

// talkPrompt tells the model what is true, how the two have begun and the plan.
func talkPrompt(v sim.TalkView, steps []talkStep) string {
	var b strings.Builder
	b.WriteString(talkFacts(v) + "They have said:\n")
	for i, s := range steps {
		if name := v.Pair[s.who].Name; i < talkBegun {
			fmt.Fprintf(&b, "%s: %s\n", name, s.do)
		} else {
			fmt.Fprintf(&b, "%d. %s %s\n", i-talkBegun+1, name, s.do)
		}
		if i == talkBegun-1 {
			b.WriteString("Steps:\n")
		}
	}
	return b.String()
}

// talkFacts tells who the two are and how the village is.
func talkFacts(v sim.TalkView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The village: %d people. Food in store: %s.", v.Pop, stored(v.Food))
	if v.Season != "" {
		fmt.Fprintf(&b, " It is %s.", v.Season)
	}
	if v.Site != "" {
		fmt.Fprintf(&b, " A %s is being built.", v.Site)
	}
	if v.Day {
		hour := fmt.Sprintf("%02d:%02d", v.Tod/6, (v.Tod%6)*10)
		part := "morning"
		if v.Tod >= 72 {
			part = "afternoon"
		} else if v.Tod >= 60 {
			part = "midday"
		}
		fmt.Fprintf(&b, " It is %s, %s, and they talk while they work, rest or stand at the storehouse. Their work is not done.\n", part, hour)
	} else {
		b.WriteString(" It is evening, after work.\n")
	}
	if v.Rain {
		b.WriteString(" It is raining.\n")
	} else if v.Day {
		b.WriteString(" The sky is clear.\n")
	}
	for i, p := range v.Pair {
		how := voices[p.Personality].how[0]
		if i == 1 && p.Personality == v.Pair[0].Personality {
			how = voices[p.Personality].how[1]
		}
		fmt.Fprintf(&b, "%s: %s", p.Name, cmp.Or(how, "plain and friendly"))
		for _, word := range []string{"shy", "sociable"} {
			if strings.Contains(p.Nature, word) {
				b.WriteString(", " + word)
			}
		}
		if p.Old {
			b.WriteString(", one of the old people")
		}
		b.WriteString(".")
		if p.Job != "" {
			if v.Day {
				fmt.Fprintf(&b, " Is working as %s now.", p.Job)
			} else {
				fmt.Fprintf(&b, " Works as %s.", p.Job)
			}
			if p.Why != "" && p.Why != lovesWork && p.Why != villageNeeds {
				fmt.Fprintf(&b, " Said this morning: %q.", p.Why)
			}
		}
		if p.Likes != "" && p.Likes != p.Job {
			fmt.Fprintf(&b, " Would rather be a %s.", p.Likes)
		}
		if p.Partner != "" && v.Tie != "couple" {
			fmt.Fprintf(&b, " Lives with %s.", p.Partner)
		}
		if len(p.Children) > 0 {
			fmt.Fprintf(&b, " Children: %s.", strings.Join(p.Children, ", "))
		}
		if p.MindSet {
			fmt.Fprintf(&b, " On its mind: %s.", p.Mind.About)
		}
		if p.PlanSet {
			fmt.Fprintf(&b, " %s", planFact(p))
		}
		fmt.Fprintf(&b, " %s\n", feeling(p.Score, v.Pair[1-i].Name))
	}
	switch v.Tie {
	case "couple":
		b.WriteString("The two are a couple.\n")
	case "neighbours", "cool":
	case "friends", "rivals", "siblings":
		fmt.Fprintf(&b, "The two are %s.\n", v.Tie)
	default:
		fmt.Fprintf(&b, "%s.\n", v.Tie)
	}
	return b.String()
}

// planFact is what a conversation is told of a person's own plan, in
// the same words and numbers as the panel line.
func planFact(p sim.TalkPerson) string {
	var what string
	switch p.Plan {
	case "trade":
		what = fmt.Sprintf("wants to become a %s %s. It is level %d of %d.", levelWords[min(p.PlanTarget, len(levelWords)-1)], p.PlanJob, p.PlanLevel, p.PlanTarget)
	case "teacher":
		if p.PlanLevel < 1 {
			what = "wants to become the teacher, and first to learn to write."
		} else {
			what = "wants to become the teacher."
		}
	case "near":
		if p.PlanDist >= 0 {
			what = fmt.Sprintf("wants to live near %s, its %s. The homes are %d squares apart.", p.PlanOther, p.PlanRel, p.PlanDist)
		} else {
			what = fmt.Sprintf("wants to live near %s, its %s.", p.PlanOther, p.PlanRel)
		}
	case "closer":
		what = fmt.Sprintf("wants to get closer to %s. It likes %s %d of %d.", p.PlanOther, p.PlanOther, p.PlanScore, sim.FriendAt)
	default:
		return ""
	}
	if p.PlanWhy != "" {
		what += fmt.Sprintf(" It said why: %q.", p.PlanWhy)
	}
	return "Has a plan, on day " + fmt.Sprint(p.PlanDay) + ": " + what
}

func stored(tenths int) string {
	switch {
	case tenths < 5:
		return "almost none, that is dangerous"
	case tenths < 12:
		return "little"
	case tenths < 40:
		return "enough"
	}
	return "plenty"
}

func feeling(score int, name string) string {
	switch {
	case score >= 70:
		return "Is very fond of " + name + "."
	case score >= sim.FriendAt:
		return "Is a good friend of " + name + "."
	case score > 0:
		return "Likes " + name + "."
	case score > sim.RivalAt:
		return "Doesn't care much for " + name + "."
	}
	return "Can't stand " + name + "."
}

// notHere are words for what a small model likes to put into a village and what
// this one doesn't have, or what nobody told it. A line with one is not used.
var notHere = regexp.MustCompile(`(?i)\b(he|she|him|her|his|hers|husband|wife|mother|father|mom|dad|son|daughter|boy|girl|m[ae]n|wom[ae]n|fisherm[ae]n|lady|guy|brother|sister|` +
	`roads?|sea|ocean|tide|waves?|boats?|ships?|markets?|church|bells?|king|town|city|inn|tavern|ale|beer|wine|bread|cheese|milk|meat|soup|stew|crusts?|lunch|` +
	`horses?|cows?|goats?|sheep|pigs?|dogs?|cats?|wolf|wolves|bears?|plows?|ploughs?|carts?|coins?|gold|money|sheds?|barns?|mill|` +
	`they return|(?:come|comes) back|them back|snow\w*|ice|frost\w*|frozen|storms?|thunder|wind|clouds?|mud\w*|fog|sap|moon|stars?|birds?|honey|jars?|nails?|valley|ditch|cellars?|granary|crates?|sacks?|baskets?|forge|fires?|wheels?|caves?|rivers?|mountains?|tools?|fences?|roofs?|pockets?|metal|bowls?|walls?|doors?|windows?|nets?|ropes?|paint\w*|pots?|kitchen|oven|fields|weeks?|months?|years?|hunt\w*|yesterday|last (?:night|week|year)|this morning|[0-9]+)\b`)

// happened are the words for things that people did or saw: only the facts tell
// of those. dark is not for an evening's talk, unless somebody died.
var happened = regexp.MustCompile(`(?i)\b(found|caught|built|broke|broken|lost|ate|counted|dropped|brought|gave|picked|dug|planted|fell|saw|heard|stole|burn\w*|cooked|died|cut|hid|met|won)\b`)
var dark = regexp.MustCompile(`(?i)\b(die|dies|dying|dead|death|tomb|grave|kill\w*|blood|bleed\w*|breathing|sick\w*|ghosts?|corpse|choke)\b`)
var wet = regexp.MustCompile(`(?i)\b(rain\w*|wet|drip\w*|puddles?|soaked)\b`)
var gone = regexp.MustCompile(`(?i)\b(?:fish|food|store|storehouse|berries|bushes)(?: is| are|'s| looks?| seems?)? (?:all |nearly |almost |running )?(?:gone|empty|low|out)\b|\bstarv\w*`)
var plenty = regexp.MustCompile(`(?i)\bplenty\b|\bstore(?:house)? is (?:well )?(?:full|filled)\b`)
var seasonWord = regexp.MustCompile(`(?i)\b(spring|summer|autumn|winter)\b`)

// dayBan are words that say it is evening or that the work is done: a
// day talk never says them.
var dayBan = regexp.MustCompile(`(?i)\b(evenings?|nights?|tonight|supper|good night|after work|all day|long day|work (is|was|has been) done|day (is|was) done|day has been|finished (the )?work|work'?s done)\b`)
var properName = regexp.MustCompile(`[^.!?"'] ([A-Z][a-z]+)`)

// unfounded returns a word of the line that says something that is not so or that
// nobody can know, "" when there is none.
func unfounded(line string, v sim.TalkView) string {
	facts := fmt.Sprintf("%+v", v)
	for _, s := range talkPlan(v)[:talkBegun] {
		facts += " " + s.do
	}
	facts = " " + strings.Join(strings.FieldsFunc(strings.ToLower(facts), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ") + " "
	for _, words := range []*regexp.Regexp{notHere, happened, dark} {
		for _, w := range words.FindAllString(line, -1) {
			if !strings.Contains(facts, " "+strings.ToLower(w)+" ") {
				return w
			}
		}
	}
	if v.Day {
		if w := dayBan.FindString(line); w != "" {
			return w
		}
	}
	if w := wet.FindString(line); w != "" && !v.Rain {
		return w
	}
	if w := gone.FindString(line); w != "" && v.Food >= 12 {
		return w
	}
	if w := plenty.FindString(line); w != "" && v.Food < 12 {
		return w
	}
	for _, w := range seasonWord.FindAllString(line, -1) {
		if w = strings.ToLower(w); w != v.Season && !(w == "winter" && v.Winter > 0) && !(w == "spring" && v.Season == "winter") {
			return w
		}
	}
	for _, m := range properName.FindAllStringSubmatch(line, -1) {
		if m[1] != "I" && !strings.Contains(facts, " "+strings.ToLower(m[1])+" ") {
			return m[1]
		}
	}
	return ""
}
