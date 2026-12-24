package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeOpenAI is the httptest stand-in for the OpenAI-compatible server the
// compare command talks to: every POST answers with the given content.
func fakeOpenAI(content string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"content": content}}},
		})
	}))
}

func compareLines(t *testing.T, out string) []string {
	t.Helper()
	var rows []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "seed ") {
			rows = append(rows, line)
		}
	}
	return rows
}

// TestG5M5aCompareColumns pins goal-5 M5a: `compare --llm URL --model NAME
// --seeds 1-2 --ticks T` plays the same worlds with the stub and with the
// model and prints one row per seed carrying both columns — alive, starved,
// starved-while-food-in-store, houses, births, questions asked, answers
// failed — plus a header saying which safety-net setting ran. Reference:
// the PLAN contract's row shape and GOAL outcome 3 (both columns per seed).
func TestG5M5aCompareColumns(t *testing.T) {
	srv := fakeOpenAI(`{"action":"idle","target":"","say":"","reason":"test"}`)
	defer srv.Close()
	var buf bytes.Buffer
	args := []string{"--llm", srv.URL + "/v1", "--model", "fake", "--seeds", "1-2", "--ticks", "144", "--rules", oldWorldRules(t)}
	if rc := compareCmd(&buf, args); rc != 0 {
		t.Fatalf("compareCmd rc=%d, want 0\n%s", rc, buf.String())
	}
	out := buf.String()
	if !strings.Contains(out, "safety-net") || !strings.Contains(out, "on") {
		t.Fatalf("output must say which safety-net setting ran:\n%s", out)
	}
	rows := compareLines(t, out)
	if len(rows) != 2 {
		t.Fatalf("want 2 seed rows, got %d:\n%s", len(rows), out)
	}
	for i, row := range rows {
		for _, col := range []string{"stub ", "model "} {
			if !strings.Contains(row, col) {
				t.Fatalf("row %d lacks the %scolumn: %s", i, col, row)
			}
		}
		for _, key := range []string{"alive=", "starved=", "starved_in_store=", "houses=", "births=", "asks=", "failed="} {
			if strings.Count(row, key) < 2 {
				t.Fatalf("row %d lacks %s in both columns: %s", i, key, row)
			}
		}
		// Both brains are asked by the engine; the model column must have
		// asked and a valid reply must count no failures.
		stubPart, modelPart, _ := strings.Cut(row, "model ")
		if !strings.Contains(stubPart, "failed=0") {
			t.Fatalf("stub column must count no failures: %s", row)
		}
		if strings.Contains(modelPart, "asks=0") {
			t.Fatalf("model column must have asked: %s", row)
		}
		if !strings.Contains(modelPart, "failed=0") {
			t.Fatalf("valid replies must count no failures: %s", row)
		}
	}
}

// TestG5M5aCompareCountsFailedAnswers pins the "answers failed" column: a
// model whose replies are not valid JSON has every ask fail (GOAL outcome 3's
// column; the fallback rule answers each failure).
func TestG5M5aCompareCountsFailedAnswers(t *testing.T) {
	srv := fakeOpenAI("this is not JSON")
	defer srv.Close()
	var buf bytes.Buffer
	args := []string{"--llm", srv.URL + "/v1", "--model", "fake", "--seeds", "1", "--ticks", "144"}
	if rc := compareCmd(&buf, args); rc != 0 {
		t.Fatalf("compareCmd rc=%d, want 0\n%s", rc, buf.String())
	}
	row := compareLines(t, buf.String())
	if len(row) != 1 {
		t.Fatalf("want 1 seed row, got %d:\n%s", len(row), buf.String())
	}
	modelPart := row[0][strings.Index(row[0], "model "):]
	i := strings.Index(modelPart, "failed=")
	if i < 0 {
		t.Fatalf("model column lacks failed=: %s", row[0])
	}
	n := 0
	for _, c := range modelPart[i+len("failed="):] {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	if n == 0 {
		t.Fatalf("invalid replies must count as failed answers: %s", row[0])
	}
}

// TestG5M5aCompareRefusesBadInput pins the refusals: a bad seed spec and a
// bad --safety-net value exit 2 with a message naming the problem.
func TestG5M5aCompareRefusesBadInput(t *testing.T) {
	var buf bytes.Buffer
	if rc := compareCmd(&buf, []string{"--llm", "http://127.0.0.1:1/v1", "--model", "m", "--seeds", "abc", "--ticks", "10"}); rc != 2 {
		t.Fatalf("bad seed spec rc=%d, want 2 (%s)", rc, buf.String())
	}
	buf.Reset()
	if rc := compareCmd(&buf, []string{"--llm", "http://127.0.0.1:1/v1", "--model", "m", "--seeds", "3-1", "--ticks", "10"}); rc != 2 {
		t.Fatalf("reversed seed range rc=%d, want 2 (%s)", rc, buf.String())
	}
	buf.Reset()
	if rc := compareCmd(&buf, []string{"--llm", "http://127.0.0.1:1/v1", "--model", "m", "--seeds", "1", "--ticks", "10", "--safety-net", "maybe"}); rc != 2 {
		t.Fatalf("bad safety-net rc=%d, want 2 (%s)", rc, buf.String())
	}
	buf.Reset()
	if rc := compareCmd(&buf, []string{"--seeds", "1", "--ticks", "10"}); rc != 2 {
		t.Fatalf("missing --llm rc=%d, want 2 (%s)", rc, buf.String())
	}
}
