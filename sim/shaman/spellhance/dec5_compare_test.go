package spellhance

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

// talents13335 is a Maelstrom build of 5 December that gives up Spirit Weapons, Improved Stormstrike and two points
// of Restoration for Concussion and Reverberation.
const talents13335 = "2505001-055032031005102051-05"

// talents13335EDev moves Convection and a point of Reverberation into Elemental Devastation.
const talents13335EDev = "0534001-055032031005102051-05"

func afterDec4() func() {
	shaman.SetNov10Hotfix(true)
	shaman.SetDec4Hotfix(true)
	core.SpellPiercingShareModel = true
	return func() {
		shaman.SetNov10Hotfix(false)
		shaman.SetDec4Hotfix(false)
		core.SpellPiercingShareModel = false
	}
}

func foreverEle34BisGear() string {
	if fullBuffs() {
		return "testdata/forever-ele34-bis-fullbuffs.gear.json"
	}
	return "testdata/forever-ele34-bis.gear.json"
}

// TestDec5Enh puts the 13/33/5 against the 8/36/7 on the Enhancement BiS set after the 4 December hotfix, on one,
// three and five targets. It writes <targets>/ under $SPELLHANCE_DEC5_ENH_OUT.
func TestDec5Enh(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC5_ENH_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC5_ENH_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	for _, targets := range []int{1, 3, 5} {
		rotations := [][2]string{{"instants only", "melee_free"}}
		durations := []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
		if targets > 1 {
			rotations = [][2]string{{"instants only", "melee_free_aoe"}, {"Chain Lightning on cooldown", "melee_cl_aoe"}}
			durations = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute}
		}
		var runs []run
		for _, b := range [][2]string{{"8/36/7", talents8367}, {"13/33/5", talents13335}, {"13/33/5 Elemental Devastation", talents13335EDev}} {
			for _, rot := range rotations {
				for _, d := range durations {
					runs = append(runs, run{Build: build{b[0] + ", " + rot[0], b[1], "apls/" + rot[1] + ".apl.json", false}, Gear: foreverBisGear(),
						Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: targets})
				}
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}

// TestDec5Ele34 puts the 34/12/5 Elemental on its own BiS set against the 29/22 on the hybrid set and the Elemental
// preset on its set, after the 4 December hotfix, on one, three and five targets. It writes <targets>/ under
// $SPELLHANCE_DEC5_ELE34_OUT.
func TestDec5Ele34(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC5_ELE34_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC5_ELE34_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	for _, targets := range []int{1, 3, 5} {
		durations := []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
		rows := []dec4Row{
			{build{"Elemental 34/12/5, own set", talentsEle34, "apls/caster_no_ss.apl.json", true}, foreverEle34BisGear(), "", nil},
			{build{"Elemental 34/12/5, Elemental set", talentsEle34, "apls/caster_no_ss.apl.json", true}, foreverEleBisGear(), "", nil},
			{build{"Elemental 32/0/19, Elemental set", talentsElePreset, "apls/caster_no_ss.apl.json", true}, foreverEleBisGear(), "", nil},
			{build{"29/22 Flurry, bolt-chain", weave2922AK.Talents, "apls/chain.apl.json", false}, foreverHybBisGear(), "own", nil},
			{build{"29/22 caster-first, staff", talents2922Convection, "apls/caster_no_ss.apl.json", false}, foreverHybBisGear(), "own", jindosJudgement},
		}
		if targets > 1 {
			durations = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute}
			for i := range rows {
				rows[i].b.APL = "apls/caster_aoe.apl.json"
			}
			rows[3].b.APL = "apls/melee_cl_aoe.apl.json"
			rows[3].b.Label = "29/22 Flurry, melee with Chain Lightning"
		}
		var runs []run
		for _, row := range rows {
			for _, d := range durations {
				runs = append(runs, run{Build: row.b, Gear: row.gear, Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: row.air, MainHand: row.main, Targets: targets})
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}

// TestDec5EnhWeapons swaps two-handers into the Enhancement BiS set under the Elemental Devastation 13/33/5, each with
// Crusader unless id:enchant says otherwise, to check the gear page's weapon ranking. SPELLHANCE_DEC5_WEAPONS lists item ids; it writes to
// $SPELLHANCE_DEC5_WEAPONS_OUT.
func TestDec5EnhWeapons(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC5_WEAPONS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC5_WEAPONS_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	var runs []run
	for _, f := range strings.Fields(os.Getenv("SPELLHANCE_DEC5_WEAPONS")) {
		id, enchant := 0, 1900
		if _, err := fmt.Sscanf(strings.ReplaceAll(f, ":", " "), "%d %d", &id, &enchant); err != nil && id == 0 {
			t.Fatal(err)
		}
		runs = append(runs, run{Build: build{"13/33/5 Elemental Devastation, weapon " + f, talents13335EDev, "apls/melee_free.apl.json", false}, Gear: foreverBisGear(),
			Duration: 5 * time.Minute, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", MainHand: &proto.ItemSpec{Id: int32(id), Enchant: int32(enchant)}})
	}
	runMatrix(t, runs, out)
}

// TestDec5Trinket resims the 35/11/5 Elemental and the Flurry 29/22 on their sets before the 5 December search, with
// Natural Power on the gloves and Eye of Moam kept, and on the searched sets with The Restrained Essence of Sapphiron,
// across fight lengths and target counts. It writes <targets>/ under $SPELLHANCE_DEC5_TRINKET_OUT.
func TestDec5Trinket(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC5_TRINKET_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC5_TRINKET_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	ele := build{"Elemental 35/11/5", "5500331023121351-055000001-05", "apls/caster_no_ss.apl.json", true}
	flurry := build{"29/22 Flurry", weave2922AK.Talents, "apls/chain.apl.json", false}
	rows := []dec4Row{
		{ele, foreverEleBisGear(), "", nil}, {ele, "testdata/pen-sets/ele35-moam.gear.json", "", nil}, {ele, "testdata/forever-ele35-bis-fullbuffs.gear.json", "", nil},
		{flurry, foreverHybBisGear(), "own", nil}, {flurry, "testdata/pen-sets/flurry-moam.gear.json", "own", nil}, {flurry, "testdata/forever-flurry-bis-fullbuffs.gear.json", "own", nil},
	}
	names := []string{"old set", "Natural Power, Eye of Moam", "searched set"}
	for _, targets := range []int{1, 3} {
		durations := []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
		if targets > 1 {
			durations = durations[:3]
		}
		var runs []run
		for i, row := range rows {
			b := row.b
			b.Label += ", " + names[i%3]
			if targets > 1 {
				b.APL = "apls/caster_aoe.apl.json"
				if !b.Elemental {
					b.APL = "apls/melee_cl_aoe.apl.json"
				}
			}
			for _, d := range durations {
				runs = append(runs, run{Build: b, Gear: row.gear, Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: row.air, Targets: targets})
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}
