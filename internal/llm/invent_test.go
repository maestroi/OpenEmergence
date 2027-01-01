package llm

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func idea(name string, tries int) sim.ChoiceView {
	v := sim.ChoiceView{Name: name, Slot: "invent", Last: "farmer", Options: []string{"try it", "let it go"},
		Idea: sim.IdeaView{Key: "rotation", Name: "crop rotation", Wonder: "beans between the grain would help", Tries: tries, Days: 30, Hours: 48, Food: 6}}
	if tries > 0 {
		v.Options = []string{"try again", "give up"}
	}
	return v
}

// After a failure some give up at once and some go on, and nobody for ever.
func TestStubInvents(t *testing.T) {
	s := NewStub(1)
	said := map[string]int{}
	for _, name := range []string{"Ana", "Ben", "Cleo", "Dag", "Eva", "Finn", "Gun", "Hugo", "Ida", "Jan", "Kai", "Lea"} {
		for tries := range 7 {
			c, err := s.Choose(idea(name, tries))
			if err != nil || c.Why == "" {
				t.Fatalf("%+v, %v", c, err)
			}
			if said[c.Do]++; tries == 6 && c.Do != "give up" {
				t.Errorf("%s goes on after 6 failures", name)
			}
		}
	}
	for _, do := range []string{"try it", "let it go", "try again", "give up"} {
		if said[do] == 0 {
			t.Errorf("nobody ever says %q: %v", do, said)
		}
	}
}

// The model is told what it costs, and an answer that is not on offer becomes
// the built-in one.
func TestModelInvents(t *testing.T) {
	reply, sent := "", ""
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		sent = string(b)
		json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": reply}}}})
	}))
	defer srv.Close()
	c := NewHTTP(srv.URL+"/v1", "m")
	reply = `{"do":"try again","why":"I know what went wrong"}`
	if got, err := c.Choose(idea("Ben", 1)); err != nil || got != (sim.Choice{Do: "try again", Why: "I know what went wrong", Source: "model"}) {
		t.Errorf("choice %+v, err %v", got, err)
	}
	for _, want := range []string{"beans between the grain", "failed, 1 time", "8 hours of work, 6 food", "try again, give up"} {
		if !strings.Contains(sent, want) {
			t.Errorf("the prompt does not say %q:\n%s", want, sent)
		}
	}
	reply = `{"do":"double the harvest","why":"I can"}`
	if got, err := c.Choose(idea("Ben", 1)); err != nil || got.Source != "fallback" || got.Do != "try again" && got.Do != "give up" {
		t.Errorf("choice %+v, err %v; want the built-in one", got, err)
	}
}
