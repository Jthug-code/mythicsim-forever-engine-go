package spellhance

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/stats"
)

// TestEleHitCap takes spell hit rating off the 35/11/5 on the Elemental BiS set, 10 at a time, to find how far over the
// cap the set is. It writes to $SPELLHANCE_ELE_HIT_OUT.
func TestEleHitCap(t *testing.T) {
	out := os.Getenv("SPELLHANCE_ELE_HIT_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_ELE_HIT_OUT to run the comparison")
	}
	defer afterDec4()()
	var runs []run
	for _, off := range []float64{0, 10, 20, 30} {
		runs = append(runs, run{Build: build{fmt.Sprintf("Elemental 35/11/5, %v less hit rating", off), "5500331023121351-055000001-05", "apls/caster_no_ss.apl.json", true},
			Gear: foreverEleBisGear(), Duration: 5 * time.Minute, ReactionMs: 150, Iterations: matrixIterations(t), Seed: 7, Bonus: stats.Stats{stats.SpellHitRating: -off}})
	}
	runMatrix(t, runs, out)
}
