package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"openemergence/internal/sim"
)

// Autosave and resume (M7a, GOAL.md L7): `serve --autosave DIR` writes the
// whole world (the same save document as POST /api/save — map, bushes,
// field, villagers with needs/carry/plans, memories, relations, clock) at
// 06:00 every game day and keeps the newest 7; `serve --resume DIR`
// continues from the newest one, so a village left running survives a
// restart of the server or the machine. cmd owns the file I/O; the
// snapshot and load are sim's Snapshot/LoadSave (save.go).

const (
	autosaveKeep   = 7 // GOAL.md L7: keeps the newest 7
	autosavePrefix = "autosave-"
	autosaveSuffix = ".json"
	// autosavePoll is how often the serve loop checks the world clock for
	// the 06:00 window; at 16x an hour spans 375ms, well above the poll.
	autosavePoll = 100 * time.Millisecond
)

// autosaveHourTick is the first tick of 06:00 within a game day: 10 game
// minutes per tick (GOAL.md L23), 6 ticks per hour, so 06:00 falls on tick
// 36 of the 144-tick day.
const autosaveHourTick = 6 * sim.DayTicks / 24

// autosaver watches the world's clock and writes a whole-world save at
// 06:00 each game day. afterTick runs under the world mutex.
type autosaver struct {
	mu      *sync.Mutex
	box     *worldBox // goal-5 M2c: the swappable world (the panel may replace it)
	dir     string
	lastDay int // game day of the last autosave; -1 before the first
}

func newAutosaver(mu *sync.Mutex, box *worldBox, dir string) *autosaver {
	return &autosaver{mu: mu, box: box, dir: dir, lastDay: -1}
}

// afterTick is called under mu after each world tick: while the clock reads
// hour 6 (06:00–06:59) of a game day not yet autosaved, it snapshots the
// whole world into dir and prunes the directory to the newest
// autosaveKeep files.
func (a *autosaver) afterTick(tick int) {
	hour := (tick % sim.DayTicks) / (sim.DayTicks / 24)
	day := tick / sim.DayTicks
	if hour != 6 || day == a.lastDay {
		return
	}
	path := filepath.Join(a.dir, autosaveName(a.box.get().Seed(), tick))
	if err := os.MkdirAll(a.dir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "autosave: %v\n", err)
		return
	}
	if err := writeSaveFile(path, a.box.get()); err != nil {
		fmt.Fprintf(os.Stderr, "autosave: %v\n", err)
		return
	}
	// M7 (GOAL.md L42): the document just written holds the decisions since
	// the previous autosave; the world drops them so the next one stays a
	// window and both file and memory stay bounded however long the village
	// ran.
	a.box.get().TrimLogs(tick)
	a.lastDay = day
	pruneAutosaves(a.dir, autosaveKeep)
}

// autosaveLoop polls the world's tick under mu so the 06:00 autosave fires
// from serve's own pace loop, whatever speed the page selects.
func autosaveLoop(mu *sync.Mutex, a *autosaver, done <-chan struct{}) {
	t := time.NewTicker(autosavePoll)
	defer t.Stop()
	for {
		select {
		case <-done:
			return
		case <-t.C:
			mu.Lock()
			a.afterTick(a.box.get().CurrentTick())
			mu.Unlock()
		}
	}
}

// defaultAutosaveDir is where autosaves go when --autosave was not given:
// autosave/ next to where the server was started (GOAL.md L7).
func defaultAutosaveDir() string {
	p, err := filepath.Abs("autosave")
	if err != nil {
		return "autosave"
	}
	return p
}

// autosaveName is one autosave's file name: autosave-<seed>-<tick>.json,
// the tick zero-padded so names sort by tick.
func autosaveName(seed int64, tick int) string {
	return fmt.Sprintf("%s%d-%08d%s", autosavePrefix, seed, tick, autosaveSuffix)
}

// autosaveTick parses the tick out of an autosave file name (-1: not one).
func autosaveTick(name string) int {
	base := strings.TrimSuffix(strings.TrimPrefix(name, autosavePrefix), autosaveSuffix)
	parts := strings.Split(base, "-")
	if len(parts) != 2 {
		return -1
	}
	n, err := strconv.Atoi(parts[1])
	if err != nil {
		return -1
	}
	return n
}

// listAutosaves returns DIR's autosave file names, last written first (the
// larger tick on a tie). Not by tick alone: a new world starts at tick 0, and
// an older village's saves would then outrank and prune its own.
func listAutosaves(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	written := map[string]time.Time{}
	for _, e := range ents {
		if !e.IsDir() && strings.HasPrefix(e.Name(), autosavePrefix) && strings.HasSuffix(e.Name(), autosaveSuffix) {
			names = append(names, e.Name())
			if fi, err := e.Info(); err == nil {
				written[e.Name()] = fi.ModTime()
			}
		}
	}
	sort.Slice(names, func(i, j int) bool {
		if a, b := written[names[i]], written[names[j]]; !a.Equal(b) {
			return a.After(b)
		}
		return autosaveTick(names[i]) > autosaveTick(names[j])
	})
	return names, nil
}

// pruneAutosaves keeps the newest keep autosaves in DIR, removing the rest.
func pruneAutosaves(dir string, keep int) {
	names, err := listAutosaves(dir)
	if err != nil {
		return
	}
	if keep < len(names) {
		for _, name := range names[keep:] {
			os.Remove(filepath.Join(dir, name))
		}
	}
}

// newestAutosave returns the newest autosave file in DIR — what
// `serve --resume DIR` continues from — or an error when DIR holds none.
func newestAutosave(dir string) (string, error) {
	names, err := listAutosaves(dir)
	if err != nil {
		return "", err
	}
	if len(names) == 0 {
		return "", fmt.Errorf("no autosave in %s", dir)
	}
	return filepath.Join(dir, names[0]), nil
}

// resumePath is the save `serve --resume DIR` continues from. "" means a new
// village: DIR is this server's own autosave directory and holds none yet, the
// first start of a container that always passes --resume.
func resumePath(dir, autosaveDir string) (string, error) {
	if filepath.Clean(dir) == filepath.Clean(autosaveDir) {
		names, err := listAutosaves(dir)
		if os.IsNotExist(err) || err == nil && len(names) == 0 {
			return "", nil
		}
	}
	return newestAutosave(dir)
}
