package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// goal-5 M4b (GOAL outcome 2 "Watchers can't touch it" + PLAN Auth contract):
// repeated wrong passwords slow the login down (429); a serve bound to a
// non-loopback address without a password serves the watching page only —
// every mutating request refused 403; the default loopback serve without a
// password stays fully usable. Red until the slowdown and the watch-only
// fallback exist.

func newM4bServer(t *testing.T, password, addr string) *httptest.Server {
	t.Helper()
	w := sim.NewWorld(1)
	box := newWorldBox(w)
	h := newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", "", nil, 1, nil, nil)
	// serve's wiring: watch-only when there is no password on a non-loopback
	// address, then the login gate (nil without a password).
	if password == "" && !isLoopbackAddr(addr) {
		h = watchOnlyWrap(h)
	}
	h = newAdminAuth(password).wrap(h)
	return httptest.NewServer(h)
}

func m4bDo(t *testing.T, srv *httptest.Server, method, path, body string) int {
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
	defer r.Body.Close()
	return r.StatusCode
}

func TestG5M4bWrongPasswordsSlowed(t *testing.T) {
	srv := newM4bServer(t, "hunter2", "127.0.0.1")
	defer srv.Close()

	// The first few wrong passwords answer 401 (M4a's gate); repeated wrong
	// passwords then slow the login down: 429, even for the right password.
	for i := 1; i <= 3; i++ {
		if got := m4bDo(t, srv, http.MethodPost, "/api/admin/login", `{"password":"wrong"}`); got != 401 {
			t.Fatalf("wrong-password attempt %d answered %d, want 401", i, got)
		}
	}
	if got := m4bDo(t, srv, http.MethodPost, "/api/admin/login", `{"password":"wrong"}`); got != 429 {
		t.Fatalf("4th wrong password answered %d, want 429 (slowed)", got)
	}
	if got := m4bDo(t, srv, http.MethodPost, "/api/admin/login", `{"password":"hunter2"}`); got != 429 {
		t.Fatalf("right password while slowed answered %d, want 429", got)
	}
}

func TestG5M4bWatchOnlyNonLoopback(t *testing.T) {
	// No password, non-loopback address: the watching page only — every
	// mutating request refused 403.
	srv := newM4bServer(t, "", "0.0.0.0")
	defer srv.Close()

	if got := m4bDo(t, srv, http.MethodGet, "/api/state", ""); got != 200 {
		t.Fatalf("GET /api/state watch-only answered %d, want 200 (watching stays open)", got)
	}
	if got := m4bDo(t, srv, http.MethodPost, "/api/pause", ""); got != 403 {
		t.Fatalf("POST /api/pause watch-only answered %d, want 403", got)
	}
	if got := m4bDo(t, srv, http.MethodPost, "/api/admin/storehouse", `{"kind":"food","amount":5}`); got != 403 {
		t.Fatalf("POST /api/admin/storehouse watch-only answered %d, want 403", got)
	}
}

func TestG5M4bLoopbackDefaultUsable(t *testing.T) {
	// No password on the default loopback address: fully usable (GOAL "How a
	// person uses it": serve on your own computer opens with the panel).
	srv := newM4bServer(t, "", "127.0.0.1")
	defer srv.Close()

	if got := m4bDo(t, srv, http.MethodPost, "/api/pause", ""); got != 200 {
		t.Fatalf("POST /api/pause loopback without password answered %d, want 200", got)
	}
}

func TestG5M4bIsLoopbackAddr(t *testing.T) {
	for _, ok := range []string{"127.0.0.1", "localhost", "::1", ""} {
		if !isLoopbackAddr(ok) {
			t.Fatalf("isLoopbackAddr(%q) = false, want true", ok)
		}
	}
	for _, no := range []string{"0.0.0.0", "192.168.1.10", "example.com", "::"} {
		if isLoopbackAddr(no) {
			t.Fatalf("isLoopbackAddr(%q) = true, want false", no)
		}
	}
}
