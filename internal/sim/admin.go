package sim

import "fmt"

// goal-5 M2b (GOAL "World"): the god actions the admin panel performs on the
// live village — stock added to the storehouse, a villager added, a villager
// fed, rain (Rain lives in sim.go). Each is checked here and logged by the
// handler with LogAdmin (`admin: …`, GOAL "How a person uses it"); the
// effects ride the save document like any other village change.

// RecordGod records one admin action with its tick and parameters, so the
// save carries it and the replay re-applies it (GOAL "Facts about the target":
// replaying a world with its recorded admin changes gives the same state
// hash). Recording marks the world admin-touched.
func (w *World) RecordGod(action string, p SaveGod) {
	p.Tick = w.tick
	p.Action = action
	w.godLog = append(w.godLog, p)
	w.adminTouched = true
}

// MarkAdminTouched marks the world as touched by an admin without recording a
// god action (the panel's rain: Rain() already records its own).
func (w *World) MarkAdminTouched() { w.adminTouched = true }

// AdminTouched reports whether an admin action touched this world (GOAL
// "Facts about the target": a world touched by an admin is marked, and
// compare never uses such a world).
func (w *World) AdminTouched() bool { return w.adminTouched }

// AdminSetRule changes one game number and records it, so a panel rule edit
// counts from the next tick and rides the save and the replay.
func (w *World) AdminSetRule(name string, value int) error {
	stock := w.Rule("starting_stock")
	if err := w.Rules().Set(name, value); err != nil {
		return err
	}
	w.RecordGod("set_rule", SaveGod{Rule: name, Value: value})
	w.restock(stock)
	return nil
}

// restock gives a village that has not begun the food that starting_stock says
// now: it was made, store and all, before anybody could set a rule. The log has
// it as added food, so a save from before this replays with the store it had.
func (w *World) restock(before int) {
	n := max(w.Rule("starting_stock")-before, -w.village.Food)
	if w.tick > 0 || n == 0 {
		return
	}
	w.village.Food += n
	w.godLog = append(w.godLog, SaveGod{Action: "add_stock", Kind: "food", Amount: n})
}

// SetRule changes one game number the way a --rules file does: recorded, so a
// replay plays by the same numbers, but the world stays unmarked by an admin.
// A value the rule already has records nothing.
func (w *World) SetRule(name string, value int) error {
	if v, ok := w.Rules().Get(name); ok && v == value {
		return nil
	}
	stock := w.Rule("starting_stock")
	if err := w.Rules().Set(name, value); err != nil {
		return err
	}
	w.godLog = append(w.godLog, SaveGod{Tick: w.tick, Action: "set_rule", Rule: name, Value: value})
	w.restock(stock)
	return nil
}

// AdminResetRules puts every rule back to its default and records the reset.
func (w *World) AdminResetRules() {
	stock := w.Rule("starting_stock")
	w.Rules().Reset()
	w.RecordGod("reset_rules", SaveGod{})
	w.restock(stock)
}

// AdminAddStock adds amount items of one storehouse kind to the village
// stock. An unknown kind is refused with a message naming it and the four
// allowed kinds; the handler refuses non-positive amounts before calling.
func (w *World) AdminAddStock(kind string, amount int) error {
	switch kind {
	case "food":
		w.village.Food += amount
	case "wood":
		w.village.Wood += amount
	case "stone":
		w.village.Stone += amount
	case "fish":
		w.village.Fish += amount
	default:
		return fmt.Errorf("unknown storehouse kind %q (food, wood, stone, fish)", kind)
	}
	w.RecordGod("add_stock", SaveGod{Kind: kind, Amount: amount})
	return nil
}

// AdminAddVillager adds one adult villager beside the village: a seed name
// and personality like any villager's, no job, sleeping outside until a bed
// exists. The book of lives gets them at once, beginning a family of their
// own: the panel acts between ticks, so waiting for keepLives would leave
// them with no family name — and the family off the list — until the
// village ticked again, which on a paused village is never.
func (w *World) AdminAddVillager() (Villager, error) {
	name := birthName(w.seed, len(w.villagers)+w.births, w.taken())
	x, y := w.villageSpawnTile()
	v := Villager{
		Name: name, Personality: personalityFor(w.seed, name),
		X: x, Y: y,
		Hunger: 20, Energy: 80, Health: 100, Carry: 0,
		Action: "idle", Job: "none", Home: -1, // an adult with no bed sleeps outside (M5)
	}
	v.ID = w.settle(v)
	if w.lives.Next > 0 { // a book that has begun: write them in now
		l := &w.lives
		for len(l.Places) <= v.ID {
			l.Places = append(l.Places, 0)
		}
		for len(w.watch.was) <= v.ID {
			w.watch.was = append(w.watch.was, was{home: -1})
		}
		p := Life{ID: l.Next, Name: name, Start: Came, Since: w.tick, FamilySince: w.tick}
		p.Family = w.newFamily(w.tick)
		l.Next++
		l.Places[v.ID], l.People = p.ID, append(l.People, p)
		l.addMember(p.Family, p.ID)
		// Seen now, so the next keepLives does not write them in again.
		w.watch.was[v.ID] = w.seenNow(v.ID)
	}
	w.RecordGod("add_villager", SaveGod{})
	return v, nil
}

// AdminWake wakes villager i (GOAL "World": "feed or wake the selected
// villager"): the sleeping state clears and the villager goes idle, the way
// the 06:00 wake does (engine.go). A villager that is not sleeping, dead or
// unknown is refused.
func (w *World) AdminWake(i int) error {
	if i < 0 || i >= len(w.villagers) {
		return fmt.Errorf("no villager with id %d", i)
	}
	if w.villagers[i].Dead {
		return fmt.Errorf("villager %d (%s) is dead", i, w.villagers[i].Name)
	}
	v := &w.villagers[i]
	if !v.Sleeping {
		return fmt.Errorf("villager %d (%s) is not sleeping", i, v.Name)
	}
	v.Sleeping = false
	v.Action = "idle"
	w.RecordGod("wake", SaveGod{ID: i})
	return nil
}

// villageSpawnTile picks a passable tile on the ring around the first
// villager (the village's own ground), widening until it finds one — the
// added villager never lands in water or on a tree.
func (w *World) villageSpawnTile() (int, int) {
	bx, by := FieldX0+w.margin(), FieldY0+w.margin()
	if len(w.villagers) > 0 {
		bx, by = w.villagers[0].X, w.villagers[0].Y
	}
	walls := w.blocked()
	for r := 0; r < 16; r++ {
		for dx := -r; dx <= r; dx++ {
			for dy := -r; dy <= r; dy++ {
				if r > 0 && dx != -r && dx != r && dy != -r && dy != r {
					continue // only the ring, inner tiles were tried already
				}
				x, y := bx+dx, by+dy
				if x >= 0 && y >= 0 && x < w.size && y < w.size && w.passable(x, y) && !walls[y*w.size+x] {
					return x, y
				}
			}
		}
	}
	return bx, by
}

// AdminFeed feeds villager i: hunger drops by EatRelief, the way eating one
// food item relieves it (supply.go), and — per the M2b contract — the
// storehouse stock is not spent, so a panel feed right after adding stock
// leaves that stock visible. An unknown or dead villager is refused.
func (w *World) AdminFeed(i int) error {
	if i < 0 || i >= len(w.villagers) {
		return fmt.Errorf("no villager with id %d", i)
	}
	if w.villagers[i].Dead {
		return fmt.Errorf("villager %d (%s) is dead", i, w.villagers[i].Name)
	}
	v := &w.villagers[i]
	relief := EatRelief
	if r := w.Rule("eat_relief"); r > 0 {
		relief = r // the panel's rule counts, same as the routine eat
	}
	v.Hunger -= relief
	if v.Hunger < 0 {
		v.Hunger = 0
	}
	w.RecordGod("feed", SaveGod{ID: i})
	return nil
}
