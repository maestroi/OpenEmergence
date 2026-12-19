package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"openemergence"
	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: openemergence serve [--seed N] [--port P] [--load FILE] | run [--seed N] --ticks T [--rain-at TICK] [--metrics FILE] [--save FILE] | replay FILE")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "--version":
		fmt.Print(openemergence.Version) // the VERSION file's content alone
		return
	case "serve":
		os.Exit(serve(os.Args[2:]))
	case "run":
		os.Exit(run(os.Args[2:]))
	case "replay":
		os.Exit(replay(os.Args[2:], os.Stdout))
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}

// run steps the world headlessly (GOAL.md L12): seed line, feed lines,
// survivors, state hash. The stub brain is the default; --llm lands with M7.
func run(args []string) int {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	seed := fs.Int64("seed", 1, "world seed")
	ticks := fs.Int("ticks", 0, "ticks to step")
	rainAt := fs.Int("rain-at", -1, "tick at which the god action Rain() fires")
	metricsPath := fs.String("metrics", "", "write per-day metrics JSON to FILE")
	savePath := fs.String("save", "", "write the world's save JSON to FILE")
	fs.Parse(args)

	w := sim.NewWorld(*seed)
	w.SetBrain(llm.NewStub(*seed))

	fmt.Printf("seed %d\n", *seed)
	stepRun(w, *ticks, *rainAt, func(ev sim.Event) {
		fmt.Printf("%s: %s (%s)\n", ev.Villager, ev.Action, ev.Reason)
	})
	fmt.Printf("survivors: %d\n", w.Survivors())
	fmt.Printf("state: %016x\n", w.StateHash())
	if *savePath != "" {
		if err := writeSaveFile(*savePath, w); err != nil {
			fmt.Fprintf(os.Stderr, "save: %v\n", err)
			return 1
		}
	}
	if *metricsPath != "" {
		if err := writeMetrics(*metricsPath, w.DayStats()); err != nil {
			fmt.Fprintf(os.Stderr, "metrics: %v\n", err)
			return 1
		}
	}
	return 0
}

// stepRun steps the world for ticks ticks, firing the god action Rain()
// before the step whose 0-based loop index equals rainAt (-1: never — GOAL.md
// L12's --rain-at TICK), and reports every feed event to onEvent (nil: drop).
func stepRun(w *sim.World, ticks, rainAt int, onEvent func(sim.Event)) {
	for i := 0; i < ticks; i++ {
		if i == rainAt {
			w.Rain()
		}
		for _, ev := range w.Tick() {
			if onEvent != nil {
				onEvent(ev)
			}
		}
	}
}

func serve(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	seed := fs.Int64("seed", time.Now().UnixNano(), "world seed")
	port := fs.Int("port", 8080, "port to listen on")
	loadPath := fs.String("load", "", "continue the saved world in FILE")
	fs.Parse(args)

	// --load continues a saved world where it stopped (GOAL.md L5); its file
	// is also where a later Save writes, so the round trip stays one file.
	var w *sim.World
	savePath := ""
	if *loadPath != "" {
		loaded, err := loadSaveFile(*loadPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "load: %v\n", err)
			return 1
		}
		w = loaded
		ap, err := filepath.Abs(*loadPath)
		if err != nil {
			ap = *loadPath
		}
		savePath = ap
	} else {
		w = sim.NewWorld(*seed)
	}
	w.SetBrain(llm.NewStub(w.Seed()))

	fmt.Printf("seed %d\n", w.Seed())
	fmt.Printf("open http://localhost:%d\n", *port)

	// The server paces the world itself: 2 ticks/s at 1× (GOAL.md L23), so
	// /api/state advances with no client action.
	mu := &sync.Mutex{}
	ctrl := &paceCtrl{speed: 1}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go stepWorldPaced(mu, w, 500*time.Millisecond, ctx.Done(), ctrl)

	srv := &http.Server{Addr: fmt.Sprintf(":%d", *port), Handler: newHandlerLocked(w, mu, ctrl, savePath)}
	go func() {
		<-ctx.Done() // Ctrl+C / SIGTERM stops the server
		shCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		srv.Shutdown(shCtx)
	}()
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, "serve:", err)
		return 1
	}
	return 0
}
