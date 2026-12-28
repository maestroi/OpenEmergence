package sim

import (
	"maps"
	"slices"
)

// The family tree: everybody who ever had a family's name, laid out
// generation by generation, couples beside each other and children
// under their parents. It reads only the family's own tree record
// (families.go), which outlasts forgetOld dropping the long-dead from
// the book of lives, so a person the book has forgotten still stands
// in the tree — as "somebody", with their parents and partners still
// known. Like the book itself it changes nothing in the world and the
// state hash does not know it.

// TreeNodeInfo is one person in a tree, laid out.
type TreeNodeInfo struct {
	ID          int
	Name        string   // "somebody" when the book has forgotten the person
	Generation  int      // 0 for the first people of the family
	Alive       bool     // false when dead, and when forgotten (the forgotten were dead)
	Forgotten   bool     // the book of lives has dropped this person
	Since       int      // the tick the person began in the book
	Parents     []int    // life-book IDs, 0 for a parent not by number
	ParentNames []string // aligned with Parents: the parent's name, "somebody" when not known
	Partners    []int    // life-book IDs of every couple partner
}

// FamilyTree is one family's tree, one generation per row.
type FamilyTree struct {
	ID       int
	Name     string
	Alive    int
	Ever     int
	Since    int
	DiedOut  bool
	LastTick int
	LastName string
	// Generations, the first generation first; within a generation the
	// order is by parent, so a child stands under the couple it came
	// from, and a couple's partners stand beside each other.
	Generations [][]TreeNodeInfo
}

// FamilyTree lays out the tree of the family famID. The second result
// is false when no such family was ever used in this village.
func (w *World) FamilyTree(famID int) (FamilyTree, bool) {
	rec := w.lives.familyByID(famID)
	if rec == nil {
		return FamilyTree{}, false
	}
	// The nodes: the tree record, or, for a family whose tree was never
	// written, the members list with whatever the book still knows.
	raw := make([]TreePerson, 0, len(rec.Members))
	seen := map[int]bool{}
	for _, n := range rec.Tree {
		if !seen[n.ID] {
			seen[n.ID] = true
			raw = append(raw, n)
		}
	}
	if len(raw) == 0 {
		for _, id := range rec.Members {
			if seen[id] {
				continue
			}
			seen[id] = true
			node := TreePerson{ID: id}
			if p := w.lives.Find(id); p != nil {
				node = treePersonFromLife(p)
			}
			raw = append(raw, node)
		}
	}
	slices.SortFunc(raw, func(a, b TreePerson) int {
		if a.Since != b.Since {
			return a.Since - b.Since
		}
		return a.ID - b.ID
	})
	byID := make(map[int]*TreePerson, len(raw))
	for i := range raw {
		byID[raw[i].ID] = &raw[i]
	}
	// Generations: a child one below its parents, a partner level
	// with the other. The parent rule is the hard one — a child must
	// stand below every parent in the tree — so generations start as
	// the longest chain of parents in the tree (raw is in birth
	// order, so one pass settles it). A partner is then raised once,
	// from those starting generations, to the higher of their
	// partners': a married-in person takes their partner's
	// generation. One final pass in birth order puts every child
	// below its parents again if a raise disturbed that. Partner
	// equality is only ever raised from the starting generations,
	// never chased through a child and back through another
	// partner: in a village where people partner with people from
	// several generations, chasing it would inflate every
	// generation without bound.
	gen := map[int]int{}
	for _, n := range raw {
		best := -1
		for _, pid := range n.Parents {
			if _, ok := byID[pid]; ok && gen[pid] > best {
				best = gen[pid]
			}
		}
		if best >= 0 {
			gen[n.ID] = best + 1
		} else {
			gen[n.ID] = 0
		}
	}
	start := maps.Clone(gen)
	for _, n := range raw {
		for _, pid := range n.Partners {
			if _, ok := byID[pid]; ok && start[pid] > gen[n.ID] {
				gen[n.ID] = start[pid]
			}
		}
	}
	for _, n := range raw {
		for _, pid := range n.Parents {
			if _, ok := byID[pid]; ok && gen[n.ID] <= gen[pid] {
				gen[n.ID] = gen[pid] + 1
			}
		}
	}
	// Units per generation: a couple (or a person with two partners)
	// is one unit, so its members stay beside each other.
	byGen := map[int][]int{}
	maxGen := -1
	for _, n := range raw {
		byGen[gen[n.ID]] = append(byGen[gen[n.ID]], n.ID)
		if gen[n.ID] > maxGen {
			maxGen = gen[n.ID]
		}
	}
	out := FamilyTree{}
	for _, f := range w.Families() {
		if f.ID == famID {
			out.ID, out.Name, out.Alive, out.Ever, out.Since = f.ID, f.Name, f.Alive, f.Ever, f.Since
			out.DiedOut, out.LastTick, out.LastName = f.DiedOut, f.LastTick, f.LastName
			break
		}
	}
	if out.Ever == 0 {
		out.Ever = len(raw)
	}
	key := func(id int) (int, int) { return byID[id].Since, id }
	var prevUnits [][]int
	for g := 0; g <= maxGen; g++ {
		ids := byGen[g]
		if len(ids) == 0 {
			continue
		}
		units := treeUnits(ids, byID)
		slices.SortFunc(units, func(a, b []int) int {
			as, ai := key(a[0])
			bs, bi := key(b[0])
			if as != bs {
				return as - bs
			}
			return ai - bi
		})
		ordered := [][]int{}
		if g > 0 && len(prevUnits) > 0 {
			placed := map[int]bool{}
			for _, parentUnit := range prevUnits {
				inParent := map[int]bool{}
				for _, id := range parentUnit {
					inParent[id] = true
				}
				for ui, unit := range units {
					if placed[ui] {
						continue
					}
					for _, id := range unit {
						for _, pid := range byID[id].Parents {
							if inParent[pid] {
								ordered = append(ordered, unit)
								placed[ui] = true
								break
							}
						}
						if placed[ui] {
							break
						}
					}
				}
			}
			for ui, unit := range units {
				if !placed[ui] {
					ordered = append(ordered, unit)
				}
			}
		} else {
			ordered = units
		}
		row := []TreeNodeInfo{}
		for _, unit := range ordered {
			for _, id := range unit {
				row = append(row, w.treeNode(byID[id], gen[id]))
			}
		}
		out.Generations = append(out.Generations, row)
		prevUnits = ordered
	}
	if out.Generations == nil {
		out.Generations = [][]TreeNodeInfo{}
	}
	return out, true
}

// treeUnits groups one generation's people into units joined by a
// partnership: a couple, or a person with two partners, stays one
// unit and is drawn beside itself. Members of a unit are in birth
// order.
func treeUnits(ids []int, byID map[int]*TreePerson) [][]int {
	joined := map[int]bool{}
	var units [][]int
	for _, id := range ids {
		if joined[id] {
			continue
		}
		unit := []int{}
		stack := []int{id}
		joined[id] = true
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			unit = append(unit, cur)
			for _, pid := range byID[cur].Partners {
				if _, ok := byID[pid]; ok && genOf(pid, byID, ids) && !joined[pid] {
					joined[pid] = true
					stack = append(stack, pid)
				}
			}
		}
		slices.SortFunc(unit, func(a, b int) int {
			if byID[a].Since != byID[b].Since {
				return byID[a].Since - byID[b].Since
			}
			return a - b
		})
		units = append(units, unit)
	}
	return units
}

// genOf reports whether pid is in this generation's ids.
func genOf(pid int, _ map[int]*TreePerson, ids []int) bool {
	return slices.Contains(ids, pid)
}

// ForgottenPerson finds a person in a family tree record whose life
// the book has forgotten (Find returns nil). The tree record still
// holds their number, the day they began and whose child they were,
// so a life story can say the book has forgotten them instead of
// answering with nobody. The second result is the family they stood
// in. False when the book still has the person, or no tree knows them.
func (w *World) ForgottenPerson(id int) (TreePerson, FamilyInfo, bool) {
	if id <= 0 || w.lives.Find(id) != nil {
		return TreePerson{}, FamilyInfo{}, false
	}
	for i := range w.lives.Families {
		for _, n := range w.lives.Families[i].Tree {
			if n.ID != id {
				continue
			}
			for _, f := range w.Families() {
				if f.ID == w.lives.Families[i].ID {
					return n, f, true
				}
			}
			return n, FamilyInfo{ID: w.lives.Families[i].ID, Name: w.lives.Families[i].Name}, true
		}
	}
	return TreePerson{}, FamilyInfo{}, false
}

// treeNode puts one raw tree place into words: the name from the book
// when it still has the person, "somebody" when it has forgotten
// them, and the parents' names in the same way.
func (w *World) treeNode(n *TreePerson, generation int) TreeNodeInfo {
	out := TreeNodeInfo{ID: n.ID, Generation: generation, Since: n.Since, Parents: slices.Clone(n.Parents), Partners: slices.Clone(n.Partners)}
	if p := w.lives.Find(n.ID); p != nil {
		out.Name = p.Name
		_, dead := p.Death()
		out.Alive = !dead
	} else {
		out.Name, out.Forgotten = "somebody", true
	}
	if len(n.Parents) > 0 {
		out.ParentNames = make([]string, len(n.Parents))
		for i, pid := range n.Parents {
			switch {
			case pid > 0:
				if p := w.lives.Find(pid); p != nil {
					out.ParentNames[i] = p.Name
				} else {
					out.ParentNames[i] = "somebody"
				}
			case i < len(n.ParentNames) && n.ParentNames[i] != "":
				out.ParentNames[i] = n.ParentNames[i]
			default:
				out.ParentNames[i] = "somebody"
			}
		}
	} else if len(n.ParentNames) > 0 {
		out.ParentNames = make([]string, len(n.ParentNames))
		for i, name := range n.ParentNames {
			if name == "" {
				name = "somebody"
			}
			out.ParentNames[i] = name
		}
	}
	return out
}
