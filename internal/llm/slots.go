package llm

// M3a (GOAL "Model server"): llama-server reports its slot count at
// GET /props (field total_slots) on the server root, not under /v1. Other
// OpenAI-compatible servers may not have /props: ProbeSlots reports ok=false
// so the caller can fall back to a default slot count.

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// ProbeSlots asks an OpenAI-compatible server's root /props for its slot
// count. baseURL is the client's base URL (ending /v1); the probe goes to
// the server root. ok is false when the server has no /props, the reply is
// not JSON or total_slots is not positive.
func ProbeSlots(baseURL string, timeout time.Duration) (slots int, ok bool) {
	root := strings.TrimRight(baseURL, "/")
	root = strings.TrimSuffix(root, "/v1")
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, root+"/props", nil)
	if err != nil {
		return 0, false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, false
	}
	var props struct {
		TotalSlots int `json:"total_slots"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&props); err != nil {
		return 0, false
	}
	if props.TotalSlots <= 0 {
		return 0, false
	}
	return props.TotalSlots, true
}
