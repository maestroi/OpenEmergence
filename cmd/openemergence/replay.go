package main

// `openemergence replay FILE` (GOAL.md L12): re-apply the save's recorded
// decisions and god actions from the seed — the model is never called — and
// print the run's state hash plus `replay ok` (exit 0), or the first tick
// where the state differs (exit 1). cmd owns the file I/O; sim.ReplaySave
// does the replay.

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"openemergence/internal/sim"
)

func replay(args []string, stdout io.Writer) int {
	fs := flag.NewFlagSet("replay", flag.ExitOnError)
	fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: openemergence replay FILE")
		return 2
	}
	b, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "replay: %v\n", err)
		return 2
	}
	var doc sim.SaveDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		fmt.Fprintf(os.Stderr, "replay: %v\n", err)
		return 2
	}
	res := sim.ReplaySave(doc)
	if res.Err != nil {
		fmt.Fprintf(os.Stderr, "replay: %v\n", res.Err)
		return 2
	}
	if res.OK {
		fmt.Fprintf(stdout, "state: %016x\n", res.Hash)
		fmt.Fprintf(stdout, "replay ok\n")
		return 0
	}
	fmt.Fprintf(stdout, "tick %d differs\n", res.DifferTick)
	return 1
}
