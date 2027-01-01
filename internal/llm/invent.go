package llm

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"openemergence/internal/sim"
)

// The question about an invention (sim/inventions.go): try the idea or let it
// go, and after a failure try again or give up. The first option is always the
// one that tries.

// stubInvent: most people try an idea of their own. After a failure it is their
// stubbornness that counts, which stays with a person for life.
func stubInvent(v sim.ChoiceView) sim.Choice {
	yes, no := v.Options[0], v.Options[1]
	if v.Idea.Tries == 0 {
		if !v.Idea.Helps && nameHash(v.Name+v.Idea.Key)%4 == 0 {
			return sim.Choice{Do: no, Why: "there is enough other work", Source: "stub"}
		}
		if v.Idea.Helps {
			return sim.Choice{Do: yes, Why: "the village could use it", Source: "stub"}
		}
		return sim.Choice{Do: yes, Why: "wants to know if it works", Source: "stub"}
	}
	if stubborn := 1 + int(nameHash(v.Name+"stubborn")%5); v.Idea.Tries >= stubborn {
		return sim.Choice{Do: no, Why: "has tried often enough", Source: "stub"}
	}
	return sim.Choice{Do: yes, Why: "knows now what went wrong", Source: "stub"}
}

const inventSystem = `You are one villager in a small village. Your own work has given you an idea. You choose whether to try it out. A trial takes hours and goods and may fail; each new try is more likely to work.
Reply with JSON only: {"do": one of the actions, "why": "under 10 words, in your own voice"}`

func inventPrompt(v sim.ChoiceView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are %s: %s.%s", v.Name, v.Personality, selfLine(v))
	if v.Last != "" {
		fmt.Fprintf(&b, " Your work lately is %s, for %d days.", v.Last, v.Idea.Days)
	}
	fmt.Fprintf(&b, " You wonder if %s.", v.Idea.Wonder)
	if v.Idea.Tries > 0 {
		fmt.Fprintf(&b, " You have tried it and failed, %d time(s).", v.Idea.Tries)
	}
	if v.Idea.Helps {
		b.WriteString(" It is what the village is short of now.")
	}
	fmt.Fprintf(&b, " A trial takes %d hours of work, %d food, %d wood and %d stone.", v.Idea.Hours/6, v.Idea.Food, v.Idea.Wood, v.Idea.Stone)
	fmt.Fprintf(&b, " The village has food for %s days, %d wood and %d stone.", days(v.Reserve), v.Wood, v.Stone)
	fmt.Fprintf(&b, " Actions: %s.", strings.Join(v.Options, ", "))
	return b.String()
}

// chooseInvent asks the model. An answer that is broken or not on offer becomes
// the built-in one, marked and counted as a failure.
func (c *HTTPClient) chooseInvent(v sim.ChoiceView) sim.Choice {
	var reply struct {
		Do  string `json:"do"`
		Why string `json:"why"`
	}
	content, err := c.chatAfterTalk(inventSystem, inventPrompt(v), ChoiceMaxTokens, true, false, v.Options...)
	if err == nil {
		if json.Unmarshal([]byte(content), &reply) != nil {
			err = errors.New("invalid JSON reply")
		} else if !slices.Contains(v.Options, reply.Do) {
			err = fmt.Errorf("%q is not an option", reply.Do)
		}
	}
	if err == nil {
		return sim.Choice{Do: reply.Do, Why: reply.Why, Source: "model"}
	}
	fb := stubInvent(v)
	fb.Source = "fallback"
	atomic.AddInt64(&c.failed, 1)
	logFailure(v.Name, err)
	fb.Why = plainFailure(v.Name) + " fallback: " + fb.Why
	return fb
}
