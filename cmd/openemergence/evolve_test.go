package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// stoneWorld is ten days of seed 1, then made a stone village with a stone
// house, a big storehouse and work on a third building. It gives their places
// in the buildings list.
func stoneWorld(t *testing.T) (w *sim.World, house, store, work int) {
	t.Helper()
	doc := layoutWorld(t, 1).Snapshot()
	doc.Stage = 1
	houses := []int{}
	for i, b := range doc.Buildings {
		if b.Kind == "house" && b.Done {
			houses = append(houses, i)
		}
	}
	if len(houses) < 2 {
		t.Fatalf("only %d houses after ten days", len(houses))
	}
	doc.Buildings[0].Level, doc.Buildings[houses[0]].Level = 1, 1
	w, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"wood", "stone"} {
		if err := w.AdminAddStock(kind, 40); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.AdminUpgrade(houses[1]); err != nil {
		t.Fatal(err)
	}
	return w, houses[0], 0, houses[1]
}

func TestEvolveState(t *testing.T) {
	st := stateOf(layoutWorld(t, 1), nil)
	if s := st.Village.Stage; s == nil || s.Name != "wooden camp" || s.Next != "stone village" || len(s.Missing) == 0 {
		t.Errorf("after ten days the stage is %+v", s)
	}
	w, house, store, work := stoneWorld(t)
	st = stateOf(w, nil)
	if s := st.Village.Stage; s == nil || s.Name != "stone village" || s.Next != "" || len(s.Missing) > 0 {
		t.Errorf("the stage of a stone village is %+v", s)
	}
	for i, name := range map[int]string{house: "stone house", store: "big storehouse", work: "house"} {
		if b := st.Buildings[i]; b.Name != name || b.Gives == "" || b.Why == "" {
			t.Errorf("building %d is %+v, want a %s", i, b, name)
		}
	}
	b := st.Buildings[work]
	if b.Task != "upgrade" || !b.Done || !strings.Contains(b.Why, "stone house") {
		t.Errorf("a house that is upgraded: %+v", b)
	}
	site := slices.IndexFunc(st.Village.Sites, func(s siteJSON) bool { return s.X == b.X && s.Y == b.Y })
	if site < 0 || st.Village.Sites[site].Task != "upgrade" || !strings.Contains(st.Village.Sites[site].Need, "stone") {
		t.Errorf("the upgrade is not among the sites: %+v", st.Village.Sites)
	}
	w.SetRule("evolve", 0)
	if st = stateOf(w, nil); st.Village.Stage != nil {
		t.Error("a stage without the rule")
	}
}

func TestEvolveAdmin(t *testing.T) {
	w, _, store, work := stoneWorld(t)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	at := func(i int, action string) string {
		b := w.Buildings()[i]
		return fmt.Sprintf(`{"action":%q,"x":%d,"y":%d}`, action, b.X, b.Y)
	}
	if code, body := adminPost(t, srv, "/api/admin/building", at(work, "upgrade")); code != 400 || !strings.Contains(body, "already") {
		t.Errorf("upgrading it twice answers %d %s", code, body)
	}
	if code, body := adminPost(t, srv, "/api/admin/building", at(store, "upgrade")); code != 400 || !strings.Contains(body, "nothing better") {
		t.Errorf("upgrading a big storehouse answers %d %s", code, body)
	}
	if code, body := adminPost(t, srv, "/api/admin/building", `{"action":"upgrade","x":0,"y":0}`); code != 400 || !strings.Contains(body, "no building") {
		t.Errorf("upgrading nothing answers %d %s", code, body)
	}
	if code, _ := adminPost(t, srv, "/api/admin/building", at(store, "paint")); code != 400 {
		t.Errorf("an unknown action answers %d", code)
	}
	other := slices.IndexFunc(w.Buildings(), func(b sim.Building) bool { return b.Kind == "house" && b.Done && b.Level == 0 && b.Task == "" })
	if other < 0 {
		t.Skip("no third house")
	}
	if code, body := adminPost(t, srv, "/api/admin/building", at(other, "upgrade")); code != 200 {
		t.Fatalf("upgrading a house answers %d %s", code, body)
	}
	if !w.AdminTouched() || w.Buildings()[other].Task != "upgrade" {
		t.Errorf("no upgrade: %+v", w.Buildings()[other])
	}
	if feed := fetchM2bState(t, srv).Feed; !slices.ContainsFunc(feed, func(l string) bool { return strings.HasPrefix(l, "admin: ") && strings.Contains(l, "upgrade") }) {
		t.Errorf("the feed does not say it: %q", feed)
	}
}

func TestEvolvePage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available")
	}
	w, house, _, work := stoneWorld(t)
	st := stateOf(w, nil)
	st.Villagers = st.Villagers[:0]
	st.Feed = []string{"The wooden camp is now a stone village!", "A house has moved: 9 steps closer to the store."}
	dir, root := t.TempDir(), filepath.Join("..", "..")
	run := func(st stateJSON, size [2]string, taps ...string) (sum struct {
		Sprites map[string]int
		Texts   map[string]string
	}) {
		t.Helper()
		b, err := json.Marshal(st)
		if err != nil {
			t.Fatal(err)
		}
		state := filepath.Join(dir, "state.json")
		if err := os.WriteFile(state, b, 0o644); err != nil {
			t.Fatal(err)
		}
		args := append([]string{filepath.Join(root, "tools", "oe-mapshot"), filepath.Join(root, "web", "app.js"), state, "--width", size[0], "--height", size[1]}, taps...)
		out, err := exec.Command(node, args...).CombinedOutput()
		if err == nil {
			err = json.Unmarshal(out, &sum)
		}
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return sum
	}
	tap := func(i int) []string {
		return []string{"--tap", fmt.Sprint(st.Buildings[i].X*8 + 8), fmt.Sprint(st.Buildings[i].Y*8 + 8)}
	}
	for _, size := range [][2]string{{"1280", "800"}, {"390", "844"}} {
		sum := run(st, size, tap(house)...)
		if sum.Sprites["stone_house"] != 1 || sum.Sprites["big_storehouse"] != 1 || sum.Sprites["house"] == 0 || sum.Sprites["house_site"] != 0 {
			t.Errorf("%v: the map draws %v", size, sum.Sprites)
		}
		if got := sum.Texts["village-panel"]; !strings.Contains(got, "stone village") {
			t.Errorf("%v: the top bar reads %q", size, got)
		}
		want := "Stone house. " + st.Buildings[house].Gives + " " + st.Buildings[house].Why
		if got := sum.Texts["why"]; got != want {
			t.Errorf("%v: tapping a stone house shows %q, want %q", size, got, want)
		}
		if got := run(st, size, tap(work)...).Texts["why"]; !strings.Contains(got, "Built up to a stone house") {
			t.Errorf("%v: tapping a house that is upgraded shows %q", size, got)
		}
	}
	camp := stateOf(layoutWorld(t, 1), nil)
	got := run(camp, [2]string{"390", "844"}).Texts["village-panel"]
	for _, want := range append([]string{"wooden camp", "stone village"}, camp.Village.Stage.Missing...) {
		if !strings.Contains(got, want) {
			t.Errorf("the top bar reads %q, want %q in it", got, want)
		}
	}
}

func TestEvolveRunPrintsTheVillage(t *testing.T) {
	if got := eventLine(sim.Event{Villager: "village", Action: "village", Reason: "A house is now a stone house."}); got != "A house is now a stone house." {
		t.Errorf("the feed says %q", got)
	}
}

// The shipped rules file does not switch the rule on in an old world.
func TestEvolveOldSaveWithRulesFile(t *testing.T) {
	w := layoutWorld(t, 1)
	doc := w.Snapshot()
	doc.Rules = slices.DeleteFunc(doc.Rules, func(r sim.SaveRule) bool { return r.Name == "evolve" || r.Name == "rebuild" })
	old, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	w.Rules().Set("evolve", 0)
	for _, w := range []*sim.World{w, old} {
		w.SetBrain(llm.NewStub(1))
		if err := applyRulesFile(thrivingRules, w); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 10*sim.DayTicks; i++ {
			w.Tick()
		}
	}
	if old.Rule("evolve") != 0 || old.Rule("layout") != 1 || old.StateHash() != w.StateHash() {
		t.Errorf("after the rules file evolve is %d, layout %d, and the state %016x, want %016x", old.Rule("evolve"), old.Rule("layout"), old.StateHash(), w.StateHash())
	}
}
