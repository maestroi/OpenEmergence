package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"openemergence"
	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// llmTimeoutDefault is the --llm-timeout default on serve and run: a reply
// (including the wait for a free slot) that has not arrived by then counts
// as failed — the feed says `(fallback: timeout)`. M4c (GOAL outcome 5):
// with 2 slots and one ask in flight per villager the gate queue caps at
// 10, so a 30 s default could never fire against the 5 s fake and the
// fallback share could never rise; 10 s sits above the 0.5 s fake's worst
// gate wait (~3 s at 2 slots) and below the 5 s fake's (~15-22 s).
const llmTimeoutDefault = 10 * time.Second

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: openemergence serve [--seed N] [--map-size 64|96|128] [--port P] [--load FILE] [--rules FILE] [--llm stub|URL --model NAME] [--llm-parallel N] [--llm-timeout D] [--llm-think off|on] [--llm-max-tokens N] [--day D|auto --day-min D --day-max D --safety-net on|off --autosave DIR --resume DIR] | run [--seed N] [--map-size 64|96|128] --ticks T [--rain-at TICK] [--load FILE] [--rules FILE] [--llm stub|URL --model NAME] [--llm-parallel N] [--llm-timeout D] [--llm-think off|on] [--llm-max-tokens N] [--no-memory] [--metrics FILE] [--save FILE] [--safety-net on|off] | replay FILE | rules | compare --llm URL --model NAME [--seeds 1-5 --ticks 1440 --safety-net on|off] | sweep --vary FILE [--rules FILE] [--map-size 64|96|128] [--seeds 1-20 --ticks T --llm stub --jobs N --out FILE --safety-net on|off] | balance --targets FILE [--rules FILE] [--seeds 1-20 --jobs N --effects] | tune --targets FILE [--rules FILE] [--seeds 1-20 --final-seeds LIST --runs N --time 1h --search-seed N --jobs N --out DIR]")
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
	case "rules":
		os.Exit(rulesCmd(os.Stdout))
	case "compare":
		os.Exit(compareCmd(os.Stdout, os.Args[2:]))
	case "sweep":
		os.Exit(sweep(os.Stdout, os.Stderr, os.Args[2:]))
	case "balance":
		os.Exit(balanceCmd(os.Stdout, os.Stderr, os.Args[2:]))
	case "tune":
		os.Exit(tuneCmd(os.Stdout, os.Stderr, os.Args[2:]))
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(2)
	}
}

// newBrain wires --llm/--model (GOAL.md L11): "stub" (the default) is the
// built-in stand-in; an http(s) URL is the OpenAI chat-completions client.
func newBrain(spec, model string, seed int64) (sim.Brain, error) {
	switch {
	case spec == "" || spec == "stub":
		return llm.NewStub(seed), nil
	case strings.HasPrefix(spec, "http://"), strings.HasPrefix(spec, "https://"):
		if model == "" {
			return nil, errors.New("--llm URL needs --model NAME")
		}
		return llm.NewHTTP(spec, model), nil
	default:
		return nil, fmt.Errorf("unknown --llm %q: use stub or an http(s) URL ending /v1", spec)
	}
}

// run steps the world headlessly (GOAL.md L12): seed line, feed lines,
// survivors, state hash. The stub brain is the default; --llm URL --model
// NAME speaks chat completions (M7).
// applyRequestFieldFlags wires M3b's request flags (GOAL "How a person uses
// it"): --llm-think off|on and --llm-max-tokens N (0 keeps 300/600).
func applyRequestFieldFlags(c *llm.HTTPClient, think string, maxTokens int) error {
	switch think {
	case "off":
		c.Think = false
	case "on":
		c.Think = true
	default:
		return fmt.Errorf("--llm-think must be off or on, got %q", think)
	}
	if maxTokens < 0 {
		return fmt.Errorf("--llm-max-tokens must be positive, got %d", maxTokens)
	}
	c.MaxTokens = maxTokens
	return nil
}

func run(args []string) int { return runTo(os.Stdout, args) }

// runTo runs the world writing its feed to out (tests capture it). The
// --safety-net flag (GOAL outcome 4) wires the net: on (default), a starving
// model-idle villager is sent to food it can reach; off, it can starve
// through its own choices (the fixture-model starvation rung 1's off leg
// records).
func runTo(out io.Writer, args []string) int {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	seed := fs.Int64("seed", 1, "world seed")
	ticks := fs.Int("ticks", 0, "ticks to step")
	villagers := fs.Int("villagers", 20, "villagers to spawn (stock 20, GOAL-4; T1 load-test knob)")
	resScale := fs.Float64("resource-scale", 1, "multiply every resource source: bush count, regrowth, field tiles (T1 load-test knob)")
	mapSize := fs.Int("map-size", sim.DefaultMapSize, "squares on a side of a new world's map: 64, 96 or 128")
	rainAt := fs.Int("rain-at", -1, "tick at which the god action Rain() fires")
	llmSpec := fs.String("llm", "stub", "brain: stub, or an OpenAI-compatible base URL ending /v1")
	modelName := fs.String("model", "", "model name for an --llm URL")
	parallel := fs.Int("llm-parallel", 2, "how many model requests may be open at once (GOAL outcome 5)")
	timeout := fs.Duration("llm-timeout", llmTimeoutDefault, "model request timeout; a timed-out reply counts as failed")
	think := fs.String("llm-think", "off", "model thinking: off (default, enables no reasoning) or on")
	maxTokens := fs.Int("llm-max-tokens", 0, "max_tokens per model request: a decision uses N, a day plan 2N (default 300 / 600)")
	metricsPath := fs.String("metrics", "", "write per-day metrics JSON to FILE")
	savePath := fs.String("save", "", "write the world's save JSON to FILE")
	loadPath := fs.String("load", "", "continue the saved world in FILE (metrics/run the save's world; --seed/--villagers/--map-size ignored)")
	rulesPath := fs.String("rules", "", "apply a rules document (the `rules` command's shape with value per entry) to the world")
	noMemory := fs.Bool("no-memory", false, "turn memory off (GOAL outcome 4's comparison)")
	safetyNet := fs.String("safety-net", "on", "safety-net setting: on (default) or off (GOAL outcome 4: a starving villager is sent to food it can reach)")
	fs.Parse(args)

	if *safetyNet != "on" && *safetyNet != "off" {
		fmt.Fprintf(os.Stderr, "--safety-net must be on or off, got %q\n", *safetyNet)
		return 2
	}
	if err := sim.CheckMapSize(*mapSize); err != nil {
		fmt.Fprintln(os.Stderr, "--map-size: "+err.Error())
		return 2
	}

	var w *sim.World
	if *loadPath != "" {
		lw, err := loadSaveFile(*loadPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "load: "+err.Error())
			return 2
		}
		w = lw // the save's world, admin-touched and all (GOAL "Facts about the target")
	} else {
		w = sim.NewWorldSized(*seed, *villagers, *resScale, *mapSize)
	}
	if *rulesPath != "" { // goal-5 M3b: --rules FILE applies before the first tick
		if err := applyRulesFile(*rulesPath, w); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			return 2
		}
	}
	if *noMemory {
		w.SetMemory(false) // GOAL.md "Memory": --no-memory turns memory off
	}
	brain, err := newBrain(*llmSpec, *modelName, w.Seed())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	// Headless run waits for each reply (GOAL.md L12): the flags still wire
	// through — the bound holds (one ask at a time here) and the timeout
	// decides when a reply counts as failed.
	if c, ok := brain.(*llm.HTTPClient); ok {
		c.Parallel = *parallel
		c.Timeout = *timeout
		if err := applyRequestFieldFlags(c, *think, *maxTokens); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
	}
	w.SetBrain(brain)
	w.SetSafetyNet(*safetyNet == "on") // GOAL outcome 4: the net is a switch, on by default

	fmt.Fprintf(out, "seed %d\n", w.Seed())
	// goal-6 M2a (GOAL "How a person uses it"): the run says what comes first
	// for the feed's villagers — collect their names as the feed prints.
	feedOrder := []string{}
	seenFeed := map[string]bool{}
	noteFeed := func(name string) {
		if name != "" && !seenFeed[name] {
			seenFeed[name] = true
			feedOrder = append(feedOrder, name)
		}
	}
	for done, n := 0, 0; done < *ticks; done += n { // day by day, for the line at its end
		prev := w.CurrentTick()
		n = min(*ticks-done, sim.DayTicks-w.CurrentTick()%sim.DayTicks)
		stepRun(w, n, *rainAt-done, func(ev sim.Event) {
			noteFeed(ev.Villager)
			fmt.Fprintln(out, eventLine(ev))
		})
		// goal-9 M9 (GOAL "How a person uses it"): a line for every fire that
		// ended in the day just run, in the day it ended.
		for _, r := range w.Fires() {
			if r.End > prev && r.End <= w.CurrentTick() {
				fmt.Fprintln(out, fireLine(r, false))
			}
		}
		if rows := w.DayStats(); w.CurrentTick()%sim.DayTicks == 0 {
			if w.Season().Name != "" {
				d := rows[len(rows)-2]
				fmt.Fprintf(out, "day %d: %s. %d people, food for %d.%d days, born %d, died %d\n",
					d.Day+1, d.Season, d.Population, d.FoodDays/10, d.FoodDays%10, d.Births, len(d.Deaths))
				// goal-8 M6 (GOAL "How a person uses it"): one line a day
				// with the stage and the nature counts — the `tools: N`
				// line stays for the older checks. With shifts 0 the report
				// tells of no days at all (TestYearsOffReport), so this
				// line rides the calendar like the one above.
				r := rows[len(rows)-2]
				fmt.Fprintf(out, "day %d: stage %s, pits %d, workshops %d, henhouses %d, hens %d, trees %d, tools %d\n",
					r.Day+1, r.Stage, r.Buildings["quarry_pit"], r.Buildings["workshop"], r.Henhouses, r.Hens, r.Trees, w.VillageStock().Tools)
			}
			fmt.Fprintf(out, "tools: %d\n", w.VillageStock().Tools) // goal-7 M3, PLAN M3
		}
	}
	// goal-9 M9: a fire still burning when the run ends prints last, with
	// `still burning` in place of what was lost — it has no record, so it is
	// not in the metrics.
	if f, ok := w.BurningFire(); ok {
		fmt.Fprintln(out, fireLine(sim.FireRecord{
			Start: f.Start, End: w.TickCount(), Building: f.Kind, X: f.X, Y: f.Y,
			Cause: f.Cause, Lost: f.Lost, Goods: f.Goods, Died: f.Died, Fought: f.Fought,
		}, true))
	}
	// The focus line in GOAL's words for every villager the feed named.
	for _, name := range feedOrder {
		for j, v := range w.Villagers() {
			if v.Name == name {
				fmt.Fprintf(out, "focus: %s: %s\n", name, w.Focus(j).Full)
				break
			}
		}
	}
	if why := w.Decline(); why != "" { // years.go: it died out or lost half its people
		fmt.Fprintln(out, why)
	}
	fmt.Fprintf(out, "survivors: %d\n", w.Survivors())
	fmt.Fprintf(out, "state: %016x\n", w.StateHash())
	if *savePath != "" {
		if err := writeSaveFile(*savePath, w); err != nil {
			fmt.Fprintf(os.Stderr, "save: %v\n", err)
			return 1
		}
	}
	if *metricsPath != "" {
		ac := w.AskCounts()
		if err := writeMetrics(*metricsPath, w.Size(), w.DayStats(), gameDays(w.TickCount()), w.TerrainCounts(), w.SourceCounts(), w.Classes(), ac["decision"], ac["plan"], w.AdminTouched()); err != nil {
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
	villagers := fs.Int("villagers", 20, "villagers to spawn (stock 20, GOAL-4; T1 load-test knob)")
	resScale := fs.Float64("resource-scale", 1, "multiply every resource source: bush count, regrowth, field tiles (T1 load-test knob)")
	mapSize := fs.Int("map-size", sim.DefaultMapSize, "squares on a side of a new world's map: 64, 96 or 128")
	llmSpec := fs.String("llm", "stub", "brain: stub, or an OpenAI-compatible base URL ending /v1")
	modelName := fs.String("model", "", "model name for an --llm URL")
	parallel := fs.Int("llm-parallel", 0, "how many model requests may be open at once (GOAL outcome 5); 0 asks the server's /props")
	timeout := fs.Duration("llm-timeout", llmTimeoutDefault, "model request timeout; a timed-out reply counts as failed")
	think := fs.String("llm-think", "off", "model thinking: off (default, enables no reasoning) or on")
	maxTokens := fs.Int("llm-max-tokens", 0, "max_tokens per model request: a decision uses N, a day plan 2N (default 300 / 600)")
	daySpec := fs.String("day", "72s", "real-time length of a game day at 1×: auto or a duration (GOAL.md L6)")
	dayMin := fs.Duration("day-min", defaultDayMin, "auto pace floor: the shortest game day")
	dayMax := fs.Duration("day-max", defaultDayMax, "auto pace ceiling: the longest game day")
	autosaveFlag := fs.String("autosave", "", "directory of 06:00 autosaves (default: autosave/ next to the start dir; the newest 7 are kept)")
	resumeFlag := fs.String("resume", "", "continue from the newest autosave in DIR")
	savesFlag := fs.String("saves", "", "directory of named saves for the admin panel (default: saves/ next to the start dir)")
	rulesPath := fs.String("rules", "", "apply a rules document (the `rules` command's shape with value per entry) to the world")
	safetyNet := fs.String("safety-net", "on", "safety-net setting: on (default) or off (GOAL outcome 4)")
	pwFile := fs.String("admin-password-file", "", "admin password file: mutating requests need the login (M4a; also OPENEMERGENCE_ADMIN_PASSWORD)")
	addr := fs.String("addr", serveAddrDefault(), "address (HOST) to bind; default OPENEMERGENCE_ADDR or loopback — a non-loopback address without a password serves watch-only (M4b)")
	fs.Parse(args)
	auto, dayLen, err := parseDaySpec(*daySpec, *dayMin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if *dayMin > *dayMax {
		fmt.Fprintln(os.Stderr, "--day-min must not exceed --day-max")
		return 2
	}
	if err := sim.CheckMapSize(*mapSize); err != nil {
		fmt.Fprintln(os.Stderr, "--map-size: "+err.Error())
		return 2
	}

	// --resume continues the newest autosave of a DIR (M7a, GOAL.md L7);
	// --load continues one saved file — the two are alternative sources.
	if *loadPath != "" && *resumeFlag != "" {
		fmt.Fprintln(os.Stderr, "use --load or --resume, not both")
		return 2
	}
	autosaveDir := *autosaveFlag
	if autosaveDir == "" {
		autosaveDir = defaultAutosaveDir() // GOAL.md L7: autosave/ next to the start dir
	}
	var w *sim.World
	savePath := ""
	newest := ""
	if *resumeFlag != "" {
		var err error
		if newest, err = resumePath(*resumeFlag, autosaveDir); err != nil {
			fmt.Fprintf(os.Stderr, "resume: %v\n", err)
			return 1
		}
		if newest == "" {
			fmt.Fprintf(os.Stderr, "resume: no autosave in %s yet, starting a new village\n", *resumeFlag)
		}
	}
	if newest != "" {
		loaded, err := loadSaveFile(newest)
		if errors.Is(err, sim.ErrOtherVersion) && filepath.Clean(*resumeFlag) == filepath.Clean(autosaveDir) {
			// A new version means a new village, also for a container that always passes --resume.
			fmt.Fprintf(os.Stderr, "resume: %v, starting a new village\n", err)
			loaded, err = sim.NewWorldSized(*seed, *villagers, *resScale, *mapSize), nil
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "resume: %v\n", err)
			return 1
		}
		w = loaded
	} else if *loadPath != "" {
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
		w = sim.NewWorldSized(*seed, *villagers, *resScale, *mapSize)
	}
	if *rulesPath != "" { // goal-5 M3b: --rules FILE applies before the first tick
		if err := applyRulesFile(*rulesPath, w); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			return 2
		}
	}
	if *safetyNet != "on" && *safetyNet != "off" {
		fmt.Fprintf(os.Stderr, "--safety-net must be on or off, got %q\n", *safetyNet)
		return 2
	}
	w.SetSafetyNet(*safetyNet == "on") // GOAL outcome 4: the net is a switch, on by default
	brain, err := newBrain(*llmSpec, *modelName, w.Seed())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	// M5 (GOAL.md "Model requests"): the asks run in the background — the
	// llm client's own gate bounds how many are open (--llm-parallel), the
	// timeout decides when a reply counts as failed (--llm-timeout), and
	// M5b's tracker marks the waiting villagers `thinking…` on the panel.
	// The stub never waits and needs none of it.
	tracker := newAskTracker()
	// In its own hidden folder: every plain file in autosaveDir is a save.
	tracker.loadStats(filepath.Join(autosaveDir, ".stats", "ai.json"))
	var slotsLine string
	var httpBrain *llm.HTTPClient // M2c: a swapped world reuses the model client
	var tuneSrc waitObserver      // M6b: the auto tuner reads this client's request window
	var panel *brainPanel         // goal-5 M5b: the Brain panel switches stub/model live
	if c, ok := brain.(*llm.HTTPClient); ok {
		// M3a (GOAL outcome 3): ask the server's slots at GET /props on
		// the server root unless --llm-parallel was given; print one line
		// about the model server at startup.
		slotsLine = wireModelSlots(c, *llmSpec, *parallel, modelProbeTimeout)
		c.Timeout = *timeout
		if err := applyRequestFieldFlags(c, *think, *maxTokens); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		tracker.setModel() // M2a: the model panel shows shares, not stub
		c.Auto = auto      // goal-3 L40: in auto mode the timeout runs from slot acquisition
		httpBrain = c
		// goal-5 M5b (GOAL.md L10): the panel routes every ask — the village
		// starts on the model, /api/admin/brain switches it or one villager.
		panel = newBrainPanel(llm.NewStub(w.Seed()), c, tracker)
		brain = panel
		tuneSrc = c // M6b: the auto tuner reads this client's request window
	} else {
		panel = newBrainPanel(brain, nil, tracker)
		brain = panel
	}
	w.SetBrain(brain)
	if slotsLine != "" {
		fmt.Println(slotsLine)
	}

	fmt.Printf("seed %d\n", w.Seed())
	fmt.Printf("open http://localhost:%d\n", *port)

	// The server paces the world itself: 2 ticks/s at 1× (GOAL.md L23), so
	// /api/state advances with no client action. goal-5 M2c: the world lives
	// in a box the panel can swap (new world, loaded save).
	mu := &sync.Mutex{}
	box := newWorldBox(w)
	box.rulesPath = *rulesPath
	ctrl := &paceCtrl{speed: 1, auto: auto, fixedLen: dayLen, dayLen: dayLen, dayMin: *dayMin, dayMax: *dayMax}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go stepWorldPaced(mu, box, 500*time.Millisecond, ctx.Done(), ctrl, tracker)
	go autosaveLoop(mu, newAutosaver(mu, box, autosaveDir), ctx.Done()) // M7a: whole-world save at 06:00 every game day
	if httpBrain != nil {
		go watchModel(ctrl, panel, func() string { return httpBrain.Away(5 * time.Second) }, modelWatchEvery, ctx.Done())
	}
	if auto && tuneSrc != nil {
		// M6b (GOAL.md L40): every 10 real seconds the auto day length is
		// retuned from the model requests. The stub never tunes — auto runs
		// at --day-min (rung 1).
		go autoTuneLoop(ctrl, tuneSrc, autoTuneInterval, ctx.Done())
	}

	// goal-5 M2c: a world the panel swaps in (new world, loaded save) gets a
	// brain — the model client when serve had one, else a stub seeded with
	// the new world.
	rebrain := func(nw *sim.World) {
		if panel != nil {
			panel.rewire(nw) // goal-5 M5b: a new stub for the new world, the model client kept
			nw.SetBrain(panel)
			return
		}
		if httpBrain != nil {
			nw.SetBrain(newAsyncBrain(httpBrain, tracker))
		} else {
			nw.SetBrain(llm.NewStub(nw.Seed()))
		}
	}
	// goal-5 M4a/M4b (GOAL outcome 2): with a password set, every mutating
	// request needs the login session; without one on a non-loopback address
	// the serve is watch-only — the watching page, mutating requests 403.
	adminPW, err := readAdminPassword(*pwFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "admin password: %v\n", err)
		return 2
	}
	handler := newHandlerBox(box, mu, ctrl, savePath, *savesFlag, tracker, *resScale, rebrain, panel)
	if adminPW == "" && !isLoopbackAddr(*addr) {
		fmt.Fprintf(os.Stderr, "watch-only: bound to %s without an admin password — serving the watching page only, mutating requests are refused\n", *addr)
		handler = watchOnlyWrap(handler)
	}
	srv := &http.Server{Addr: fmt.Sprintf("%s:%d", *addr, *port), Handler: lighter(newAdminAuth(adminPW).wrap(handler))}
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
