// goal-5 fix (GOAL.md L10 "Brain"): the admin panel's Brain section must
// carry the live stub<->model switches (whole village and the selected
// villager) and the live model numbers, not the stale note that claimed the
// village "runs on the built-in stub brain" and that switching "arrives with
// the brain milestone" while /api/admin/brain already switches. The served
// page is the embedded web/index.html, so this reads the same bytes serve
// hands out.
package openemergence

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

func brainSectionHTML(t *testing.T) string {
	t.Helper()
	raw, err := fs.ReadFile(Web, "web/index.html")
	if err != nil {
		t.Fatalf("embedded page not readable: %v", err)
	}
	m := regexp.MustCompile(`(?s)id="admin-brain".*?</section>`).FindString(string(raw))
	if m == "" {
		t.Fatal("no <section id=\"admin-brain\"> in the served page")
	}
	return m
}

func TestBrainSectionHasLiveSwitchesAndNumbers(t *testing.T) {
	s := brainSectionHTML(t)
	// The item's own gate: controls exist and the stale note is gone.
	if !regexp.MustCompile(`<(button|select|input)`).MatchString(s) {
		t.Errorf("Brain section has no <button|select|input> control")
	}
	for _, stale := range []string{"arrives with the brain milestone", "runs on the built-in stub brain"} {
		if strings.Contains(s, stale) {
			t.Errorf("stale note %q still in the Brain section", stale)
		}
	}
	// GOAL.md L10: village switch, one-villager switch, and the four numbers.
	for _, id := range []string{
		`admin-brain-village`,  // whole-village stub<->model control
		`admin-brain-villager`, // selected-villager control
		`admin-brain-model`,    // model name
		`admin-brain-avg`,      // average reply time
		`admin-brain-failures`, // failures
		`admin-brain-prompt`,   // what the selected villager was told
		`admin-brain-answer`,   // and answered
	} {
		if !strings.Contains(s, `id="`+id+`"`) && !strings.Contains(s, `id="`+id+`-`) {
			t.Errorf("Brain section lacks the %s control/display", id)
		}
	}
}
