package llm

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

// Away says in plain words why the village's own model cannot answer now, or
// "" when it can. It reads GET <BaseURL>/models: a server that is off, still
// loading or refuses the key is offline, and one that lists other models only
// has the wrong one loaded (a llama.cpp server answers with whatever it has,
// whatever name is asked for). A gateway may list a model it cannot serve now
// with "ready": false. A server without such a list cannot tell, so it counts
// as there. The words go to the page: no address and no error text in them.
func (c *HTTPClient) Away(timeout time.Duration) string {
	const offline = "its AI is offline"
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(c.BaseURL, "/")+"/models", nil)
	if err != nil {
		return offline
	}
	if key := os.Getenv("OPENEMERGENCE_LLM_KEY"); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := (&http.Client{Timeout: timeout}).Do(req)
	if err != nil {
		return offline
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return offline
	}
	var list struct {
		Data []struct {
			ID      string   `json:"id"`
			Aliases []string `json:"aliases"`
			Ready   *bool    `json:"ready"`
		} `json:"data"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&list) != nil || len(list.Data) == 0 {
		return ""
	}
	for _, m := range list.Data {
		for _, name := range append(m.Aliases, m.ID) {
			if name == c.Model {
				if m.Ready != nil && !*m.Ready {
					return offline
				}
				return ""
			}
		}
	}
	return "another AI model is loaded"
}
