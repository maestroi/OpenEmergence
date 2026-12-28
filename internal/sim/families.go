package sim

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
	"unicode"
)

// Family names: a name for everybody, passed on to children, taken by a
// couple and lost when the last one dies. Like the book of lives it lives
// in, it is only for whoever watches: nothing in the world reads it and
// the state hash does not know it, so the village goes exactly as before.
//
// A family is a name, not a bloodline: a couple takes one name, their
// earlier children keep theirs, and a name belongs to whoever carries it
// now. The record below keeps every name that was ever used and everybody
// who ever carried it, so a name never comes back by itself and a family
// that died out stays on the list even when the book forgets the dead.

// familyNames is the list the names come from, in no order that matters:
// the village's seed picks from it, and a name is used once in a village.
// Short, easy to say, and not names of real, well-known people.
var familyNames = []string{
	"Ashford", "Brindle", "Callow", "Drennan", "Emberly", "Fenn", "Gorse", "Halden",
	"Iverly", "Joren", "Kellan", "Larkin", "Marsh", "Nettle", "Orin", "Pell",
	"Quill", "Rowan", "Sallow", "Tern", "Ullin", "Venn", "Wexford", "Yorath",
	"Arden", "Brann", "Corwin", "Delve", "Erden", "Fable", "Glyn", "Havel",
	"Iden", "Jett", "Korin", "Lumen", "Marlow", "Nym", "Oaken", "Pryn",
	"Quade", "Rellan", "Sorin", "Tallow", "Ulden", "Valen", "Wren", "Ysolt",
	"Zorin", "Ashby", "Bramble", "Cinder", "Dallow", "Emry", "Fenwick", "Gallow",
	"Hallow", "Ivy", "Juniper", "Kettle", "Lark", "Mallow", "Norin", "Parry",
	"Quell", "Raven", "Selly", "Thorn", "Upton", "Vell", "Wynn", "Yarrow",
	"Zelma", "Arlan", "Bren", "Caryn", "Dorin", "Elden", "Fennel", "Gard",
	"Hollin", "Iral", "Joss", "Kevyn", "Lenn", "Merrin", "Nolan", "Pellin",
	"Quin", "Rolin", "Sennen", "Tavin", "Urlen", "Varian", "Wellen", "Ylen",
	"Zenn", "Aldric", "Bran", "Corel", "Dray", "Eamon", "Ferris", "Galvin",
	"Hald", "Ives", "Jarvis", "Kelso", "Lorin", "Mervin", "Nevin", "Orlan",
	"Perrin", "Quinlan", "Roden", "Sven", "Talon", "Ulric", "Varen", "Wick",
	"Yandel", "Zerik", "Ashlin", "Bryn", "Cadel", "Dellen", "Emmet", "Falk",
	"Gwenn", "Haren", "Idris", "Jeral", "Keld", "Laver", "Mullen", "Neryn",
	"Ordel", "Pavy", "Quillan", "Reyner", "Soren", "Talen", "Uldar", "Vellin",
}

// TreePerson is one place in a family's tree: who the person was in the
// book of lives, whose child they were, and who they were a couple with.
// It is kept in the family record itself, not only in the book, so the
// tree outlasts forgetOld dropping the long-dead from the book: the
// number, the parents and the partners stay, and only the name then
// comes from the book when it still has the person (family_tree.go
// shows "somebody" when it does not).
type TreePerson struct {
	ID          int      `json:"id"`
	Since       int      `json:"since"`                 // the tick the person began in the book
	Parents     []int    `json:"parents,omitempty"`     // life-book IDs, 0 for a parent not by number
	ParentNames []string `json:"parentNames,omitempty"` // aligned with Parents: the name of a parent known by name only
	Partners    []int    `json:"partners,omitempty"`    // life-book IDs of every couple partner, in the order they formed
}

// FamilyRecord is one name that was ever used in the village.
type FamilyRecord struct {
	ID       int          `json:"id"`
	Name     string       `json:"name"`
	Since    int          `json:"since"`              // the tick the name began
	Members  []int        `json:"members,omitempty"`  // life-book IDs that ever carried it
	Tree     []TreePerson `json:"tree,omitempty"`     // the tree of the same people, kept with the name
	Former   []string     `json:"former,omitempty"`   // names the family had before a rename (never reused)
	DiedOut  int          `json:"diedOut,omitempty"`  // the tick the last one died, 0 while alive
	LastName string       `json:"lastName,omitempty"` // the first name of the last one
}

// FamilyInfo is one family for the page: the living first, then the dead.
type FamilyInfo struct {
	ID       int
	Name     string
	Alive    int
	Ever     int
	Since    int // the tick the name began
	DiedOut  bool
	LastTick int // the tick the last one died
	LastName string
}

// nextFamilyName picks a name from the list by the seed, the first one no
// family of the village has had. The same seed and the same set of used
// names always give the same name, so a save and its replay agree.
func (w *World) nextFamilyName(used map[string]bool) string {
	for attempt := 0; attempt < len(familyNames)*4; attempt++ {
		h := fnv.New64a()
		fmt.Fprintf(h, "%d:family:%d", w.seed, attempt)
		if name := familyNames[h.Sum64()%uint64(len(familyNames))]; !used[name] {
			return name
		}
	}
	// The list is used up: number a name, which is still a name nobody had.
	for n := 2; ; n++ {
		h := fnv.New64a()
		fmt.Fprintf(h, "%d:family:%d", w.seed, n)
		if name := fmt.Sprintf("%s %d", familyNames[h.Sum64()%uint64(len(familyNames))], n); !used[name] {
			return name
		}
	}
}

func (l *Lives) familyByID(id int) *FamilyRecord {
	for i := range l.Families {
		if l.Families[i].ID == id {
			return &l.Families[i]
		}
	}
	return nil
}

func (l *Lives) familyName(id int) string {
	if f := l.familyByID(id); f != nil {
		return f.Name
	}
	return ""
}

func (l *Lives) addMember(famID, personID int) {
	f := l.familyByID(famID)
	if f == nil || personID <= 0 {
		return
	}
	if !slices.Contains(f.Members, personID) {
		f.Members = append(f.Members, personID)
	}
	if slices.ContainsFunc(f.Tree, func(n TreePerson) bool { return n.ID == personID }) {
		return
	}
	node := TreePerson{ID: personID}
	if p := l.Find(personID); p != nil {
		node = treePersonFromLife(p)
	}
	f.Tree = append(f.Tree, node)
}

// treePersonFromLife snapshots the links a tree needs from a life: its
// parents (by number when the book knows them, by name when it only
// knows the name) and when it began. Partners are added by
// recordPartner, as couples form.
func treePersonFromLife(p *Life) TreePerson {
	n := TreePerson{ID: p.ID, Since: p.Since, Parents: slices.Clone(p.Parents)}
	if len(p.Parents) > 0 {
		n.ParentNames = make([]string, len(p.Parents))
		for i := range p.Parents {
			if p.Parents[i] <= 0 && i < len(p.Of) {
				n.ParentNames[i] = p.Of[i]
			}
		}
	} else if len(p.Of) > 0 {
		n.ParentNames = slices.Clone(p.Of)
	}
	return n
}

// recordPartner writes a couple into every tree both people stand in,
// in both directions, once. A person can be a partner in more than one
// family over a life, and each of those trees needs the link.
func (l *Lives) recordPartner(aID, bID int) {
	if aID <= 0 || bID <= 0 || aID == bID {
		return
	}
	for i := range l.Families {
		for j := range l.Families[i].Tree {
			n := &l.Families[i].Tree[j]
			switch n.ID {
			case aID:
				if !slices.Contains(n.Partners, bID) {
					n.Partners = append(n.Partners, bID)
				}
			case bID:
				if !slices.Contains(n.Partners, aID) {
					n.Partners = append(n.Partners, aID)
				}
			}
		}
	}
}

// backfillTrees rebuilds the tree of every family that has members but
// no tree yet — a save written before the tree was kept. Names and
// links come from the book as it stands; a member the book has already
// forgotten keeps only its number, and the tree shows "somebody" for it.
func (l *Lives) backfillTrees() {
	changed := false
	for i := range l.Families {
		f := &l.Families[i]
		if len(f.Tree) > 0 || len(f.Members) == 0 {
			continue
		}
		changed = true
		for _, id := range f.Members {
			node := TreePerson{ID: id}
			if p := l.Find(id); p != nil {
				node = treePersonFromLife(p)
			}
			f.Tree = append(f.Tree, node)
		}
	}
	if !changed {
		return
	}
	for i := range l.People {
		p := &l.People[i]
		if p.Partner > 0 {
			l.recordPartner(p.ID, p.Partner)
		}
		for _, e := range p.Events {
			if e.Kind == LifeCouple && e.Who > 0 {
				l.recordPartner(p.ID, e.Who)
			}
		}
	}
}

// newFamily makes a family with a fresh name, beginning at since.
// Its first member is added by the caller. A book replayed from an
// old save passes the tick the name began, not the tick it is loaded:
// a family cannot begin on the load day and die out before it.
func (w *World) newFamily(since int) int {
	l := &w.lives
	used := map[string]bool{}
	for _, f := range l.Families {
		used[f.Name] = true
		for _, former := range f.Former {
			used[former] = true
		}
	}
	id := len(l.Families) + 1
	l.Families = append(l.Families, FamilyRecord{ID: id, Name: w.nextFamilyName(used), Since: since})
	return id
}

// aliveCounts counts the living people by family, from the book: a person
// counts when the book has no death for them. The book's places are not
// used: a dead person's place is reused by the next child before the
// birth loop has written the new one.
func (w *World) aliveCounts() map[int]int {
	counts := map[int]int{}
	for _, p := range w.lives.People {
		if p.Family > 0 {
			if _, dead := p.Death(); !dead {
				counts[p.Family]++
			}
		}
	}
	return counts
}

// FamilyOf is villager place i's family name and number, "" and 0 when
// the book does not know it yet.
func (w *World) FamilyOf(i int) (string, int) {
	if i < 0 || i >= len(w.villagers) || i >= len(w.lives.Places) {
		return "", 0
	}
	p := w.lives.Find(w.lives.Places[i])
	if p == nil || p.Family == 0 {
		return "", 0
	}
	return w.lives.familyName(p.Family), p.Family
}

// Families lists every family of the village, the living first, biggest
// on top, then the ones that died out, the most recent first.
func (w *World) Families() []FamilyInfo {
	l := &w.lives
	counts := w.aliveCounts()
	out := make([]FamilyInfo, 0, len(l.Families))
	for _, f := range l.Families {
		info := FamilyInfo{ID: f.ID, Name: f.Name, Alive: counts[f.ID], Since: f.Since, Ever: len(f.Members)}
		if info.Ever == 0 { // a record without members: count from the book
			for _, p := range l.People {
				if p.Family == f.ID {
					info.Ever++
				}
			}
		}
		info.DiedOut, info.LastTick, info.LastName = f.DiedOut > 0, f.DiedOut, f.LastName
		if !info.DiedOut && info.Alive == 0 && info.Ever > 0 {
			// The last one died before the record began: read it off the book.
			for _, id := range f.Members {
				if p := l.Find(id); p != nil {
					if e, dead := p.Death(); dead && e.Tick >= info.LastTick {
						info.DiedOut, info.LastTick, info.LastName = true, e.Tick, p.Name
					}
				}
			}
		}
		out = append(out, info)
	}
	slices.SortStableFunc(out, func(a, b FamilyInfo) int {
		if a.DiedOut != b.DiedOut {
			return map[bool]int{false: -1, true: 1}[a.DiedOut]
		}
		if a.DiedOut {
			if a.LastTick != b.LastTick {
				return b.LastTick - a.LastTick
			}
		} else if a.Alive != b.Alive {
			return b.Alive - a.Alive
		} else if a.Since != b.Since {
			return a.Since - b.Since
		}
		return cmpName(a.Name, b.Name)
	})
	return out
}

func cmpName(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func familyPlural(name string) string {
	if len(name) > 0 && name[len(name)-1] == 's' {
		return name + "es"
	}
	return name + "s"
}

// coupleWinner is the name a couple takes: the one fewer living people
// have, and the older person's when that is equal. The same rule as
// familyCouples, for seeding a book that has no families yet.
func coupleWinner(counts map[int]int, a, b *Life) int {
	switch {
	case counts[b.Family] < counts[a.Family]:
		return b.Family
	case counts[a.Family] < counts[b.Family]:
		return a.Family
	case b.Since < a.Since:
		return b.Family
	case a.Since == b.Since && b.ID < a.ID:
		return b.Family
	}
	return a.Family
}

// emptyFamily records a family whose last living carrier took another
// name, as familyNews does when it happens in a live village: the day
// is when the name was left, not when that person later died.
func (w *World) emptyFamily(famID, tick int, name string) {
	if f := w.lives.familyByID(famID); f != nil && f.DiedOut == 0 {
		f.DiedOut, f.LastName = tick, name
	}
}

// seedFamiliesFromVillagers gives everybody in the book a family when the
// book begins: people without parents in the book begin a family of
// their own, a couple takes one name, and a child takes the name its
// parents have. New worlds have no couples or children yet, so every
// founder begins a family alone; an old save keeps as much as the book
// still knows. It does not join everybody who is ever related into one
// group: a child of a couple keeps the name it was born with, and only
// the partners change when a couple takes a name.
func (w *World) seedFamiliesFromVillagers() {
	l := &w.lives
	// Couples take one name, among the people who already have one.
	mergeCouples := func() {
		for i := range l.People {
			a := &l.People[i]
			if a.Family == 0 || a.Partner <= 0 || a.Partner == a.ID {
				continue
			}
			b := l.Find(a.Partner)
			if b == nil {
				continue
			}
			// The link is recorded even when both already share one
			// name: the tree needs the couple, not only the rename.
			l.recordPartner(a.ID, b.ID)
			if b.Family == 0 || b.Family == a.Family {
				continue
			}
			counts := w.aliveCounts()
			winner := coupleWinner(counts, a, b)
			if loser := b; winner != b.Family {
				if counts[b.Family] <= 1 {
					w.emptyFamily(b.Family, w.tick, loser.Name)
				}
				loser.Family, loser.FamilySince = winner, w.tick
				l.addMember(winner, loser.ID)
			} else if winner != a.Family {
				if counts[a.Family] <= 1 {
					w.emptyFamily(a.Family, w.tick, a.Name)
				}
				a.Family, a.FamilySince = winner, w.tick
				l.addMember(winner, a.ID)
			}
			l.recordPartner(a.ID, b.ID) // again: the loser has just joined the winner's tree
		}
	}
	for i := range l.People {
		p := &l.People[i]
		hasParent := false
		for _, pid := range p.Parents {
			if pid > 0 {
				hasParent = true
			}
		}
		if hasParent {
			continue
		}
		p.Family, p.FamilySince = w.newFamily(p.Since), w.tick
		l.addMember(p.Family, p.ID)
	}
	mergeCouples() // a couple and its children at home share one
	for i := range l.People {
		p := &l.People[i]
		if p.Family > 0 {
			continue
		}
		for _, pid := range p.Parents {
			if fp := l.Find(pid); fp != nil && fp.Family > 0 {
				p.Family, p.FamilySince = fp.Family, w.tick
				l.addMember(p.Family, p.ID)
				break
			}
		}
		if p.Family == 0 {
			p.Family, p.FamilySince = w.newFamily(p.Since), w.tick
			l.addMember(p.Family, p.ID)
		}
	}
	mergeCouples() // a child who is now a partner takes one name with them
	w.markDiedOut()
}

// seedFamiliesFromBook gives a book loaded from a save that kept no
// families a name for everybody, as far as the book still knows. It
// replays the book in the order things happened, the way a live village
// gives names: the first people begin families of their own, a couple
// takes one name when it forms, and a child takes the name its parents
// have on the day of its birth. Joining everybody who is ever related
// into one group would put the whole village under one name after a
// few generations: children marry into other families, and only the
// partners change when they do.
func (w *World) seedFamiliesFromBook() {
	l := &w.lives
	deathTick := map[int]int{}
	for i := range l.People {
		if e, dead := l.People[i].Death(); dead {
			deathTick[l.People[i].ID] = e.Tick
		}
	}
	aliveAt := func(id, tick int) bool {
		if d, ok := deathTick[id]; ok {
			return tick < d
		}
		return true
	}
	// kind 0 is a couple forming, kind 1 is a person beginning; a couple
	// is in the book before the child born that night, as in keepLives.
	type action struct{ tick, kind, id, who int }
	actions := []action{}
	for i := range l.People {
		p := &l.People[i]
		actions = append(actions, action{tick: p.Since, kind: 1, id: p.ID})
		for _, e := range p.Events {
			if e.Kind == LifeCouple && e.Who > 0 {
				actions = append(actions, action{tick: e.Tick, kind: 0, id: p.ID, who: e.Who})
			}
		}
	}
	slices.SortFunc(actions, func(a, b action) int {
		if a.tick != b.tick {
			return a.tick - b.tick
		}
		if a.kind != b.kind {
			return a.kind - b.kind
		}
		return a.id - b.id
	})
	for _, a := range actions {
		if a.kind == 1 {
			p := l.Find(a.id)
			if p == nil || p.Family > 0 {
				continue
			}
			if p.Start == Born {
				for _, pid := range p.Parents {
					if fp := l.Find(pid); fp != nil && fp.Family > 0 {
						p.Family, p.FamilySince = fp.Family, a.tick
						l.addMember(p.Family, p.ID)
						break
					}
				}
			}
			if p.Family == 0 {
				p.Family, p.FamilySince = w.newFamily(a.tick), a.tick
				l.addMember(p.Family, p.ID)
			}
			continue
		}
		// A couple forms: only the two partners take one name, and
		// only while both still live. Their earlier children keep theirs.
		me, them := l.Find(a.id), l.Find(a.who)
		if me == nil || them == nil {
			continue
		}
		if !aliveAt(me.ID, a.tick) || !aliveAt(them.ID, a.tick) {
			continue
		}
		// The link is recorded even when both already share one name
		// (children of couples who took the same name) or one has no
		// name yet: the tree needs the couple, not only the rename.
		l.recordPartner(me.ID, them.ID)
		if me.Family == 0 || them.Family == 0 || me.Family == them.Family {
			continue
		}
		counts := map[int]int{}
		for i := range l.People {
			if l.People[i].Family > 0 && aliveAt(l.People[i].ID, a.tick) {
				counts[l.People[i].Family]++
			}
		}
		winner := coupleWinner(counts, me, them)
		if loser := them; winner != them.Family {
			if counts[them.Family] <= 1 {
				w.emptyFamily(them.Family, a.tick, loser.Name)
			}
			loser.Family, loser.FamilySince = winner, a.tick
			l.addMember(winner, loser.ID)
		} else if winner != me.Family {
			if counts[me.Family] <= 1 {
				w.emptyFamily(me.Family, a.tick, me.Name)
			}
			me.Family, me.FamilySince = winner, a.tick
			l.addMember(winner, me.ID)
		}
		l.recordPartner(me.ID, them.ID) // again: the loser has just joined the winner's tree
	}
	// A couple still living whose forming the book did not record
	// (the book began with them already a couple) shares one now.
	for i := range l.People {
		a := &l.People[i]
		if a.Family == 0 || a.Partner <= 0 || a.Partner == a.ID || !aliveAt(a.ID, w.tick) {
			continue
		}
		b := l.Find(a.Partner)
		if b == nil || !aliveAt(b.ID, w.tick) {
			continue
		}
		l.recordPartner(a.ID, b.ID) // even when both already share one name
		if b.Family == 0 || b.Family == a.Family {
			continue
		}
		counts := w.aliveCounts()
		winner := coupleWinner(counts, a, b)
		if loser := b; winner != b.Family {
			if counts[b.Family] <= 1 {
				w.emptyFamily(b.Family, w.tick, loser.Name)
			}
			loser.Family, loser.FamilySince = winner, w.tick
			l.addMember(winner, loser.ID)
		} else if winner != a.Family {
			if counts[a.Family] <= 1 {
				w.emptyFamily(a.Family, w.tick, a.Name)
			}
			a.Family, a.FamilySince = winner, w.tick
			l.addMember(winner, a.ID)
		}
		l.recordPartner(a.ID, b.ID) // again: the loser has just joined the winner's tree
	}
	w.markDiedOut()
	w.seedBiggestBaseline()
}

// seedBiggestBaseline takes the biggest family as it stands, without
// news: the village was already as it was when the book was loaded,
// so a tie at the top is not a change and the first lead after the
// load is not news at once. The ten days of quiet after a load stand
// in for the announcement that the old book never kept.
func (w *World) seedBiggestBaseline() {
	l := &w.lives
	counts := w.aliveCounts()
	if len(counts) == 0 {
		l.BiggestTick = w.tick
		return
	}
	best, n := 0, 0
	unique := true
	for id, c := range counts {
		if c > n {
			best, n, unique = id, c, true
		} else if c == n {
			unique = false
		}
	}
	if unique && n > 0 {
		l.Biggest = best
	}
	l.BiggestTick = w.tick
}

// markDiedOut silently records the families that have nobody living, for
// a book that begins with them already dead. No feed line: it happened
// before the book began.
func (w *World) markDiedOut() {
	counts := w.aliveCounts()
	for i := range w.lives.Families {
		f := &w.lives.Families[i]
		if f.DiedOut > 0 || counts[f.ID] > 0 {
			continue
		}
		// The last death among the members, whenever it was: a book
		// loaded from a save begins after those deaths, not at them.
		last, name := -1, ""
		for _, id := range f.Members {
			if p := w.lives.Find(id); p != nil {
				if e, dead := p.Death(); dead && e.Tick >= last {
					last, name = e.Tick, p.Name
				} else if last < 0 && name == "" && p.Name != "" {
					name = p.Name
				}
			}
		}
		if last >= 0 {
			f.DiedOut, f.LastName = last, name
		}
	}
}

// familyCouples takes the name for couples that have just formed: the
// name fewer living people have, and the older person's when that is
// equal. Only the two partners change; their earlier children keep
// their name, and nobody changes when a partner dies.
func (w *World) familyCouples() {
	for i := range w.villagers {
		if w.villagers[i].Dead || i >= len(w.watch.was) {
			continue
		}
		now := w.partnerOf(i)
		if now <= 0 || now == w.watch.was[i].partner {
			continue
		}
		me := w.lives.Find(w.lives.Places[i])
		them := w.lives.Find(now)
		if me == nil || them == nil {
			continue
		}
		w.lives.recordPartner(me.ID, them.ID)
		if me.Family == 0 && them.Family > 0 {
			me.Family, me.FamilySince = them.Family, w.tick
			w.lives.addMember(me.Family, me.ID)
			w.lives.recordPartner(me.ID, them.ID)
			continue
		}
		if them.Family == 0 && me.Family > 0 {
			them.Family, them.FamilySince = me.Family, w.tick
			w.lives.addMember(them.Family, them.ID)
			w.lives.recordPartner(me.ID, them.ID)
			continue
		}
		if me.Family == them.Family || me.Family == 0 || them.Family == 0 {
			continue
		}
		counts := w.aliveCounts()
		winner := me.Family
		switch {
		case counts[them.Family] < counts[me.Family]:
			winner = them.Family
		case counts[me.Family] < counts[them.Family]:
			winner = me.Family
		case them.Since < me.Since:
			winner = them.Family
		case me.Since == them.Since && them.ID < me.ID:
			winner = them.Family
		}
		if loser := them; winner != them.Family {
			loser.Family, loser.FamilySince = winner, w.tick
			w.lives.addMember(winner, loser.ID)
		} else if winner != me.Family {
			me.Family, me.FamilySince = winner, w.tick
			w.lives.addMember(winner, me.ID)
		}
		w.lives.recordPartner(me.ID, them.ID) // again: the loser has just joined the winner's tree
	}
}

// familyNews is the feed's word of families: a family that died out, and
// the biggest family when another one takes the lead. At most one biggest
// line in ten days. It is called once a tick, after the deaths, the
// births and the couples of the tick are in the book.
func (w *World) familyNews() []Event {
	l := &w.lives
	counts := w.aliveCounts()
	var events []Event
	for i := range l.Families {
		f := &l.Families[i]
		if f.DiedOut > 0 || counts[f.ID] > 0 || len(f.Members) == 0 {
			continue
		}
		// The last one to carry the name: the one who died latest, or,
		// when nobody died this tick, the one who took another name
		// this tick. The family only became empty this tick, by one
		// of the two.
		last, lastTick, found := "", -1, false
		for _, id := range f.Members {
			if p := l.Find(id); p != nil {
				if e, dead := p.Death(); dead && e.Tick >= lastTick {
					last, lastTick, found = p.Name, e.Tick, true
				}
			}
		}
		if lastTick != w.tick {
			for _, id := range f.Members {
				if p := l.Find(id); p != nil && p.FamilySince == w.tick && p.Family != f.ID {
					last, lastTick, found = p.Name, w.tick, true
				}
			}
		}
		if !found {
			continue
		}
		f.DiedOut, f.LastName = lastTick, last
		if lastTick == w.tick {
			events = append(events, Event{Tick: w.tick, Villager: "village", Action: "village",
				Reason: fmt.Sprintf("The %s have died out: %s was the last.", familyPlural(f.Name), last)})
		}
	}
	best, n, unique := 0, 0, false
	for id, c := range counts {
		switch {
		case c > n:
			best, n, unique = id, c, true
		case c == n:
			unique = false
		}
	}
	if unique && n > 0 && best != l.Biggest && w.tick-l.BiggestTick >= 10*DayTicks {
		l.Biggest, l.BiggestTick = best, w.tick
		events = append(events, Event{Tick: w.tick, Villager: "village", Action: "village",
			Reason: fmt.Sprintf("The %s are now the biggest family.", familyPlural(l.familyName(best)))})
	}
	return events
}

// ValidateFamilyName checks a name a person gives a family: 2 to 20
// letters, accents allowed, with a space, a hyphen or an apostrophe
// only between letters. Typed text is never read as HTML: the page
// draws it as text, and this check refuses anything that is not a name.
func ValidateFamilyName(name string) error {
	name = strings.TrimSpace(name)
	letters, prevSep := 0, true // a separator at the start is one too many
	for _, r := range name {
		switch {
		case unicode.IsLetter(r):
			letters++
			prevSep = false
		case r == ' ' || r == '-' || r == '\'' || r == '’':
			if prevSep {
				return fmt.Errorf("family name %q must have a space, hyphen or apostrophe only between letters", name)
			}
			prevSep = true
		default:
			return fmt.Errorf("family name %q may only use letters, spaces, hyphens and apostrophes between letters", name)
		}
	}
	if prevSep && letters > 0 { // the name ends on a separator
		return fmt.Errorf("family name %q must have a space, hyphen or apostrophe only between letters", name)
	}
	if letters < 2 || letters > 20 {
		return fmt.Errorf("family name must be 2 to 20 letters")
	}
	return nil
}

// renameFamily gives family famID the name, or says why not. Only the
// record's name changes: everybody who ever carried the family is
// numbered by family, living and dead alike, and children born later
// take the family number, so the new name is everywhere at once. The
// old name is kept in Former so no other family takes it by itself.
func (w *World) renameFamily(famID int, name string) (string, error) {
	name = strings.TrimSpace(name)
	f := w.lives.familyByID(famID)
	if f == nil {
		return "", fmt.Errorf("no family with number %d", famID)
	}
	if err := ValidateFamilyName(name); err != nil {
		return "", err
	}
	for i := range w.lives.Families {
		other := &w.lives.Families[i]
		if other.ID == famID {
			if strings.EqualFold(other.Name, name) {
				return "", fmt.Errorf("the family already has the name %q", name)
			}
			continue
		}
		if strings.EqualFold(other.Name, name) || slices.ContainsFunc(other.Former, func(n string) bool {
			return strings.EqualFold(n, name)
		}) {
			return "", fmt.Errorf("the name %q is already used by another family", name)
		}
	}
	old := f.Name
	if !slices.Contains(f.Former, old) {
		f.Former = append(f.Former, old)
	}
	f.Name = name
	return old, nil
}

// AdminRenameFamily renames a family from the admin panel and records
// the change, so a save carries it and a replay re-applies it. It
// returns the name the family had.
func (w *World) AdminRenameFamily(famID int, name string) (string, error) {
	old, err := w.renameFamily(famID, name)
	if err != nil {
		return "", err
	}
	w.RecordGod("rename_family", SaveGod{ID: famID, Name: strings.TrimSpace(name)})
	return old, nil
}
