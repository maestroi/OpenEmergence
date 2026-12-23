package llm

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestLLMKeyHeader proves GOAL.md L28's model key: the key comes from
// OPENEMERGENCE_LLM_KEY and, when set, rides every chat request as
// `Authorization: Bearer <key>`; unset means no header (every existing
// fake-model gate runs unchanged); and the key never leaks into an error
// string.
func TestLLMKeyHeader(t *testing.T) {
	const key = "sk-secret-key-abc123"

	okServer := func(seen *string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*seen = r.Header.Get("Authorization")
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"choices":[{"message":{"content":"go eat"}}]}`)
		}))
	}

	t.Run("set sends bearer header", func(t *testing.T) {
		var seen string
		srv := okServer(&seen)
		defer srv.Close()
		t.Setenv("OPENEMERGENCE_LLM_KEY", key)
		c := NewHTTP(srv.URL, "test-model")
		if _, err := c.chat("s", "u", 300, true); err != nil {
			t.Fatalf("chat: %v", err)
		}
		if seen != "Bearer "+key {
			t.Fatalf("Authorization header = %q, want %q", seen, "Bearer "+key)
		}
	})

	t.Run("unset sends no header", func(t *testing.T) {
		var seen string
		srv := okServer(&seen)
		defer srv.Close()
		t.Setenv("OPENEMERGENCE_LLM_KEY", "")
		c := NewHTTP(srv.URL, "test-model")
		if _, err := c.chat("s", "u", 300, true); err != nil {
			t.Fatalf("chat: %v", err)
		}
		if seen != "" {
			t.Fatalf("Authorization header = %q, want none", seen)
		}
	})

	t.Run("error text never carries the key", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// an error reply whose body echoes the key back — the error
			// must still not surface it
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "server saw %q", r.Header.Get("Authorization"))
		}))
		defer srv.Close()
		t.Setenv("OPENEMERGENCE_LLM_KEY", key)
		c := NewHTTP(srv.URL, "test-model")
		_, err := c.chat("s", "u", 300, true)
		if err == nil {
			t.Fatal("expected an error from a 500 reply")
		}
		if strings.Contains(err.Error(), key) {
			t.Fatalf("error text carries the key: %q", err.Error())
		}
	})
}
