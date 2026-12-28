package spellhance

import (
	"os"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

// TestNov10WeaponEnchants puts each caster two-hand enchant on Jin'do's Judgement, on the caster-first 29/22
// casting bolts and shocks. It writes results.csv under $SPELLHANCE_NOV10_WEAPON_ENCHANT_OUT.
func TestNov10WeaponEnchants(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_WEAPON_ENCHANT_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_WEAPON_ENCHANT_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	var runs []run
	for _, e := range []struct {
		name string
		id   int32
	}{{"none", 0}, {"Mighty Spell Power +55", 8211}, {"Spellblasting +65", 7662}, {"Grand Arcanist", 7941}, {"Revelation", 8217}, {"Mighty Intellect +22", 2568}} {
		for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
			runs = append(runs, run{Build: build{e.name, talents2922Convection, "apls/caster_no_ss.apl.json", false}, Gear: foreverHybBisGear(),
				Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", MainHand: &proto.ItemSpec{Id: 19884, Enchant: e.id}})
		}
	}
	runMatrix(t, runs, out)
}
