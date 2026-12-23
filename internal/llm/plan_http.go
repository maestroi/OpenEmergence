package llm

// M2 (GOAL "Day plan reply" + "What the model is told"): the HTTP client's
// day plan ask — the same chat-completions request with max_tokens 600 and
// the plan prompt; the reply {"goal": "...", "steps": [{"action": ...,
// "target": ..., "why": ...}, ...]} needs a goal and 3 to 6 steps, each an
// allowed action. A target may be a string (a villager's name, a place name
// like `field` or `bush 31,18`, or a tile `"31,18"`) or a tile sent as a
// list [31, 18] or an object {"x": 31, "y": 18} (GOAL "What the model is
// told"); the engine accepts all three. An invalid plan errors, so the
// engine asks a decision instead (GOAL "Day plan reply"); the decision's
// own failure is the fallback (Decide).

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync/atomic"

	"openemergence/internal/sim"
)

// Request token limits (GOAL "How a person uses it"): 300 for a decision,
// twice that for a day plan.
const (
	DecisionMaxTokens = 300
	PlanMaxTokens     = 600
)

// Plan asks the model for a day plan. An invalid or empty plan returns an
// error (the engine then asks a decision instead — GOAL "Day plan reply");
// the plan ask records no fallback of its own.
func (c *HTTPClient) Plan(v sim.VillagerView) (sim.Plan, error) {
	content, err := c.chat(planSystemPrompt(),
		userPrompt(v)+"\nPlan your day: reply with the JSON goal and 3 to 6 steps.",
		c.planMaxTokens(), false)
	if err != nil {
		if !errors.Is(err, ErrNoFreeSlot) {
			atomic.AddInt64(&c.failed, 1) // goal-5 M5a: the answer failed
		}
		return sim.Plan{}, err
	}
	return parsePlan(content)
}

// decisionMaxTokens is the decision's max_tokens (--llm-max-tokens, or the
// default 300); planMaxTokens is twice that (default 600) — GOAL "How a
// person uses it".
func (c *HTTPClient) decisionMaxTokens() int {
	if c.MaxTokens > 0 {
		return c.MaxTokens
	}
	return DecisionMaxTokens
}

func (c *HTTPClient) planMaxTokens() int {
	if c.MaxTokens > 0 {
		return 2 * c.MaxTokens
	}
	return PlanMaxTokens
}

// parsePlan parses a day-plan reply and validates it (a goal, 3 to 6 steps,
// each an allowed action; targets normalised to the engine's strings).
func parsePlan(content string) (sim.Plan, error) {
	var reply struct {
		Goal  string `json:"goal"`
		Steps []struct {
			Action string          `json:"action"`
			Target json.RawMessage `json:"target"`
			Why    string          `json:"why"`
		} `json:"steps"`
	}
	if err := json.Unmarshal([]byte(content), &reply); err != nil {
		return sim.Plan{}, fmt.Errorf("invalid plan JSON")
	}
	if reply.Goal == "" {
		return sim.Plan{}, fmt.Errorf("empty plan goal")
	}
	if len(reply.Steps) < sim.PlanStepsMin || len(reply.Steps) > sim.PlanStepsMax {
		return sim.Plan{}, fmt.Errorf("plan needs 3-6 steps, got %d", len(reply.Steps))
	}
	steps := make([]sim.PlanStep, 0, len(reply.Steps))
	for _, s := range reply.Steps {
		if !allowedAction(s.Action) {
			return sim.Plan{}, fmt.Errorf("disallowed plan action %q", s.Action)
		}
		target, err := parseTarget(s.Target)
		if err != nil {
			return sim.Plan{}, err
		}
		steps = append(steps, sim.PlanStep{Action: s.Action, Target: target, Why: s.Why})
	}
	return sim.Plan{Goal: reply.Goal, Steps: steps, Source: "model"}, nil
}

// parseTarget accepts the three target forms GOAL "What the model is told"
// names: a string (a name, a place name or a "x,y" tile), a tile as a list
// [31, 18], or a tile as an object {"x": 31, "y": 18}. Missing or null is
// the empty target; anything else is invalid.
func parseTarget(raw json.RawMessage) (string, error) {
	s := string(raw)
	if s == "" || s == "null" {
		return "", nil
	}
	switch s[0] {
	case '"':
		var out string
		if err := json.Unmarshal(raw, &out); err != nil {
			return "", fmt.Errorf("invalid target")
		}
		return out, nil
	case '[':
		var xy []json.Number
		if err := json.Unmarshal(raw, &xy); err != nil || len(xy) != 2 {
			return "", fmt.Errorf("invalid target tile %s", s)
		}
		x, err1 := strconv.Atoi(xy[0].String())
		y, err2 := strconv.Atoi(xy[1].String())
		if err1 != nil || err2 != nil {
			return "", fmt.Errorf("invalid target tile %s", s)
		}
		return fmt.Sprintf("%d,%d", x, y), nil
	case '{':
		var pt struct {
			X json.Number `json:"x"`
			Y json.Number `json:"y"`
		}
		if err := json.Unmarshal(raw, &pt); err != nil {
			return "", fmt.Errorf("invalid target tile %s", s)
		}
		x, err1 := strconv.Atoi(pt.X.String())
		y, err2 := strconv.Atoi(pt.Y.String())
		if err1 != nil || err2 != nil {
			return "", fmt.Errorf("invalid target tile %s", s)
		}
		return fmt.Sprintf("%d,%d", x, y), nil
	}
	return "", fmt.Errorf("invalid target %s", s)
}
