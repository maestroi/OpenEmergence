package tune

import (
	"context"
	"os"
	"testing"

	"openemergence/internal/sim"
)

// The proof for Tune, written down before the first line of the search. The
// built-in brain plays 100 days on maps of 64 with testdata/proof.json, five
// targets that the game meets as it is.
//
// Five games are broken on purpose (broken, below). Tune gets the broken rules as
// today's and is not told what was changed. It tunes on seeds 1-20 with at most
// 800 runs; then today's rules and its result play 40 villages that it picks
// itself and that nothing used before.
//
//  1. Repair: in at least four of the five, every target is met on the final
//     villages. Met is what the report calls met, sure or not: the share of
//     villages that the target asks for.
//  2. Better than chance: random search gets the runs that Tune used. It draws
//     settings with 1 to 4 rules changed, each to anywhere in its range, doubling
//     being the same step everywhere as for Tune; every setting plays 10 of the
//     same villages, and the best by the same measure wins. Tune beats it in a
//     case when its score on the final villages is more than 0.01 above the
//     average of three random searches, or within 0.01 with less changed. It
//     has to in at least four of the five.
//  3. It holds: on the final villages the score is at most 10% below that on
//     the tuning villages, in every case. If not, the report says so.
//  4. A target that can't be met: 100 people, where the limit is 60, on top of the
//     five and with the game as it is. The report names that one as out of reach
//     and no other, and since all else is well already, nothing is changed.
//  5. Luck: points 1 and 2 are judged by the search seed 1. Seeds 2 and 3 are
//     run as well and reported.
//  6. The game is the same: state hashes of 20 seeds on both maps, day 30 and day
//     120, equal those of main.
//
// By tests that always run: the same seed and settings give the same report,
// also when the search was stopped and continued; seeds for tuning and for the
// end never overlap; a rule nobody heard of takes part.
//
// Nothing here changes once the search is there. What misses is reported.
var broken = []struct {
	name  string
	rules Setting
}{
	{"fields give little and berries hardly grow back", Setting{"harvest_food": 1, "berry_regrow_ticks": 144}},
	{"births hardly happen", Setting{"birth_gap_days": 60, "birth_reserve": 100}},
	{"stores hold next to nothing, and no food", Setting{"storehouse_cap": 30, "material_share": 90}},
	{"everybody is tired and carries little", Setting{"bed_energy_per_tick": 1, "energy_routine_at": 60, "carry_cap": 2}},
	{"long hard winters and thin meals", Setting{"winter_days": 20, "winter_fish": 50, "eat_relief": 20}},
}

// proofLab is a lab whose rules of today are the game's own but for the changes.
func proofLab(t *testing.T, changes Setting) *Lab {
	t.Helper()
	if os.Getenv("TUNE_PROOF") == "" {
		t.Skip("TUNE_PROOF=1 runs it")
	}
	data, err := os.ReadFile("testdata/proof.json")
	if err != nil {
		t.Fatal(err)
	}
	rs := sim.NewRuleset()
	for name, v := range changes {
		if err := rs.Set(name, v); err != nil {
			t.Fatal(err)
		}
	}
	return NewLab(parse(t, string(data)), rs.List(), 16)
}

// The start of the proof: the game as it is meets the targets and the broken
// ones don't. Seeds 1-40.
func TestProofStart(t *testing.T) {
	v := seeds(1, 40, 64)
	for i := -1; i < len(broken); i++ {
		name, changes := "the game as it is", Setting(nil)
		if i >= 0 {
			name, changes = broken[i].name, broken[i].rules
		}
		l := proofLab(t, changes)
		runs, err := l.Runs(context.Background(), []Setting{nil}, v)
		if err != nil {
			t.Fatal(err)
		}
		r := l.Targets.Judge(v, runs[0])
		t.Logf("%s: score %.2f\n%s", name, r.Score, r.Text())
		if r.Met() != (i < 0) {
			t.Errorf("%s: met is %v", name, r.Met())
		}
	}
}
