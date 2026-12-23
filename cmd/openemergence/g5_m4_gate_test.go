package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// goal-5 M4 (GOAL outcome 2 "Watchers can't touch it", checks/G5M4.sh leg 1):
// with a password set the whole /api/admin surface is behind the login —
// even its GETs (GET /api/admin/rules is an admin read, not watching) —
// while the watching page (/api/state) stays open to anyone with the
// address. Red until the gate covers admin GETs.

func TestG5M4AdminReadsNeedLogin(t *testing.T) {
	srv := newM4aServer(t, "hunter2")
	defer srv.Close()

	// 1. GET /api/admin/rules without a cookie: refused 401.
	resp := m4aDo(t, srv, http.MethodGet, "/api/admin/rules", "", "")
	if resp.StatusCode != 401 {
		t.Fatalf("GET /api/admin/rules without login answered %d, want 401", resp.StatusCode)
	}
	resp.Body.Close()

	// 2. GET /api/admin/saves without a cookie: refused 401 too.
	resp = m4aDo(t, srv, http.MethodGet, "/api/admin/saves", "", "")
	if resp.StatusCode != 401 {
		t.Fatalf("GET /api/admin/saves without login answered %d, want 401", resp.StatusCode)
	}
	resp.Body.Close()

	// 3. Watching stays open: GET /api/state needs no login.
	resp = m4aDo(t, srv, http.MethodGet, "/api/state", "", "")
	if resp.StatusCode != 200 {
		t.Fatalf("GET /api/state without login answered %d, want 200 (watching stays open)", resp.StatusCode)
	}
	resp.Body.Close()

	// 4. After the login the admin reads work with the session cookie.
	resp = m4aDo(t, srv, http.MethodPost, "/api/admin/login", `{"password":"hunter2"}`, "")
	ck := resp.Header.Get("Set-Cookie")
	resp.Body.Close()
	if i := strings.Index(ck, ";"); i >= 0 {
		ck = ck[:i]
	}
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/admin/rules", nil)
	req.Header.Set("Cookie", ck)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("GET /api/admin/rules with session cookie answered %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()
}

// Watch-only refuses every mutating request, but its GETs stay open —
// including /api/admin/rules, which the watching page may show. Pinned here
// so a later gate change cannot flip it.
func TestG5M4WatchOnlyGetOpen(t *testing.T) {
	srv := httptest.NewServer(watchOnlyWrap(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.WriteHeader(http.StatusOK)
	})))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/admin/rules")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("watch-only GET /api/admin/rules answered %d, want 200 (watching stays open)", resp.StatusCode)
	}
	resp.Body.Close()
}
