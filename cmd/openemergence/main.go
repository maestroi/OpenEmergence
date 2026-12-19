package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"openemergence"
	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: openemergence serve [--seed N] [--port P]")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "--version":
		fmt.Print(openemergence.Version) // the VERSION file's content alone
		return
	case "serve":
		os.Exit(serve(os.Args[2:]))
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}

func serve(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	seed := fs.Int64("seed", time.Now().UnixNano(), "world seed")
	port := fs.Int("port", 8080, "port to listen on")
	fs.Parse(args)

	w := sim.NewWorld(*seed)
	w.SetBrain(llm.NewStub(*seed))

	fmt.Printf("seed %d\n", *seed)
	fmt.Printf("open http://localhost:%d\n", *port)

	srv := &http.Server{Addr: fmt.Sprintf(":%d", *port), Handler: newHandler(w)}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
