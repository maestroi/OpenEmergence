// Package llm holds Brain implementations: the seeded stub, the
// OpenAI-compatible chat-completions client and the fallback rule. It
// imports sim only for the view/decision types.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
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
// empty bush only while it is not remembered empty (GOAL.md "Memory"). M4's
// foraging robustness adds two rules so a hungry villager never burns its
// health on long walks to bushes that are empty on arrival: a hungry villager
// standing on a ripe field tile harvests it (2 food, GOAL.md L25) before it
// sets off, and an awake villager beside a bush holding berries stocks its
// carry (up to StockCap) while not hungry, so hunger 70 usually finds food.
// It gives a short reason like a model would; every decision is marked
// Source "stub" (PLAN save contract: decisions[].source).
func (s *Stub) Decide(v sim.VillagerView) (sim.Decision, error) {
	d := s.decide(v)
	d.Source = "stub"
	return d, nil
}

// StockCap is how full a not-hungry villager's carry may get from stocking
// (M4 foraging robustness).
const StockCap = 5

// siteNeedFillsHold reports whether an open site's undelivered materials
// fill the carrier's free hold. The engine's take hauls site materials
// first and food after (M1c haul-first), so a take for a small site — the
// plot's 4 wood — carries the pantry out with it (measured: the stock
// world's 20 food hit 0 on day 1); the take case runs only when no food
// rides along, and a small site's materials come from the chop/quarry
// errands instead.
func siteNeedFillsHold(v sim.VillagerView) bool {
	need := 0
	if v.SiteNeedWood-v.CarryWood > 0 {
		need += v.SiteNeedWood - v.CarryWood
	}
	if v.SiteNeedStone-v.CarryStone > 0 {
		need += v.SiteNeedStone - v.CarryStone
	}
	free := sim.CarryCap - (v.Carry + v.CarryWood + v.CarryStone + v.CarryFish)
	return need >= free
}

// stockFoodAt is the storehouse food buffer the material errands wait for
// (GOAL: the village eats before it builds). Fish counts as food (GOAL
// "Fish": a fish eases hunger like a berry, and routine eating takes the
// storehouse's fish once the food is gone) — the buffer is food+fish.
const stockFoodAt = 12

// errandTarget is the material stock the chop/quarry errands work toward,
// decoupled from the open site (M1e, GOAL outcome 1): the house chain's cost
// — the engine proposes the house first (houses < 1) and again while houses
// < 3, and the plots' 4 wood ride the same top-up — lifted to the storehouse's
// cost when the engine's next phase is the storehouse (the capacity phase,
// GOAL L36). A zero-material farm_plot BuildKind must not starve the house's
// stone errand: the target keys to the next site's materials, not the current
// site's kind (NOTES 2026-12-22, the fourth measured variant — the errand's
// gate keyed to BuildKind, which stayed farm_plot while the plot site stood,
// so the house's 4-stone errand never ran and no house completed).
func errandTarget(v sim.VillagerView) (wood, stone int) {
	if v.BuildKind == "storehouse" {
		return woodNeed("storehouse"), stoneNeed("storehouse")
	}
	return woodNeed("house"), stoneNeed("house")
}

// errandWood/errandStone are errandTarget's two costs (the plan ladder's
// errand cases read one at a time).
func errandWood(v sim.VillagerView) int  { w, _ := errandTarget(v); return w }
func errandStone(v sim.VillagerView) int { _, s := errandTarget(v); return s }

// siteIdleForErrand reports whether the open site's materials are all
// delivered (the build phase) or no site is open — the window the proactive
// stockpile runs in: the errands stock for the NEXT site's materials while
// the current site is raised (M1e: "run proactive chop/quarry stockpiling
// ahead of site needs" — the site-gating is the stub's choice, not GOAL's).
// A site that still wants materials stands down: the site-need errands own
// those hands.
func siteIdleForErrand(v sim.VillagerView) bool {
	return v.OpenSites == 0 || (v.SiteNeedWood == 0 && v.SiteNeedStone == 0)
}

func (s *Stub) decide(v sim.VillagerView) sim.Decision {
	hungry := v.Hunger >= 70
	// Goal-4 M1d (GOAL "Families and births"): a child eats and sleeps, never
	// works — whatever the view offers, its decisions stay eat, sleep or idle.
	if v.IsChild {
		if hungry && v.Carry > 0 {
			return sim.Decision{Action: "eat", Reason: "hungry"}
		}
		if v.Night || v.Energy < 20 {
			return sim.Decision{Action: "sleep", Reason: "sleepy"}
		}
		return sim.Decision{Action: "idle", Reason: "a child plays"}
	}
	if hungry && v.Carry == 0 && v.CarryFish > 0 && sim.Economy.SuppressEat && v.Hunger < sim.HealthHungerAt {
		// M1 (NOTES 2026-12-22, twelfth session): GOAL never mandates eating
		// the catch in place — a fish-only carrier under the health line walks
		// it to the storehouse (deposit needs only adjacency) and eats from
		// the storehouse; the catch feeds the ledger, not the belly.
		job := ""
		if v.Job == "fisher" {
			job = "fisher"
		}
		if v.AdjacentStorehouse {
			return sim.Decision{Action: "deposit", Reason: "banking the catch", Job: job}
		}
		if v.NearestStorehouseX >= 0 {
			return sim.Decision{
				Action: "move_to",
				Target: fmt.Sprintf("%d,%d", v.NearestStorehouseX, v.NearestStorehouseY),
				Reason: "banking the catch",
				Job:    job,
			}
		}
	}
	if hungry && (v.Carry > 0 || v.CarryFish > 0) {
		// Goal-4 M1d-pre (GOAL "Fish"): a fish eases hunger like a berry —
		// the meal takes the fish first, so a fish-full villager eats its own
		// catch instead of walking to the bushes.
		return sim.Decision{Action: "eat", Reason: "hungry"}
	}
	if hungry && v.AdjacentBush {
		return sim.Decision{Action: "gather", Reason: "hungry, picking berries"}
	}
	// M4c (GOAL.md "Memory"): an adjacent empty bush the villager does not
	// remember as empty (the view hides remembered-empty ones for
	// EmptyBushSkipTicks ticks) is tried — the engine refuses it and the
	// feed says "bush empty" (outcome 4's comparison). Awake villagers
	// only: a sleepy one sleeps (GOAL.md L30), and probing an empty bush
	// while drained costs the health that keeps it alive.
	if hungry && !v.Night && v.Energy >= 20 && v.AdjacentEmptyBush {
		return sim.Decision{Action: "gather", Reason: "hungry, picking berries"}
	}
	// M4 foraging robustness: a hungry villager standing on a ripe crop
	// harvests it (GOAL.md L25: harvest is one of the hungry villager's
	// errands) — 2 food in hand beats a long walk to a bush that may be
	// empty on arrival.
	if hungry && v.OnField && v.FieldRipe {
		return sim.Decision{Action: "harvest", Reason: "hungry, field ripe"}
	}
	// M1 economy rework (GOAL "Buildings"): a ready site is raised by whoever
	// stands beside it — the engine's build rule has no hunger condition (1
	// work a tick) and the house's beds are what the village sleeps outside
	// for, so a hungry villager under the health line banks build ticks before
	// the hunger errand takes over; at or past HealthHungerAt the villager
	// keeps its food errand (self-preservation above the village work). The
	// food-bound stock village never satisfies Hunger < 70 by the site's turn,
	// so the old gate left the house site at 1 work tick in 30 days (measured).
	if hungry && !v.Night && v.Hunger < sim.HealthHungerAt && v.OpenSites > 0 && v.SiteAdjacent && v.SiteReady {
		// M2 (GOAL "Jobs"/outcome 2): the build names the builder — the
		// hungry hand raises the site it stands beside (the engine's build
		// rule, no hunger condition), so the job rides the work the hand
		// already does (measured: work-creating builder naming on the
		// break-even village shuffles its 16th survivor; the at-work naming
		// is the zero-delta one).
		return sim.Decision{Action: "build", Reason: "raising the site", Job: "builder"}
	}
	// M1 economy rework (GOAL "Buildings"): the same short-walk rule on the
	// decision path — a hungry villager within reach of a ready site under
	// the health line walks to raise it (the plan side carries the build
	// steps; the arrival's plan ask finds them beside the site). Day-gated
	// like the errand (the plan side's measurement: ungated it pulled the
	// crunch foraging off the day-0 farm plot).
	if hungry && !v.Night && v.Day >= 6 && v.Hunger < sim.HealthHungerAt && v.OpenSites > 0 && v.SiteReady && !v.SiteAdjacent &&
		v.SiteX >= 0 && manhattan(v.X, v.Y, v.SiteX, v.SiteY) <= 8 && v.Hunger+manhattan(v.X, v.Y, v.SiteX, v.SiteY) < sim.HealthHungerAt {
		return sim.Decision{
			Action: "move_to",
			Target: fmt.Sprintf("%d,%d", v.SiteX, v.SiteY),
			Reason: "raising the site",
			Job:    "builder", // M2: the walk to the ready site is the builder's work at hand
		}
	}
	// M1 economy rework (GOAL "Buildings"): a hungry hand carrying site
	// materials walks them to the site — the food errand below otherwise
	// hijacks the carrier mid-haul (measured: the house site's materials
	// took 3-5 days to cross a few tiles while hungry carriers foraged).
	if hungry && !v.Night && v.Day >= 6 && v.OpenSites > 0 && v.SiteX >= 0 &&
		((v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0)) &&
		manhattan(v.X, v.Y, v.SiteX, v.SiteY) <= 8 {
		return sim.Decision{
			Action: "move_to",
			Target: fmt.Sprintf("%d,%d", v.SiteX, v.SiteY),
			Reason: "delivering materials to the site",
		}
	}
	if hungry && v.NearestBushX >= 0 {
		return sim.Decision{
			Action: "move_to",
			Target: fmt.Sprintf("%d,%d", v.NearestBushX, v.NearestBushY),
			Reason: "seeking food",
		}
	}
	if v.Night || v.Energy < 20 {
		return sim.Decision{Action: "sleep", Reason: "sleepy"}
	}
	// Goal-4 M1b note: a villager asked while standing on a ripe crop
	// harvests it whatever its hunger — the day plan's OnField&&FieldRipe
	// step does the same (GOAL L25: harvest is field work, not only a hungry
	// errand), so a walk that lands on a ripe tile never leaves it uncut.
	if v.OnField && v.FieldRipe {
		return sim.Decision{Action: "harvest", Reason: "field ripe"}
	}
	// M4c (GOAL.md "Relationships"): give 1 carried item to a hungry
	// adjacent friend — the stub gives when a friend next to it has hunger
	// above 70 and it carries 3 or more. After the night rule: a villager
	// asleep at night stays asleep (giving would wake it); self-preservation
	// (eat) above.
	if v.Carry >= 3 && v.AdjacentFriendHunger > 70 {
		return sim.Decision{Action: "give", Reason: "sharing food with a hungry friend"}
	}
	// Goal-4 M1d-pre (GOAL "Jobs"): name the job by need — GOAL outcome 2's
	// stub rule. A scarce storehouse (under 2 food per villager) puts villagers
	// to fishing and farming, the roles that add food beyond the berry bushes;
	// a plentiful one puts them to building. When the need band shifted since
	// the villager's job was named, the decision names the new role and works
	// it; the routing below then keeps the villager on its role's work. With no
	// role work reachable, the decision falls through to the generic rules —
	// the job is named on the decision that has the work, and a jobless
	// villager forages meanwhile (the M5 field golden's Job "" views expect
	// the generic field rules, not an idle hold).
	if j := s.jobForNeed(v); j != v.Job {
		nv := v
		nv.Job = j
		room := v.Carry+v.CarryWood+v.CarryStone+v.CarryFish+1 <= sim.CarryCap
		if v.Energy >= 40 && v.Hunger < 70 { // a drained or hungry villager rests/forages
			if d := s.routeJob(nv, room); d.Action != "" {
				d.Job = j
				return d
			}
		}
	}
	// Goal-4 M1d-pre (GOAL "Jobs"): role routing — a villager that holds a job
	// works its role (fishers the shore, farmers the field, woodcutters the
	// trees, quarriers the rocks, haulers and builders the materials). The role
	// is worked conservatively (only where its food/material is at hand), so
	// the foragers are not pulled off the berry bushes that feed the village.
	if room := v.Carry+v.CarryWood+v.CarryStone+v.CarryFish+1 <= sim.CarryCap; v.Job != "" && v.Job != "none" && v.Energy >= 40 && v.Hunger < 70 {
		if d := s.routeJob(v, room); d.Action != "" {
			return d
		}
	}
	// Goal-4 M1b (GOAL.md "Resources"/"Storehouse"): village work beside the
	// self-preservation rules — carried items go into an adjacent storehouse,
	// and a fed villager with light hands next to the water fishes it (fish
	// are food, GOAL "Fish"). The day plan (plan.go) walks to the shore and
	// the storehouse; a decision only acts on what is next to the villager.
	if v.AdjacentStorehouse && v.OpenSites > 0 && (siteNeedFillsHold(v) || v.SiteKind == "house") {
		return sim.Decision{Action: "take", Reason: "taking materials for the site"}
	}
	// M1 economy rework (GOAL "Buildings"): deposit only what the open sites
	// do not want — a hand carrying site materials standing by the storehouse
	// must not dump them back. The plain deposit-first rule ran a take→deposit
	// revolving door: the house site's 10 wood cycled between stock and hand
	// for four days (measured: needW 10 held while stock w swung 0↔10) while
	// the site stood unbuilt. What the site wants goes to the site (the
	// deliver case below); the rest still stocks the storehouse.
	siteWants := v.OpenSites > 0 && ((v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0))
	if v.AdjacentStorehouse && !siteWants && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish > 0 {
		return sim.Decision{Action: "deposit", Reason: "delivering to the storehouse"}
	}
	if !v.OnField && !v.Night && v.Energy >= 20 && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish+2 <= sim.CarryCap && v.NearWater {
		return sim.Decision{Action: "fish", Reason: "fishing by the river"}
	}
	// Goal-4 M1c (GOAL "Buildings"): the village work — haul materials to an
	// open site, build a site whose materials are all there, and propose the
	// house while the village sleeps outside and holds the materials. The
	// engine re-checks every rule (a proposal is refused with a reason when
	// the placement rules do not hold).
	if v.OpenSites > 0 {
		if v.SiteAdjacent {
			if v.SiteReady {
				return sim.Decision{Action: "build", Reason: "raising the site", Job: "builder"} // M2: the fed build names the builder
			}
			if (v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0) {
				return sim.Decision{Action: "deliver", Reason: "delivering materials to the site"}
			}
		}
		if v.SiteX >= 0 && (v.SiteReady || (v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0)) {
			return sim.Decision{
				Action: "move_to",
				Target: fmt.Sprintf("%d,%d", v.SiteX, v.SiteY),
				Reason: "hauling materials to the site",
			}
		}
	}
	if v.BuildKind != "" && v.BuildX >= 0 && buildReady(v) {
		return sim.Decision{
			Action: "propose",
			Target: fmt.Sprintf("%s,%d,%d", v.BuildKind, v.BuildX, v.BuildY),
			Reason: "the family sleeps outside",
		}
	}
	// M1c/M1e: cut and quarry for the village's material needs — the errands
	// stock toward errandTarget (the house chain's cost), decoupled from the
	// open site: a zero-material farm_plot site must not starve the house's
	// stone errand (M1e). The site-gated chop/quarry ("chop only when a site
	// needs wood; quarry only to stone < 4") was this engine's stub choice,
	// not GOAL's: proactive stockpiling ahead of site needs is the withdrawn
	// ceiling's missed lever (PLAN M1e) — the errand runs while no site is
	// open AND while the open site's materials are delivered (siteIdleForErrand,
	// the build phase), standing down only while the site still wants materials
	// (the site-need branches own those hands). The gates stand: the food panic
	// comes first (a fed hand only, the village eats before it builds) and only
	// a village with hands to spare stocks (Villagers >= 15).
	room := v.Carry+v.CarryWood+v.CarryStone+v.CarryFish+1 <= sim.CarryCap
	// The proactive branch stocks only on a food buffer (the errands' own
	// rule, GOAL: the village eats before it builds): chopping for the
	// second house in a food-bound village pulled hands off the bushes and
	// starved the run (measured: survivors 16→14).
	stockOK := v.VillageFood+v.VillageFish >= stockFoodAt
	siteIdle := siteIdleForErrand(v) && (v.BuildKind != "" || v.OpenSites > 0)
	tWood, tStone := errandTarget(v)
	if !v.OnField && v.Energy >= 20 && room && v.Hunger < 70 {
		if v.AdjacentRock && (v.SiteNeedStone > 0 || (stockOK && siteIdle && v.Villagers >= 15 && v.VillageStone < tStone)) {
			// M2 (GOAL "Jobs"/outcome 2): the errand's own stone work names
			// the quarrier — the job rides the tick the hand already spends
			// on the rock (zero-delta naming; work-creating naming on the
			// break-even village shuffles its 16th survivor).
			return sim.Decision{Action: "quarry", Reason: "the village needs stone", Job: "quarrier"}
		}
		if v.AdjacentTree && ((v.OpenSites > 0 && v.SiteNeedWood > 0) || (stockOK && siteIdle && v.Villagers >= 15 && v.VillageWood < tWood)) {
			return sim.Decision{Action: "chop", Reason: "the village needs wood"}
		}
	}
	// A meeting (GOAL "When the model is asked": next to a friend, a rival
	// or an unmet villager — a decision: talk, give or carry on): talk to
	// the adjacent villager while not hungry. It comes before the local
	// bush/field work: a meeting is the one moment two villagers can talk,
	// and field work always has a tile to walk to (the ask rules ask far
	// less often, so the old lower rank left the village silent).
	if v.AdjacentVillager >= 0 && v.AdjacentName != "" {
		return sim.Decision{
			Action: "talk",
			Say:    greetings[s.rng.Intn(len(greetings))],
			Reason: "good company",
		}
	}
	// M4 foraging robustness: an awake villager beside a bush holding
	// berries stocks its carry while not hungry — hunger 70 then usually
	// finds food in hand instead of a panic walk to the nearest bush.
	if v.AdjacentBush && v.Carry < StockCap {
		return sim.Decision{Action: "gather", Reason: "stocking the pantry"}
	}
	// Field work (GOAL.md L25/L30: harvest is one of the hungry villager's
	// errands, and outcome 3's rain-vs-dry comparison needs the field sown):
	// on a ripe tile harvest, on a bare tile plant, otherwise walk to the
	// nearest tile that can be acted on.
	if v.OnField && v.FieldRipe {
		return sim.Decision{Action: "harvest", Reason: "field ripe"}
	}
	if v.OnField && !v.FieldPlanted {
		return sim.Decision{Action: "plant", Reason: "sowing the field"}
	}
	if v.NearestFieldX >= 0 {
		return sim.Decision{
			Action: "move_to",
			Target: fmt.Sprintf("%d,%d", v.NearestFieldX, v.NearestFieldY),
			Reason: "tending the field",
		}
	}
	// The whole field is growing (nothing to act on): walk its rows. Arriving
	// ends a move and asks again (GOAL.md L27), so patrolling keeps the ask
	// chain going and a tile ripening under a walker is caught within a few
	// ticks instead of waiting for the next hunger/time event.
	x := sim.FieldX0 + v.FieldShift + s.rng.Intn(sim.FieldSize)
	y := sim.FieldY0 + v.FieldShift + s.rng.Intn(sim.FieldSize)
	return sim.Decision{
		Action: "move_to",
		Target: fmt.Sprintf("%d,%d", x, y),
		Reason: "walking the field",
	}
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
	// Parallel is the most requests this client may have open at once
	// (M5, GOAL outcome 5: --llm-parallel, default 2); 0 means no gate.
	// cmd sets it from the flag; the gate is created lazily because
	// callers set the field after NewHTTP.
	Parallel int
	// Think sends thinking on: when false (default, --llm-think off) every
	// request carries chat_template_kwargs {"enable_thinking": false} so a
	// thinking model does not run away (GOAL "Model server"); when true the
	// request omits the field, leaving the server's default thinking on.
	Think bool
	// MaxTokens is the decision limit (--llm-max-tokens); 0 uses the
	// default 300 for a decision and 600 (twice that) for a day plan.
	MaxTokens int
	// Auto marks serve's --day auto mode (goal-3 GOAL.md L40): a request
	// queued for a free slot is slow, not timed out, so the request
	// timeout runs from slot acquisition — a villager never falls back
	// because the model is slow, only on a timeout of the reply itself
	// or an invalid reply. Outside auto the timeout includes the queue
	// wait (GOAL outcome 5's fallback-for-slowness leg).
	Auto bool
	// Reporter receives the model panel's live counts (M4a): requests
	// waiting for a free slot, requests open at the model, and reply times.
	Reporter Reporter
	mu       sync.Mutex
	cond     *sync.Cond
	used     int
	highWait int                        // decision asks waiting for a slot (they go before plans)
	waiting  int                        // decisions and plans waiting for a slot
	talks    map[context.Context]func() // talk.go: what stops each conversation that has a slot
	speaking int                        // talk.go: conversations being written or waiting for it
	noSlot   int64                      // HTTP 503 replies: no free slot, not a failed model
	failed   int64                      // goal-5 M5a: answers that failed (GOAL outcome 3's compare column) — not 503s
	// goal-5 M5b (GOAL.md L10 "Brain"): the last prompt the client sent and
	// the last reply content it read — what the selected villager was told
	// and answered, for the panel.
	lastPrompt string
	lastAnswer string
	// M6b (GOAL.md L40) auto-speed window counters, under mu: the longest a
	// request waited for a free slot and the 503 count since the last
	// TakeWindow, plus the live waiting/open counts.
	winMaxWait time.Duration
	winNoSlot  int64
	waitingNow int
	openNow    int
}

// WaitWindow is one window of request stats for the auto-speed tuner (M6b,
// GOAL.md L40): MaxWait is the longest a request waited for a free slot and
// NoSlot the HTTP 503 replies since the last window; Waiting and Open are
// the live counts of requests waiting for a slot and open at the model;
// Slots is the gate's slot count (--llm-parallel, default from /props).
type WaitWindow struct {
	MaxWait time.Duration
	Waiting int
	Open    int
	Slots   int
	NoSlot  int64
}

// TakeWindow reports the auto tuner's window and resets its counters (M6b:
// the game looks at the model requests every 10 real seconds).
func (c *HTTPClient) TakeWindow() WaitWindow {
	c.mu.Lock()
	defer c.mu.Unlock()
	w := WaitWindow{
		MaxWait: c.winMaxWait,
		Waiting: c.waitingNow,
		Open:    c.openNow,
		Slots:   c.Parallel,
		NoSlot:  c.winNoSlot,
	}
	c.winMaxWait = 0
	c.winNoSlot = 0
	return w
}

// ErrNoFreeSlot marks a reply the model server refused with HTTP 503
// (GOAL "Model server": a 503 counts as "no free slot" for auto speed, not
// as a failed model). The engine still falls back to its safe action.
var ErrNoFreeSlot = errors.New("no free slot")

// Reporter observes requests for the model panel (M4a, GOAL "The model
// panel is honest"): Waiting counts requests waiting for a free slot, Open
// counts requests currently open at the model, and Replied records how long
// the reply took after the request was sent. A nil Reporter observes nothing.
type Reporter interface {
	Waiting(delta int)
	Open(delta int)
	Replied(d time.Duration)
	// Requested records one sent request: failed (not a 503 no-free-slot),
	// and the token counts the server reported (0 on failure).
	Requested(failed bool, promptTokens, completionTokens int)
}

// SetReporter wires the model panel's live counts (M4a).
func (c *HTTPClient) SetReporter(r Reporter) { c.Reporter = r }

// ModelBacked reports that this brain asks a real model server (M4b): the
// sim engine's model-first cadence keys off it — an unusable or finished day
// plan hands the day to decisions instead of the routine rules. The stub is
// not model-backed (GOAL: its ask budget and seed-1 metrics stay).
func (c *HTTPClient) ModelBacked() bool { return true }

// NoSlotCount is how many replies were HTTP 503 since the client started
// (GOAL "Model server"): auto speed counts them as slot contention.
func (c *HTTPClient) NoSlotCount() int64 { return atomic.LoadInt64(&c.noSlot) }

// FailureCount is how many answers failed since the client started (goal-5
// M5a, GOAL outcome 3's compare column "answers failed"): an unreachable
// server, a timeout, a non-200 reply, an invalid JSON reply or a disallowed
// action — everything that turns an ask into a fallback, except an HTTP 503
// (NoSlotCount), which is the server saying its slots are taken.
func (c *HTTPClient) FailureCount() int64 { return atomic.LoadInt64(&c.failed) }

func NewHTTP(baseURL, model string) *HTTPClient {
	return &HTTPClient{BaseURL: baseURL, Model: model, Timeout: 10 * time.Second}
}

// LastPrompt is the user message the client last sent — what the selected
// villager was told (goal-5 M5b, GOAL.md L10). Recorded before the request
// goes out, so a failed answer still shows the prompt.
func (c *HTTPClient) LastPrompt() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastPrompt
}

// LastAnswer is the reply content the client last read — what the model
// answered (goal-5 M5b, GOAL.md L10); empty when the last answer failed.
func (c *HTTPClient) LastAnswer() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastAnswer
}

// acquire takes one of the Parallel slots, held for the whole request — from
// just before it is sent until the reply is read — so the server never sees
// more than Parallel requests open at once. With Parallel <= 0 there is no
// gate and the returned release is a no-op.
//
// M2a (checks/M5.sh): a decision ask is priority — when more requests are
// waiting than there are slots it takes the next free slot before queued
// day-plan asks, so a morning plan ask against a slow server can never
// starve the decisions the world needs (GOAL outcome 5).
func (c *HTTPClient) acquire(priority bool) func() { return c.acquireAfterTalk(priority, false) }

// acquireAfterTalk is acquire; a patient request goes behind all others.
func (c *HTTPClient) acquireAfterTalk(priority, patient bool) func() {
	if c.Parallel <= 0 {
		return func() {}
	}
	c.mu.Lock()
	if c.cond == nil {
		c.cond = sync.NewCond(&c.mu)
	}
	waited := time.Now()
	if patient && c.letTalk() {
		waited = time.Now() // who listens to a conversation doesn't make the day longer
	}
	if priority {
		c.highWait++
	}
	c.waiting++
	if c.used >= c.Parallel {
		c.stopTalk() // talk.go: a conversation gives its slot to a decision or a plan
	}
	for c.used >= c.Parallel || (!priority && c.highWait > 0) {
		c.cond.Wait()
	}
	c.waiting--
	// M6b (GOAL.md L40): the tuner reads the longest slot wait per window.
	if w := time.Since(waited); w > c.winMaxWait {
		c.winMaxWait = w
	}
	if priority {
		c.highWait--
	}
	c.used++
	c.mu.Unlock()
	return c.giveBack
}

// giveBack frees a slot.
func (c *HTTPClient) giveBack() {
	c.mu.Lock()
	c.used--
	c.cond.Broadcast()
	c.mu.Unlock()
}

// letTalk lets every other request and the conversations somebody listens to go
// first, until there is a slot. Conversations hold a request up for c.patience() at
// most: after that it queues like every decision, and takes a conversation's slot
// when it needs one. held: there was a conversation to wait for. The caller holds
// c.mu.
func (c *HTTPClient) letTalk() (held bool) {
	late := false
	for !late && (c.speaking > 0 || c.used >= c.Parallel || c.waiting > 0) {
		if c.speaking > 0 && !held {
			held = true
			defer time.AfterFunc(c.patience(), func() {
				c.mu.Lock()
				late = true
				c.cond.Broadcast()
				c.mu.Unlock()
			}).Stop()
		}
		c.cond.Wait()
	}
	return held
}

// plainFailure is what a person sees when the AI does not answer: the
// technical error goes to the server log only, never into a reason, feed or save.
func plainFailure(name string) string {
	if name == "" {
		return "The AI did not answer, so the villager went by habit."
	}
	return "The AI did not answer, so " + name + " went by habit."
}

func logFailure(name string, err error) {
	log.Printf("model failed for %s: %v", name, err)
}

// Decide asks the model and applies its reply. On any failure — unreachable,
// timeout, invalid JSON, disallowed action — it answers GOAL.md L29's
// fallback with the feed saying so ("fallback" in the reason).
func (c *HTTPClient) Decide(v sim.VillagerView) (sim.Decision, error) {
	d, err := c.complete(v)
	if err != nil {
		if !errors.Is(err, ErrNoFreeSlot) {
			atomic.AddInt64(&c.failed, 1) // goal-5 M5a: the answer failed
		}
		fb := Fallback(v)
		if errors.Is(err, ErrNoFreeSlot) {
			fb.Reason = "no free slot, fallback: " + fb.Reason
		} else {
			logFailure(v.Name, err)
			fb.Reason = plainFailure(v.Name) + " fallback: " + fb.Reason
			if errors.Is(err, context.DeadlineExceeded) {
				fb.Reason += " (timed out)"
			}
		}
		fb.Source = "fallback"
		return fb, nil
	}
	d.Source = "model"
	return d, nil
}

// complete performs one chat-completions request and parses the reply.
func (c *HTTPClient) complete(v sim.VillagerView) (sim.Decision, error) {
	content, err := c.chat(systemPrompt(), userPrompt(v), c.decisionMaxTokens(), true)
	if err != nil {
		return sim.Decision{}, err
	}
	var reply struct {
		Action string          `json:"action"`
		Target json.RawMessage `json:"target"`
		Say    string          `json:"say"`
		Reason string          `json:"reason"`
	}
	if err := json.Unmarshal([]byte(content), &reply); err != nil {
		return sim.Decision{}, fmt.Errorf("invalid JSON reply")
	}
	if !allowedAction(reply.Action) {
		return sim.Decision{}, fmt.Errorf("disallowed action %q", reply.Action)
	}
	target, err := parseTarget(reply.Target)
	if err != nil {
		return sim.Decision{}, err
	}
	return sim.Decision{Action: reply.Action, Target: target, Say: reply.Say, Reason: reply.Reason}, nil
}

// chat performs one chat-completions request and returns the reply's
// content. Every request carries max_tokens (GOAL "How a person uses it":
// 300 for a decision, 600 for a day plan) so a thinking model cannot run
// away; response_format is json_object (GOAL.md L46). With options the reply is
// {"do": one of them, "why": …}.
func (c *HTTPClient) chat(system, user string, maxTokens int, priority bool, options ...string) (string, error) {
	return c.chatAfterTalk(system, user, maxTokens, priority, false, options...)
}

// chatAfterTalk is chat; a patient request lets conversations go first (talk.go).
func (c *HTTPClient) chatAfterTalk(system, user string, maxTokens int, priority, patient bool, options ...string) (string, error) {
	reqBody := map[string]any{
		"model": c.Model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"response_format": responseFormat(options...),
		"max_tokens":      maxTokens,
	}
	// M3b (GOAL "Model server"): thinking off by default — a thinking
	// model's reasoning is cut off with chat_template_kwargs
	// {"enable_thinking": false}; --llm-think on leaves it to the server.
	if !c.Think {
		reqBody["chat_template_kwargs"] = map[string]any{"enable_thinking": false}
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}
	// goal-5 M5b (GOAL.md L10): keep what the villager was told, before the
	// request goes out — a failed answer still shows the prompt.
	c.mu.Lock()
	c.lastPrompt = user
	c.mu.Unlock()
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	// In auto mode the timeout runs from slot acquisition (see Auto):
	// queueing behind slower replies is slowness, not a timeout. Outside
	// auto it starts now, queue wait included.
	var ctx context.Context
	var cancel context.CancelFunc
	if !c.Auto {
		ctx, cancel = context.WithTimeout(context.Background(), timeout)
		defer cancel()
	}
	// M5 (GOAL outcome 5): never more than Parallel requests open at once —
	// callers that need a decision while the gate is full wait here (their
	// villager keeps its current action meanwhile). M2a: a decision ask is
	// priority over queued day-plan asks. M4a: the model panel counts the
	// wait for a slot separately from the requests open at the model, and
	// measures the reply time from send to reply.
	if c.Reporter != nil && c.Parallel > 0 {
		c.Reporter.Waiting(1)
	}
	if c.Parallel > 0 {
		c.mu.Lock()
		c.waitingNow++
		c.mu.Unlock()
	}
	release := c.acquireAfterTalk(priority, patient)
	if c.Parallel > 0 {
		c.mu.Lock()
		c.waitingNow--
		c.mu.Unlock()
	}
	if c.Reporter != nil {
		if c.Parallel > 0 {
			c.Reporter.Waiting(-1)
		}
		c.Reporter.Open(1)
	}
	if c.Parallel > 0 {
		c.mu.Lock()
		c.openNow++
		c.mu.Unlock()
	}
	if c.Auto {
		ctx, cancel = context.WithTimeout(context.Background(), timeout)
		defer cancel()
	}
	started := time.Now()
	defer func() {
		if c.Reporter != nil {
			c.Reporter.Open(-1)
			c.Reporter.Replied(time.Since(started))
		}
		if c.Parallel > 0 {
			c.mu.Lock()
			c.openNow--
			c.mu.Unlock()
		}
	}()
	defer release()
	content, usage, err := c.send(ctx, body)
	if c.Reporter != nil {
		c.Reporter.Requested(err != nil && !errors.Is(err, ErrNoFreeSlot), usage.Prompt, usage.Completion)
	}
	if errors.Is(err, ErrNoFreeSlot) {
		// M3b (GOAL "Model server"): a 503 is the server saying its
		// slots are taken — counted as "no free slot" for auto speed,
		// not as a failed model.
		atomic.AddInt64(&c.noSlot, 1)
		c.mu.Lock()
		c.winNoSlot++
		c.mu.Unlock()
	}
	if err != nil {
		return "", err
	}
	// goal-5 M5b (GOAL.md L10): keep what the model answered.
	c.mu.Lock()
	c.lastAnswer = content
	c.mu.Unlock()
	return content, nil
}

type tokenUsage struct{ Prompt, Completion int }

// send posts one chat-completions request and returns the reply's content
// and the server's token usage.
func (c *HTTPClient) send(ctx context.Context, body []byte) (string, tokenUsage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(c.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", tokenUsage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	// GOAL.md L28: the model key comes from OPENEMERGENCE_LLM_KEY and rides
	// every request as Authorization: Bearer <key>; unset means no header.
	// The key is only ever put in this header — never in an error string,
	// the world state, the feed or the page.
	if key := os.Getenv("OPENEMERGENCE_LLM_KEY"); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", tokenUsage{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusServiceUnavailable {
		return "", tokenUsage{}, fmt.Errorf("%w (HTTP 503)", ErrNoFreeSlot)
	}
	if resp.StatusCode != http.StatusOK {
		return "", tokenUsage{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var env struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return "", tokenUsage{}, err
	}
	if len(env.Choices) == 0 {
		return "", tokenUsage{}, fmt.Errorf("no choices in reply")
	}
	return env.Choices[0].Message.Content, tokenUsage{env.Usage.PromptTokens, env.Usage.CompletionTokens}, nil
}

func allowedAction(a string) bool {
	for _, n := range sim.ActionNames {
		if n == a {
			return true
		}
	}
	return false
}

// placeRules is what an action needs: without it a model eats with empty
// hands, harvests a growing crop and starves beside a full storehouse.
const placeRules = "You eat only what you carry. Everyone may take food from the village storehouse: take, then eat. " +
	"harvest needs a ripe crop. gather, plant, harvest, take, deposit, chop, quarry and fish first walk you to the place; gather fills your hands up to 3 berries. "

// systemPrompt is the world's rules and the allowed actions (GOAL.md L28).
func systemPrompt() string {
	return "You are a villager in OpenEmergence, a village simulation. " +
		"World rules: one tick is 10 game minutes and 144 ticks make a day; " +
		"hunger rises 1 a tick and eating lowers it 30; energy falls while awake and rises while asleep; " +
		"above hunger 90 or below energy 10 health falls, and at 0 health a villager dies. " +
		"Berry bushes hold 5 berries and regrow; planted field crops ripen in 288 ticks. " +
		placeRules +
		"Allowed actions: " + strings.Join(sim.ActionNames, ", ") + ". " +
		"A target is a villager's name, a place name (field, bush 31,18) or a tile \"x,y\". " +
		`Reply with JSON only: {"action": ..., "target": ..., "say": ..., "reason": ...}. ` +
		"Keep say and reason under 12 words each."
}

// planSystemPrompt asks for a day plan (GOAL "Day plan reply"): a goal and
// 3 to 6 steps, each an allowed action with a target and a why. The target
// forms are the same as a decision's (GOAL "What the model is told").
func planSystemPrompt() string {
	return "You are a villager in OpenEmergence, a village simulation. " +
		"World rules: one tick is 10 game minutes and 144 ticks make a day; " +
		"hunger rises 1 a tick and eating lowers it 30; energy falls while awake and rises while asleep; " +
		"above hunger 90 or below energy 10 health falls, and at 0 health a villager dies. " +
		"Berry bushes hold 5 berries and regrow; planted field crops ripen in 288 ticks. " +
		placeRules +
		"Allowed actions: " + strings.Join(sim.ActionNames, ", ") + ". " +
		"A target is a villager's name, a place name (field, bush 31,18) or a tile \"x,y\". " +
		`Reply with JSON only: {"goal": "what the day is for", "steps": [{"action": ..., "target": ..., "why": ...}, ...]}` +
		" with 3 to 6 steps, each one of the allowed actions. Keep goal and why under 12 words each."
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
	fmt.Fprintf(&b, "Time %s (%s). Hunger: %d, energy: %d, health: %d.\n",
		v.Time, day, v.Hunger, v.Energy, v.Health)
	// GOAL "What the model is told": carried items are named with what
	// eating one does, not just counted.
	fmt.Fprintf(&b, "Carry: %d berries and food (eating one lowers hunger by 30).\n", v.Carry)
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
	}
	// GOAL "AI decides for itself" (M6a): the nearest food the villager
	// knows of, with the walking distance to reach it.
	if !v.AdjacentBush {
		fx, fy, what := -1, -1, ""
		if v.NearestBushX >= 0 {
			fx, fy, what = v.NearestBushX, v.NearestBushY, "berry bush"
		} else if v.NearestFieldX >= 0 && v.RipeTiles > 0 {
			fx, fy, what = v.NearestFieldX, v.NearestFieldY, "ripe field crop"
		}
		if fx >= 0 {
			d := v.X - fx
			if d < 0 {
				d = -d
			}
			dy := v.Y - fy
			if dy < 0 {
				dy = -dy
			}
			fmt.Fprintf(&b, "Nearest food: %s at %d,%d — distance %d steps.\n", what, fx, fy, d+dy)
		} else {
			b.WriteString("Nearest food: none known.\n")
		}
	}
	switch {
	case v.AdjacentStorehouse:
		fmt.Fprintf(&b, "You are beside the storehouse: it holds %d food to take.\n", v.VillageFood)
	case v.NearestStorehouseX > 0 || v.NearestStorehouseY > 0:
		fmt.Fprintf(&b, "Storehouse at %d,%d — distance %d steps, it holds %d food to take.\n", v.NearestStorehouseX, v.NearestStorehouseY,
			manhattan(v.X, v.Y, v.NearestStorehouseX, v.NearestStorehouseY), v.VillageFood)
	}
	fmt.Fprintf(&b, "Field: %d ripe crops, %d growing.\n", v.RipeTiles, v.GrowingTiles)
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
	// Goal-4 M2 (GOAL "Jobs"/"What the model is told"): the village state —
	// the storehouse stock, the open sites and what they still need, the
	// population, the sleeping-outside count and the job counts.
	fmt.Fprintf(&b, "Village stock: food %d, wood %d, stone %d, fish %d.\n",
		v.VillageFood, v.VillageWood, v.VillageStone, v.VillageFish)
	// GOAL "AI decides for itself" (M6a): the stock's days, not just its count.
	fmt.Fprintf(&b, "Village food stock lasts about %d days at the current population.\n", v.VillageStockDays)
	fmt.Fprintf(&b, "Population %d; sleeping outside: %d.\n", v.Villagers, v.SleepingOutside)
	if v.OpenSites > 0 {
		fmt.Fprintf(&b, "Open sites: %d; the nearest still needs wood %d, stone %d.\n",
			v.OpenSites, v.SiteNeedWood, v.SiteNeedStone)
	} else {
		b.WriteString("No open construction sites.\n")
	}
	fmt.Fprintf(&b, "Jobs: woodcutter %d, quarrier %d, fisher %d, farmer %d, builder %d, hauler %d, none %d.\n",
		v.Jobs["woodcutter"], v.Jobs["quarrier"], v.Jobs["fisher"], v.Jobs["farmer"],
		v.Jobs["builder"], v.Jobs["hauler"], v.Jobs["none"])
	b.WriteString("Choose one allowed action and reply with the JSON.")
	return b.String()
}

// responseFormat constrains the reply to a JSON object (GOAL.md L46,
// measured 2026-12-19 against an OpenAI-compatible server running Qwen 35B:
// it ignored goal 1's json_schema form and replied in prose, but it followed
// json_object — the reply's fields and the allowed actions are described in
// the system message instead of a schema). With options it also carries the
// schema of a choice: llama-server then lets the model write nothing but one of
// them, where Qwen 3.5 9B wrote "haul" for "hauler". The type stays json_object,
// so a server that does not know the field can do what it did before.
func responseFormat(options ...string) map[string]any {
	f := map[string]any{"type": "json_object"}
	if len(options) > 0 {
		f["schema"] = map[string]any{
			"type": "object",
			"properties": map[string]any{
				"do":  map[string]any{"type": "string", "enum": options},
				"why": map[string]any{"type": "string"},
			},
			"required": []string{"do", "why"},
		}
	}
	return f
}

// SourceMark renders a decision's source as the feed's trailing mark
// (GOAL.md L10: `Mira: eat — hunger 75, eating a berry (model)`, `(stub)`,
// `(fallback: timeout)`). The fallback mark names the one failure GOAL.md
// names — a request timeout, whose client-deadline error says so; any other
// failure is just `(fallback)`. An unknown source marks nothing.
func SourceMark(source, reason string) string {
	switch source {
	case "model":
		return " (model)"
	case "stub":
		return " (stub)"
	case "routine":
		return " (routine)" // GOAL: routine actions are marked (routine)
	case "fallback":
		if strings.Contains(reason, "deadline") || strings.Contains(reason, "timeout") || strings.Contains(reason, "timed out") {
			return " (fallback: timeout)"
		}
		return " (fallback)"
	}
	return ""
}

// fishHold is the hold of fish a fisher banks at the storehouse (M1 economy
// rework, GOAL "Storehouse"/"Fish"): the catch feeds the village and the
// birth gate once it is banked, so a fisher carries a hold's fish to the
// storehouse instead of eating its own catch. The number is Economy.FishHold
// (internal/sim/economy.go) — a free routing number the sweep varies.
func fishHold(v sim.VillagerView) int {
	if sim.Economy.AdjDeposit && v.AdjacentStorehouse {
		// The bank walk eats on the way, so the deposit at the storehouse
		// does not re-gate on the hold (NOTES 2026-12-22, sixteenth session).
		return 1
	}
	return sim.Economy.FishHold
}

// jobForNeed is GOAL outcome 2's stub rule: the job a villager holds follows
// the storehouse's need. A scarce storehouse (under 2 food per villager) puts
// villagers to fishing and farming — the roles that add food beyond the berry
// bushes — and keeps the rest foraging (a bush regrows one berry per 36
// ticks: the bushes are the village's food engine, and an all-farmer village
// measured harvest 3-9/day while it starved). A plentiful storehouse (over 5
// per villager) puts the village to building work. The middle band keeps the
// current job, so a role holds while the need holds. The split is a stable
// per-villager hash of the name — the same hands fish, farm and forage every
// day, and the village never pulls every hand off the bushes at once.
//
// M1 economy rework (GOAL "Fish"): the storehouse's food is food+fish — a
// fish eases hunger like a berry — so the need bands weigh both, and the
// scarce band puts a third of the hands to fish and a third to farm: the
// ledger counts the banked fish, so the fisher's catch is food the village
// keeps, and the forage third still gathers the berries the regrow caps at.
func (s *Stub) jobForNeed(v sim.VillagerView) string {
	if v.IsChild {
		return "none"
	}
	pop := v.Villagers
	if pop <= 0 {
		pop = 1
	}
	food := v.VillageFood + v.VillageFish
	if food > 5*pop {
		switch nameHash(v.Name) % 3 { // plentiful: building work
		case 0:
			return "hauler"
		case 1:
			return "woodcutter"
		default:
			return "builder"
		}
	}
	if food < 2*pop {
		if pop >= 15 {
			// M1 economy rework: the stock world (20) puts a sixth of its
			// hands on the field (the banked crop is the surplus), a sixth on
			// the shore (the fisher banks its catch at the storehouse — the
			// ledger counts it as food) and leaves the rest foraging (the
			// berries are the daily food). A small village (M4's 10) keeps
			// every hand picking: the M5 field goldens ride the 10-villager
			// world.
			//
			// M2 (GOAL "Jobs"/outcome 2): the material roles answer the
			// village's material needs from the remaining hands — the stock
			// world's woodcutter/quarrier/hauler/builder legs name someone on
			// the real days (the old plentiful band that named them never
			// fires: cap 100 ⇒ food/pop ≤ 5.0, PLAN §Rulings). The gates are
			// the errand's: the food panic comes first (day 3) and only the
			// fed work materials (the village eats before it builds — a hand
			// at hunger 70+ stays foraging, which keeps the berries the
			// village eats on).
			switch nameHash(v.Name) % 6 {
			case 0:
				return "fisher"
			case 1:
				if v.Day >= 2 {
					return "farmer"
				}
			case 3, 4, 5:
				// M2 (GOAL "Jobs"/outcome 2): the village's material work —
				// the stock world's woodcutter/quarrier/hauler/builder legs
				// name someone on the real days (the old plentiful band that
				// named them never fires: cap 100 ⇒ food/pop ≤ 5.0, PLAN
				// §Rulings).
				//
				// Name the job on the work the hand is doing anyway: the
				// errand's own quarry ticks beside the rock (the rock-tile
				// work the errand banks) — zero-delta naming, measured safe
				// where work-creating naming on the break-even village shuffles
				// its 16th survivor under every gate. No day gate: the work
				// is the gate (the naming path's own fed gate stands).
				if len(v.Recent) > 0 && v.Recent[len(v.Recent)-1].Action == "quarry" &&
					v.AdjacentRock && v.VillageStone < stoneNeed("house") {
					return "quarrier"
				}
				// The site's stone window: the site takes its 4 stone at
				// opening, so the village's stone sits under the house's need
				// while the site stands — a fed hand beside the stock joins
				// the stone work (its role runs the errand's own round trip,
				// so the naming never pulls a hand off work it already does;
				// the bush≤10 gate is the errand's own safety rule). The
				// pre-house errand days belong to the errand alone (measured:
				// a joiner there pulled the errand's hands and the house
				// slipped day 17→21).
				if v.Day >= 3 && v.Day <= 15 && v.OpenSites > 0 && v.SleepingOutside >= v.Villagers &&
					nameHash(v.Name)%6 == 5 && v.VillageStone < stoneNeed("house") &&
					v.Hunger < sim.HealthHungerAt && v.NearestBushX >= 0 &&
					manhattan(v.X, v.Y, v.NearestBushX, v.NearestBushY) <= 10 {
					return "quarrier"
				}
				// The food panic comes first (day 3) and only the fed work
				// materials (the village eats before it builds — a hand at
				// hunger 70+ stays foraging, which keeps the berries the
				// village eats on). While a site is open the hands raise it
				// (builder beside a ready site, hauler while it still needs
				// materials); the stock's wood and stone needs name only once
				// a house stands (SleepingOutside < Villagers).
				//
				// The builder names inside the health line (hunger < 90):
				// the ready window is the crisis tail (measured: every
				// bucket 3/4/5 ask at ready sat at hunger 70-90), and the
				// build is adjacent work — the hand builds beside the site
				// it stands at, never walking off the bushes (the routine
				// eat/sleep still run; the named hand only stops foraging,
				// which the 12 work ticks of the house need anyway).
				if v.Day < 3 {
					break
				}
				if v.OpenSites > 0 {
					if v.SiteReady {
						if v.Hunger < sim.HealthHungerAt {
							return "builder"
						}
						break
					}
					if v.Hunger < 70 {
						return "hauler"
					}
					break
				}
				if v.Hunger >= 70 {
					break
				}
				if v.SleepingOutside < v.Villagers && v.VillageWood < woodNeed("house") && v.AdjacentTree {
					return "woodcutter"
				}
				if v.SleepingOutside < v.Villagers && v.VillageStone < stoneNeed("house") && v.AdjacentRock {
					return "quarrier"
				}
			}
			return "none"
		}
		switch nameHash(v.Name) % 6 { // scarce: fish and farm, most forage
		case 0:
			return "fisher"
		case 1:
			return "farmer"
		default:
			return "none"
		}
	}
	return v.Job
}

// nameHash is FNV-1a over the name — the stub's stable per-villager role pick
// (no rng: a replay redraws the same roles).
func nameHash(name string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(name); i++ {
		h ^= uint64(name[i])
		h *= 1099511628211
	}
	return h
}

// routeJob applies the villager's job (GOAL "Jobs"): a villager that holds a
// job works its role — fishers keep the shore, farmers the field, woodcutters
// the trees, quarriers the rocks, haulers the materials between the storehouse
// and the sites, builders raise the sites. The role's work is unavailable
// (no water to reach, the field all growing, no trees, no site), the decision
// is empty and decide's generic rules take over — they name a job by the work
// they answer, so a job follows the village's need (GOAL outcome 2's stub
// rule: the scarce village fishes and farms, the plentiful one builds).
func (s *Stub) routeJob(v sim.VillagerView, room bool) sim.Decision {
	switch v.Job {
	case "fisher":
		// M1 economy rework (GOAL "Fish"/"Storehouse"): the fisher banks its
		// catch — a hold of fish goes to the storehouse (the ledger counts it
		// as storehouse food, so the catch feeds the village and the birth
		// gate), an empty hand fishes where it stands, and a fisher inland
		// walks to the shore. The old conservative rule (fish only where it
		// stands, never commute, eat its own catch) left the catch in the
		// fisher's belly and the Fish column dead; the ledger rework gives
		// the banked fish its value, so the commute is worth its walk.
		if v.Night || v.Energy < 20 {
			break
		}
		// M1e (GOAL "Fish"): the fisher banks its catch before hunger forces
		// the eat-own-catch rule — a trip started at hunger 65+ lands the
		// fisher eating its own deposit (measured: the Fish column stayed 0
		// for the whole run, "banking" never fired). The hold and the hunger
		// line are Economy knobs; RoomFix runs the deposit check before the
		// carry-room check (a full-hold fisher is the carry cap — the +1 room
		// gate locked it out of the storehouse; NOTES 2026-12-22, sixteenth
		// session shape (4)). Defaults keep the committed order.
		hold := fishHold(v)
		banking := v.CarryFish >= hold && v.Hunger < sim.Economy.BankHungerAt
		if !sim.Economy.RoomFix && !room {
			break
		}
		if banking {
			if v.AdjacentStorehouse {
				return sim.Decision{Action: "deposit", Reason: "banking the catch", Job: "fisher"}
			}
			if v.NearestStorehouseX >= 0 {
				return sim.Decision{
					Action: "move_to",
					Target: fmt.Sprintf("%d,%d", v.NearestStorehouseX, v.NearestStorehouseY),
					Reason: "banking the catch",
					Job:    "fisher",
				}
			}
		}
		if !room {
			break
		}
		if v.NearWater {
			return sim.Decision{Action: "fish", Reason: "fishing by the river", Job: "fisher"}
		}
		if v.NearestWaterX >= 0 {
			return sim.Decision{
				Action: "move_to",
				Target: fmt.Sprintf("%d,%d", v.NearestWaterX, v.NearestWaterY),
				Reason: "the shore",
				Job:    "fisher",
			}
		}
	case "farmer":
		// M1 economy rework: the farmer tends the field — a ripe tile underfoot
		// is harvested, a bare one sown, and a farmer off the field walks to
		// the nearest actionable tile. The walk pulled farmers off the feeding
		// bushes in the pre-ledger measurement; the ledger counts the banked
		// crop as storehouse Food, so the field is the village's scalable food
		// and the walk pays for itself.
		if v.Hunger >= 85 || v.Night {
			break
		}
		if v.OnField && v.FieldRipe {
			return sim.Decision{Action: "harvest", Reason: "field ripe", Job: "farmer"}
		}
		if v.OnField && !v.FieldPlanted {
			return sim.Decision{Action: "plant", Reason: "sowing the tile", Job: "farmer"}
		}
		if v.Carry >= 2 {
			if v.AdjacentStorehouse {
				return sim.Decision{Action: "deposit", Reason: "banking the harvest", Job: "farmer"}
			}
			if v.NearestStorehouseX >= 0 {
				return sim.Decision{
					Action: "move_to",
					Target: fmt.Sprintf("%d,%d", v.NearestStorehouseX, v.NearestStorehouseY),
					Reason: "banking the harvest",
					Job:    "farmer",
				}
			}
		}
		if v.NearestFieldX >= 0 {
			return sim.Decision{
				Action: "move_to",
				Target: fmt.Sprintf("%d,%d", v.NearestFieldX, v.NearestFieldY),
				Reason: "tending the field",
				Job:    "farmer",
			}
		}
	case "woodcutter":
		if room {
			if v.AdjacentTree {
				return sim.Decision{Action: "chop", Reason: "cutting wood for the village", Job: "woodcutter"}
			}
			if v.NearestTreeX >= 0 {
				return sim.Decision{
					Action: "move_to",
					Target: fmt.Sprintf("%d,%d", v.NearestTreeX, v.NearestTreeY),
					Reason: "cutting wood for the village",
					Job:    "woodcutter",
				}
			}
		}
	case "quarrier":
		if room {
			if v.AdjacentRock {
				return sim.Decision{Action: "quarry", Reason: "quarrying stone for the village", Job: "quarrier"}
			}
			if v.NearestRockX >= 0 {
				return sim.Decision{
					Action: "move_to",
					Target: fmt.Sprintf("%d,%d", v.NearestRockX, v.NearestRockY),
					Reason: "quarrying stone for the village",
					Job:    "quarrier",
				}
			}
		}
	case "hauler":
		return s.haulJob(v)
	case "builder":
		if v.OpenSites > 0 && v.SiteAdjacent && v.SiteReady {
			return sim.Decision{Action: "build", Reason: "raising the site", Job: "builder"}
		}
		// M2 (GOAL "Jobs"): a named builder walks to a ready site it does not
		// stand at — the ready window is the build's, and the hands that
		// named builder are the ones that raise it.
		if v.OpenSites > 0 && v.SiteReady && !v.SiteAdjacent && v.SiteX >= 0 && v.Energy >= 20 {
			return sim.Decision{
				Action: "move_to",
				Target: fmt.Sprintf("%d,%d", v.SiteX, v.SiteY),
				Reason: "raising the site",
				Job:    "builder",
			}
		}
		return s.haulJob(v)
	}
	return sim.Decision{}
}

// haulJob is the materials work the hauler and the builder share: what an open
// site still needs goes from the storehouse to the site, and carried materials
// go back to the storehouse when no site wants them (GOAL "Jobs": a hauler
// carries goods between storehouse, sites and workers).
func (s *Stub) haulJob(v sim.VillagerView) sim.Decision {
	if v.OpenSites > 0 {
		if v.AdjacentStorehouse && (siteNeedFillsHold(v) || v.SiteKind == "house") {
			return sim.Decision{Action: "take", Reason: "taking materials for the site", Job: "hauler"}
		}
		if v.SiteAdjacent && ((v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0)) {
			return sim.Decision{Action: "deliver", Reason: "delivering materials to the site", Job: "hauler"}
		}
		if v.SiteX >= 0 && ((v.SiteNeedWood > 0 && v.CarryWood < v.SiteNeedWood) || (v.SiteNeedStone > 0 && v.CarryStone < v.SiteNeedStone)) {
			return sim.Decision{
				Action: "move_to",
				Target: fmt.Sprintf("%d,%d", v.SiteX, v.SiteY),
				Reason: "hauling materials to the site",
				Job:    "hauler",
			}
		}
	}
	if v.CarryWood > 0 || v.CarryStone > 0 {
		if v.AdjacentStorehouse {
			return sim.Decision{Action: "deposit", Reason: "delivering to the storehouse", Job: "hauler"}
		}
		if v.NearestStorehouseX >= 0 {
			return sim.Decision{
				Action: "move_to",
				Target: fmt.Sprintf("%d,%d", v.NearestStorehouseX, v.NearestStorehouseY),
				Reason: "delivering to the storehouse",
				Job:    "hauler",
			}
		}
	}
	return sim.Decision{}
}
