package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A new world started from the panel begins at tick 0. Its autosaves are the
// newest although an older village in the same directory lived longer: they
// must survive pruning and be what --resume continues.
func TestNewestAutosaveIsTheLastWritten(t *testing.T) {
	dir := t.TempDir()
	write := func(seed int64, tick, minute int) string {
		name := autosaveName(seed, tick)
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		at := time.Unix(1700000000, 0).Add(time.Duration(minute) * time.Minute)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
		return name
	}
	for i := 0; i < autosaveKeep; i++ {
		write(1, 5000+i*144, i)
	}
	fresh := write(2, 36, autosaveKeep)
	pruneAutosaves(dir, autosaveKeep)
	got, err := newestAutosave(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != fresh {
		t.Fatalf("newest autosave %s, want the new world's %s", filepath.Base(got), fresh)
	}
}

// A container always starts with --resume on its autosave directory. The first
// start finds it empty or missing and begins a new village; any other empty
// --resume directory is still refused as a mistake.
func TestFirstStartWithResumeBeginsANewVillage(t *testing.T) {
	empty := t.TempDir()
	missing := filepath.Join(empty, "autosave")
	for _, dir := range []string{empty, missing} {
		if p, err := resumePath(dir, dir); err != nil || p != "" {
			t.Errorf("resumePath(%s) on its own autosave dir = %q, %v; want a new village", dir, p, err)
		}
		if _, err := resumePath(dir, "elsewhere"); err == nil {
			t.Errorf("resumePath(%s) with no autosave there must fail when it is not the autosave dir", dir)
		}
	}
	name := autosaveName(3, 36)
	if err := os.WriteFile(filepath.Join(empty, name), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, err := resumePath(empty, empty); err != nil || filepath.Base(p) != name {
		t.Errorf("resumePath = %q, %v; want %s", p, err, name)
	}
}
