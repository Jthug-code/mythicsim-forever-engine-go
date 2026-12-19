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

// TestDec4Casters breaks the 4 December hotfix down for Elemental on its BiS set against the 29/22 on its own: before,
// with Call of Thunder's cost change alone, with Lightning Mastery's cooldown alone, and after; one target and three.
// The after state also carries one bump of each caster stat on both. Spell Piercing is under the share rule. It
// writes <state>/<targets>/ under $SPELLHANCE_DEC4_CASTERS_OUT.
func TestDec4Casters(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC4_CASTERS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC4_CASTERS_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	core.SpellPiercingShareModel = true
	defer shaman.SetNov10Hotfix(false)
	defer shaman.SetDec4Hotfix(false)
	defer func() { core.SpellPiercingShareModel = false }()
	bumps := []struct {
		name  string
		bonus stats.Stats
	}{
		{"Intellect|50", stats.Stats{stats.Intellect: 50}},
		{"Spell power|50", stats.Stats{stats.SpellDamage: 50}},
		{"Crit rating|28", stats.Stats{stats.SpellCritRating: 28, stats.MeleeCritRating: 28}},
		{"Hit rating|20", stats.Stats{stats.SpellHitRating: 20, stats.MeleeHitRating: 20}},
		{"Haste rating|20", stats.Stats{stats.SpellHasteRating: 20, stats.MeleeHasteRating: 20}},
		{"Mana per 5|20", stats.Stats{stats.MP5: 20}},
		{"Spell piercing|20", stats.Stats{stats.SpellPiercing: 20}},
	}
	for _, state := range []struct {
		name    string
		cot, lm bool
	}{{"before", false, false}, {"call-of-thunder", true, false}, {"lightning-mastery", false, true}, {"after", true, true}} {
		shaman.SetDec4Hotfix(false)
		shaman.SetDec4Parts(state.cot, state.lm)
		for _, targets := range []int{1, 3} {
			durations := []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
			rows := []dec4Row{
				{build{"Elemental 32/0/19, bolts and shocks", talentsElePreset, "apls/caster_no_ss.apl.json", true}, foreverEleBisGear(), "", nil},
				{eleGate5, foreverEleBisGear(), "", nil},
				{build{"29/22 caster-first, bolts and shocks, staff", talents2922Convection, "apls/caster_no_ss.apl.json", false}, foreverHybBisGear(), "own", jindosJudgement},
				{build{"29/22 Flurry, bolt-chain", weave2922AK.Talents, "apls/chain.apl.json", false}, foreverHybBisGear(), "own", nil},
			}
			if targets > 1 {
				durations = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute}
				rows = []dec4Row{
					{build{"Elemental 32/0/19, cast everything", talentsElePreset, "apls/caster_aoe.apl.json", true}, foreverEleBisGear(), "", nil},
					{build{"29/22 caster-first, cast everything, staff", talents2922Convection, "apls/caster_aoe.apl.json", false}, foreverHybBisGear(), "own", jindosJudgement},
					{build{"29/22 Flurry, melee with Chain Lightning on cooldown", weave2922AK.Talents, "apls/melee_cl_aoe.apl.json", false}, foreverHybBisGear(), "own", nil},
				}
			}
			var runs []run
			for _, row := range rows {
				for _, d := range durations {
					runs = append(runs, run{Build: row.b, Gear: row.gear, Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: row.air, MainHand: row.main, Targets: targets})
				}
			}
			if state.name == "after" && targets == 1 {
				for _, row := range []dec4Row{rows[0], rows[2]} {
					for _, bump := range bumps {
						b := row.b
						b.Label = fmt.Sprintf("weights|%s|%s", row.b.Label[:9], bump.name)
						runs = append(runs, run{Build: b, Gear: row.gear, Duration: 5 * time.Minute, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: row.air, MainHand: row.main, Bonus: bump.bonus})
					}
				}
			}
			runMatrix(t, runs, filepath.Join(out, state.name, fmt.Sprint(targets)))
		}
	}
}
