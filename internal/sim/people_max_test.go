package sim

import "testing"

// TestPeopleMax: the rule people_max is the limit for births, up and down, and
// its default is the limit there always was.
func TestPeopleMax(t *testing.T) {
	births := func(people, limit int) int {
		w := preparedVillage(t, people)
		if limit != 0 {
			if err := w.SetRule("people_max", limit); err != nil {
				t.Fatal(err)
			}
		} else if w.peopleMax() != 60 {
			t.Fatalf("the limit of a new village is %d, want 60", w.peopleMax())
		}
		tickTo(w, 144)
		return w.Births()
	}
	for _, c := range []struct{ people, limit, want int }{
		{60, 0, 0}, {59, 0, 1}, {60, 61, 1}, {60, 100, 1}, {59, 59, 0}, {59, 20, 0},
	} {
		if got := births(c.people, c.limit); got != c.want {
			t.Errorf("%d people, limit %d: %d births, want %d", c.people, c.limit, got, c.want)
		}
	}
}
