package spellhance

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/shaman"
)

// TestEleVariants puts two deep Elemental builds against the 32/0/19 preset on one, three and five targets after the
// 4 December hotfix, all on the Elemental BiS set. It writes <targets>/ under $SPELLHANCE_ELE_VARIANTS_OUT.
func TestEleVariants(t *testing.T) {
	out := os.Getenv("SPELLHANCE_ELE_VARIANTS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_ELE_VARIANTS_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	shaman.SetDec4Hotfix(true)
	core.SpellPiercingShareModel = true
	defer shaman.SetNov10Hotfix(false)
	defer shaman.SetDec4Hotfix(false)
	defer func() { core.SpellPiercingShareModel = false }()
	builds := [][2]string{
		{"Elemental 32/0/19", talentsElePreset},
		{"Elemental 34/12/5", "4500331023121351-053030001-05"},
		{"Elemental 40/6/5", "5505331023121351-15-05"},
		{"Elemental 35/11/5", "5500331023121351-055000001-05"},
	}
	for _, targets := range []int{1, 3, 5} {
		apl, durations := "apls/caster_aoe.apl.json", []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute}
		if targets == 1 {
			apl, durations = "apls/caster_no_ss.apl.json", []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
		}
		var runs []run
		for _, b := range builds {
			for _, d := range durations {
				runs = append(runs, run{Build: build{b[0], b[1], apl, true}, Gear: foreverEleBisGear(), Duration: d, ReactionMs: 150,
					Iterations: iterations, Seed: 7, Targets: targets})
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}
