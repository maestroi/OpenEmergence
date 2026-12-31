package sim

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Life stories: what happened to each person of the village that is worth telling
// later. The feed forgets after 50 lines and a grave goes after ten days; this
// stays, in the save.
//
// It only looks. keepLives runs when a tick is over and compares everybody with
// how they were a tick ago, so nothing in the world depends on it and the state
// hash does not know it.
//
// A person is a number that is never given twice. Not a name, which can come back,
// and not a place in the list of villagers, which goes to a child when the grave
// of its owner is cleared.

// keptDead is how many of the dead keep their story, the latest ones.
const keptDead = 4000

// keptNews is how much of what happened to the village as a whole is kept.
const keptNews = 500

// How a life in this book began.
const (
	Founder = "founder" // there when the village began
	Born    = "born"
	Came    = "came"  // the admin added it
	Known   = "known" // there when the book began, in a save from before it
)

// What can happen in a life, and to the village.
const (
	LifeGrown  = "grown"
	LifeSkill  = "skill"  // What: the job, N: the level
	LifeCouple = "couple" // Who
	LifeChild  = "child"  // Who
	LifeHome   = "home"   // What: the kind of house
	LifeLost   = "lost"   // Who, What: partner, parent, child or sibling
	LifeDied   = "died"   // What: the cause, N: the age in days, -1 when nobody ages

	VillageStage = "stage" // What: the new stage
	VillageHas   = "has"   // What: the first building of a kind
	VillageLost  = "lost"  // Who: the last one who knew the job What

	LifeIdea    = "idea"    // thought of writing things down
	LifeWrote   = "wrote"   // What: the subject of the book
	LifeLearned = "learned" // What: the subject, Who: the book's author
	LifePlan    = "plan"    // a plan of their own ended: N 1 reached, 0 given up; Who the other person (closer and near); What "trade:<job>:<level>", "teacher", "closer" or "near:<rel>"
)

// LifeEvent is one thing that happened. It is a short string in the save.
type LifeEvent struct {
	Tick int
	Kind string
	Who  int // the other person, a life-book ID
	N    int
	What string
	By   string // LifeLearned only: the book's author by name, kept when the author is gone from the book
}

func (e LifeEvent) MarshalText() ([]byte, error) {
	s := strings.TrimSpace(fmt.Sprintf("%d %s %d %d %s", e.Tick, e.Kind, e.Who, e.N, e.What))
	if e.By != "" {
		s += " | " + e.By
	}
	return []byte(s), nil
}

func (e *LifeEvent) UnmarshalText(b []byte) error {
	s := string(b)
	if i := strings.LastIndex(s, " | "); i >= 0 { // the author name, when there is one
		e.By = strings.TrimSpace(s[i+3:])
		s = s[:i]
	}
	p := strings.SplitN(s+" ", " ", 5)
	if len(p) == 5 {
		var err [3]error
		e.Tick, err[0] = strconv.Atoi(p[0])
		e.Who, err[1] = strconv.Atoi(p[2])
		e.N, err[2] = strconv.Atoi(p[3])
		if e.Kind, e.What = p[1], strings.TrimSpace(p[4]); err == [3]error{} {
			return nil
		}
	}
	return fmt.Errorf("life event %q", b)
}

// Life is the story of one person.
type Life struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Start       string   `json:"start"`
	Since       int      `json:"since"`                 // the tick of Start
	Parents     []int    `json:"parents,omitempty"`     // 0: not in this book, see Of
	Of          []string `json:"of,omitempty"`          // the parents' names, when one of them is not in it
	Partner     int      `json:"partner,omitempty"`     // now, or at its death
	Family      int      `json:"family,omitempty"`      // the number of its family name (families.go)
	FamilySince int      `json:"familySince,omitempty"` // the tick it took that name
	// Events, the oldest first. Nothing is ever changed in it, only added.
	Events []LifeEvent `json:"events,omitempty"`
}

// Death is how the life ended, false while it lasts.
func (l *Life) Death() (LifeEvent, bool) {
	// The last event, but for books from before lifeEnds left the dead alone.
	for i := len(l.Events) - 1; i >= 0; i-- {
		if l.Events[i].Kind == LifeDied {
			return l.Events[i], true
		}
	}
	return LifeEvent{}, false
}

// Lives is the book of the village.
type Lives struct {
	Village     string         `json:"village,omitempty"`     // tells this village from every other, also one of the same seed
	From        int            `json:"from,omitempty"`        // the tick the book begins; 0: with the village
	Next        int            `json:"next"`                  // the number of the next person
	Places      []int          `json:"places"`                // who has each place in the list of villagers
	People      []Life         `json:"people"`                // by number
	News        []LifeEvent    `json:"news,omitempty"`        // what happened to the village
	Found       []FoundEntry   `json:"found,omitempty"`       // the discoveries, earliest first (discoveries.go)
	Families    []FamilyRecord `json:"families,omitempty"`    // every family name ever used (families.go)
	Biggest     int            `json:"biggest,omitempty"`     // the family last told as the biggest
	BiggestTick int            `json:"biggestTick,omitempty"` // when that was told
}

// was is what keepLives knew about a place in the list a tick ago.
type was struct {
	gone, child bool // gone: dead, or nobody yet
	partner     int  // a person
	home        int  // the square of the house, -1 for none so far
	work        [8]int
}

// lifeWatch is what keepLives remembers between two ticks. It is not in the save:
// it can be read off the world.
type lifeWatch struct {
	was   []was
	stage int
	done  int             // finished buildings
	kinds map[string]bool // of them
}

// Lives is the book, for reading only.
func (w *World) Lives() *Lives { return &w.lives }

// Find is the life of a person, nil when the book doesn't have it (any more).
func (l *Lives) Find(id int) *Life {
	i, ok := slices.BinarySearchFunc(l.People, id, func(p Life, id int) int { return p.ID - id })
	if !ok {
		return nil
	}
	return &l.People[i]
}

// NameVillage gives the village the name that tells it from every other one,
// unless it has one.
func (w *World) NameVillage(id string) {
	if w.lives.Village == "" {
		w.lives.Village = id
	}
}

// copy is the book as it is now. The lists of events are shared, which is safe:
// they only grow, and whoever adds to the copy gets a list of its own.
func (l *Lives) copy() *Lives {
	c := *l
	c.Places, c.News, c.People, c.Found, c.Families = slices.Clone(l.Places), slices.Clone(l.News), slices.Clone(l.People), slices.Clone(l.Found), slices.Clone(l.Families)
	for i := range c.People {
		c.People[i].Events = slices.Clip(c.People[i].Events)
	}
	for i := range c.Families {
		c.Families[i].Members = slices.Clone(c.Families[i].Members)
		c.Families[i].Tree = slices.Clone(c.Families[i].Tree)
		for j := range c.Families[i].Tree {
			c.Families[i].Tree[j].Parents = slices.Clone(c.Families[i].Tree[j].Parents)
			c.Families[i].Tree[j].ParentNames = slices.Clone(c.Families[i].Tree[j].ParentNames)
			c.Families[i].Tree[j].Partners = slices.Clone(c.Families[i].Tree[j].Partners)
		}
	}
	return &c
}

// loadLives takes the book out of a save. A save from before there was one starts
// it with what the save says about those who are there.
func (w *World) loadLives(l *Lives) {
	if l == nil || l.Next == 0 {
		w.beginLives()
	} else {
		w.lives = *l.copy()
		if len(w.lives.Families) == 0 && len(w.lives.People) > 0 {
			w.seedFamiliesFromBook() // a book from before family names were kept
		} else if len(w.lives.Families) > 0 {
			w.lives.backfillTrees() // a save written before the tree was kept
		}
		w.watchLives()
		w.seedFound() // a book from before discoveries were kept: from its news
	}
	// The same save is the same village every time it is loaded.
	w.NameVillage(fmt.Sprintf("%016x", w.StateHash()))
}

// beginLives writes the first page.
func (w *World) beginLives() {
	w.lives = Lives{From: w.tick, Next: 1}
	l, start := &w.lives, Founder
	if w.tick > 0 {
		start = Known
	}
	for i := range w.villagers {
		l.Places = append(l.Places, 0)
		if !w.Gone(i) {
			l.Places[i] = l.Next
			l.People = append(l.People, Life{ID: l.Next, Name: w.villagers[i].Name, Start: start, Since: w.tick})
			l.Next++
		}
	}
	for i, id := range l.Places {
		if id == 0 {
			continue
		}
		v, p := &w.villagers[i], l.Find(id)
		w.setParents(p, i, false)
		p.Partner = w.partnerOf(i)
		if v.Dead {
			end := LifeEvent{Tick: w.tick, Kind: LifeDied, N: -1, What: "unknown"}
			for _, d := range w.deaths {
				if d.Name == v.Name && d.Tick >= v.bornTick && d.Cause != "unknown" {
					end.Tick, end.What = d.Tick, d.Cause
					if d.Age > 0 {
						end.N = d.Age
					}
				}
			}
			p.Events = append(p.Events, end)
		}
	}
	w.lives.BiggestTick = -1 << 30 // the first biggest family is news at once
	w.seedFamiliesFromVillagers()
	if w.tick > 0 { // a book beginning on a loaded old save: the families
		// were already as they were, so take the biggest as it stands
		// instead of announcing it at once
		w.seedBiggestBaseline()
	}
	w.watchLives()
	w.seedFound() // what already stands was found before the book began
}

// watchLives reads off the world how everybody is now. A place whose owner is not
// the one in the book has somebody new, whom the next tick will find.
func (w *World) watchLives() {
	w.watch = lifeWatch{stage: w.stage}
	w.watch.done, w.watch.kinds = w.finishedKinds()
	l := &w.lives
	l.Places = l.Places[:min(len(l.Places), len(w.villagers))]
	for i := range w.villagers {
		s := was{gone: true, home: -1}
		if i < len(l.Places) {
			if p := l.Find(l.Places[i]); p != nil && p.Name == w.villagers[i].Name {
				s = w.seenNow(i)
			}
		}
		w.watch.was = append(w.watch.was, s)
	}
}

func (w *World) seenNow(i int) was {
	v := &w.villagers[i]
	return was{gone: v.Dead, child: v.IsChild, partner: w.partnerOf(i), home: w.homeSquare(i), work: v.person.Work}
}

// partnerOf is the person villager i lives with as a couple, 0 for none.
func (w *World) partnerOf(i int) int {
	if p := w.villagers[i].shift.Partner; p > 0 && p <= len(w.lives.Places) {
		return w.lives.Places[p-1]
	}
	return 0
}

// homeSquare is where villager i's house stands. Not its place in the list of
// buildings, which changes when one of them is taken down.
func (w *World) homeSquare(i int) int {
	if h := w.villagers[i].Home; h >= 0 && h < len(w.buildings) {
		return w.buildings[h].Y*w.size + w.buildings[h].X
	}
	return -1
}

// setParents writes down whose child villager i is. By their names only at its
// birth, when they are both there: later a name may be somebody else's.
func (w *World) setParents(p *Life, i int, birth bool) {
	v := &w.villagers[i]
	var ids [2]int
	names, missing := [2]string{}, false
	for k := range ids {
		j := v.shift.Parents[k] - 1
		if j < 0 && birth && v.from[k] != "" {
			j = w.villagerByName(v.from[k])
		}
		if names[k] = v.from[k]; j >= 0 && j < len(w.lives.Places) {
			ids[k], names[k] = w.lives.Places[j], w.villagers[j].Name
		}
		missing = missing || ids[k] == 0 && names[k] != ""
	}
	if ids != [2]int{} {
		p.Parents = ids[:]
	}
	if missing {
		p.Of = names[:]
	}
}

func (w *World) finishedKinds() (n int, kinds map[string]bool) {
	kinds = map[string]bool{}
	for _, b := range w.buildings {
		if b.Done {
			n++
			kinds[b.Kind] = true
		}
	}
	return n, kinds
}

// keepLives closes a tick: it writes down what has changed. It returns the
// feed lines the families earned (a death of a family, a new biggest one),
// which endTick puts in the feed; the book itself never speaks.
func (w *World) keepLives() []Event {
	l := &w.lives
	if l.Next == 0 {
		w.beginLives()
		return nil
	}
	for len(w.watch.was) < len(w.villagers) {
		w.watch.was = append(w.watch.was, was{gone: true, home: -1})
	}
	for len(l.Places) < len(w.villagers) {
		l.Places = append(l.Places, 0)
	}
	add := func(id int, e LifeEvent) {
		if p := l.Find(id); p != nil {
			e.Tick = w.tick
			p.Events = append(p.Events, e)
		}
	}

	// The dead first: the partner of one may be a couple with somebody else by now.
	today := len(w.deaths)
	for today > 0 && w.deaths[today-1].Tick == w.tick {
		today--
	}
	for i := range w.villagers {
		s := &w.watch.was[i]
		if s.gone || !w.villagers[i].Dead {
			continue
		}
		s.gone = true
		w.lifeEnds(i, s.partner, today, add)
		today++ // both lists are in the order of the villagers
	}

	// Couples first: a child born in the same night takes the name its
	// parents have just agreed on.
	w.familyCouples()

	// Then who is new, so that everybody has a number.
	var born []int
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || !w.watch.was[i].gone {
			continue
		}
		p := Life{ID: l.Next, Name: v.Name, Start: Came, Since: w.tick}
		birth := v.IsChild && v.bornTick == w.tick
		if birth {
			p.Start = Born
		}
		w.setParents(&p, i, birth)
		// A child takes the name its parents have on the day of the birth;
		// anybody else who comes begins a family of their own.
		if birth {
			for _, pid := range p.Parents {
				if fp := l.Find(pid); fp != nil && fp.Family > 0 {
					p.Family = fp.Family
					break
				}
			}
		}
		if p.Family == 0 {
			p.Family = w.newFamily(w.tick)
		}
		p.FamilySince = w.tick
		l.Next++
		l.Places[i], l.People = p.ID, append(l.People, p)
		l.addMember(p.Family, p.ID)
		born = append(born, p.ID)
		w.watch.was[i] = w.seenNow(i)
	}

	for i := range w.villagers {
		v, s := &w.villagers[i], &w.watch.was[i]
		if v.Dead {
			continue
		}
		id := l.Places[i]
		if s.child && !v.IsChild {
			add(id, LifeEvent{Kind: LifeGrown})
		}
		s.child = v.IsChild
		if now := w.partnerOf(i); now != s.partner {
			if s.partner = now; now > 0 {
				add(id, LifeEvent{Kind: LifeCouple, Who: now})
			}
			if p := l.Find(id); p != nil {
				p.Partner = now
			}
		}
		if now := w.homeSquare(i); now >= 0 && now != s.home {
			if s.home = now; !v.IsChild { // a child goes where its parents go
				add(id, LifeEvent{Kind: LifeHome, What: w.buildings[v.Home].name()})
			}
		}
		if v.person.Work != s.work {
			w.learned(i, s.work, add)
			s.work = v.person.Work
		}
	}
	for _, id := range born { // last: two can become a couple, get a home and have a child in one night
		for _, parent := range l.Find(id).Parents {
			add(parent, LifeEvent{Kind: LifeChild, Who: id})
		}
	}
	news := w.familyNews()
	w.keepNews()
	if w.tick%DayTicks == 0 {
		l.forgetOld(keptDead)
	}
	return news
}

// lifeEnds writes down the death of villager i, for itself and for its family.
// d is its place in the list of deaths.
func (w *World) lifeEnds(i, partner, d int, add func(int, LifeEvent)) {
	l, v := &w.lives, &w.villagers[i]
	id := l.Places[i]
	end := LifeEvent{Kind: LifeDied, N: w.Age(i), What: "unknown"}
	if d < len(w.deaths) {
		end.What = w.deaths[d].Cause
	}
	add(id, end)
	me := l.Find(id)
	if me == nil {
		return
	}
	for j := range w.villagers {
		o := l.Find(l.Places[j])
		if o == nil || w.villagers[j].Dead {
			continue
		}
		if _, dead := o.Death(); dead {
			continue // a child born this tick has the place, and is not in the book yet
		}
		as := ""
		switch {
		case o.ID == partner:
			as = "partner"
		case slices.Contains(o.Parents, id):
			as = "parent"
		case slices.Contains(me.Parents, o.ID):
			as = "child"
		case Siblings(me, o):
			as = "sibling"
		default:
			continue
		}
		add(o.ID, LifeEvent{Kind: LifeLost, Who: id, What: as})
	}
	if !w.peopleOn() {
		return
	}
	for k, work := range v.person.Work { // as World.lost says it in the feed
		if w.level(work) >= skilled && !slices.ContainsFunc(w.villagers, func(o Villager) bool {
			return !o.Dead && w.level(o.person.Work[k]) >= skilled
		}) {
			e := LifeEvent{Tick: w.tick, Kind: VillageLost, Who: id, What: ShiftJobs[k]}
			l.News = slices.DeleteFunc(l.News, func(o LifeEvent) bool { // two died at once: the last of them
				return o.Tick == e.Tick && o.Kind == e.Kind && o.What == e.What
			})
			l.News = append(l.News, e)
		}
	}
}

// Siblings reports whether two people have a parent in common.
func Siblings(a, b *Life) bool {
	return a.ID != b.ID && slices.ContainsFunc(a.Parents, func(p int) bool { return p > 0 && slices.Contains(b.Parents, p) })
}

// learned writes down the levels that count: the first, the one from which
// somebody knows the job, and the last. Each once, also when an admin changes what
// a level takes.
func (w *World) learned(i int, before [8]int, add func(int, LifeEvent)) {
	id := w.lives.Places[i]
	for k, work := range w.villagers[i].person.Work {
		if work <= before[k] {
			continue
		}
		from, to := w.level(before[k]), w.level(work)
		for _, n := range []int{maxLevel, skilled, 1} {
			if from >= n || to < n {
				continue
			}
			p := w.lives.Find(id)
			if p != nil && !slices.ContainsFunc(p.Events, func(e LifeEvent) bool {
				return e.Kind == LifeSkill && e.What == ShiftJobs[k] && e.N >= n
			}) {
				add(id, LifeEvent{Kind: LifeSkill, What: ShiftJobs[k], N: n})
			}
			break
		}
	}
}

// keepNews writes down what is new in the village.
func (w *World) keepNews() {
	l := &w.lives
	if w.stage > w.watch.stage {
		e := LifeEvent{Tick: w.tick, Kind: VillageStage, What: stages[w.stage].name}
		l.News = append(l.News, e)
		if key, ok := discoveryKeyForNews(e); ok {
			w.recordFound(key, e.Tick)
		}
	}
	w.watch.stage = w.stage
	n := 0
	for i := range w.buildings {
		if w.buildings[i].Done {
			n++
		}
	}
	if n != w.watch.done {
		done, kinds := w.finishedKinds()
		for _, b := range w.buildings { // in their order, a map has none
			if b.Done && !w.watch.kinds[b.Kind] {
				w.watch.kinds[b.Kind] = true
				e := LifeEvent{Tick: w.tick, Kind: VillageHas, What: b.name()}
				l.News = append(l.News, e)
				if key, ok := discoveryKeyForNews(e); ok {
					w.recordFound(key, e.Tick)
				}
			}
		}
		w.watch.done, w.watch.kinds = done, kinds
	}
	if len(l.News) > keptNews {
		l.News = slices.Clone(l.News[len(l.News)-keptNews:])
	}
}

// forgetOld leaves out those who died first when the book has more than keep dead.
func (l *Lives) forgetOld(keep int) {
	if len(l.People) <= keep {
		return
	}
	var ends []int
	for i := range l.People {
		if e, dead := l.People[i].Death(); dead {
			ends = append(ends, e.Tick)
		}
	}
	if len(ends) <= keep {
		return
	}
	slices.Sort(ends)
	last := ends[len(ends)-keep] // whoever died before this
	l.People = slices.DeleteFunc(l.People, func(p Life) bool {
		e, dead := p.Death()
		return dead && e.Tick < last
	})
}

// SeasonOn is the season of a day in the past, Name "" when there was none.
func (w *World) SeasonOn(day int) Season {
	for k := len(w.seasons) - 1; k >= 0; k-- {
		if s := w.seasons[k]; s.Day <= day {
			if long := map[bool]int{true: 2 * seasonDays, false: seasonDays}[s.Name == "winter"]; day-s.Day >= long {
				break // the rule years was off that day
			}
			return Season{Name: s.Name, Day: day - s.Day + 1, Year: s.Year}
		}
	}
	return Season{}
}
