package spellhance

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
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

// TestEnhHitCap moves melee and spell hit rating separately on the Elemental Devastation 13/33/5 on the Enhancement BiS
// set, to find where each stops paying. It logs the set's hit and writes to $SPELLHANCE_ENH_HIT_OUT.
func TestEnhHitCap(t *testing.T) {
	out := os.Getenv("SPELLHANCE_ENH_HIT_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_ENH_HIT_OUT to run the comparison")
	}
	defer afterDec4()()
	b := build{"13/33/5", talents13335EDev, "apls/melee_free.apl.json", false}
	base := run{Build: b, Gear: foreverBisGear(), Duration: 5 * time.Minute, ReactionMs: 150, Iterations: matrixIterations(t), Seed: 7, Air: "own"}
	ps := core.ComputeStats(&proto.ComputeStatsRequest{Raid: base.request().Raid}).RaidStats.Parties[0].Players[0].FinalStats.PseudoStats
	t.Logf("spell hit %.1f%%, melee hit %.1f%%", ps[proto.PseudoStat_PseudoStatSpellHitPercent], ps[proto.PseudoStat_PseudoStatMeleeHitPercent])
	var runs []run
	for _, kind := range []stats.Stat{stats.MeleeHitRating, stats.SpellHitRating} {
		for _, d := range []float64{-40, -30, -20, -10, 0, 10, 20, 30, 40} {
			r := base
			r.Build.Label = fmt.Sprintf("13/33/5, %s %+v", kind.StatName(), d)
			r.Bonus[kind] = d
			runs = append(runs, r)
		}
	}
	runMatrix(t, runs, out)
}
