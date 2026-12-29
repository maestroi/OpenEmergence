package sim_test

import (
	"strings"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestWritingOutcomes12 is GOAL "Success looks like" outcomes 1 to 3, the
// way GOAL states them: the built-in brain, default rules, map 64, seeds 1
// to 12, 400 days, run side by side. At least 11 villages stand with an
// archive on some day and at least 10 end with four books or more; at
// least 6 lost subjects are learned again from a book, each re-known
// within 10 days of the loss when the book was there and the archive
// stood; writing costs little — at least 95% of the writing-off survivors
// together, and no village dies out.
func TestWritingOutcomes12(t *testing.T) {
	type outcome struct {
		archives, bigBooks, relearned, on, off int
	}
	results := make([]outcome, 12)
	var wg sync.WaitGroup
	for s := 1; s <= 12; s++ {
		wg.Add(1)
		go func(s int) {
			defer wg.Done()
			var o outcome
			type loss struct {
				day     int
				subj    string
				book    bool // a book for the subject was kept at the loss
				day10   int  // last day a re-knowing within 10 days counts
				counted bool
			}
			var losses []loss
			run := func(writing bool) {
				w := sim.NewWorld(int64(s))
				w.SetRule("care", 0)       // with long lives less is lost, and there are fewer books in 400 days
				w.SetRule("real_names", 0) // and old seed names
				w.SetRule("go_home", 0)    // and from before go_home
				w.SetRule("life_days", 120)
				w.SetRule("child_days", 12)
				w.SetBrain(llm.NewStub(int64(s)))
				if !writing {
					w.SetRule("writing", 0)
				}
				sawArchive := false
				for day := 0; day < 400; day++ {
					for range sim.DayTicks {
						for _, e := range w.Tick() {
							if writing && strings.Contains(e.Reason, "was the last skilled") {
								for _, j := range []string{"farmer", "forager", "fisher", "woodcutter", "quarrier", "builder", "hauler", "toolmaker"} {
									if strings.Contains(e.Reason, j) {
										has := false
										for _, b := range w.Buildings() {
											for _, bk := range b.Books {
												if bk.Subject == j {
													has = true
												}
											}
										}
										losses = append(losses, loss{day: day + 1, subj: j, book: has, day10: day + 11})
									}
								}
							}
							if writing && strings.Contains(e.Reason, "was the last who knew how to build a well") {
								has := false
								for _, b := range w.Buildings() {
									for _, bk := range b.Books {
										if bk.Subject == "well" {
											has = true
										}
									}
								}
								losses = append(losses, loss{day: day + 1, subj: "well", book: has, day10: day + 11})
							}
						}
					}
					for i := range losses {
						if !losses[i].counted && losses[i].book && day+1 <= losses[i].day10 && w.SubjectKnown(losses[i].subj) {
							losses[i].counted = true
							o.relearned++
						}
					}
					for _, b := range w.Buildings() {
						if b.Kind == "archive" && b.Done {
							sawArchive = true
						}
					}
				}
				if writing && sawArchive {
					o.archives++
					for _, b := range w.Buildings() {
						if b.Kind == "archive" && b.Done && len(b.Books) >= 4 {
							o.bigBooks++
						}
					}
				}
				if writing {
					o.on = w.Survivors()
				} else {
					o.off = w.Survivors()
				}
			}
			run(true)
			run(false)
			results[s-1] = o
		}(s)
	}
	wg.Wait()
	on, off := 0, 0
	for _, o := range results {
		on, off = on+o.on, off+o.off
		if o.on == 0 || o.off == 0 {
			t.Errorf("a village died out (writing on %d, off %d)", o.on, o.off)
		}
	}
	total := outcome{}
	for _, o := range results {
		total.archives, total.bigBooks, total.relearned = total.archives+o.archives, total.bigBooks+o.bigBooks, total.relearned+o.relearned
	}
	// One subtest per GOAL outcome, so each has its own check.
	t.Run("outcome1", func(t *testing.T) {
		if total.archives < 11 {
			t.Errorf("%d of 12 villages stood with an archive, want at least 11", total.archives)
		}
		if total.bigBooks < 10 {
			t.Errorf("%d of 12 villages ended with four books or more, want at least 10", total.bigBooks)
		}
	})
	t.Run("outcome2", func(t *testing.T) {
		if total.relearned < 6 {
			t.Errorf("%d lost subjects were re-known from a book within 10 days, want at least 6", total.relearned)
		}
	})
	t.Run("outcome3", func(t *testing.T) {
		if on*100 < off*95 {
			t.Errorf("writing-on survivors %d are less than 95%% of writing-off %d", on, off)
		}
	})
}

// TestWritingOffGoldenHash is GOAL outcome 6's pinned state: seed 1, 14400
// ticks, with `writing` off, ends in 541ee5b53c112974 — the old game.
func TestWritingOffGoldenHash(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	if err := w.SetRule("writing", 0); err != nil {
		t.Fatal(err)
	}
	w.SetRule("land", 0)       // the hash is from before land
	w.SetRule("care", 0)       // and long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	for range 14400 {
		w.Tick()
	}
	if got := w.StateHash(); got != 0x541ee5b53c112974 {
		t.Errorf("state %016x after 14400 ticks with writing off, want 541ee5b53c112974", got)
	}
}
