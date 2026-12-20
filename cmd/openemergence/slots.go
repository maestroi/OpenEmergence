package main

// M3a (GOAL "Model server" + "How a person uses it"): `serve` with a model
// URL asks the server's slots at GET /props on the server root and prints
// one startup line about the server. The default `--llm-parallel` (0) means
// "ask the server"; an explicit N still wins, and a server without /props
// falls back to 2.

import (
	"fmt"
	"time"

	"openemergence/internal/llm"
)

// modelProbeTimeout bounds the /props probe so an unreachable model server
// delays serve's startup by at most this much.
const modelProbeTimeout = 2 * time.Second

// wireModelSlots assigns the HTTP client's request bound and returns the
// startup line serve prints about the model server (GOAL outcome 3):
//   - explicit --llm-parallel N > 0: uses N; the count is not asked;
//   - otherwise GET /props total_slots: uses it and prints
//     `model server: 8 slots`;
//   - no /props (or a bad reply): uses 2 and prints
//     `model server: slot count unknown, using 2`.
func wireModelSlots(c *llm.HTTPClient, baseURL string, parallelFlag int, probeTimeout time.Duration) string {
	if parallelFlag > 0 {
		c.Parallel = parallelFlag
		return fmt.Sprintf("model server: slot count unknown, using %d", parallelFlag)
	}
	if n, ok := llm.ProbeSlots(baseURL, probeTimeout); ok {
		c.Parallel = n
		return fmt.Sprintf("model server: %d slots", n)
	}
	c.Parallel = 2
	return "model server: slot count unknown, using 2"
}
