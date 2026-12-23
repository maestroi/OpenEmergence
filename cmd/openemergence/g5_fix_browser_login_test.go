package main

import (
	"strings"
	"testing"

	"openemergence"
)

// goal-5 fix (GOAL outcome 2 "Watchers can't touch it" + "How a person uses
// it"): the served page must carry a browser login for the admin panel — a
// password field, app.js calling POST /api/admin/login, and until logged in
// the admin controls show a needs-login state instead of failing silently
// (the [ux] password play found 0 password inputs, app.js never called
// /api/admin/login, and a watcher's clicks failed silently).

func readAppJS(t *testing.T) string {
	t.Helper()
	b, err := openemergence.Web.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestG5FixBrowserLoginPageHasPasswordField(t *testing.T) {
	page := readWorldPage(t)
	if !strings.Contains(page, `type="password"`) {
		t.Error("the served page carries no password field (type=\"password\")")
	}
	for _, id := range []string{"admin-login-password", "admin-login-do", "admin-login-note"} {
		if !strings.Contains(page, `id="`+id+`"`) {
			t.Errorf("the admin panel lacks the login control %s", id)
		}
	}
}

func TestG5FixBrowserLoginCallsLoginEndpoint(t *testing.T) {
	appjs := readAppJS(t)
	if !strings.Contains(appjs, "/api/admin/login") {
		t.Error("app.js never calls /api/admin/login")
	}
	if !strings.Contains(appjs, "needs login") {
		t.Error("app.js has no needs-login state message")
	}
}

func TestG5FixAdminControlsShowNeedsLoginOn401(t *testing.T) {
	appjs := readAppJS(t)
	if !strings.Contains(appjs, "401") {
		t.Error("app.js never handles a 401 from the admin endpoints")
	}
	page := readWorldPage(t)
	if !strings.Contains(page, "showAdminNeedsLogin") {
		t.Error("the page's admin controls never route a refused (401) action to the needs-login state")
	}
	if !strings.Contains(page, "401") {
		t.Error("the page never checks the 401 status of an admin action")
	}
}
