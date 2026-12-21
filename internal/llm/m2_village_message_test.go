package llm

// M2 (GOAL "Jobs"/"What the model is told", PLAN §Rulings 2026-12-21): the
// model's user message carries the village state — stock, open sites and what
// they still need, population, the sleeping-outside count and the job counts.
// Pinned against an httptest fake server only (GOAL constraint: tests never
// call a real model); expected values are the crafted view's own, GOAL's list.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// capturePlanFake answers every plan ask with a valid 3-step plan and records
// the request body.
func capturePlanFake(t *testing.T) (*httptest.Server, *string) {
	t.Helper()
	body := new(string)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*body = string(b)
		resp := map[string]any{"choices": []map[string]any{{"message": map[string]string{
			"content": `{"goal":"stock up","steps":[{"action":"gather","why":"hungry"},{"action":"gather","why":"hungry"},{"action":"gather","why":"hungry"}]}`,
		}}}}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	return srv, body
}

// userMessageOf extracts the user message's content from a request body.
func userMessageOf(t *testing.T, body string) string {
	t.Helper()
	var req struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatalf("request body is not JSON: %v", err)
	}
	for _, m := range req.Messages {
		if m.Role == "user" {
			return m.Content
		}
	}
	t.Fatal("the request carries no user message")
	return ""
}

func TestVillageStateInUserMessage(t *testing.T) {
	srv, body := capturePlanFake(t)
	c := NewHTTP(srv.URL+"/v1", "fake-model")
	v := sim.VillagerView{
		Name: "Mira", Personality: "loves berries", Hunger: 40, Energy: 60, Health: 90,
		Villagers: 21, VillageFood: 34, VillageWood: 12, VillageStone: 5, VillageFish: 3,
		SleepingOutside: 4, OpenSites: 1, SiteNeedWood: 3, SiteNeedStone: 2, SiteReady: false,
		Jobs: map[string]int{"woodcutter": 2, "quarrier": 1, "fisher": 5, "farmer": 3, "builder": 2, "hauler": 1, "none": 7},
	}
	if _, err := c.Plan(v); err != nil {
		t.Fatalf("Plan: %v", err)
	}
	msg := userMessageOf(t, *body)
	for _, want := range []string{
		"food 34", "wood 12", "stone 5", "fish 3", // the stock
		"Population 21", "sleeping outside: 4", // population + the outside count
		"wood 3, stone 2",                                                                       // what the open site still needs
		"woodcutter 2", "quarrier 1", "fisher 5", "farmer 3", "builder 2", "hauler 1", "none 7", // job counts
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("the user message lacks %q:\n%s", want, msg)
		}
	}
}

// TestVillageStateNoSitesMessage pins the no-site branch: the model is told
// there are no open sites rather than a phantom need.
func TestVillageStateNoSitesMessage(t *testing.T) {
	srv, body := capturePlanFake(t)
	c := NewHTTP(srv.URL+"/v1", "fake-model")
	v := sim.VillagerView{
		Name: "Ana", Hunger: 40, Energy: 60, Health: 90,
		Villagers: 20, VillageFood: 8, VillageWood: 10, VillageStone: 0, VillageFish: 0,
		SleepingOutside: 20, OpenSites: 0,
		Jobs: map[string]int{"none": 20},
	}
	if _, err := c.Plan(v); err != nil {
		t.Fatalf("Plan: %v", err)
	}
	msg := userMessageOf(t, *body)
	if !strings.Contains(msg, "No open construction sites") {
		t.Errorf("the user message must say there are no open sites:\n%s", msg)
	}
}
