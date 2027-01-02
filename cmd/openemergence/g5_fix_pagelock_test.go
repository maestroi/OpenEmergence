package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// goal-5 fix (QA M9 gap 1): on a password-protected page the logged-out
// watcher's Pause/Play button must not flip to the paused label when the
// change is refused — the page renders pause, speed, rain and save disabled
// (title "log in to change") until an admin session exists, so a refused
// change never looks like it happened. Red until the page lock exists.

var pauseLockedRe = regexp.MustCompile(`id="pause"[^>]*disabled`)

func getPage(t *testing.T, srv *httptest.Server, cookie string) string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/classic", nil)
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func TestPageLocksControlsWhenLoggedOut(t *testing.T) {
	srv := newM4aServer(t, "hunter2")
	defer srv.Close()

	// 1. logged out: pause (and speed, rain, save) render disabled with the
	//    "log in to change" title.
	page := getPage(t, srv, "")
	if !pauseLockedRe.MatchString(page) {
		t.Fatalf("logged-out page does not render #pause disabled: %q", snippetAround(page, `id="pause"`))
	}
	for _, id := range []string{"speed", "rain", "save"} {
		re := regexp.MustCompile(`id="` + id + `"[^>]*disabled`)
		if !re.MatchString(page) {
			t.Fatalf("logged-out page does not render #%s disabled", id)
		}
	}
	if !strings.Contains(page, `title="log in to change"`) {
		t.Fatal("logged-out page lacks the \"log in to change\" title")
	}

	// 2. logged in with a session cookie: the controls are not disabled.
	resp := m4aDo(t, srv, http.MethodPost, "/api/admin/login", `{"password":"hunter2"}`, "")
	ck := resp.Header.Get("Set-Cookie")
	resp.Body.Close()
	if i := strings.Index(ck, ";"); i >= 0 {
		ck = ck[:i]
	}
	page = getPage(t, srv, ck)
	if pauseLockedRe.MatchString(page) {
		t.Fatal("logged-in page still renders #pause disabled")
	}
	if strings.Contains(page, "log in to change") {
		t.Fatal("logged-in page still carries the lock title")
	}
}

func TestPageUnlockedWithoutPassword(t *testing.T) {
	// No password: the page is fully usable, nothing disabled.
	srv := newM4aServer(t, "")
	defer srv.Close()
	page := getPage(t, srv, "")
	if pauseLockedRe.MatchString(page) {
		t.Fatal("page without a password renders #pause disabled")
	}
}

func snippetAround(s, needle string) string {
	i := strings.Index(s, needle)
	if i < 0 {
		return "<not found>"
	}
	lo := i - 40
	if lo < 0 {
		lo = 0
	}
	hi := i + 80
	if hi > len(s) {
		hi = len(s)
	}
	return s[lo:hi]
}
