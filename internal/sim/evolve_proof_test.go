package sim_test

import (
	"fmt"
	"os"
	"testing"

	"openemergence/internal/sim"
)

// The proof for the rules `evolve` and `rebuild`, written down before the first
// line of the feature and before any tuning. The stub brain plays 120 days on
// maps of 64 and of 128, and every point has to hold on each of the two sizes.
// Numbers are tuned on seeds 1-10 only; seeds 21-30 are run once at the end and
// reported whatever they say.
//
//  1. evolve 0: the same state hash as before the change, on seeds 1-20.
//  2. evolve 1 against 0: no more deaths in all, and on average no fewer people
//     alive on day 30 and on day 120.
//  3. At least 8 of 10 villages are a stone village by day 90 and none is on
//     day 1. At least 8 of 10 finish an upgrade between day 90 and day 120.
//  4. On average fewer squares under houses per person on day 120 than with
//     evolve 0.
//  5. rebuild 1 against 0, both with evolve 1: fewer squares walked per person
//     per day between day 90 and day 120 on at least 8 of 10 seeds, no more
//     deaths and no fewer people. If this fails, rebuild is 0 by default.
//  6. No building is moved twice within 30 days.
//  7. After every tick: nobody is cut off, nobody who had a home has none, and
//     the store holds no less than before but for what people ate and took.
//  8. Saved halfway through an upgrade, a demolition and a move, and loaded, a
//     village has the state hashes of one that was never saved. It replays.

// The state hashes of the base branch (1595467), layout 1, seeds 1-20.
var beforeEvolve = map[int]struct{ day30, day120 [20]uint64 }{
	64: {
		day30: [20]uint64{
			0x8281a21dbb355977, 0x3f2588eb1557ac9a, 0x46ee04f7249b0116, 0xba4bd7aa744bc3f6,
			0xdeb0683456dd9837, 0x5d999f3149eccaee, 0x28071b4e2067fc79, 0x527ae18a9acc987a,
			0xe2e9af706bc0ed51, 0x589c0d113a3121e5, 0x743d238c4cca7fc3, 0x78ff339cc27a621a,
			0x8f4aa13d293bd944, 0x8712118863885cc5, 0xca2b535bef6d5f12, 0x1c14909ca32311ad,
			0x1511a820bb3183e6, 0x5d2fbcb4dd1ed894, 0xc2c9cfaf06a2c26c, 0x0e0a998ace8ac859,
		},
		day120: [20]uint64{
			0x3bf12aca452faa56, 0x16de736e2d1515ea, 0x99455a795de12a1a, 0x2c269b17ffde9c35,
			0x0edb17adc34c68d2, 0xd7429169b2e2554f, 0x1b4f4e0c13152340, 0x4bdeb2d798181019,
			0x08cc8ce524df776a, 0x5e4334570df0cfd8, 0x2e415ea7a88e569a, 0xa9255f41caffd07a,
			0xd87ff59f6d1364c0, 0x6c0dbcda7071e5b6, 0x42f70cb7f490931a, 0x758a3ee9f450c83f,
			0x68095cb27a16458f, 0xb7e9ce36563f3c01, 0x09a20e1ed9d3562a, 0xc1819eccb3b9e95b,
		},
	},
	128: {
		day30: [20]uint64{
			0x98deaaecf9fb6b32, 0xad491ada4204210b, 0x68de6886ca36814b, 0xfd59b6fc663eddd5,
			0xaa0bbeda3494ff44, 0x81460013a6181146, 0x19f71515788c3102, 0x9ee27bbb250e8abe,
			0x4cf5994f007dbd98, 0x7241b12330ebd64b, 0xac0bb0fe1c010791, 0xfde9b3a6a49f1c8b,
			0x0809c87f7df012c4, 0x7a800cd02d05f6d9, 0x993600dfd4fff93f, 0xb3c99aac369b414d,
			0x3e2331b929a257da, 0xe8b11330275e8485, 0xa05661dc898955e0, 0xfa770a0fd9f899d6,
		},
		day120: [20]uint64{
			0x98d5885c3a5a59b1, 0x9c10dadebfb349c6, 0x46578f6bfd74301b, 0x5044b714f09410d4,
			0x2812fb0760f63018, 0x6d1a3354a5f0d8bc, 0x7244c213259ceeaa, 0x56d83e70e441373d,
			0x260f94b691b4da9a, 0x29b17748e6238926, 0xf50eecce1eceac00, 0x441e6c2a7cb67733,
			0x8f6e7fdfc2faf626, 0xf4c9057133281d06, 0x250904ac865aa45f, 0xed178cea92648b8f,
			0x7c06aa7ffaae807c, 0x2ed8e4a53151f440, 0xf60643f9440470db, 0x35d1a9507543c2be,
		},
	},
}

// Point 1. The 120 days take minutes: EVOLVE_PROOF=1-10 plays them too.
func TestEvolveOffIsTheOldGame(t *testing.T) {
	for size, want := range beforeEvolve {
		for i := range want.day30 {
			t.Run(fmt.Sprintf("%d-seed%d", size, i+1), func(t *testing.T) {
				if size != 64 && os.Getenv("EVOLVE_PROOF") == "" {
					t.Skip("EVOLVE_PROOF=1-10 runs it")
				}
				t.Parallel()
				w := sized(int64(i+1), size, 1)
				if err := w.SetRule("evolve", 0); err != nil {
					t.Fatal(err)
				}
				if ticks(w, month); w.StateHash() != want.day30[i] {
					t.Fatalf("state %016x after 30 days, was %016x", w.StateHash(), want.day30[i])
				}
				if os.Getenv("EVOLVE_PROOF") == "" {
					return
				}
				if ticks(w, 90*sim.DayTicks); w.StateHash() != want.day120[i] {
					t.Errorf("state %016x after 120 days, was %016x", w.StateHash(), want.day120[i])
				}
			})
		}
	}
}
