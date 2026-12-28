package spellhance

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

// TestNov10FlurryBurst runs the Flurry 29/22 in a melee-first set with an Arcanite Reaper (testdata/pen-sets/
// flurry_burst) against a caster set with a staff (flurry_caster), neither enchanted, before raids. One target:
// Stormstrike and shocks, bolt-chain, and Stormstrike into Chain Lightning. Three targets: melee with Chain Lightning
// on cooldown, Stormstrike into Chain Lightning with bolts, and the melee set swapping to a caster staff for Chain
// Lightning. It writes 1/ and 3/ under $SPELLHANCE_NOV10_FLURRY_BURST_OUT.
func TestNov10FlurryBurst(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_FLURRY_BURST_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_FLURRY_BURST_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	staff := &proto.ItemSpec{Id: 20069}
	for _, targets := range []int{1, 3} {
		rotations := [][2]string{{"Stormstrike and shocks", "melee_free"}, {"bolt-chain", "chain"}, {"Stormstrike into Chain Lightning, bolts", "ss_cl"}}
		if targets > 1 {
			rotations = [][2]string{{"melee, Chain Lightning on cooldown", "melee_cl_aoe"}, {"Stormstrike into Chain Lightning, Fire Nova, bolts", "ss_cl_aoe"}}
		}
		var runs []run
		for _, d := range []time.Duration{30 * time.Second, time.Minute, 3 * time.Minute} {
			for _, set := range []string{"flurry_burst", "flurry_caster"} {
				for _, rot := range rotations {
					runs = append(runs, run{Build: build{set + ": " + rot[0], weave2922AK.Talents, "apls/" + rot[1] + ".apl.json", false},
						Gear: "testdata/pen-sets/" + set + ".gear.json", Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: targets})
				}
			}
			if targets > 1 {
				runs = append(runs, run{Build: build{"flurry_burst: melee, swap to a caster staff for Chain Lightning", weave2922AK.Talents, "apls/melee_cl_aoe_swap.apl.json", false},
					Gear: "testdata/pen-sets/flurry_burst.gear.json", Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: targets, SwapMH: staff})
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}
