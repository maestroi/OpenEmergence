package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// Pinned reference values for the vendored prebuilt PixiJS, from PLAN.md's
// M1a item (NOTES pins the byte-identical jsdelivr pixi.js@8 download).
const (
	pixiSHA256 = "f049bd1ae2a586a7eb5c66ade02636149e02215f8c524d7863cdbbc5a17efbe1"
	pixiMinLen = 919821
)

// TestM1AVendoredPixiLoaded: GOAL.md's Constraint requires the prebuilt
// pixi.min.js + MIT LICENSE committed under web/vendor/ and the page loads
// them (PLAN.md M1a item 1: index.html loads /vendor/pixi.min.js ahead of
// /app.js). The served page must reference the vendor script before app.js,
// and both vendor files must be served with the pinned reference bytes.
func TestM1AVendoredPixiLoaded(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/classic")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	html := string(body)
	iPixi := strings.Index(html, `<script src="/vendor/pixi.min.js">`)
	iApp := strings.Index(html, `<script src="/app.js">`)
	if iPixi < 0 {
		t.Fatal(`index.html does not load /vendor/pixi.min.js`)
	}
	if iApp < 0 {
		t.Fatal(`index.html does not load /app.js`)
	}
	if iPixi > iApp {
		t.Fatal("vendor/pixi.min.js must load ahead of app.js")
	}

	r, err := http.Get(srv.URL + "/vendor/pixi.min.js")
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode != 200 {
		t.Fatalf("GET /vendor/pixi.min.js: status %d", r.StatusCode)
	}
	got := fmt.Sprintf("%x", sha256.Sum256(b))
	if got != pixiSHA256 {
		t.Errorf("pixi.min.js sha256 = %s, want pinned %s", got, pixiSHA256)
	}
	if len(b) != pixiMinLen {
		t.Errorf("pixi.min.js length = %d, want %d", len(b), pixiMinLen)
	}

	lr, err := http.Get(srv.URL + "/vendor/LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	lb, err := io.ReadAll(lr.Body)
	lr.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if lr.StatusCode != 200 {
		t.Fatalf("GET /vendor/LICENSE: status %d", lr.StatusCode)
	}
	if !strings.Contains(string(lb), "MIT") {
		t.Error("web/vendor/LICENSE does not look like the MIT license")
	}
}
