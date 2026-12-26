package sim

// town.go — goal-7 "a village becomes a town" (GOAL.md "Quarry pit"): the rule
// `town` switches the quarry pit and, with it, what comes after (the town
// stage, the workshop and the tools). Everything new asks townOn() first; with
// town 0 nothing changes and the state hash stays the one from before this
// goal (GOAL "Conventions").

// townOn reports whether the town rule is on (a new world's rule, 0 until M5).
func (w *World) townOn() bool { return w.Rule("town") > 0 && w.evolveOn() }

// stageLimit is how many stages a village can reach: the town entry stands
// behind the town rule, so without it the stone village is the last stage a
// village can reach (2) — Stage() shows nothing missing there and nobody moves
// on. Used wherever the code looks at the length of stages.
func (w *World) stageLimit() int {
	if w.townOn() {
		return len(stages)
	}
	return 2
}

// wantsPit reports whether the village wants a quarry pit now (GOAL "Quarry
// pit": "A village without a model builds one when the rocks it can reach are
// nearly used up"): the rule on, no pit standing or opening (an open site
// counts), and the stone the loose rocks hold below pit_at. A map without any
// rock counts as 0, so it gets a pit too.
func (w *World) wantsPit() bool {
	if !w.townOn() {
		return false
	}
	for _, b := range w.buildings {
		if b.Kind == "quarry_pit" {
			return false
		}
	}
	return w.pitStone() < w.Rule("pit_at")
}

// pitStone is the stone the loose rocks on the first storehouse's land hold —
// what a quarrier can reach (lands, speed.go: nobody walks from one land to
// another).
func (w *World) pitStone() int {
	if len(w.rockAt) == 0 {
		return 0
	}
	sh := -1
	for i, b := range w.buildings {
		if b.Kind == "storehouse" {
			sh = i
			break
		}
	}
	if sh < 0 {
		return 0
	}
	land := w.lands()
	at := land[w.buildings[sh].Y*w.size+w.buildings[sh].X]
	total := 0
	for t, n := range w.rockAt {
		if land[t] == at {
			total += n
		}
	}
	return total
}

// pit is the index of the village's finished quarry pit, ok false when there
// is none.
func (w *World) pit() (bi int, ok bool) {
	for i, b := range w.buildings {
		if b.Kind == "quarry_pit" && b.Done {
			return i, true
		}
	}
	return -1, false
}

// pitDoor is the index of the finished quarry pit whose door the tile (x,y)
// stands in front of, -1 when there is none (GOAL: "Quarriers work at it from
// its door").
func (w *World) pitDoor(x, y int) int {
	for i, b := range w.buildings {
		if b.Kind == "quarry_pit" && b.Done && b.atDoor(x, y) {
			return i
		}
	}
	return -1
}

// workshop is the index of the village's finished workshop, ok false when there
// is none (GOAL "Workshop").
func (w *World) workshop() (bi int, ok bool) {
	for i, b := range w.buildings {
		if b.Kind == "workshop" && usable(b) {
			return i, true
		}
	}
	return -1, false
}

// workshopDoor is the index of the finished workshop whose door the tile (x,y)
// stands in front of, -1 when there is none (GOAL "Tools": a tool is made in
// the workshop).
func (w *World) workshopDoor(x, y int) int {
	for i, b := range w.buildings {
		if b.Kind == "workshop" && usable(b) && b.atDoor(x, y) {
			return i
		}
	}
	return -1
}

// toolmakerOn reports whether the toolmaker job is on offer (GOAL "The new
// job"): the rule on and a workshop standing — no prompt or option changes
// otherwise.
func (w *World) toolmakerOn() bool {
	if !w.townOn() {
		return false
	}
	_, ok := w.workshop()
	return ok
}

// toolsWanted reports whether the village wants tools now (GOAL "Tools" and
// outcome 5 "First things first"): fewer tools in store than one for every 4
// adults, not short of food, and the wood and stone no open site claims still
// leave the cost of one tool after the building lacks() names takes its share.
func (w *World) toolsWanted() bool {
	if !w.townOn() {
		return false
	}
	_, adults, _ := w.people()
	if w.village.Tools >= (adults+3)/4 {
		return false
	}
	if w.short() {
		return false
	}
	wood, stone := w.unclaimed()
	if kind := w.lacks(); kind != "" {
		sp := buildingSpecs[kind]
		wood, stone = wood-sp.wood, stone-sp.stone
	}
	return wood >= w.Rule("tool_wood") && stone >= w.Rule("tool_stone")
}

// effort is the work one tick of tool work gives (GOAL "Tools": a tool makes
// the work faster — farming, chopping, quarrying and building): 1, and with a
// tool one more in tool_speed of every 100 ticks, counted from w.tick and not
// by chance, so the same tick always gives the same work.
func (w *World) effort(i int) int {
	if w.villagers[i].Tool <= 0 || !w.townOn() || w.tick%100 >= w.Rule("tool_speed") {
		return 1
	}
	return 2
}

// wearTool spends n uses of villager i's tool; at 0 the tool is gone (GOAL
// "Tools": a tool wears out by use, and the worker goes on without one).
func (w *World) wearTool(i int, n int) {
	v := &w.villagers[i]
	if v.Tool > 0 {
		v.Tool = max(0, v.Tool-n)
	}
}

// takeToolIfBesideStore gives a toolless tool worker (farmer, woodcutter,
// quarrier, builder) standing beside a store one of the store's tools (GOAL
// "Tools": a tool is taken by a worker who has none — nobody walks extra for
// it).
func (w *World) takeToolIfBesideStore(i int) {
	v := &w.villagers[i]
	if v.Tool > 0 || w.village.Tools <= 0 || !w.townOn() {
		return
	}
	if !w.nextToStorehouse(v.Y*w.size + v.X) {
		return
	}
	w.village.Tools--
	v.Tool = w.Rule("tool_uses")
}

// toolWork is one tick of the toolmaker's day (GOAL "Tools"/"The new job"):
// take the tool's materials at a store, as haulWork does, walk to the
// workshop's door and work tool_work ticks there (Building.Dug again) — then
// the tool is in the store. When tools are not wanted and nothing is in hand
// the job has no work left, like the other jobs.
func (w *World) toolWork(i int) string {
	v := &w.villagers[i]
	if !w.toolsWanted() && v.CarryWood+v.CarryStone == 0 {
		return ""
	}
	bi, ok := w.workshop()
	if !ok {
		return ""
	}
	if v.CarryWood < w.Rule("tool_wood") || v.CarryStone < w.Rule("tool_stone") {
		if !w.nextToStorehouse(v.Y*w.size + v.X) {
			if x, y, ok := w.find(i, w.nextToStorehouse); ok {
				w.walkTo(i, x, y, "")
			}
			return ""
		}
		wood := min(w.Rule("tool_wood")-v.CarryWood, w.village.Wood)
		stone := min(w.Rule("tool_stone")-v.CarryStone, w.village.Stone)
		w.village.Wood, v.CarryWood = w.village.Wood-wood, v.CarryWood+wood
		w.village.Stone, v.CarryStone = w.village.Stone-stone, v.CarryStone+stone
		v.Action = "take"
		return "take"
	}
	if w.do(i, "toolmake", "") {
		return "toolmake"
	}
	w.visit(i, w.buildings[bi], 0)
	return ""
}

// hashTown adds what the rule knows to the state hash (GOAL "Conventions":
// stage, buildings and tools are part of the state hash): the tools in store,
// the tools in hand and the Dug the buildings bank. It runs only with the
// rule on (M5), so a town-0 world keeps the hash from before this goal.
func (w *World) hashTown(h *quickHash) {
	putInt(h, int64(w.village.Tools))
	for i := range w.buildings {
		putInt(h, int64(w.buildings[i].Dug))
	}
	for i := range w.villagers {
		putInt(h, int64(w.villagers[i].Tool))
	}
}
