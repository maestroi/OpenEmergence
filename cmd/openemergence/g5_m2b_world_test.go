package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// goal-5 M2b (GOAL "World"): the admin acts on the live village — the
// storehouse gains food/wood/stone/fish, a villager is added, a villager is
// fed and rain starts — stock rises, the count rises, rain shows, and every
// action logs an `admin:` feed line (GOAL "How a person uses it":
// `admin: added 20 food`). Red until the admin World API exists.

type m2bState struct {
	Village struct {
		Food  int `json:"food"`
		Wood  int `json:"wood"`
		Stone int `json:"stone"`
		Fish  int `json:"fish"`
	} `json:"village"`
	Villagers []villagerJSON `json:"villagers"`
	Feed      []string       `json:"feed"`
	Rain      bool           `json:"rain"`
}

func fetchM2bState(t *testing.T, srv *httptest.Server) m2bState {
	t.Helper()
	resp, err := http.Get(srv.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	body := new(bytes.Buffer)
	body.ReadFrom(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("GET /api/state answered %d: %s", resp.StatusCode, body.String())
	}
	var st m2bState
	if err := json.Unmarshal(body.Bytes(), &st); err != nil {
		t.Fatalf("GET /api/state: %v (%s)", err, body.String())
	}
	return st
}

func adminPost(t *testing.T, srv *httptest.Server, path, payload string) (int, string) {
	t.Helper()
	resp, err := http.Post(srv.URL+path, "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	body := new(bytes.Buffer)
	body.ReadFrom(resp.Body)
	resp.Body.Close()
	return resp.StatusCode, body.String()
}

func countAdmin(t *testing.T, st m2bState, sub string) int {
	t.Helper()
	n := 0
	for _, l := range st.Feed {
		if strings.HasPrefix(l, "admin:") && strings.Contains(l, sub) {
			n++
		}
	}
	return n
}

func TestG5M2bStorehouseAddsAndLogs(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	before := fetchM2bState(t, srv)
	code, body := adminPost(t, srv, "/api/admin/storehouse", `{"kind":"food","amount":20}`)
	if code != 200 {
		t.Fatalf("POST /api/admin/storehouse answered %d: %s", code, body)
	}
	after := fetchM2bState(t, srv)
	if after.Village.Food != before.Village.Food+20 {
		t.Errorf("storehouse food %d -> %d, want +20", before.Village.Food, after.Village.Food)
	}
	if countAdmin(t, after, "added 20 food") < 1 {
		t.Errorf("the feed lacks the `admin: added 20 food` line: %v", after.Feed)
	}
	// every kind lands on its own stock line
	for _, k := range []struct {
		kind string
		get  func(m2bState) int
	}{{"wood", func(s m2bState) int { return s.Village.Wood }}, {"stone", func(s m2bState) int { return s.Village.Stone }}, {"fish", func(s m2bState) int { return s.Village.Fish }}} {
		b := k.get(fetchM2bState(t, srv))
		code, body := adminPost(t, srv, "/api/admin/storehouse", fmt.Sprintf(`{"kind":%q,"amount":7}`, k.kind))
		if code != 200 {
			t.Fatalf("POST /api/admin/storehouse %s answered %d: %s", k.kind, code, body)
		}
		if g := k.get(fetchM2bState(t, srv)); g != b+7 {
			t.Errorf("storehouse %s %d -> %d, want +7", k.kind, b, g)
		}
	}
	// an unknown kind and a non-positive amount are refused
	if code, body := adminPost(t, srv, "/api/admin/storehouse", `{"kind":"gold","amount":5}`); code != 400 || !strings.Contains(body, "gold") {
		t.Errorf("unknown kind answered %d: %s (want 400 naming it)", code, body)
	}
	if code, body := adminPost(t, srv, "/api/admin/storehouse", `{"kind":"food","amount":0}`); code != 400 {
		t.Errorf("zero amount answered %d: %s (want 400)", code, body)
	}
}

func TestG5M2bVillagerAddAndFeed(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	before := fetchM2bState(t, srv)
	code, body := adminPost(t, srv, "/api/admin/villager", `{"action":"add"}`)
	if code != 200 {
		t.Fatalf("POST /api/admin/villager add answered %d: %s", code, body)
	}
	added := fetchM2bState(t, srv)
	if len(added.Villagers) != len(before.Villagers)+1 {
		t.Fatalf("villager count %d -> %d, want +1", len(before.Villagers), len(added.Villagers))
	}
	if countAdmin(t, added, "added a villager") < 1 {
		t.Errorf("the feed lacks the admin add line: %v", added.Feed)
	}

	h0 := before.Villagers[0].Hunger
	code, body = adminPost(t, srv, "/api/admin/villager", `{"action":"feed","id":0}`)
	if code != 200 {
		t.Fatalf("POST /api/admin/villager feed answered %d: %s", code, body)
	}
	fed := fetchM2bState(t, srv)
	want := h0 - sim.EatRelief
	if want < 0 {
		want = 0
	}
	if fed.Villagers[0].Hunger != want {
		t.Errorf("villager 0 hunger %d -> %d, want %d (EatRelief %d)", h0, fed.Villagers[0].Hunger, want, sim.EatRelief)
	}
	if countAdmin(t, fed, "fed ") < 1 {
		t.Errorf("the feed lacks the admin feed line: %v", fed.Feed)
	}
	// feeding must not spend the storehouse (the M2b check feeds right after
	// adding 20 food and still demands stock >= f0+20)
	if fed.Village.Food != added.Village.Food {
		t.Errorf("feeding changed the storehouse food %d -> %d", added.Village.Food, fed.Village.Food)
	}
	// an unknown id and an unknown action are refused
	if code, body := adminPost(t, srv, "/api/admin/villager", `{"action":"feed","id":9999}`); code != 400 {
		t.Errorf("unknown id answered %d: %s (want 400)", code, body)
	}
	if code, body := adminPost(t, srv, "/api/admin/villager", `{"action":"shrink"}`); code != 400 {
		t.Errorf("unknown action answered %d: %s (want 400)", code, body)
	}
}

func TestG5M2bRainLogs(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	if fetchM2bState(t, srv).Rain {
		t.Fatal("a fresh world already rains")
	}
	code, body := adminPost(t, srv, "/api/admin/rain", `{}`)
	if code != 200 {
		t.Fatalf("POST /api/admin/rain answered %d: %s", code, body)
	}
	st := fetchM2bState(t, srv)
	if !st.Rain {
		t.Error("rain does not show in /api/state after the admin rain")
	}
	if countAdmin(t, st, "rain") < 1 {
		t.Errorf("the feed lacks the admin rain line: %v", st.Feed)
	}
}
