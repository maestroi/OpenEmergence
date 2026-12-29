package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence"
	"openemergence/internal/sim"
)

func TestStateCarriesVersion(t *testing.T) {
	rec := httptest.NewRecorder()
	newHandler(sim.NewWorld(1)).ServeHTTP(rec, httptest.NewRequest("GET", "/api/state", nil))
	var st struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Version != strings.TrimSpace(openemergence.Version) {
		t.Errorf("version %q, want %q", st.Version, openemergence.Version)
	}
}
