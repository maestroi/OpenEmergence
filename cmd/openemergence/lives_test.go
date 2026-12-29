package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func askLife(t *testing.T, box *worldBox, query string) (out lifeJSON) {
	t.Helper()
	rec := httptest.NewRecorder()
	newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", t.TempDir(), nil, 1, nil, nil).ServeHTTP(rec, httptest.NewRequest("GET", "/api/life?"+query, nil))
	if rec.Code != 200 {
		t.Fatalf("%s: %d %s", query, rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLifePage(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for range 125 * sim.DayTicks {
		w.Tick()
	}
	box := newWorldBox(w)
	path := filepath.Join(t.TempDir(), "save.json")
	if err := writeSaveFile(path, w); err != nil {
		t.Fatal(err)
	}
	back, err := loadSaveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	again := newWorldBox(back)
	dead, longAgo, cards := 0, 0, 0
	for i, p := range w.Lives().People {
		q := "person=" + str(p.ID) + "&since=" + str(100*sim.DayTicks)
		if i%9 != 0 {
			q = "person=" + str(p.ID)
		}
		s := askLife(t, box, q)
		if i%9 == 0 && !reflect.DeepEqual(s, askLife(t, again, q)) {
			t.Errorf("%s: another story after a restart", p.Name)
		}
		if s.Person.Name != p.Name || len(s.Story) != len(p.Events)+1 {
			t.Fatalf("%+v for %+v", s, p)
		}
		for _, l := range s.Story {
			if l.When == "" || !strings.HasSuffix(l.Text, ".") || strings.Contains(l.Text, "  ") {
				t.Errorf("%s: %+v", p.Name, l)
			}
		}
		if !s.Person.Alive {
			if dead++; s.Person.Villager == nil {
				longAgo++
			}
			if !strings.HasPrefix(s.Person.End, "died of ") || s.Person.EndWhen == "" {
				t.Errorf("%s: %+v", p.Name, s.Person)
			}
		}
		if len(s.Away) > awayMost {
			t.Errorf("%d lines on the card", len(s.Away))
		}
		order := "person family village"
		for k, l := range s.Away {
			cards++
			if l.Tick <= 100*sim.DayTicks || k > 0 && strings.Index(order, l.About) < strings.Index(order, s.Away[k-1].About) {
				t.Errorf("%s: %+v", p.Name, s.Away)
			}
		}
		if len(askLife(t, box, "person="+str(p.ID)+"&since="+str(w.CurrentTick())).Away) != 0 {
			t.Errorf("%s: a card with nothing new", p.Name)
		}
	}
	if dead == 0 || longAgo == 0 || cards == 0 {
		t.Errorf("%d dead, %d without a grave, %d lines on cards", dead, longAgo, cards)
	}
	if s := askLife(t, box, "person=99999&since=0"); s.Person != nil || s.Village == "" {
		t.Errorf("somebody unknown: %+v", s)
	}
	if id := askLife(t, box, "").Village; id == askLife(t, newWorldBox(sim.NewWorld(1)), "").Village {
		t.Error("a village that starts again with the same seed has the name of the old one")
	}
	for _, bad := range []string{"person=x", "person=-1", "villager=a", "person=1&since=z"} {
		rec := httptest.NewRecorder()
		newHandler(w).ServeHTTP(rec, httptest.NewRequest("GET", "/api/life?"+bad, nil))
		if rec.Code != 400 {
			t.Errorf("%s: %d", bad, rec.Code)
		}
	}
}

func str(n int) string { b, _ := json.Marshal(n); return string(b) }

// A life story carries the person's family name and number, so the
// story opened from a family tree can be headed "Dina Neryn" with
// the family name as a button, as the living villager's panel is.
func TestLifeCarriesFamily(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	box := newWorldBox(w)
	names := map[int]string{}
	for _, f := range w.Families() {
		names[f.ID] = f.Name
	}
	checked := 0
	for _, p := range w.Lives().People {
		if p.Family == 0 || names[p.Family] == "" {
			continue
		}
		s := askLife(t, box, "person="+str(p.ID))
		if s.Person.FamilyID != p.Family || s.Person.FamilyName != names[p.Family] {
			t.Errorf("person %d: life says family %d %q, the book says %d %q", p.ID, s.Person.FamilyID, s.Person.FamilyName, p.Family, names[p.Family])
		}
		checked++
	}
	if checked == 0 {
		t.Error("no person with a family name was checked")
	}
}

// A person the book has forgotten still stands in their family's tree
// (as "somebody"), so /api/life must answer for them — a note that the
// book has forgotten them, with their family — instead of a null
// person that leaves the tree press silent. The book is pruned as
// forgetOld prunes it: every dead life dropped, the living kept.
func TestLifeForgottenTreePerson(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(1)
	w.SetRule("care", 0)       // from before long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	w.SetBrain(llm.NewStub(1))
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	// A dead person who stands in a family tree.
	var deadID int
	for _, p := range w.Lives().People {
		if _, dead := p.Death(); dead {
			deadID = p.ID
			break
		}
	}
	if deadID == 0 {
		t.Fatal("day 100 has nobody dead to forget")
	}
	doc := w.Snapshot()
	kept := doc.Lives.People[:0]
	for _, p := range doc.Lives.People {
		if p.ID != deadID {
			kept = append(kept, p)
		}
	}
	doc.Lives.People = kept
	path := filepath.Join(t.TempDir(), "forgotten.json")
	b, err := json.MarshalIndent(doc, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	back, err := loadSaveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	box := newWorldBox(back)
	if back.Lives().Find(deadID) != nil {
		t.Fatalf("person %d was not forgotten by the pruning", deadID)
	}
	s := askLife(t, box, "person="+str(deadID))
	if s.Person == nil {
		t.Fatalf("forgotten person %d: /api/life answered with no person", deadID)
	}
	if s.Person.Name != "somebody" || s.Person.Alive || !s.Person.Forgotten {
		t.Errorf("forgotten person: %+v, want somebody, not alive, forgotten", s.Person)
	}
	if s.Person.FamilyID == 0 || s.Person.FamilyName == "" {
		t.Errorf("forgotten person carries no family: %+v", s.Person)
	}
	found := false
	for _, l := range s.Story {
		if strings.Contains(l.Text, "forgotten") {
			found = true
		}
	}
	if !found {
		t.Errorf("forgotten person story does not say the book forgot them: %+v", s.Story)
	}
	if s := askLife(t, box, "person=99999"); s.Person != nil {
		t.Errorf("a person in no tree still answers with no person: %+v", s.Person)
	}
}

// A save from before the book says so, and what happens from then on is told.
func TestLifeFromBefore(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(5)
	w.SetRule("go_home", 0) // person 1 has news in days 41 to 50 only without it
	w.SetBrain(llm.NewStub(5))
	for range 40 * sim.DayTicks {
		w.Tick()
	}
	doc := w.Snapshot()
	doc.Lives = nil
	old, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	old.SetBrain(llm.NewStub(5))
	box := newWorldBox(old)
	s := askLife(t, box, "villager=2")
	if len(s.Story) != 1 || !strings.HasPrefix(s.Story[0].Text, "Nothing is known from before day 41") {
		t.Errorf("made up: %+v", s.Story)
	}
	for range 10 * sim.DayTicks {
		old.Tick()
	}
	if len(askLife(t, box, "person=1&since="+str(doc.Tick)).Away) == 0 {
		t.Error("nothing to tell after ten days")
	}
}

func TestAwayPicksWhatMatters(t *testing.T) {
	w := sim.NewWorld(3)
	l := w.Lives()
	l.People[0].Events = []sim.LifeEvent{
		{Tick: 1, Kind: sim.LifeSkill, What: "fisher", N: 1}, {Tick: 2, Kind: sim.LifeHome, What: "house"},
		{Tick: 3, Kind: sim.LifeCouple, Who: 2}, {Tick: 4, Kind: sim.LifeSkill, What: "farmer", N: 2},
		{Tick: 5, Kind: sim.LifeSkill, What: "fisher", N: 5}, {Tick: 6, Kind: sim.LifeHome, What: "stone house"},
		{Tick: 7, Kind: sim.LifeLost, Who: 2, What: "partner"},
	}
	l.People[1].Events = []sim.LifeEvent{{Tick: 3, Kind: sim.LifeCouple, Who: 1}, {Tick: 4, Kind: sim.LifeSkill, What: "fisher", N: 2}, {Tick: 7, Kind: sim.LifeDied, What: "starved", N: 30}}
	l.News = []sim.LifeEvent{{Tick: 7, Kind: sim.VillageLost, Who: 2, What: "fisher"}}
	got := teller{w, l}.away(&l.People[0], 0)
	var ticks []int
	for _, a := range got {
		ticks = append(ticks, a.Tick)
	}
	// four of the person without the least of it, the partner's skill, and the village's
	// worst: its hunger. The death is told once.
	if len(got) != 6 || !reflect.DeepEqual(ticks[:4], []int{3, 4, 5, 7}) || got[4].About != "family" || !strings.Contains(got[4].Text, "(partner)") || got[5].About != "village" || !strings.Contains(got[5].Text, "hunger") {
		t.Errorf("%+v", got)
	}
}

// A coupling is written down on both partners, with Who swapped
// and the phrasing picked per person, so the away news must tell
// it once — in the person's news (its family section includes the
// partner) and in the family news alike, whichever partner the
// list reaches first.
func TestAwayCoupleToldOnce(t *testing.T) {
	// Two relatives of the person (not the person and a partner:
	// that reciprocal event is already skipped), coupling each
	// other: both halves are in the family section.
	w := sim.NewWorld(1)
	l := w.Lives()
	l.People[0] = sim.Life{ID: 1, Name: "Ana", Start: sim.Founder}
	l.People[1] = sim.Life{ID: 2, Name: "Ben", Start: sim.Founder, Parents: []int{1},
		Events: []sim.LifeEvent{{Tick: 3, Kind: sim.LifeCouple, Who: 3}}}
	l.People[2] = sim.Life{ID: 3, Name: "Cid", Start: sim.Founder, Parents: []int{1},
		Events: []sim.LifeEvent{{Tick: 3, Kind: sim.LifeCouple, Who: 2}}}
	got := teller{w, l}.away(&l.People[0], 0)
	if len(got) != 1 || !strings.Contains(got[0].Text, "became a couple") && !strings.Contains(got[0].Text, "found a partner") {
		t.Errorf("the coupling is told %+v, want exactly one couple line", got)
	}
}

func TestFamilyAwayCoupleToldOnce(t *testing.T) {
	for _, members := range [][]int{{1, 2}, {2, 1}} {
		w := sim.NewWorld(1)
		l := w.Lives()
		l.People[0] = sim.Life{ID: 1, Name: "Ana", Start: sim.Founder,
			Events: []sim.LifeEvent{{Tick: 3, Kind: sim.LifeCouple, Who: 2}}}
		l.People[1] = sim.Life{ID: 2, Name: "Ben", Start: sim.Founder,
			Events: []sim.LifeEvent{{Tick: 3, Kind: sim.LifeCouple, Who: 1}}}
		l.Families = []sim.FamilyRecord{{ID: 7, Name: "Test", Members: members}}
		got := teller{w, l}.familyAway(7, sim.FamilyInfo{ID: 7, Name: "Test"}, 0)
		couples := 0
		for _, a := range got {
			if strings.Contains(a.Text, "became a couple") || strings.Contains(a.Text, "found a partner") {
				couples++
			}
		}
		if len(got) != 1 || couples != 1 {
			t.Errorf("members %v: the coupling is told %+v, want exactly one couple line", members, got)
		}
	}
}

// Every cause of death has its own words, also one this file does not know yet.
func TestDeathInWords(t *testing.T) {
	for cause, want := range map[string]string{
		"old age": "died of old age, 9 days old",
		"fire":    "died in a fire, 9 days old",
		"plague":  "died: plague, 9 days old",
		"unknown": "died before this was written down, 9 days old",
	} {
		if got := (teller{}).says(&sim.Life{ID: 1}, sim.LifeEvent{Kind: sim.LifeDied, N: 9, What: cause}); got != want {
			t.Errorf("%s: %q, want %q", cause, got, want)
		}
	}
}
