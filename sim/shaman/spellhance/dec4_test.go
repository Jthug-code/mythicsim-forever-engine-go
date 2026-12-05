package spellhance

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

// Jesse's two builds of 5 December 2026 (wowhead links), in the sim's talent order.
const (
	// 21/30: Concussion 5, Elemental Devastation 3, Reverberation 4, Elemental Alacrity 3, Elemental Focus, Eye of
	// the Storm 3, Earthbound, Call of Thunder; Thundering Strikes 5, Ancestral Knowledge 3, Mental Dexterity 3,
	// Elemental Weapons 3, Shamanistic Focus, Flurry 5, Stormstrike, Improved Ghost Wolf 2, Mental Quickness 2,
	// Maelstrom Weapon 5.
	talents2130 = "0534301003101-05303203100510205"
	// 8/35/8: Concussion 5, Elemental Devastation 3; the same Enhancement points with Ancestral Knowledge 5, Spirit
	// Weapons and Improved Stormstrike 2; Tidal Focus 5, Mindfulness 3. No Rage of the Farseer.
	talents8358 = "053-05503203100511225-053"
)

type dec4Row struct {
	b    build
	gear string
	air  string
	main *proto.ItemSpec
}

func dec4Rows() []dec4Row {
	return []dec4Row{
		{free8367, foreverBisGear(), "own", nil},
		{build{"8/35/8 Maelstrom 5, no hard casts", talents8358, "apls/melee_free.apl.json", false}, foreverBisGear(), "own", nil},
		{freeEnhPreset, foreverBisGear(), "own", nil},
		{build{"21/30 Maelstrom 5, no hard casts, Enhancement gear", talents2130, "apls/melee_free.apl.json", false}, foreverBisGear(), "own", nil},
		{build{"21/30 Maelstrom 5, no hard casts, hybrid gear", talents2130, "apls/melee_free.apl.json", false}, foreverHybBisGear(), "own", nil},
		{build{"21/30 Maelstrom 5, bolt-chain, hybrid gear", talents2130, "apls/chain.apl.json", false}, foreverHybBisGear(), "own", nil},
		{build{"29/22 Flurry, bolt-chain", weave2922AK.Talents, "apls/chain.apl.json", false}, foreverHybBisGear(), "own", nil},
		{build{"29/22 caster-first, bolts and shocks, staff", talents2922Convection, "apls/caster_no_ss.apl.json", false}, foreverHybBisGear(), "own", jindosJudgement},
		{eleGate5, foreverEleBisGear(), "", nil},
		{build{"Ele 32/0/19, bolts and shocks", talentsElePreset, "apls/caster_no_ss.apl.json", true}, foreverEleBisGear(), "", nil},
		{elePreset, foreverEleBisGear(), "", nil},
	}
}

// TestDec4Hotfix runs the Enhancement, hybrid and Elemental rows before and after the 4 December hotfix
// (shaman.SetDec4Hotfix), each on top of the 10 November state. It writes before/ and after/ under
// $SPELLHANCE_DEC4_OUT.
func TestDec4Hotfix(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC4_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC4_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	defer shaman.SetDec4Hotfix(false)
	// SPELLHANCE_PIERCING_SHARE=1 runs both states under core.SpellPiercingShareModel.
	core.SpellPiercingShareModel = os.Getenv("SPELLHANCE_PIERCING_SHARE") == "1"
	defer func() { core.SpellPiercingShareModel = false }()
	for _, state := range []string{"before", "after"} {
		shaman.SetDec4Hotfix(state == "after")
		var runs []run
		for _, row := range dec4Rows() {
			for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
				runs = append(runs, run{Build: row.b, Gear: row.gear, Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: row.air, MainHand: row.main})
			}
		}
		runMatrix(t, runs, filepath.Join(out, state))
	}
}

// talents2130CoF is Jesse's second 21/30 (5 December): Reverberation and one Eye of the Storm point out, Call of Flame
// 3 and Trial by Fire 2 in.
const talents2130CoF = "0530331022101-05303203100510205"

// TestDec4Rotation tries Chain Lightning hard cast after Stormstrike (apls/mw_cl*: on one target only below 5
// Maelstrom stacks, with adds always) against instants alone, on the Maelstrom builds after the hotfix. It writes 1/
// and 3/ under $SPELLHANCE_DEC4_ROTATION_OUT. SPELLHANCE_DEC4_GEAR replaces the Enhancement BiS set.
func TestDec4Rotation(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC4_ROTATION_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC4_ROTATION_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	shaman.SetDec4Hotfix(true)
	core.SpellPiercingShareModel = true
	defer shaman.SetNov10Hotfix(false)
	defer shaman.SetDec4Hotfix(false)
	defer func() { core.SpellPiercingShareModel = false }()
	builds := [][2]string{{"21/30 Call of Flame", talents2130CoF}, {"21/30 Reverberation", talents2130}, {"8/35/8", talents8358}, {"8/36/7", talents8367}}
	for _, targets := range []int{1, 3} {
		rotations := [][2]string{{"instants only", "melee_free"}, {"Chain Lightning after Stormstrike below 5 stacks", "mw_cl"}}
		durations := []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
		if targets > 1 {
			rotations = [][2]string{{"instants only", "melee_free_aoe"}, {"Chain Lightning after Stormstrike", "mw_cl_aoe"}, {"Chain Lightning on cooldown", "melee_cl_aoe"}}
			durations = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute}
		}
		var runs []run
		for _, b := range builds {
			gear := foreverBisGear()
			if g := os.Getenv("SPELLHANCE_DEC4_GEAR_" + b[1][:3]); g != "" {
				gear = g
			}
			for _, rot := range rotations {
				for _, d := range durations {
					runs = append(runs, run{Build: build{b[0] + ", " + rot[0], b[1], "apls/" + rot[1] + ".apl.json", false}, Gear: gear,
						Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: targets})
				}
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}
