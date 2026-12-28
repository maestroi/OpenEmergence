package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// The chat box shows everything, or only news such as births and deaths, and
// the villager list is one tab of the single panel on the right.
func TestChatFilter(t *testing.T) {
	all := mapshotRun(t, "g4-m3a.json")["feed"]
	news := mapshotRunArgs(t, "g4-m3a.json", "--click", "chatNews")["feed"]
	people := mapshotRunArgs(t, "g4-m3a.json", "--click", "chatPeople")["feed"]
	const birth = "have a child: Lio"
	if !strings.Contains(all, birth) || !strings.Contains(news, birth) || strings.Contains(people, birth) {
		t.Errorf("a birth belongs in all and news only\nall: %q\nnews: %q\nvillagers: %q", all, news, people)
	}
	if people != "" {
		t.Errorf("this feed holds no villager's line, got %q", people)
	}
	choice := `{"tick":0,"seed":1,"feed":["Mira: farmer (Fields are bare.) (model)","Ana and Tomas are a couple"],"villagers":[],"village":{}}`
	file := filepath.Join(t.TempDir(), "feed.json")
	if err := os.WriteFile(file, []byte(choice), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(chatLines(t, file, "chatPeople"), "\n"); !strings.Contains(got, "Mira") || strings.Contains(got, "couple") {
		t.Errorf("villagers' lines: %q", got)
	}
}

// chatLines is the chat after a click on one of its buttons.
func chatLines(t *testing.T, state, button string) []string {
	t.Helper()
	out, err := exec.Command("node", "../../tools/oe-mapshot", "../../web/app.js", state, "--click", button).Output()
	if err != nil {
		t.Fatal(err)
	}
	var sum struct{ Texts map[string]string }
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatal(err)
	}
	return strings.Split(sum.Texts["feed"], "\n")
}

// Family news — a family that died out and the biggest family — is
// village-wide news like deaths and finished buildings, not a
// villager's line: it belongs in All and News, not in People.
func TestChatFilterFamilyNews(t *testing.T) {
	file := filepath.Join(t.TempDir(), "feed.json")
	state := `{"tick":100,"day":0,"seed":1,"feed":["Rosa died: starved (stub)","The Talons have died out: Rosa was the last.","The Ashfords are now the biggest family.","Mira: chop (wood) (routine)"],"feed_ticks":[90,91,92,93],"villagers":[{"id":1,"name":"Mira","x":1,"y":1}],"village":{}}`
	if err := os.WriteFile(file, []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
	const diedOut = "The Talons have died out: Rosa was the last."
	const biggest = "The Ashfords are now the biggest family."
	all := strings.Join(chatLines(t, file, "chatAll"), "\n")
	news := strings.Join(chatLines(t, file, "chatNews"), "\n")
	people := strings.Join(chatLines(t, file, "chatPeople"), "\n")
	if !strings.Contains(all, diedOut) || !strings.Contains(all, biggest) {
		t.Errorf("All must show both family lines with their wording\nall: %q", all)
	}
	if !strings.Contains(news, diedOut) || !strings.Contains(news, biggest) {
		t.Errorf("News must show the died-out and biggest-family lines\nnews: %q", news)
	}
	if !strings.Contains(news, "Rosa died: starved") {
		t.Errorf("News must still show the death line\nnews: %q", news)
	}
	if strings.Contains(people, "have died out") || strings.Contains(people, "biggest family") {
		t.Errorf("People must not show village-wide family news\npeople: %q", people)
	}
	if !strings.Contains(people, "Mira") {
		t.Errorf("People must still show Mira's line\npeople: %q", people)
	}
}

// A died-out line keeps its colon in the browser feed, as it does in
// /api/state and the run log: the browser must not split it at the
// colon into a "who" and a text, the way it splits a death line.
func TestChatLineDiedOutKeepsColon(t *testing.T) {
	file := filepath.Join(t.TempDir(), "feed.json")
	state := `{"tick":100,"day":0,"seed":1,"feed":["The Talons have died out: Rosa was the last."],"feed_ticks":[91],"villagers":[],"village":{}}`
	if err := os.WriteFile(file, []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(chatLines(t, file, "chatAll"), "\n")
	if !strings.Contains(got, "The Talons have died out: Rosa was the last.") {
		t.Errorf("the died-out line lost its wording in the feed: %q", got)
	}
	if strings.Contains(got, "have died out Rosa") {
		t.Errorf("the died-out line was split at its colon: %q", got)
	}
}

// A line has its time and its reason but not its source, a repeat on one day
// counts up, and a line stands between two days.
func TestChatLine(t *testing.T) {
	file := filepath.Join(t.TempDir(), "feed.json")
	state := `{"tick":150,"day":1,"seed":1,"feed":["Mira: chop (wood) (routine)","Mira: chop (wood) (stub)","Mira: chop (wood) (model)","Mira plans: eat (a lot) now (model)"],
		"feed_ticks":[1,2,145,146],"villagers":[],"village":{}}`
	if err := os.WriteFile(file, []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
	want := "00:20Mira eat (a lot) now|00:10Mira wood|Day 2|00:20Mira wood ×2|Day 1" // newest first
	if got := strings.Join(chatLines(t, file, "chatAll"), "|"); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// Who lies within two squares of the own door sleeps inside, and a tap on the
// house lists them; the one further off doesn't.
func TestTapHouseListsSleepers(t *testing.T) {
	tiles := strings.TrimSuffix(strings.Repeat("0,", 32*32), ",")
	file := filepath.Join(t.TempDir(), "night.json")
	state := `{"tick":0,"seed":1,"time":"02:00","feed":[],"village":{},"tiles":[` + tiles + `],
		"buildings":[{"kind":"house","name":"house","x":10,"y":10,"done":true,"doors":[394,395],"why":"Here."}],
		"villagers":[{"id":0,"name":"Ana","x":11,"y":12,"action":"sleep","home":0},
			{"id":1,"name":"Bob","x":10,"y":16,"action":"sleep","home":0},
			{"id":2,"name":"Cas","x":10,"y":12,"action":"idle","home":0}]}`
	if err := os.WriteFile(file, []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("node", "../../tools/oe-mapshot", "../../web/app.js", file, "--tap", "88", "84").Output()
	if err != nil {
		t.Fatal(err)
	}
	var sum struct{ Texts map[string]string }
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatal(err)
	}
	if got := sum.Texts["why"]; got != "House. Here.Asleep inside:\nAna" {
		t.Errorf("the tapped house says %q", got)
	}
}

// The page needs the time of every feed line.
func TestFeedTicks(t *testing.T) {
	w := sim.NewWorld(1)
	w.LogAdmin("rain", "one day")
	if st := stateOf(w, nil); len(st.Feed) == 0 || len(st.Feed) != len(st.FeedTicks) {
		t.Errorf("%d lines, %d times", len(st.Feed), len(st.FeedTicks))
	}
}
