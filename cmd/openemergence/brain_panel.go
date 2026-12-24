package main

// goal-5 M5b (GOAL.md L10 "Brain"): the admin panel switches the whole
// village between stub and model while the village runs, and gives one
// selected villager the other brain. brainPanel is the world's brain: it
// routes every ask to the stub or the model client per villager (the village
// mode, an individual choice winning), answers the engine's async and plan
// contracts like the brains it routes to, and carries the panel's live
// numbers for /api/state.

import (
	"errors"
	"strconv"
	"sync"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

type brainPanel struct {
	mu        sync.Mutex
	village   string            // "stub" or "model" — the whole village
	overrides map[string]string // villager name -> the mode it alone runs
	stub      sim.Brain
	http      *llm.HTTPClient // nil when serve has no --llm
	async     *asyncBrain     // nil when serve has no --llm
	tracker   *askTracker
}

// newBrainPanel wires the panel's two brains. With a model client the village
// starts on the model (serve --llm ran the model before M5b), else on the
// stub; the model side keeps the async wrapper's background asks and the
// tracker's live counts.
func newBrainPanel(stub sim.Brain, model *llm.HTTPClient, tracker *askTracker) *brainPanel {
	p := &brainPanel{village: "stub", overrides: map[string]string{}, stub: stub, http: model, tracker: tracker}
	if model != nil {
		p.village = "model"
		p.async = newAsyncBrain(model, tracker)
	}
	return p
}

// set applies a panel switch: without an id the whole village takes mode and
// the individual choices are cleared; with one, only that villager's brain
// changes and the village keeps its mode.
func (p *brainPanel) set(mode, name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if name == "" {
		p.village = mode
		p.overrides = map[string]string{}
	} else {
		p.overrides[name] = mode
	}
}

// modeFor reports which brain a villager runs.
func (p *brainPanel) modeFor(name string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if m, ok := p.overrides[name]; ok {
		return m
	}
	return p.village
}

func (p *brainPanel) villageMode() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.village
}

func (p *brainPanel) hasModel() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.async != nil
}

// rewire points the panel at a swapped world (M2c): a stub seeded with the
// new world, the model client and its async wrapper kept, the individual
// choices cleared (they named the old world's villagers).
func (p *brainPanel) rewire(w *sim.World) {
	p.mu.Lock()
	p.stub = llm.NewStub(w.Seed())
	p.overrides = map[string]string{}
	p.mu.Unlock()
}

// perVillager maps the individually assigned villagers to their /api/state
// ids (the panel keys per_villager by id, GOAL.md L10).
func (p *brainPanel) perVillager(w *sim.World) map[string]string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := map[string]string{}
	for _, v := range w.Villagers() {
		if m, ok := p.overrides[v.Name]; ok {
			out[strconv.Itoa(v.ID)] = m
		}
	}
	return out
}

// numbers reports the panel's live numbers (GOAL.md L10: the model, how long
// answers take, how many failed, what the villager was told and answered).
func (p *brainPanel) numbers() (model string, avg float64, failures int64, lastPrompt, lastAnswer string) {
	if p.tracker != nil {
		_, _, avg = p.tracker.snapshot()
	}
	if p.http != nil {
		model = p.http.Model
		failures = p.http.FailureCount()
		lastPrompt = p.http.LastPrompt()
		lastAnswer = p.http.LastAnswer()
	}
	return
}

// Decide routes one ask: a model villager's ask starts in the background
// (asyncBrain — empty decision, the reply lands at the tick it arrives); a
// stub villager is answered at once, exactly as a stub-only serve answered.
func (p *brainPanel) Decide(v sim.VillagerView) (sim.Decision, error) {
	if p.async != nil && p.modeFor(v.Name) == "model" {
		return p.async.Decide(v)
	}
	return p.stub.Decide(v)
}

// Arrivals hands the engine the model replies that landed since the last
// call (a stub reply is synchronous — there are none to hand).
func (p *brainPanel) Arrivals() []sim.Arrival {
	if p.async == nil {
		return nil
	}
	return p.async.Arrivals()
}

// Waiting says whether a model ask for this villager is in flight (the
// panel's `thinking…`).
func (p *brainPanel) Waiting(name string) bool {
	return p.async != nil && p.async.Waiting(name)
}

// Plan routes a day-plan ask like Decide: the model's plan is asked in the
// background (ErrPlanPending until it lands), the stub answers synchronously.
func (p *brainPanel) Plan(v sim.VillagerView) (sim.Plan, error) {
	if p.async != nil && p.modeFor(v.Name) == "model" {
		return p.async.Plan(v)
	}
	if pl, ok := p.stub.(sim.Planner); ok {
		return pl.Plan(v)
	}
	return sim.Plan{}, errors.New("no planner")
}

// PlanArrivals hands the engine the day plans that landed since the last
// call.
func (p *brainPanel) PlanArrivals() []sim.PlanArrival {
	if p.async == nil {
		return nil
	}
	return p.async.PlanArrivals()
}

// Choose routes a choice like Decide.
func (p *brainPanel) Choose(v sim.ChoiceView) (sim.Choice, error) {
	if p.async != nil && p.modeFor(v.Name) == "model" {
		return p.async.Choose(v)
	}
	if ch, ok := p.stub.(sim.Chooser); ok {
		return ch.Choose(v)
	}
	return sim.Choice{}, errors.New("no chooser")
}

// ChoiceArrivals hands the engine the choices that landed since the last call.
func (p *brainPanel) ChoiceArrivals() []sim.ChoiceArrival {
	if p.async == nil {
		return nil
	}
	return p.async.ChoiceArrivals()
}

// ModelBacked reports whether the village runs on the model (M4b's model-first
// cadence keys off it; an individually stubbed villager keeps its own plan).
func (p *brainPanel) ModelBacked() bool {
	return p.villageMode() == "model"
}
