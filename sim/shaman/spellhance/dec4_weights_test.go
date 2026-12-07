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

// TestDec4Weights measures one bump of each stat on the Enhancement BiS set for 8/36/7 and the 21/30, no hard casts,
// 5 minutes, before and after the 4 December hotfix. Gear hit and crit count for melee and spells alike, so both
// ratings are bumped. It writes before/ and after/ under $SPELLHANCE_DEC4_WEIGHTS_OUT.
func TestDec4Weights(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC4_WEIGHTS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC4_WEIGHTS_OUT to run the stat weights")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	defer shaman.SetDec4Hotfix(false)
	bumps := []struct {
		name  string
		bonus stats.Stats
		by    float64
	}{
		{"base", stats.Stats{}, 0},
		{"Attack power", stats.Stats{stats.AttackPower: 100}, 100},
		{"Strength", stats.Stats{stats.Strength: 50}, 50},
		{"Agility", stats.Stats{stats.Agility: 50}, 50},
		{"Intellect", stats.Stats{stats.Intellect: 50}, 50},
		{"Spell power", stats.Stats{stats.SpellDamage: 50}, 50},
		{"Crit rating", stats.Stats{stats.SpellCritRating: 28, stats.MeleeCritRating: 28}, 28},
		{"Hit rating", stats.Stats{stats.SpellHitRating: 20, stats.MeleeHitRating: 20}, 20},
	}
	for _, state := range []string{"before", "after"} {
		shaman.SetDec4Hotfix(state == "after")
		var runs []run
		for _, b := range [][2]string{{"8/36/7", talents8367}, {"21/30", talents2130}} {
			for _, bump := range bumps {
				runs = append(runs, run{Build: build{fmt.Sprintf("%s|%s|%g", b[0], bump.name, bump.by), b[1], "apls/melee_free.apl.json", false},
					Gear: foreverBisGear(), Duration: 5 * time.Minute, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Bonus: bump.bonus})
			}
		}
		runMatrix(t, runs, filepath.Join(out, state))
	}
}

// TestDec4WeightsCaster is TestNov10WeightsCaster's bolts-and-shocks block after the 4 December hotfix, with Spell
// Piercing under the share rule, plus Elemental casting the same rotation. It writes results.csv under
// $SPELLHANCE_DEC4_CASTER_OUT.
func TestDec4WeightsCaster(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC4_CASTER_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC4_CASTER_OUT to run the stat weights")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	shaman.SetDec4Hotfix(true)
	core.SpellPiercingShareModel = true
	defer shaman.SetNov10Hotfix(false)
	defer shaman.SetDec4Hotfix(false)
	defer func() { core.SpellPiercingShareModel = false }()
	bumps := []struct {
		name  string
		bonus stats.Stats
		by    float64
	}{
		{"base", stats.Stats{}, 0},
		{"Intellect", stats.Stats{stats.Intellect: 50}, 50},
		{"Spell power", stats.Stats{stats.SpellDamage: 50}, 50},
		{"Crit rating", stats.Stats{stats.SpellCritRating: 28, stats.MeleeCritRating: 28}, 28},
		{"Hit rating", stats.Stats{stats.SpellHitRating: 20, stats.MeleeHitRating: 20}, 20},
		{"Haste rating", stats.Stats{stats.SpellHasteRating: 20, stats.MeleeHasteRating: 20}, 20},
		{"Mana per 5", stats.Stats{stats.MP5: 20}, 20},
		{"Spell piercing", stats.Stats{stats.SpellPiercing: 20}, 20},
	}
	var runs []run
	for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
		for _, bump := range bumps {
			runs = append(runs, run{Build: build{fmt.Sprintf("29/22 caster|%s|%g", bump.name, bump.by), talents2922Convection, "apls/caster_no_ss.apl.json", false},
				Gear: foreverHybBisGear(), Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", MainHand: jindosJudgement, Bonus: bump.bonus})
		}
		runs = append(runs, run{Build: build{"Elemental 32/0/19, bolts and shocks|base|0", talentsElePreset, "apls/caster_no_ss.apl.json", true},
			Gear: foreverEleBisGear(), Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7})
	}
	runMatrix(t, runs, out)
}
