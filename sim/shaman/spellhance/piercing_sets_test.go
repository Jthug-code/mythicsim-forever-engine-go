package spellhance

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/shaman"
)

// TestNov10PiercingSets runs the gear page's top-ranked set against its most-piercing set, before raids and with
// raid gear (testdata/pen-sets, no enchants on any of them), on the caster-first 29/22 casting bolts and shocks.
// Each is run under the linear Spell Vulnerability rule the earlier runs used and under the share rule of
// core.SpellPiercingShareModel. A third block measures 20 Spell Piercing and 50 spell power on the BiS set under
// both rules, for the stat weight. It writes linear/ and share/ under $SPELLHANCE_NOV10_PIERCING_OUT.
func TestNov10PiercingSets(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_PIERCING_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_PIERCING_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	defer func() { core.SpellPiercingShareModel = false }()
	for _, model := range []string{"linear", "share"} {
		core.SpellPiercingShareModel = model == "share"
		var runs []run
		for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
			for _, set := range []string{"preraid_top", "preraid_pen", "raid_top", "raid_pen"} {
				runs = append(runs, run{Build: build{set, talents2922Convection, "apls/caster_no_ss.apl.json", false},
					Gear: "testdata/pen-sets/" + set + ".gear.json", Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own"})
			}
			for _, bump := range []struct {
				name  string
				bonus stats.Stats
			}{{"base", stats.Stats{}}, {"Spell piercing|20", stats.Stats{stats.SpellPiercing: 20}}, {"Spell power|50", stats.Stats{stats.SpellDamage: 50}}} {
				runs = append(runs, run{Build: build{fmt.Sprintf("weights|%s", bump.name), talents2922Convection, "apls/caster_no_ss.apl.json", false},
					Gear: foreverHybBisGear(), Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", MainHand: jindosJudgement, Bonus: bump.bonus})
			}
		}
		runMatrix(t, runs, filepath.Join(out, model))
	}
}
