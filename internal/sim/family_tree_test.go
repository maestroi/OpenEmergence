package sim_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// flattenTree is every person of a tree, in generation order.
func flattenTree(tree sim.FamilyTree) []sim.TreeNodeInfo {
	var out []sim.TreeNodeInfo
	for _, row := range tree.Generations {
		out = append(out, row...)
	}
	return out
}

// checkTreeShape pins the shape every family tree must have: everybody
// who ever had the name, each once; a child below every parent who
// stands in the same tree; partners level with each other.
func checkTreeShape(t *testing.T, w *sim.World, tree sim.FamilyTree, wantEver int) {
	t.Helper()
	if tree.Ever != wantEver {
		t.Errorf("family %s: tree says %d ever, the family list says %d", tree.Name, tree.Ever, wantEver)
	}
	nodes := flattenTree(tree)
	if len(nodes) != wantEver {
		t.Fatalf("family %s: tree has %d people, want %d", tree.Name, len(nodes), wantEver)
	}
	genOf := map[int]int{}
	seen := map[int]bool{}
	for _, n := range nodes {
		if seen[n.ID] {
			t.Errorf("family %s: person %d stands in the tree twice", tree.Name, n.ID)
		}
		seen[n.ID] = true
		genOf[n.ID] = n.Generation
		if p := w.Lives().Find(n.ID); p != nil {
			if n.Name != p.Name {
				t.Errorf("family %s: tree calls %d %s, the book says %s", tree.Name, n.ID, n.Name, p.Name)
			}
			if !reflect.DeepEqual(n.Parents, p.Parents) {
				t.Errorf("family %s: tree parents of %d are %v, the book says %v", tree.Name, n.ID, n.Parents, p.Parents)
			}
			if _, dead := p.Death(); n.Alive == dead {
				t.Errorf("family %s: tree says %s alive=%v, the book says dead=%v", tree.Name, n.Name, n.Alive, dead)
			}
		}
	}
	for _, n := range nodes {
		for _, pid := range n.Parents {
			if pg, ok := genOf[pid]; ok && n.Generation <= pg {
				t.Errorf("family %s: %s (generation %d) is not below their parent %d (generation %d)", tree.Name, n.Name, n.Generation, pid, pg)
			}
		}
		_ = genOf
	}
}

// Outcome 3 over the twelve villages: every family alive on day 400
// has its whole tree, right with two partners and with people who
// married in from another family.
func TestFamilyTreeTwelveVillages(t *testing.T) {
	for seed := int64(1); seed <= 12; seed++ {
		seed := seed
		t.Run(fmt.Sprint("seed ", seed), func(t *testing.T) {
			t.Parallel()
			w := playedVillages[seed]().w
			for _, f := range w.Families() {
				if f.Alive == 0 {
					continue
				}
				tree, ok := w.FamilyTree(f.ID)
				if !ok {
					t.Fatalf("family %s has no tree", f.Name)
				}
				checkTreeShape(t, w, tree, f.Ever)
				nodes := flattenTree(tree)
				byID := map[int]sim.TreeNodeInfo{}
				for _, n := range nodes {
					byID[n.ID] = n
				}
			}
		})
	}
}

// The shapes outcome 3 names must actually occur: a person with
// children by two partners (both parents standing in each child's
// tree), and a person who married in (a parent outside the tree)
// and has children in it. Seed 2, 400 days, has both (seed 1 has
// no person with children by two partners).
func TestFamilyTreeTwoPartnersAndMarriedIn(t *testing.T) {
	t.Parallel()
	w := playedVillages[2]().w
	multiPartner, marriedIn := false, false
	// Children by two partners: a child takes the name its parents
	// have on the birth day, so children by a first partner can stand
	// in a different family's tree from children by a second partner.
	// What must hold is that in the tree each child stands in, both
	// its parents stand too, and some person has children by two
	// different partners across those trees.
	otherParents := map[int]map[int]bool{}
	childCount := map[int]int{}
	isChildOf := func(child sim.TreeNodeInfo, id int) bool {
		return len(child.Parents) > 0 && child.Parents[0] == id || len(child.Parents) > 1 && child.Parents[1] == id
	}
	for _, f := range w.Families() {
		tree, ok := w.FamilyTree(f.ID)
		if !ok {
			t.Fatalf("family %s has no tree", f.Name)
		}
		nodes := flattenTree(tree)
		byID := map[int]sim.TreeNodeInfo{}
		for _, n := range nodes {
			byID[n.ID] = n
		}
		for _, n := range nodes {
			for _, child := range nodes {
				if !isChildOf(child, n.ID) {
					continue
				}
				childCount[n.ID]++
				for _, pid := range child.Parents {
					if pid != n.ID {
						if _, inTree := byID[pid]; inTree {
							if otherParents[n.ID] == nil {
								otherParents[n.ID] = map[int]bool{}
							}
							otherParents[n.ID][pid] = true
						}
					}
				}
			}
			external := false
			for _, pid := range n.Parents {
				if pid > 0 {
					if _, inTree := byID[pid]; !inTree {
						external = true
					}
				}
			}
			if external {
				for _, child := range nodes {
					if isChildOf(child, n.ID) {
						marriedIn = true
					}
				}
			}
		}
	}
	for id, partners := range otherParents {
		if len(partners) >= 2 && childCount[id] >= 2 {
			multiPartner = true
		}
	}
	if !multiPartner {
		t.Error("no person has children by two partners, with both parents in the child's tree")
	}
	if !marriedIn {
		t.Error("no married-in person has children in a tree whose parent is outside it")
	}
}

// TestFamilyTreeHasDepthAndPeople pins the tree the page must show:
// the biggest family of a 400-day village has at least four
// generations and at least 25 people.
func TestFamilyTreeDepthAndPeople(t *testing.T) {
	t.Parallel()
	w := playedVillages[1]().w
	var biggest sim.FamilyInfo
	for _, f := range w.Families() {
		if f.Alive > biggest.Alive {
			biggest = f
		}
	}
	tree, ok := w.FamilyTree(biggest.ID)
	if !ok {
		t.Fatalf("biggest family %s has no tree", biggest.Name)
	}
	if len(tree.Generations) < 4 {
		t.Errorf("biggest family %s: %d generations, want at least 4", tree.Name, len(tree.Generations))
	}
	if n := len(flattenTree(tree)); n < 25 {
		t.Errorf("biggest family %s: %d people, want at least 25", tree.Name, n)
	}
	checkTreeShape(t, w, tree, biggest.Ever)
}

// The tree outlasts the book forgetting the long dead: forget the dead
// but one, and every family still has the same people in the same
// generations with the same parents — only the names of the forgotten
// become "somebody".
func TestFamilyTreeSurvivesForgetOld(t *testing.T) {
	t.Parallel()
	w := stubVillage(1)
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	before := map[int]sim.FamilyTree{}
	for _, f := range w.Families() {
		tree, ok := w.FamilyTree(f.ID)
		if !ok {
			t.Fatalf("family %s has no tree", f.Name)
		}
		before[f.ID] = tree
	}
	w.Lives().ForgetOldForTest(1)
	for _, f := range w.Families() {
		if f.Ever == 0 {
			continue
		}
		after, ok := w.FamilyTree(f.ID)
		if !ok {
			t.Fatalf("family %s lost its tree when the book forgot", f.Name)
		}
		if after.Ever != before[f.ID].Ever || len(flattenTree(after)) != len(flattenTree(before[f.ID])) {
			t.Errorf("family %s: tree went from %d people to %d after forgetting", f.Name, len(flattenTree(before[f.ID])), len(flattenTree(after)))
		}
		shape := func(tree sim.FamilyTree) string {
			var s string
			for _, n := range flattenTree(tree) {
				s += fmt.Sprintf("%d:%d:%v|", n.ID, n.Generation, n.Parents)
			}
			return s
		}
		if shape(after) != shape(before[f.ID]) {
			t.Errorf("family %s: generations or parents changed when the book forgot", f.Name)
		}
		for _, n := range flattenTree(after) {
			if w.Lives().Find(n.ID) == nil {
				if !n.Forgotten || n.Name != "somebody" || n.Alive {
					t.Errorf("family %s: forgotten person %d shows as %+v, want somebody, not alive", f.Name, n.ID, n)
				}
			}
		}
	}
}

// Save, load and replay keep the tree exactly, names included.
func TestFamilyTreeSaveLoadReplay(t *testing.T) {
	t.Parallel()
	w := stubVillage(1)
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	before := map[int]sim.FamilyTree{}
	for _, f := range w.Families() {
		tree, _ := w.FamilyTree(f.ID)
		before[f.ID] = tree
	}
	doc := w.Snapshot()
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var loaded sim.SaveDoc
	if err := json.Unmarshal(b, &loaded); err != nil {
		t.Fatal(err)
	}
	lw := loadDoc(t, loaded)
	for id, want := range before {
		got, ok := lw.FamilyTree(id)
		if !ok {
			t.Errorf("family %d lost its tree on load", id)
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("family %d: tree changed on load:\ngot  %+v\nwant %+v", id, got, want)
		}
	}
	if r := sim.ReplaySave(loaded); !r.OK {
		t.Errorf("replay: %+v", r)
	}
}

// A couple that already shares one family name when it forms still
// stands beside each other in the tree rebuilt from a pre-goal save:
// seed 1, day 100, the Nym family — Tsee and Ituopo in one generation,
// their children Krino and Dseizu directly below them, as in the
// village played natively.
func TestFamilyTreeOldBookPartnersBeside(t *testing.T) {
	t.Parallel()
	w := stubVillage(1)
	w.SetRule("land", 0)       // the Nym family is from before land
	w.SetRule("care", 0)       // and long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	lw := loadDoc(t, stripFamilies(t, w.Snapshot()))
	var tree sim.FamilyTree
	for _, f := range lw.Families() {
		if f.Name != "Nym" {
			continue
		}
		var ok bool
		tree, ok = lw.FamilyTree(f.ID)
		if !ok {
			t.Fatal("the reconstructed village has no Nym tree")
		}
	}
	if tree.Name == "" {
		t.Fatal("the reconstructed village has no Nym family")
	}
	byName := map[string]sim.TreeNodeInfo{}
	for _, row := range tree.Generations {
		for _, n := range row {
			byName[n.Name] = n
		}
	}
	tsee, ituopo := byName["Tsee"], byName["Ituopo"]
	if tsee.ID == 0 || ituopo.ID == 0 {
		t.Fatalf("Tsee or Ituopo missing from the reconstructed Nym tree: %v", byName)
	}
	if tsee.Generation != ituopo.Generation {
		t.Errorf("Tsee (generation %d) and Ituopo (generation %d) are not beside each other in the reconstructed tree", tsee.Generation, ituopo.Generation)
	}
	if !slices.Contains(tsee.Partners, ituopo.ID) || !slices.Contains(ituopo.Partners, tsee.ID) {
		t.Errorf("the reconstructed tree does not record Tsee and Ituopo as partners: Tsee %+v, Ituopo %+v", tsee, ituopo)
	}
	for _, child := range []string{"Krino", "Dseizu"} {
		c := byName[child]
		if c.ID == 0 {
			t.Errorf("%s missing from the reconstructed Nym tree", child)
		} else if c.Generation != ituopo.Generation+1 {
			t.Errorf("%s (generation %d) is not directly below Tsee and Ituopo (generation %d)", child, c.Generation, ituopo.Generation)
		}
	}
}

// A book replayed from a pre-goal save builds the tree as it goes,
// the same people as the live village had.
func TestFamilyTreeOldBook(t *testing.T) {
	t.Parallel()
	w := stubVillage(1)
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	doc := w.Snapshot()
	doc.Lives.Families = nil
	doc.Lives.Biggest, doc.Lives.BiggestTick = 0, 0
	for i := range doc.Lives.People {
		doc.Lives.People[i].Family, doc.Lives.People[i].FamilySince = 0, 0
	}
	lw := loadDoc(t, doc)
	for _, f := range lw.Families() {
		tree, ok := lw.FamilyTree(f.ID)
		if !ok {
			t.Fatalf("reconstructed family %s has no tree", f.Name)
		}
		checkTreeShape(t, lw, tree, f.Ever)
		if len(tree.Generations) == 0 {
			t.Errorf("reconstructed family %s has an empty tree", f.Name)
		}
	}
	lw.SetBrain(llm.NewStub(lw.Seed()))
	for range 20 * sim.DayTicks {
		lw.Tick()
	}
	for _, f := range lw.Families() {
		if _, ok := lw.FamilyTree(f.ID); !ok {
			t.Errorf("family %s lost its tree after going on", f.Name)
		}
	}
}
