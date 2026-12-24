package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
