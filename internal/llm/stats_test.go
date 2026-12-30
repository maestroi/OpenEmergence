package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"openemergence/internal/sim"
)

type recReporter struct{ reqs [][3]int }

func (r *recReporter) Waiting(int)           {}
func (r *recReporter) Open(int)              {}
func (r *recReporter) Replied(time.Duration) {}
func (r *recReporter) Requested(failed bool, p, c int) {
	f := 0
	if failed {
		f = 1
	}
	r.reqs = append(r.reqs, [3]int{f, p, c})
}

func TestStatsReportedWithUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"idle\",\"reason\":\"ok\"}"}}],"usage":{"prompt_tokens":11,"completion_tokens":7}}`))
	}))
	defer srv.Close()
	c := NewHTTP(srv.URL, "m")
	rep := &recReporter{}
	c.SetReporter(rep)
	if _, err := c.Decide(sim.VillagerView{Name: "Mira"}); err != nil {
		t.Fatal(err)
	}
	if len(rep.reqs) != 1 || rep.reqs[0] != [3]int{0, 11, 7} {
		t.Fatalf("reported %v, want one success with 11/7 tokens", rep.reqs)
	}
}

func TestTalkRequestsReportedWithUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{}"}}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`))
	}))
	defer srv.Close()
	c := NewHTTP(srv.URL, "m")
	rep := &recReporter{}
	c.SetReporter(rep)
	if _, err := c.askBehind(context.Background(), "s", "u", 0, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if len(rep.reqs) != 1 || rep.reqs[0] != [3]int{0, 3, 2} {
		t.Fatalf("reported %v, want one success with 3/2 tokens", rep.reqs)
	}
}
