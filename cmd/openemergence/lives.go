package main

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"

	"openemergence/internal/sim"
)

// Life stories for the page. GET /api/life?person=ID or ?villager=PLACE is the
// story of one person and its family; with &since=TICK also what somebody who
// looked last at that tick has missed. Every line is made from an event in the book
// (sim/lives.go) with one of a few templates, always the same one for that event.

type lifeJSON struct {
	Village string      `json:"village"` // another one after the village was started again
	Tick    int         `json:"tick"`
	Person  *aboutJSON  `json:"person"` // null: nobody the book knows
	Story   []storyJSON `json:"story"`  // the oldest first
	Family  []kinJSON   `json:"family"` // the living first
	Away    []awayJSON  `json:"away,omitempty"`
}

type aboutJSON struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Since      int    `json:"since"` // with the name it tells whether a number still means the same person
	Alive      bool   `json:"alive"`
	Forgotten  bool   `json:"forgotten,omitempty"` // the book dropped them; only the tree still knows them
	Villager   *int   `json:"villager"`            // its id in /api/state, null when it is not there any more
	FamilyName string `json:"family_name,omitempty"`
	FamilyID   int    `json:"family_id,omitempty"`
	End        string `json:"end,omitempty"` // how it died: "died of old age, 112 days old"
	EndWhen    string `json:"end_when,omitempty"`
	EndTick    int    `json:"end_tick,omitempty"`
}

type storyJSON struct {
	Tick int    `json:"tick"`
	When string `json:"when"` // "Day 34, winter"; "" for what has no day
	Text string `json:"text"`
}

type kinJSON struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	As       string `json:"as"` // partner, child, sibling, parent; of one without any of these alive also grandchild, child of a sibling
	Alive    bool   `json:"alive"`
	Villager *int   `json:"villager"`
}

type awayJSON struct {
	About string `json:"about"` // person, family or village
	storyJSON
}

func registerLives(mux *http.ServeMux, box *worldBox, mu *sync.Mutex) {
	mux.HandleFunc("/api/life", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(rw, "GET only", http.StatusMethodNotAllowed)
			return
		}
		number := func(name string) (int, bool) {
			s := r.URL.Query().Get(name)
			n, err := strconv.Atoi(s)
			if s != "" && (err != nil || n < 0) {
				http.Error(rw, name+" must be a number", http.StatusBadRequest)
			}
			return n, s == "" || err == nil && n >= 0
		}
		person, ok1 := number("person")
		if !ok1 {
			return
		}
		villager, ok2 := number("villager")
		if !ok2 {
			return
		}
		since, ok3 := number("since")
		if !ok3 {
			return
		}
		if mu != nil {
			mu.Lock()
			defer mu.Unlock()
		}
		t := teller{w: box.get(), l: box.get().Lives()}
		if places := t.l.Places; person == 0 && r.URL.Query().Get("villager") != "" && villager < len(places) {
			person = places[villager]
		}
		out := lifeJSON{Village: t.l.Village, Tick: t.w.CurrentTick(), Story: []storyJSON{}, Family: []kinJSON{}}
		if p := t.l.Find(person); p != nil {
			about := t.about(p)
			out.Person, out.Story, out.Family = &about, t.story(p), t.family(p)
			if r.URL.Query().Get("since") != "" {
				out.Away = t.away(p, since)
			}
		} else if node, fam, ok := t.w.ForgottenPerson(person); ok {
			// The book has forgotten them, but their family's tree
			// still holds them: answer with what the tree knows,
			// instead of nobody, so pressing them in the tree says
			// so instead of doing nothing.
			about := aboutJSON{ID: node.ID, Name: "somebody", Since: node.Since, Alive: false, Forgotten: true,
				FamilyID: fam.ID, FamilyName: fam.Name, End: "died long ago"}
			out.Person = &about
			out.Story = t.forgottenStory(node)
		}
		writeJSON(rw, out)
	})
}

// teller puts the book into words.
type teller struct {
	w *sim.World
	l *sim.Lives
}

func (t teller) about(p *sim.Life) aboutJSON {
	a := aboutJSON{ID: p.ID, Name: p.Name, Since: p.Since, Alive: true, Villager: t.place(p.ID)}
	if p.Family > 0 {
		a.FamilyID = p.Family
		for _, f := range t.w.Families() {
			if f.ID == p.Family {
				a.FamilyName = f.Name
				break
			}
		}
	}
	if e, dead := p.Death(); dead {
		a.Alive, a.End, a.EndTick = false, t.says(p, e), e.Tick
		if e.What != "unknown" {
			a.EndWhen = t.when(e.Tick)
		}
	}
	return a
}

// place is the id a person has in /api/state, as long as it or its grave is there.
func (t teller) place(id int) *int {
	i := slices.Index(t.l.Places, id)
	if i < 0 || t.w.Gone(i) {
		return nil
	}
	return &i
}

func (t teller) name(id int) string {
	if p := t.l.Find(id); p != nil {
		return p.Name
	}
	return "somebody the village has forgotten"
}

func (t teller) when(tick int) string {
	day := tick / sim.DayTicks
	if s := t.w.SeasonOn(day); s.Name != "" {
		return fmt.Sprintf("Day %d, %s", day+1, s.Name)
	}
	return fmt.Sprintf("Day %d", day+1)
}

// pick is one of the ways to say something, the same every time for one event.
func pick(who, tick int, ways ...string) string {
	h := fnv.New32a()
	fmt.Fprintf(h, "%d %d %s", who, tick, ways[0])
	return ways[h.Sum32()%uint32(len(ways))]
}

// begins says how somebody came to the village, "" for who was there when the book
// began.
func (t teller) begins(p *sim.Life) string {
	switch p.Start {
	case sim.Founder:
		return pick(p.ID, p.Since, "was there when the village began", "was one of the first people of the village")
	case sim.Came:
		return pick(p.ID, p.Since, "came to live in the village", "joined the village")
	case sim.Born:
		if of := t.parents(p); of != "" {
			return pick(p.ID, p.Since, "was born, a child of ", "was born to ") + of
		}
		return "was born"
	}
	return ""
}

func (t teller) parents(p *sim.Life) string {
	var names []string
	for k := range 2 {
		if k < len(p.Parents) && p.Parents[k] > 0 {
			names = append(names, t.name(p.Parents[k]))
		} else if k < len(p.Of) && p.Of[k] != "" {
			names = append(names, p.Of[k])
		}
	}
	return strings.Join(names, " and ")
}

// bookAbout is how a book's subject reads, the same wording as the
// feed and the archive page: the work itself, never a job title.
func bookAbout(subject string) string {
	switch subject {
	case "farmer":
		return "farming"
	case "forager":
		return "foraging"
	case "fisher":
		return "fishing"
	case "woodcutter":
		return "woodcutting"
	case "quarrier":
		return "quarrying"
	case "builder":
		return "building"
	case "hauler":
		return "hauling"
	case "toolmaker":
		return "toolmaking"
	case "well":
		return "building a well"
	}
	return sim.InventionName(subject)
}

// planLevelWord is the word for a level in a job, as the panel says it.
func planLevelWord(n int) string {
	switch n {
	case 1:
		return "beginning"
	case 2:
		return "fair"
	case 3:
		return "good"
	case 4:
		return "very good"
	case 5:
		return "master"
	}
	return "higher"
}

// planInWords is what an ended plan of their own says in the life story:
// the same kind, the same other person and the same end the feed said.
func planInWords(t teller, p *sim.Life, e sim.LifeEvent) string {
	kind, rest, _ := strings.Cut(e.What, ":")
	switch kind {
	case "trade":
		job, level, _ := strings.Cut(rest, ":")
		if e.N == 1 {
			return pick(p.ID, e.Tick, "became a "+planLevelWord(mustAtoi(level))+" "+job+", as wanted",
				"was a "+planLevelWord(mustAtoi(level))+" "+job+" now, as wanted")
		}
		return pick(p.ID, e.Tick, "gave up getting better at "+job, "gave up becoming a "+planLevelWord(mustAtoi(level))+" "+job)
	case "teacher":
		if e.N == 1 {
			return pick(p.ID, e.Tick, "became the teacher, as wanted", "taught at the school, as wanted")
		}
		return "gave up becoming the teacher"
	case "closer":
		if e.N == 1 {
			return pick(p.ID, e.Tick, "became friends with "+t.name(e.Who)+", as wanted",
				"got closer to "+t.name(e.Who)+" and became friends, as wanted")
		}
		return "gave up getting closer to " + t.name(e.Who)
	case "near":
		if e.N == 1 {
			if rest != "" {
				return pick(p.ID, e.Tick, "moved to live near their "+rest+" "+t.name(e.Who)+", as wanted",
					"lived near their "+rest+" "+t.name(e.Who)+" now, as wanted")
			}
			return "moved to live near " + t.name(e.Who) + ", as wanted"
		}
		if rest != "" {
			return "gave up living near their " + rest + " " + t.name(e.Who)
		}
		return "gave up living near " + t.name(e.Who)
	}
	return e.Kind // a newer version's plan
}

func mustAtoi(s string) int { n, _ := strconv.Atoi(s); return n }

// says is what happened to p in words that go after its name.
func (t teller) says(p *sim.Life, e sim.LifeEvent) string {
	ways := func(w ...string) string { return pick(p.ID, e.Tick, w...) }
	switch e.Kind {
	case sim.LifeGrown:
		return ways("grew up and started to work", "was a child no longer and went to work")
	case sim.LifeSkill:
		switch {
		case e.N >= 5:
			return ways("became a master "+e.What, "reached the highest level as a "+e.What)
		case e.N >= 2:
			return ways("became a skilled "+e.What, "got good at the work of a "+e.What)
		}
		return ways("learned the work of a "+e.What, "learned to be a "+e.What)
	case sim.LifeCouple:
		return ways("became a couple with ", "found a partner: ") + t.name(e.Who)
	case sim.LifeChild:
		return ways("had a child: ", "became the parent of ") + t.name(e.Who)
	case sim.LifeHome:
		return ways("moved into a ", "got a new home: a ") + e.What
	case sim.LifeLost:
		return ways("lost their "+e.What+" ", "had to say goodbye to their "+e.What+" ") + t.name(e.Who)
	case sim.LifeIdea:
		return ways("thought of writing things down", "had the idea of writing things down")
	case sim.LifeInvented:
		if e.N > 1 {
			return ways("did not give up and found out about ", "failed first, then found out about ") + sim.InventionName(e.What)
		}
		return ways("had an idea that worked: ", "found out about ") + sim.InventionName(e.What)
	case sim.LifeWrote:
		return ways("wrote a book about ", "put into a book: ") + bookAbout(e.What)
	case sim.LifeLearned:
		what := "how to build a well"
		if name := sim.InventionName(e.What); name != e.What {
			what = "about " + name
		} else if e.What != "well" {
			what = "the work of a " + e.What
		}
		author := e.By
		if author == "" { // a story written before the author's name was kept
			author = t.name(e.Who)
		}
		return "learned " + what + " from " + author + "'s book"
	case sim.LifePlan:
		return planInWords(t, p, e)
	case sim.LifeDied:
		how, known := map[string]string{"old age": "died of old age", "starved": "died of hunger", "exhausted": "died of exhaustion", "fire": "died in a fire"}[e.What]
		if !known {
			how = "died: " + e.What // a cause that came later
		}
		if e.N >= 0 {
			how += fmt.Sprintf(", %d days old", e.N)
		}
		return how
	}
	return e.Kind // a newer version's
}

// news is what happened to the village, as a sentence.
func (t teller) news(e sim.LifeEvent) string {
	switch e.Kind {
	case sim.VillageStage:
		return pick(0, e.Tick, "The village became a ", "The village has grown into a ") + e.What + "."
	case sim.VillageHas:
		return pick(0, e.Tick, "The first "+e.What+" was finished.", "The village got its first "+e.What+".")
	case sim.VillageLost:
		return pick(e.Who, e.Tick, "The village lost its last skilled "+e.What+", "+t.name(e.Who)+".",
			"With "+t.name(e.Who)+" the last skilled "+e.What+" of the village died.")
	}
	return e.Kind + "."
}

func (t teller) line(tick int, text string) storyJSON {
	return storyJSON{Tick: tick, When: t.when(tick), Text: text}
}

func sentence(s string) string { return strings.ToUpper(s[:1]) + s[1:] + "." }

// forgottenStory is what the tree still knows of a person the book
// has forgotten: that the book has forgotten them, and whose child
// the tree still says they were.
func (t teller) forgottenStory(n sim.TreePerson) []storyJSON {
	out := []storyJSON{t.line(n.Since, "The book of lives has forgotten this person.")}
	var names []string
	for i, pid := range n.Parents {
		switch {
		case pid > 0:
			if p := t.l.Find(pid); p != nil {
				names = append(names, p.Name)
			} else {
				names = append(names, "somebody")
			}
		case i < len(n.ParentNames) && n.ParentNames[i] != "":
			names = append(names, n.ParentNames[i])
		default:
			names = append(names, "somebody")
		}
	}
	if len(names) > 0 {
		out = append(out, t.line(n.Since, "The tree still knows they were a child of "+strings.Join(names, " and ")+"."))
	}
	return out
}

func (t teller) story(p *sim.Life) []storyJSON {
	out := []storyJSON{}
	out = append(out, t.line(p.Since, sentence(t.begins(p))))
	for _, e := range p.Events {
		out = append(out, t.line(e.Tick, sentence(t.says(p, e))))
	}
	return out
}

// family lists the relatives of p, the living first. When none of the close ones
// lives, the next generation is there too, so that there is somebody to follow.
func (t teller) family(p *sim.Life) []kinJSON {
	out := []kinJSON{}
	seen := map[int]bool{p.ID: true}
	living := false
	add := func(id int, as string) {
		o := t.l.Find(id)
		if o == nil || seen[id] {
			return
		}
		seen[id] = true
		_, dead := o.Death()
		living = living || !dead
		out = append(out, kinJSON{ID: id, Name: o.Name, As: as, Alive: !dead, Villager: t.place(id)})
	}
	add(p.Partner, "partner")
	for _, e := range p.Events {
		if e.Kind == sim.LifeCouple || e.Kind == sim.LifeLost && e.What == "partner" {
			add(e.Who, "partner")
		}
	}
	childOf := func(o *sim.Life, id int) bool { return slices.Contains(o.Parents, id) }
	for i := range t.l.People {
		if o := &t.l.People[i]; childOf(o, p.ID) {
			add(o.ID, "child")
		}
	}
	for i := range t.l.People {
		if o := &t.l.People[i]; sim.Siblings(p, o) {
			add(o.ID, "sibling")
		}
	}
	for _, id := range p.Parents {
		add(id, "parent")
	}
	if !living {
		for _, k := range slices.Clone(out) {
			as := map[string]string{"child": "grandchild", "sibling": "child of a sibling"}[k.As]
			for i := range t.l.People {
				if o := &t.l.People[i]; as != "" && childOf(o, k.ID) {
					if _, dead := o.Death(); !dead {
						add(o.ID, as)
					}
				}
			}
		}
	}
	rank := []string{"child", "partner", "sibling", "grandchild", "child of a sibling", "parent"}
	slices.SortStableFunc(out, func(a, b kinJSON) int {
		if a.Alive != b.Alive {
			return map[bool]int{true: -1, false: 1}[a.Alive]
		}
		return slices.Index(rank, a.As) - slices.Index(rank, b.As)
	})
	return out
}

// What of all that happened matters most to somebody who was away.
func weight(e sim.LifeEvent) int {
	switch e.Kind {
	case sim.LifeDied:
		return 100
	case sim.LifeLost:
		return map[string]int{"partner": 90, "child": 85, "parent": 60, "sibling": 45}[e.What]
	case sim.LifeCouple:
		return 80
	case sim.LifeChild:
		return 75
	case sim.LifeSkill:
		return 30 + 8*e.N
	case sim.LifeGrown:
		return 55
	case sim.LifeHome:
		return 40
	case sim.LifePlan:
		return 50
	case sim.LifeInvented:
		return 85
	}
	return 0
}

const awayMost = 6 // lines on the card

type missed struct {
	weight int
	line   storyJSON
}

// away is what happened after the tick since: to p, then to its family, then to
// the village. Empty when nothing did.
func (t teller) away(p *sim.Life, since int) []awayJSON {
	var mine, family, village []missed
	told := map[string]bool{} // a birth, a death or a new home belongs to more than one person
	// A coupling is written down on both partners, Who swapped, so
	// its key is the pair unordered: either half tells the one event.
	key := func(subject int, e sim.LifeEvent) string {
		if e.Kind == sim.LifeCouple {
			a, b := subject, e.Who
			if b < a {
				a, b = b, a
			}
			return fmt.Sprintf("%s %d %d", e.Kind, a, b)
		}
		if e.Kind == sim.LifeHome {
			return fmt.Sprintf("%s on %d", e.Kind, e.Tick)
		}
		if e.Kind == sim.LifePlan {
			return fmt.Sprintf("%s %d %d", e.Kind, e.Who, e.Tick)
		}
		return fmt.Sprintf("%s %d", e.Kind, e.Who)
	}
	for _, e := range p.Events {
		if e.Tick <= since {
			continue
		}
		told[key(p.ID, e)] = e.Kind != sim.LifeSkill && e.Kind != sim.LifeGrown && e.Kind != sim.LifePlan
		if e.Kind == sim.LifeLost {
			told[fmt.Sprintf("death of %d", e.Who)] = true
		}
		mine = append(mine, missed{weight(e), t.line(e.Tick, p.Name+" "+t.says(p, e)+".")})
	}
	for _, k := range t.family(p) {
		o := t.l.Find(k.ID)
		say := func(weight, tick int, what string) {
			family = append(family, missed{weight, t.line(tick, fmt.Sprintf("%s (%s) %s.", o.Name, k.As, what))})
		}
		if o.Since > since && o.Start == sim.Born && !told[fmt.Sprintf("%s %d", sim.LifeChild, o.ID)] {
			say(65, o.Since, t.begins(o))
		}
		for _, e := range o.Events {
			if e.Tick <= since || e.Who == p.ID || told[key(o.ID, e)] || e.Kind == sim.LifeLost ||
				e.Kind == sim.LifeDied && told[fmt.Sprintf("death of %d", o.ID)] {
				continue
			}
			if e.Kind == sim.LifeChild || e.Kind == sim.LifeHome || e.Kind == sim.LifeCouple {
				told[key(o.ID, e)] = true
			}
			say(weight(e), e.Tick, t.says(o, e))
		}
	}
	for _, e := range t.l.News {
		if e.Tick > since {
			village = append(village, missed{map[string]int{sim.VillageStage: 90, sim.VillageLost: 80, sim.VillageHas: 40}[e.Kind], t.line(e.Tick, t.news(e))})
		}
	}
	village = append(village, t.counts(since)...)
	if len(mine)+len(family)+len(village) == 0 {
		return nil
	}

	out := []awayJSON{}
	take := func(about string, from []missed, most int) {
		slices.SortStableFunc(from, func(a, b missed) int { return cmp.Or(b.weight-a.weight, b.line.Tick-a.line.Tick) })
		from = from[:min(len(from), most)]
		slices.SortStableFunc(from, func(a, b missed) int { return a.line.Tick - b.line.Tick })
		for _, m := range from {
			out = append(out, awayJSON{about, m.line})
		}
	}
	// a place for each of the others, when they have something
	take("person", mine, awayMost-min(1, len(family))-min(1, len(village)))
	take("family", family, awayMost-len(out)-min(1, len(village)))
	take("village", village, awayMost-len(out))
	return out
}

// familyInfo is one family by number, from the book.
func (t teller) familyInfo(id int) (sim.FamilyInfo, bool) {
	for _, f := range t.w.Families() {
		if f.ID == id {
			return f, true
		}
	}
	return sim.FamilyInfo{}, false
}

func familyPluralName(name string) string {
	if strings.HasSuffix(name, "s") {
		return name + "es"
	}
	return name + "s"
}

// familyAway is what happened to one family since the tick since: its
// people born, becoming couples, growing up, dying, and the family
// itself dying out. Everybody who ever carried the name counts, even
// a person who later took another name in a new couple; a forgotten
// person still counts for the day the family died out, which the
// record keeps. At most awayMost lines, the heaviest first, then in
// the order they happened.
func (t teller) familyAway(id int, info sim.FamilyInfo, since int) []awayJSON {
	var items []missed
	told := map[string]bool{}
	// As in away(): a coupling is written down on both partners,
	// Who swapped, so its key is the pair unordered.
	key := func(subject int, e sim.LifeEvent) string {
		if e.Kind == sim.LifeCouple {
			a, b := subject, e.Who
			if b < a {
				a, b = b, a
			}
			return fmt.Sprintf("%s %d %d", e.Kind, a, b)
		}
		if e.Kind == sim.LifeHome {
			return fmt.Sprintf("%s on %d", e.Kind, e.Tick)
		}
		if e.Kind == sim.LifePlan {
			return fmt.Sprintf("%s %d %d", e.Kind, e.Who, e.Tick)
		}
		return fmt.Sprintf("%s %d", e.Kind, e.Who)
	}
	for _, memberID := range t.familyMembers(id) {
		p := t.l.Find(memberID)
		if p == nil {
			continue
		}
		if p.Since > since {
			switch p.Start {
			case sim.Born:
				items = append(items, missed{65, t.line(p.Since, p.Name+" "+t.begins(p)+".")})
			case sim.Came:
				items = append(items, missed{30, t.line(p.Since, p.Name+" "+t.begins(p)+".")})
			}
		}
		for _, e := range p.Events {
			if e.Tick <= since || e.Kind == sim.LifeLost || told[key(p.ID, e)] {
				continue
			}
			if e.Kind == sim.LifeChild || e.Kind == sim.LifeHome || e.Kind == sim.LifeCouple {
				told[key(p.ID, e)] = true
			}
			items = append(items, missed{weight(e), t.line(e.Tick, p.Name+" "+t.says(p, e)+".")})
		}
	}
	if info.DiedOut && info.LastTick > since {
		items = append(items, missed{110, t.line(info.LastTick, fmt.Sprintf("The %s have died out: %s was the last.", familyPluralName(info.Name), info.LastName))})
	}
	if len(items) == 0 {
		return nil
	}
	slices.SortStableFunc(items, func(a, b missed) int { return cmp.Or(b.weight-a.weight, b.line.Tick-a.line.Tick) })
	items = items[:min(len(items), awayMost)]
	slices.SortStableFunc(items, func(a, b missed) int { return a.line.Tick - b.line.Tick })
	out := make([]awayJSON, 0, len(items))
	for _, m := range items {
		out = append(out, awayJSON{"family", m.line})
	}
	return out
}

// familyMembers is everybody who ever carried family id, from the
// family's own record — not only the people the book still has.
func (t teller) familyMembers(id int) []int {
	for i := range t.l.Families {
		if t.l.Families[i].ID == id {
			return t.l.Families[i].Members
		}
	}
	return nil
}

// counts is how many were born and died since then, and what is left of them.
func (t teller) counts(since int) (out []missed) {
	born, died, hungry := 0, 0, 0
	for i := range t.l.People {
		p := &t.l.People[i]
		if p.Start == sim.Born && p.Since > since {
			born++
		}
		if e, dead := p.Death(); dead && e.Tick > since {
			if died++; e.What == "starved" {
				hungry++
			}
		}
	}
	now, count := t.w.CurrentTick(), func(n int, one, many string) string {
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %s", n, many)
	}
	say := func(weight int, text string) { // a sum has no day of its own
		out = append(out, missed{weight, storyJSON{Tick: now, Text: text}})
	}
	alive := t.w.Survivors()
	if hungry > 0 {
		say(85, count(hungry, "person", "people")+" of the village died of hunger.")
	}
	if born+died > 0 {
		say(20, fmt.Sprintf("%s born and %s in the village.", count(born, "child was", "children were"), count(died, "person died", "people died")))
		if alive == 0 {
			say(95, "Nobody is left in the village.")
		} else {
			say(10, count(alive, "person lives", "people live")+" in the village now.")
		}
	}
	return out
}
