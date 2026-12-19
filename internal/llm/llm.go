// Package llm holds Brain implementations: the seeded stub, the
// OpenAI-compatible chat-completions client and the fallback rule. It
// imports sim only for the view/decision types.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"openemergence/internal/sim"
)

// Fallback is GOAL.md L29's safe rule: eat if hungry and carrying food, else
// sleep if night or energy below 20, else idle. It is also the stub's core,
// and what a broken model answers with (GOAL.md L19).
func Fallback(v sim.VillagerView) sim.Decision {
	if v.Hunger >= 70 && v.Carry > 0 {
		return sim.Decision{Action: "eat", Reason: "hungry"}
	}
	if v.Night || v.Energy < 20 {
		return sim.Decision{Action: "sleep", Reason: "sleepy"}
	}
	return sim.Decision{Action: "idle", Reason: "nothing urgent"}
}

// Stub is the built-in stand-in: deterministic from its seed, no network.
type Stub struct {
	rng *rand.Rand
}

func NewStub(seed int64) *Stub {
	return &Stub{rng: rand.New(rand.NewSource(seed))}
}

var greetings = []string{"hello", "good day", "how goes it?", "fine weather for berries"}

// Decide is the stub core (GOAL.md L30): eat when hungry and carrying food,
// else go gather when hungry, sleep at night, work the field (harvest ripe,
// plant bare, walk to the nearest actionable tile), talk to villagers it
// meets, and otherwise walk the field's rows with the seeded random
// generator. M4c adds the two memory/relationship rules: give 1 carried item
// to a hungry adjacent friend (GOAL.md "Relationships"), and try an adjacent
// empty bush only while it is not remembered empty (GOAL.md "Memory"). It
// gives a short reason like a model would.
func (s *Stub) Decide(v sim.VillagerView) (sim.Decision, error) {
	hungry := v.Hunger >= 70
	if hungry && v.Carry > 0 {
		return sim.Decision{Action: "eat", Reason: "hungry"}, nil
	}
	if hungry && v.AdjacentBush {
		return sim.Decision{Action: "gather", Reason: "hungry, picking berries"}, nil
	}
	// M4c (GOAL.md "Memory"): an adjacent empty bush the villager does not
	// remember as empty (the view hides remembered-empty ones for
	// EmptyBushSkipTicks ticks) is tried — the engine refuses it and the
	// feed says "bush empty" (outcome 4's comparison). Awake villagers
	// only: a sleepy one sleeps (GOAL.md L30), and probing an empty bush
	// while drained costs the health that keeps it alive.
	if hungry && !v.Night && v.Energy >= 20 && v.AdjacentEmptyBush {
		return sim.Decision{Action: "gather", Reason: "hungry, picking berries"}, nil
	}
	if hungry && v.NearestBushX >= 0 {
		return sim.Decision{
			Action: "move_to",
			Target: fmt.Sprintf("%d,%d", v.NearestBushX, v.NearestBushY),
			Reason: "seeking food",
		}, nil
	}
	if v.Night || v.Energy < 20 {
		return sim.Decision{Action: "sleep", Reason: "sleepy"}, nil
	}
	// M4c (GOAL.md "Relationships"): give 1 carried item to a hungry
	// adjacent friend — the stub gives when a friend next to it has hunger
	// above 70 and it carries 3 or more. After the night rule: a villager
	// asleep at night stays asleep (giving would wake it); self-preservation
	// (eat) above.
	if v.Carry >= 3 && v.AdjacentFriendHunger > 70 {
		return sim.Decision{Action: "give", Reason: "sharing food with a hungry friend"}, nil
	}
	// Field work (GOAL.md L25/L30: harvest is one of the hungry villager's
	// errands, and outcome 3's rain-vs-dry comparison needs the field sown):
	// on a ripe tile harvest, on a bare tile plant, otherwise walk to the
	// nearest tile that can be acted on.
	if v.OnField && v.FieldRipe {
		return sim.Decision{Action: "harvest", Reason: "field ripe"}, nil
	}
	if v.OnField && !v.FieldPlanted {
		return sim.Decision{Action: "plant", Reason: "sowing the field"}, nil
	}
	if v.NearestFieldX >= 0 {
		return sim.Decision{
			Action: "move_to",
			Target: fmt.Sprintf("%d,%d", v.NearestFieldX, v.NearestFieldY),
			Reason: "tending the field",
		}, nil
	}
	if v.AdjacentVillager >= 0 {
		return sim.Decision{
			Action: "talk",
			Say:    greetings[s.rng.Intn(len(greetings))],
			Reason: "good company",
		}, nil
	}
	// The whole field is growing (nothing to act on): walk its rows. Arriving
	// ends a move and asks again (GOAL.md L27), so patrolling keeps the ask
	// chain going and a tile ripening under a walker is caught within a few
	// ticks instead of waiting for the next hunger/time event.
	x := sim.FieldX0 + s.rng.Intn(sim.FieldSize)
	y := sim.FieldY0 + s.rng.Intn(sim.FieldSize)
	return sim.Decision{
		Action: "move_to",
		Target: fmt.Sprintf("%d,%d", x, y),
		Reason: "walking the field",
	}, nil
}

// HTTPClient speaks OpenAI chat completions (GOAL.md L11/L28, base URL
// ending /v1 per L38): POST <BaseURL>/chat/completions with a system message
// (the world's rules and the allowed actions) and a user message (the
// villager's name, personality, needs, inventory, nearby tiles and
// villagers, the time and its last decisions), constrained by
// `response_format` to the decision JSON schema. The reply is
// {"action","target","say","reason"} (GOAL.md L28); an invalid reply counts
// as a failure and triggers the fallback (L28/L29) — Decide never errors, so
// the world never stops (L19).
type HTTPClient struct {
	BaseURL string // ends in /v1
	Model   string
	Timeout time.Duration // request timeout; 0 → the 10s default
}

func NewHTTP(baseURL, model string) *HTTPClient {
	return &HTTPClient{BaseURL: baseURL, Model: model, Timeout: 10 * time.Second}
}

// Decide asks the model and applies its reply. On any failure — unreachable,
// timeout, invalid JSON, disallowed action — it answers GOAL.md L29's
// fallback with the feed saying so ("fallback" in the reason).
func (c *HTTPClient) Decide(v sim.VillagerView) (sim.Decision, error) {
	d, err := c.complete(v)
	if err != nil {
		fb := Fallback(v)
		fb.Reason = "model failed (" + err.Error() + "), fallback: " + fb.Reason
		return fb, nil
	}
	return d, nil
}

// complete performs one chat-completions request and parses the reply.
func (c *HTTPClient) complete(v sim.VillagerView) (sim.Decision, error) {
	body, err := json.Marshal(map[string]any{
		"model": c.Model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt()},
			{"role": "user", "content": userPrompt(v)},
		},
		"response_format": responseFormat(),
	})
	if err != nil {
		return sim.Decision{}, err
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(c.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return sim.Decision{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return sim.Decision{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return sim.Decision{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var env struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return sim.Decision{}, err
	}
	if len(env.Choices) == 0 {
		return sim.Decision{}, fmt.Errorf("no choices in reply")
	}
	var reply struct {
		Action string `json:"action"`
		Target string `json:"target"`
		Say    string `json:"say"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(env.Choices[0].Message.Content), &reply); err != nil {
		return sim.Decision{}, fmt.Errorf("invalid JSON reply")
	}
	if !allowedAction(reply.Action) {
		return sim.Decision{}, fmt.Errorf("disallowed action %q", reply.Action)
	}
	return sim.Decision{Action: reply.Action, Target: reply.Target, Say: reply.Say, Reason: reply.Reason}, nil
}

func allowedAction(a string) bool {
	for _, n := range sim.ActionNames {
		if n == a {
			return true
		}
	}
	return false
}

// systemPrompt is the world's rules and the allowed actions (GOAL.md L28).
func systemPrompt() string {
	return "You are a villager in OpenEmergence, a village simulation. " +
		"World rules: one tick is 10 game minutes and 144 ticks make a day; " +
		"hunger rises 1 a tick and eating lowers it 30; energy falls while awake and rises while asleep; " +
		"above hunger 90 or below energy 10 health falls, and at 0 health a villager dies. " +
		"Berry bushes hold 5 berries and regrow; planted field crops ripen in 288 ticks. " +
		"Allowed actions: " + strings.Join(sim.ActionNames, ", ") + ". " +
		`Reply with JSON only: {"action": ..., "target": ..., "say": ..., "reason": ...}.`
}

// userPrompt is the villager's state (GOAL.md L28): name, personality line,
// needs, inventory, nearby tiles and villagers, the time, last decisions.
func userPrompt(v sim.VillagerView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Villager %s — %s.\n", v.Name, v.Personality)
	day := "day"
	if v.Night {
		day = "night"
	}
	fmt.Fprintf(&b, "Time %s (%s). Hunger: %d, energy: %d, health: %d. Carry: %d items.\n",
		v.Time, day, v.Hunger, v.Energy, v.Health, v.Carry)
	fmt.Fprintf(&b, "Underfoot: %s. Neighbours: %s.\n", v.TileUnder, strings.Join(v.AdjacentTiles, ", "))
	if v.AdjacentName != "" {
		fmt.Fprintf(&b, "Adjacent villager: %s.\n", v.AdjacentName)
	}
	// M4b (GOAL.md "Relationships"): the model gets the scores of the
	// villagers next to it, both sides of each pair.
	if len(v.AdjacentRelations) > 0 {
		b.WriteString("Relations with adjacent villagers:\n")
		for _, r := range v.AdjacentRelations {
			fmt.Fprintf(&b, "%s: your score %d, their score of you %d.\n", r.Name, r.Score, r.Reverse)
		}
	}
	if v.AdjacentBush {
		b.WriteString("A berry bush with berries is adjacent.\n")
	} else if v.NearestBushX >= 0 {
		fmt.Fprintf(&b, "Nearest berry bush: %d,%d.\n", v.NearestBushX, v.NearestBushY)
	}
	if v.OnField {
		switch {
		case v.FieldRipe:
			b.WriteString("Underfoot is a farm field tile with a ripe crop.\n")
		case v.FieldPlanted:
			b.WriteString("Underfoot is a farm field tile with a growing crop.\n")
		default:
			b.WriteString("Underfoot is a bare farm field tile.\n")
		}
	}
	if len(v.Recent) > 0 {
		b.WriteString("Last decisions:\n")
		for _, d := range v.Recent {
			fmt.Fprintf(&b, "tick %d: %s (%s)\n", d.Tick, d.Action, d.Reason)
		}
	}
	// M4a (GOAL.md "Memory"): the 8 newest memories plus every memory
	// about the villagers next to it.
	if len(v.Memories) > 0 {
		b.WriteString("Memories (newest first):\n")
		for _, m := range v.Memories {
			fmt.Fprintf(&b, "tick %d: %s\n", m.Tick, m.Text)
		}
	}
	b.WriteString("Choose one allowed action and reply with the JSON.")
	return b.String()
}

// responseFormat constrains the reply to the decision JSON schema
// (GOAL.md L28; llama-server supports schema-constrained JSON, per
// REFERENCES.md).
func responseFormat() map[string]any {
	return map[string]any{
		"type": "json_schema",
		"json_schema": map[string]any{
			"name": "decision",
			"schema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"action": map[string]any{"type": "string", "enum": sim.ActionNames},
					"target": map[string]any{"type": "string"},
					"say":    map[string]any{"type": "string"},
					"reason": map[string]any{"type": "string"},
				},
				"required": []string{"action", "target", "say", "reason"},
			},
		},
	}
}
