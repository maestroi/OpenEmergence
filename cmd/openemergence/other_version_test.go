package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// otherVersionSave writes a save of another version of the game to path.
func otherVersionSave(t *testing.T, path string) {
	t.Helper()
	doc := sim.NewWorld(5).Snapshot()
	doc.Version = "0.1.0"
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

const otherVersionSays = "this save is from version 0.1.0 of the game and this is version "

// On the command line a save of another version ends in one sentence. Only a
// server on its own autosave directory starts a new village instead: a container
// always passes --resume, and must come up after an upgrade.
func TestOtherVersionOnTheCommandLine(t *testing.T) {
	bin, dir := buildOe(t), t.TempDir()
	name := filepath.Join(dir, autosaveName(5, 36))
	otherVersionSave(t, name)
	for _, args := range [][]string{
		{"run", "--ticks", "1", "--load", name},
		{"serve", "--port", "8871", "--load", name},
		{"serve", "--port", "8871", "--resume", dir, "--autosave", t.TempDir()},
		{"replay", name},
	} {
		var out, errs bytes.Buffer
		cmd := exec.Command(bin, args...)
		cmd.Stdout, cmd.Stderr = &out, &errs
		if err := cmd.Run(); err == nil {
			t.Errorf("%v went on with a save of another version", args)
		}
		if said := errs.String(); strings.Count(said, "\n") != 1 || !strings.Contains(said, otherVersionSays) || out.Len() > 0 {
			t.Errorf("%v says %q and prints %q, want one sentence", args, said, out.String())
		}
	}

	var errs bytes.Buffer
	cmd := exec.Command(bin, "serve", "--seed", "9", "--port", "8871", "--resume", dir, "--autosave", dir)
	cmd.Stderr = &errs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	up := waitState(t, "127.0.0.1", "8871")
	cmd.Process.Kill()
	cmd.Wait()
	if !up || !strings.Contains(errs.String(), otherVersionSays) || !strings.Contains(errs.String(), "starting a new village") {
		t.Errorf("with its own autosaves of another version serve is up: %v, and says %q", up, errs.String())
	}
	if _, err := os.Stat(name); err != nil {
		t.Errorf("the old autosave is gone at once: %v", err)
	}
}

// On the page the village that is running stays exactly as it is.
func TestOtherVersionOnThePage(t *testing.T) {
	w, dir := sim.NewWorld(1), t.TempDir()
	otherVersionSave(t, filepath.Join(dir, "old.json"))
	box := newWorldBox(w)
	srv := httptest.NewServer(newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", dir, nil, 1, nil, nil))
	defer srv.Close()
	before := w.StateHash()
	code, body := adminPost(t, srv, "/api/admin/saves/load", `{"name":"old"}`)
	if said := strings.TrimSpace(body); code != 400 || !strings.HasPrefix(said, otherVersionSays) || strings.Contains(said, "\n") {
		t.Errorf("loading answered %d %q, want 400 and one sentence", code, body)
	}
	if box.get() != w || w.StateHash() != before {
		t.Error("the running village changed")
	}
}

// An autosave of this version is what --resume continues, hash and all.
func TestAutosaveOfThisVersionResumes(t *testing.T) {
	w, dir := sim.NewWorld(5), t.TempDir()
	for range sim.DayTicks {
		w.Tick()
	}
	if err := writeSaveFile(filepath.Join(dir, autosaveName(5, w.CurrentTick())), w); err != nil {
		t.Fatal(err)
	}
	p, err := resumePath(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := loadSaveFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if got.StateHash() != w.StateHash() || got.CurrentTick() != w.CurrentTick() {
		t.Errorf("resumed at tick %d as %016x, saved at %d as %016x", got.CurrentTick(), got.StateHash(), w.CurrentTick(), w.StateHash())
	}
}
