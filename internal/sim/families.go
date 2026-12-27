package sim

import (
	"fmt"
	"hash/fnv"
	"slices"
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

// FamilyRecord is one name that was ever used in the village.
type FamilyRecord struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Since    int    `json:"since"`              // the tick the name began
	Members  []int  `json:"members,omitempty"`  // life-book IDs that ever carried it
	DiedOut  int    `json:"diedOut,omitempty"`  // the tick the last one died, 0 while alive
	LastName string `json:"lastName,omitempty"` // the first name of the last one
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
	if f := l.familyByID(famID); f != nil && personID > 0 && !slices.Contains(f.Members, personID) {
		f.Members = append(f.Members, personID)
	}
}

// newFamily makes a family with a fresh name, beginning now. Its first
// member is added by the caller.
func (w *World) newFamily() int {
	l := &w.lives
	used := map[string]bool{}
	for _, f := range l.Families {
		used[f.Name] = true
	}
	id := len(l.Families) + 1
	l.Families = append(l.Families, FamilyRecord{ID: id, Name: w.nextFamilyName(used), Since: w.tick})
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

// seedFamiliesFromVillagers gives everybody in the book a family when the
// book begins: a couple and its children share one, everybody else gets
// a name of their own. New worlds have no couples or children yet, so
// every founder begins a family alone; an old save keeps as much as the
// book still knows.
func (w *World) seedFamiliesFromVillagers() {
	l := &w.lives
	parent := make([]int, len(w.villagers))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	union := func(a, b int) {
		if a >= 0 && b >= 0 && a < len(w.villagers) && b < len(w.villagers) {
			if ra, rb := find(a), find(b); ra != rb {
				parent[rb] = ra
			}
		}
	}
	for i := range w.villagers {
		if i >= len(l.Places) || l.Places[i] == 0 {
			continue
		}
		for _, p := range w.villagers[i].shift.Parents {
			union(i, int(p)-1)
		}
		union(i, w.villagers[i].shift.Partner-1)
	}
	seen := map[int]bool{}
	for i := range w.villagers {
		if i >= len(l.Places) || l.Places[i] == 0 {
			continue
		}
		root := find(i)
		if seen[root] {
			continue
		}
		seen[root] = true
		id := w.newFamily()
		for j := range w.villagers {
			if j >= len(l.Places) || l.Places[j] == 0 || find(j) != root {
				continue
			}
			if p := l.Find(l.Places[j]); p != nil {
				p.Family, p.FamilySince = id, w.tick
				l.addMember(id, p.ID)
			}
		}
	}
	w.markDiedOut()
}

// seedFamiliesFromBook gives a book loaded from a save that kept no
// families a name for everybody, as far as the book still knows: parents
// and children, and couples, share one.
func (w *World) seedFamiliesFromBook() {
	l := &w.lives
	ids := make([]int, len(l.People))
	for i := range l.People {
		ids[i] = l.People[i].ID
	}
	parent := map[int]int{}
	for _, id := range ids {
		parent[id] = id
	}
	find := func(id int) int {
		for parent[id] != id {
			parent[id] = parent[parent[id]]
			id = parent[id]
		}
		return id
	}
	union := func(a, b int) {
		if _, ok := parent[a]; ok {
			if _, ok := parent[b]; ok && find(a) != find(b) {
				parent[find(b)] = find(a)
			}
		}
	}
	for i := range l.People {
		p := &l.People[i]
		for _, pid := range p.Parents {
			union(p.ID, pid)
		}
		union(p.ID, p.Partner)
	}
	for i, id := range l.Places { // a couple still living, as the world says
		if id > 0 && i < len(w.villagers) && w.villagers[i].shift.Partner > 0 && w.villagers[i].shift.Partner-1 < len(l.Places) {
			union(id, l.Places[w.villagers[i].shift.Partner-1])
		}
	}
	seen := map[int]bool{}
	for i := range l.People {
		p := &l.People[i]
		if seen[find(p.ID)] {
			continue
		}
		seen[find(p.ID)] = true
		id := w.newFamily()
		for j := range l.People {
			if find(l.People[j].ID) == find(p.ID) {
				l.People[j].Family, l.People[j].FamilySince = id, w.tick
				l.addMember(id, l.People[j].ID)
			}
		}
	}
	w.markDiedOut()
	// The biggest family, without news: a change from here is news at once.
	if counts := w.aliveCounts(); len(counts) > 0 {
		best, n := 0, 0
		unique := true
		for id, c := range counts {
			if c > n {
				best, n, unique = id, c, true
			} else if c == n {
				unique = false
			}
		}
		if unique {
			l.Biggest = best
		}
	}
	l.BiggestTick = w.tick - 10*DayTicks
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
		if me.Family == 0 && them.Family > 0 {
			me.Family, me.FamilySince = them.Family, w.tick
			w.lives.addMember(me.Family, me.ID)
			continue
		}
		if them.Family == 0 && me.Family > 0 {
			them.Family, them.FamilySince = me.Family, w.tick
			w.lives.addMember(them.Family, them.ID)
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
