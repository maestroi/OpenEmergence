package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// TestG5M7aHealthzAnswersOK pins the container health leg (GOAL outcome 5,
// M7a; PLAN contract "GET /healthz → 200 ok"): the serve handler answers
// GET /healthz with 200 and body ok, with no world action beyond answering.
func TestG5M7aHealthzAnswersOK(t *testing.T) {
	srv := httptest.NewServer(newHandler(sim.NewWorld(1)))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz -> %d, want 200", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if strings.TrimSpace(string(body)) != "ok" {
		t.Fatalf("GET /healthz body %q, want ok", body)
	}
}

// TestG5M7aDockerfileCarriesNonRootUser pins the other M7a leg (GOAL outcome
// 5 "as a user other than root"): the Dockerfile carries a USER line and the
// user is not root (no name "root", no uid 0).
func TestG5M7aDockerfileCarriesNonRootUser(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "Dockerfile"))
	if err != nil {
		t.Fatalf("read Dockerfile: %v", err)
	}
	user := ""
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "USER ") {
			user = strings.TrimSpace(strings.TrimPrefix(line, "USER "))
		}
	}
	if user == "" {
		t.Fatal("Dockerfile carries no USER line (GOAL outcome 5: run as a user other than root)")
	}
	if user == "root" || user == "0" || strings.HasPrefix(user, "0:") {
		t.Fatalf("Dockerfile USER is %q — root is not allowed", user)
	}
}
