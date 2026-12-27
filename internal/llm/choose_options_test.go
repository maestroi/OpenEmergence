package llm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"openemergence/internal/sim"
)

// A choice carries the options as a schema, so that the server can hold the
// model to them; an answer off the list is still refused.
func TestChoiceSendsItsOptions(t *testing.T) {
	var req struct {
		Format struct {
			Type   string `json:"type"`
			Schema struct {
				Properties struct {
					Do struct {
						Enum []string `json:"enum"`
					} `json:"do"`
				} `json:"properties"`
			} `json:"schema"`
		} `json:"response_format"`
	}
	answer := "hauler"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		content, _ := json.Marshal(map[string]string{"do": answer, "why": "x"})
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": string(content)}}}})
	}))
	defer srv.Close()
	c := NewHTTP(srv.URL+"/v1", "m")
	v := sim.ChoiceView{Name: "Ada", Slot: "morning", Options: []string{"farmer", "hauler"}}
	if got, _ := c.Choose(v); got.Do != "hauler" || got.Source != "model" {
		t.Fatalf("answer on the list: %+v", got)
	}
	if req.Format.Type != "json_object" || !slices.Equal(req.Format.Schema.Properties.Do.Enum, v.Options) {
		t.Fatalf("response_format does not carry the options: %+v", req.Format)
	}
	answer = "haul"
	if got, _ := c.Choose(v); got.Source != "fallback" {
		t.Fatalf("answer off the list: %+v", got)
	}
}
