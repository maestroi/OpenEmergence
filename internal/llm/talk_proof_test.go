package llm

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"openemergence/internal/sim"
)

// TestTalkProof writes conversations of played villages to read:
//
//	TALK_PROOF=http://localhost:PORT/v1 go test ./internal/llm -run TestTalkProof -v
//
// TALK_PROOF=stub shows the built-in lines, TALK_PROMPT=1 the prompts, and
// TALK_SEED picks the first village.
func TestTalkProof(t *testing.T) {
	url := os.Getenv("TALK_PROOF")
	if url == "" {
		t.Skip("TALK_PROOF is not set")
	}
	first, _ := strconv.ParseInt(os.Getenv("TALK_SEED"), 10, 64)
	c := NewHTTP(url, "qwen3.5-9b")
	c.Parallel = 3 // for all of them together: a live village may use the same server
	for i, days := range []int{2, 9, 14, 23, 33, 41, 55, 72} {
		seed := first + int64(i)
		t.Run(fmt.Sprintf("village %d day %d", seed, days+1), func(t *testing.T) {
			t.Parallel()
			w := sim.NewWorld(seed)
			w.SetBrain(NewStub(seed))
			for w.CurrentTick() < days*sim.DayTicks+118 {
				w.Tick()
			}
			var b strings.Builder
			talks := w.Talks()
			for k := 0; k < len(talks); k += len(talks)/3 + 1 {
				v := w.TalkView(talks[k])
				if os.Getenv("TALK_PROMPT") != "" {
					b.WriteString(talkPrompt(v, talkPlan(v)))
				}
				lines, began, err := BuiltInTalk(v), time.Now(), error(nil)
				if url != "stub" {
					lines, err = c.Talk(context.Background(), v)
				}
				fmt.Fprintf(&b, "\n[%s, closer %v, %v, %.1f s, error %v]\n", v.Tie, v.Closer, v.Season, time.Since(began).Seconds(), err)
				for _, l := range lines {
					fmt.Fprintf(&b, "    %s: %s\n", l.Who, l.Words)
				}
			}
			t.Log(b.String())
		})
	}
}
