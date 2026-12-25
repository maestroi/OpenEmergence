package main

// M6 (GOAL outcome 3 / ACCEPTANCE M6): bad proposals refused — against a fake
// OpenAI-compatible server (in-process httptest, never a real model; GOAL
// Constraint), a proposal on water, in trees, >12 tiles from the storehouse,
// without materials and on top of another site is each refused with a reason
// in the feed, the world keeps running, and at most 2 sites are open at once.
//
// This pins the engine side; checks/G4M6.sh adds the served leg (a python fake
// and targets read from the live seed-1 map). The refusal reasons are the
// engine's own (World.proposeReason, internal/sim/village.go); the expected
// values come from GOAL "Buildings" (the placement rules and their refusals).

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// badPropFake answers every decision ask (max_tokens 300) with the next
// scenario's propose decision, cycling; every plan ask (600) gets an invalid
// plan, so the engine falls through to a decision (GOAL: an invalid plan
// triggers a decision instead).
type badPropFake struct {
	srv       *httptest.Server
	mu        sync.Mutex
	n         int
	scenarios []string
}

func newBadPropFake(t *testing.T, scenarios []string) *badPropFake {
	t.Helper()
	f := &badPropFake{scenarios: scenarios}
	f.srv = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			MaxTokens *float64 `json:"max_tokens"`
		}
		_ = json.Unmarshal(body, &req)
		f.mu.Lock()
		var content string
		if req.MaxTokens != nil && *req.MaxTokens == 600 {
			content = `not a plan at all`
		} else {
			content = fmt.Sprintf(`{"action":"propose","target":%q,"say":"","reason":"the village needs it"}`,
				f.scenarios[f.n%len(f.scenarios)])
			f.n++
		}
		f.mu.Unlock()
		out, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
			"message": map[string]any{"content": content},
		}}})
		rw.Header().Set("Content-Type", "application/json")
		rw.Write(out)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

// TestBadProposals runs the stock seed-1 world against the fake: the five bad
// proposals (water, trees, >12 tiles from the storehouse, no materials, on
// top of another site) are each refused with a reason in the feed, the world
// keeps ticking, and never more than SiteCap sites are open.
func TestBadProposals(t *testing.T) {
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	tiles := w.Tiles()
	W := sim.DefaultMapSize

	// The map facts the scenarios need, read from the live seed-1 world.
	waterX, waterY, treeX, treeY := -1, -1, -1, -1
	for i, v := range tiles {
		x, y := i%W, i/W
		if waterX < 0 && v == 2 {
			waterX, waterY = x, y
		}
		if treeX < 0 && v == 1 {
			treeX, treeY = x, y
		}
	}
	if waterX < 0 || treeX < 0 {
		t.Fatalf("seed-1 map lacks water or trees (water %d,%d tree %d,%d)", waterX, waterY, treeX, treeY)
	}
	shX, shY := -1, -1
	for _, b := range w.Buildings() {
		if b.Kind == "storehouse" && b.Done {
			shX, shY = b.X, b.Y
			break
		}
	}
	if shX < 0 {
		t.Fatal("the stock world has no finished storehouse")
	}
	bushAt := map[[2]int]bool{}
	for _, b := range w.Bushes() {
		bushAt[[2]int{b.X, b.Y}] = true
	}
	fieldAt := map[[2]int]bool{}
	for _, f := range w.Field() {
		fieldAt[[2]int{f.X, f.Y}] = true
	}
	// Rocks and stumps are overlays the tile values cannot show; the save
	// document exposes them (the fake never mines or chops, so the snapshot
	// at setup stays true for the run).
	snap := w.Snapshot()
	rockAt, stumpAt := snap.Rocks, snap.Stumps
	buildings := w.Buildings()
	// clearRing mirrors GOAL's placement rule the way a person reads it: the
	// footprint plus its ring on plain grass, no bush, no rock, no stump, no
	// field inside the footprint (the engine's clearFootprint).
	clearRing := func(x, y, fw, fh int) bool {
		for dy := -1; dy <= fh; dy++ {
			for dx := -1; dx <= fw; dx++ {
				tx, ty := x+dx, y+dy
				if tx < 0 || ty < 0 || tx >= W || ty >= W || tiles[ty*W+tx] != 0 {
					return false
				}
				i := ty*W + tx
				if _, ok := stumpAt[i]; ok {
					return false
				}
				if bushAt[[2]int{tx, ty}] || rockAt[i] > 0 {
					return false
				}
				if dx >= 0 && dx < fw && dy >= 0 && dy < fh && fieldAt[[2]int{tx, ty}] {
					return false
				}
				for _, b := range buildings {
					bw, bh, _ := sim.BuildingSpan(b.Kind)
					if tx >= b.X && tx < b.X+bw && ty >= b.Y && ty < b.Y+bh {
						return false
					}
				}
			}
		}
		return true
	}
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	// storehouseDist is the engine's buildDist: the nearest footprint tile's
	// Manhattan distance to the storehouse footprint.
	storehouseDist := func(x, y, fw, fh int) int {
		best := 1 << 30
		bw, bh, _ := sim.BuildingSpan("storehouse")
		for dy := 0; dy < fh; dy++ {
			for dx := 0; dx < fw; dx++ {
				for sy := 0; sy < bh; sy++ {
					for sx := 0; sx < bw; sx++ {
						d := abs(x+dx-shX-sx) + abs(y+dy-shY-sy)
						if d < best {
							best = d
						}
					}
				}
			}
		}
		return best
	}

	// Three buildable house tiles near the storehouse (GOAL: nearest tile
	// <=12), nearest first; one clear-grass tile farther than 12.
	var good []string
	type cand struct {
		s string
		d int
	}
	var cands []cand
	for y := 0; y < W; y++ {
		for x := 0; x < W; x++ {
			fw, fh, _ := sim.BuildingSpan("house")
			if !clearRing(x, y, fw, fh) {
				continue
			}
			d := storehouseDist(x, y, fw, fh)
			if d <= sim.BuildStorehouseRange {
				cands = append(cands, cand{fmt.Sprintf("%d,%d", x, y), d})
			}
		}
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].d < cands[j].d })
	if len(cands) < 3 {
		t.Fatalf("seed-1 map has %d buildable tiles within %d of the storehouse, want 3", len(cands), sim.BuildStorehouseRange)
	}
	for i := 0; i < 3; i++ {
		good = append(good, cands[i].s)
	}
	farXY := ""
	for y := 0; y < W && farXY == ""; y++ {
		for x := 0; x < W; x++ {
			fw, fh, _ := sim.BuildingSpan("house")
			if clearRing(x, y, fw, fh) && storehouseDist(x, y, fw, fh) > sim.BuildStorehouseRange {
				farXY = fmt.Sprintf("%d,%d", x, y)
				break
			}
		}
	}
	if farXY == "" {
		t.Fatal("seed-1 map has no clear tile farther than 12 from the storehouse")
	}

	// The five bad proposals, then the two sites the good ones may open.
	scenarios := []string{
		fmt.Sprintf("house,%d,%d", waterX, waterY), // on water
		fmt.Sprintf("house,%d,%d", treeX, treeY),   // in trees
		"house," + farXY,                           // >12 tiles from the storehouse
		"house," + good[0],                         // without materials (a house needs 4 stone; the stock holds 0)
		"fishing_hut," + good[0],                   // opens site 1 (8 wood <= the stock 10)
		"fishing_hut," + good[0],                   // on top of another site
		"fishing_hut," + good[1],                   // opens site 2
		"fishing_hut," + good[2],                   // the cap: two sites are already open
	}
	f := newBadPropFake(t, scenarios)
	w.SetBrain(llm.NewHTTP(f.srv.URL+"/v1", "fake"))

	// The refusal reasons GOAL "Buildings" carries with each refusal.
	wantReasons := map[string]string{
		"not on clear grass":              "water / trees / on top of a site",
		"far from the storehouse":         ">12 tiles from the storehouse",
		"the village lacks the materials": "without materials",
		"two sites are already open":      "the 2-site cap",
	}
	refusals := map[string]int{}
	notGrass := 0
	openSites := 0
	maxSites := 0
	doneAt := -1
	doneTick := -1
	postEvents := 0
	deadline := time.Now().Add(90 * time.Second)
	ticks := 0
	for ticks < 20000 && time.Now().Before(deadline) {
		evs := w.Tick()
		ticks++
		for _, ev := range evs {
			if ev.Action != "propose" {
				continue
			}
			if ev.Source != "model" {
				t.Errorf("a proposal from the fake model must carry the model mark: %+v", ev)
			}
			for reason := range wantReasons {
				if strings.Contains(ev.Reason, reason) {
					refusals[reason]++
					if reason == "not on clear grass" {
						notGrass++
					}
				}
			}
		}
		openSites = 0
		for _, b := range w.Buildings() {
			if !b.Done {
				openSites++
			}
		}
		if openSites > maxSites {
			maxSites = openSites
		}
		if openSites > sim.SiteCap {
			t.Fatalf("tick %d: %d sites open at once, past the cap %d", w.CurrentTick(), openSites, sim.SiteCap)
		}
		if doneAt < 0 && len(refusals) == len(wantReasons) && notGrass >= 3 && openSites == 2 {
			doneAt = ticks
			doneTick = w.CurrentTick()
			break
		}
	}
	if doneAt < 0 {
		t.Fatalf("the bad proposals never all landed: refusals %v (not-on-grass %d), sites %d, ticks %d",
			refusals, notGrass, openSites, ticks)
	}
	// Water, trees and the overlap are each refused (the same reason covers
	// all three placements — count them, do not assume one).
	if notGrass < 3 {
		t.Errorf("water/trees/on-top-of-a-site refusals: got %d, want >=3 (%v)", notGrass, refusals)
	}
	// The world keeps running: after the refusals the clock keeps ticking and
	// the feed keeps carrying events, and the two huts stay open (nothing
	// delivers to them).
	for i := 0; i < 200; i++ {
		postEvents += len(w.Tick())
	}
	if w.CurrentTick() <= doneTick {
		t.Errorf("the world stopped after the refusals (tick %d)", w.CurrentTick())
	}
	if postEvents == 0 {
		t.Error("no feed events in the 200 ticks after the refusals — the world stopped")
	}
	openSites = 0
	for _, b := range w.Buildings() {
		if !b.Done {
			openSites++
		}
	}
	if openSites != 2 {
		t.Errorf("open sites at the end: got %d, want 2 (the two huts, never delivered)", openSites)
	}
	// The bad tiles never opened a site: no building stands on the water,
	// tree or far tile the fake proposed (a refusal that silently opened a
	// site would still carry a reason, so the positions pin the refusal).
	for _, b := range w.Buildings() {
		if (b.X == waterX && b.Y == waterY) || (b.X == treeX && b.Y == treeY) ||
			fmt.Sprintf("%d,%d", b.X, b.Y) == farXY {
			t.Errorf("a %s building opened on a bad tile (%d,%d) — the proposal was not refused",
				b.Kind, b.X, b.Y)
		}
	}
	t.Logf("bad proposals refused: %v (not-on-grass %d), max open sites %d, done at tick %d, %d events in 200 ticks after",
		refusals, notGrass, maxSites, doneTick, postEvents)
}
