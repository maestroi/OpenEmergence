package llm

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAway(t *testing.T) {
	const offline, other = "its AI is offline", "another AI model is loaded"
	for _, c := range []struct {
		name, body string
		code       int
		want       string
	}{
		{"its own model", `{"data":[{"id":"mine"}]}`, 200, ""},
		{"its own model by alias", `{"data":[{"id":"file.gguf","aliases":["mine"]}]}`, 200, ""},
		{"another model", `{"data":[{"id":"glimmer15"}]}`, 200, other},
		{"gateway: ready", `{"data":[{"id":"x"},{"id":"mine","ready":true}]}`, 200, ""},
		{"gateway: not ready", `{"data":[{"id":"x"},{"id":"mine","ready":false}]}`, 200, offline},
		{"still loading", `{"error":{"code":503}}`, 503, offline},
		{"wrong key", `no`, 401, offline},
		{"no list on this server", `no`, 404, ""},
		{"something else than a list", `7`, 200, ""},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/models" {
				t.Errorf("asked %s", r.URL.Path)
			}
			w.WriteHeader(c.code)
			w.Write([]byte(c.body))
		}))
		h := NewHTTP(s.URL+"/v1", "mine")
		if got := h.Away(time.Second); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		s.Close()
		if got := h.Away(time.Second); got != offline {
			t.Errorf("server gone: %q", got)
		}
	}
}
