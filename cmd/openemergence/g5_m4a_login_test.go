package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// goal-5 M4a (GOAL outcome 2 "Watchers can't touch it"): with an admin
// password set, every mutating request — pause included — is refused 401
// without the login, a wrong password is refused, the right one sets a
// session cookie that is HttpOnly and SameSite, and the request works after
// login with the cookie. Watching (GET) stays open. Red until the login and
// session gate exist.

func newM4aServer(t *testing.T, password string) *httptest.Server {
	t.Helper()
	w := sim.NewWorld(1)
	box := newWorldBox(w)
	h := newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", "", nil, 1, nil, nil)
	h = newAdminAuth(password).wrap(h)
	return httptest.NewServer(h)
}

func m4aDo(t *testing.T, srv *httptest.Server, method, path, body, cookie string) *http.Response {
	t.Helper()
	var r *http.Response
	var err error
	if body != "" {
		r, err = http.Post(srv.URL+path, "application/json", strings.NewReader(body))
	} else {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		r, err = http.DefaultClient.Do(req)
	}
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestG5M4aLoginGate(t *testing.T) {
	srv := newM4aServer(t, "hunter2")
	defer srv.Close()

	// 1. mutating request without the login: refused 401 (pause included).
	resp := m4aDo(t, srv, http.MethodPost, "/api/pause", "", "")
	if resp.StatusCode != 401 {
		t.Fatalf("POST /api/pause without login answered %d, want 401", resp.StatusCode)
	}
	resp.Body.Close()

	// 2. wrong password: refused.
	resp = m4aDo(t, srv, http.MethodPost, "/api/admin/login", `{"password":"wrong"}`, "")
	if resp.StatusCode != 401 {
		t.Fatalf("wrong-password login answered %d, want 401", resp.StatusCode)
	}
	resp.Body.Close()

	// 3. right password: a session cookie, HttpOnly and SameSite.
	resp = m4aDo(t, srv, http.MethodPost, "/api/admin/login", `{"password":"hunter2"}`, "")
	ck := resp.Header.Get("Set-Cookie")
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("right-password login answered %d, want 200", resp.StatusCode)
	}
	if ck == "" {
		t.Fatal("right-password login set no session cookie")
	}
	if !strings.Contains(strings.ToLower(ck), "httponly") {
		t.Fatalf("session cookie is not HttpOnly: %q", ck)
	}
	if !strings.Contains(strings.ToLower(ck), "samesite") {
		t.Fatalf("session cookie is not SameSite: %q", ck)
	}

	// 4. the request works after login with the cookie.
	cookie := ck
	if i := strings.Index(cookie, ";"); i >= 0 {
		cookie = cookie[:i]
	}
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/pause", nil)
	req.Header.Set("Cookie", cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("POST /api/pause with session cookie answered %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()

	// 5. watching stays open: GET /api/state without any cookie.
	resp = m4aDo(t, srv, http.MethodGet, "/api/state", "", "")
	if resp.StatusCode != 200 {
		t.Fatalf("GET /api/state without login answered %d, want 200 (watching stays open)", resp.StatusCode)
	}
	resp.Body.Close()

	// 6. every other mutating route is gated too, not just pause.
	resp = m4aDo(t, srv, http.MethodPost, "/api/admin/storehouse", `{"kind":"food","amount":5}`, "")
	if resp.StatusCode != 401 {
		t.Fatalf("POST /api/admin/storehouse without login answered %d, want 401", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestG5M4aNoPasswordUnchanged(t *testing.T) {
	// No password set: the server stays fully usable without a login
	// (GOAL: the default serve without a password is fully usable).
	srv := newM4aServer(t, "")
	defer srv.Close()
	resp := m4aDo(t, srv, http.MethodPost, "/api/pause", "", "")
	if resp.StatusCode != 200 {
		t.Fatalf("POST /api/pause without a password set answered %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()
}
