package spellhance

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

// Run 4 compares races for 8/36/7 with no hard casts, on a Forever BiS set built from Wowhead's
// Forever item data (testdata/forever-enh-bis.gear.json; RESULTS.md says how it was chosen). Run 5
// searched again under full buffs and uses that set.
func foreverBisGear() string {
	if fullBuffs() {
		return "testdata/forever-enh-bis-fullbuffs.gear.json"
	}
	return "testdata/forever-enh-bis.gear.json"
}

// Run 7 searched the same pool for the Elemental preset (testdata/forever-ele-bis*.gear.json), to stand in for
// high-end caster gear once the SoD caster set lost its Lava Burst bonuses.
func foreverEleBisGear() string {
	if fullBuffs() {
		return "testdata/forever-ele-bis-fullbuffs.gear.json"
	}
	return "testdata/forever-ele-bis.gear.json"
}

// And for the 29/22 weave (testdata/forever-hyb-bis*.gear.json), which wants both kinds of stat.
func foreverHybBisGear() string {
	if fullBuffs() {
		return "testdata/forever-hyb-bis-fullbuffs.gear.json"
	}
	return "testdata/forever-hyb-bis.gear.json"
}

// bisBuild is what the BiS weights and search score: 8/36/7 with no hard casts as an Orc, weighed against attack
// power; with BIS_BUILD=ele the Elemental preset, or with BIS_BUILD=hyb the 29/22 weave, as the default Windshaper
// Skyborne, weighed against spell power.
// talentsEle34 is the 34/12/5 Elemental build of 5 December: Eye of the Storm, Elemental Reach and Lightning Mastery, with
// Ancestral Knowledge 3 and Mental Dexterity 3.
const talentsEle34 = "4500331023121351-053030001-05"

// bisAir sets up the game state the BiS build is searched in and returns its air totem: the two Maelstrom builds of 5
// December run after the 10 November and 4 December hotfixes, under the share rule for piercing, with their own
// Windfury Totem. Every other build keeps the state its set was first searched in.
func bisAir() string {
	switch os.Getenv("BIS_BUILD") {
	case "mw2130", "mw8358", "mw13335":
		shaman.SetNov10Hotfix(true)
		shaman.SetDec4Hotfix(true)
		core.SpellPiercingShareModel = true
		return "own"
	case "flurry":
		shaman.SetNov10Hotfix(true)
		shaman.SetDec4Hotfix(true)
		core.SpellPiercingShareModel = true
		return "own"
	case "ele34", "ele35":
		shaman.SetNov10Hotfix(true)
		shaman.SetDec4Hotfix(true)
		core.SpellPiercingShareModel = true
	}
	return ""
}

func bisBuild() (build, proto.Race, proto.Stat) {
	switch os.Getenv("BIS_BUILD") {
	case "ele":
		return elePreset, proto.Race_RaceUnknown, proto.Stat_StatSpellDamage
	case "hyb":
		return weave2922, proto.Race_RaceUnknown, proto.Stat_StatSpellDamage
	case "ele35":
		return build{"Elemental 35/11/5, bolts and shocks", "5500331023121351-055000001-05", "apls/caster_no_ss.apl.json", true}, proto.Race_RaceUnknown, proto.Stat_StatSpellDamage
	case "flurry":
		return build{"29/22 Flurry, bolt-chain", weave2922AK.Talents, "apls/chain.apl.json", false}, proto.Race_RaceUnknown, proto.Stat_StatSpellDamage
	case "ele34":
		return build{"Elemental 34/12/5, bolts and shocks", talentsEle34, "apls/caster_no_ss.apl.json", true}, proto.Race_RaceUnknown, proto.Stat_StatSpellDamage
	case "mw13335":
		return build{"13/33/5 Elemental Devastation, instants only", talents13335EDev, "apls/melee_free.apl.json", false}, proto.Race_RaceUnknown, proto.Stat_StatAttackPower
	case "mw2130":
		return build{"21/30 Call of Flame, instants only", talents2130CoF, "apls/melee_free.apl.json", false}, proto.Race_RaceUnknown, proto.Stat_StatAttackPower
	case "mw8358":
		return build{"8/35/8, instants only", talents8358, "apls/melee_free.apl.json", false}, proto.Race_RaceUnknown, proto.Stat_StatAttackPower
	}
	return melee8367, proto.Race_RaceOrc, proto.Stat_StatAttackPower
}

var raceRows = []proto.Race{proto.Race_RaceOrc, proto.Race_RaceDwarf, proto.Race_RaceWindshaperSkyborne}

// The stats the BiS search weighs, by their index in the item database.
var weighedStats = []proto.Stat{
	proto.Stat_StatStrength, proto.Stat_StatAgility, proto.Stat_StatIntellect, proto.Stat_StatSpellDamage,
	proto.Stat_StatNatureDamage, proto.Stat_StatFireDamage, proto.Stat_StatSpellHitRating, proto.Stat_StatSpellCritRating,
	proto.Stat_StatAttackPower, proto.Stat_StatMeleeHitRating, proto.Stat_StatMeleeCritRating,
	proto.Stat_StatMeleeHasteRating, proto.Stat_StatSpellHasteRating, proto.Stat_StatSpellPiercing, proto.Stat_StatExpertiseRating, proto.Stat_StatArmorPenetration, proto.Stat_StatMP5,
}

// TestBisStatWeights writes the stat weights of bisBuild (EP, its reference stat = 1) on the gear in
// $BIS_WEIGHTS_GEAR to $BIS_WEIGHTS_OUT, for the BiS search.
func TestBisStatWeights(t *testing.T) {
	gearFile, out := os.Getenv("BIS_WEIGHTS_GEAR"), os.Getenv("BIS_WEIGHTS_OUT")
	if gearFile == "" || out == "" {
		t.Skip("set BIS_WEIGHTS_GEAR and BIS_WEIGHTS_OUT to compute the weights")
	}
	b, race, reference := bisBuild()
	r := run{Build: b, Gear: gearFile, Duration: 3 * time.Minute, ReactionMs: 150, Iterations: matrixIterations(t), Seed: 7,
		Race: race, Air: bisAir()}
	request := r.request()
	result := core.StatWeights(&proto.StatWeightsRequest{
		Player:       request.Raid.Parties[0].Players[0],
		RaidBuffs:    request.Raid.Buffs,
		PartyBuffs:   request.Raid.Parties[0].Buffs,
		Debuffs:      request.Raid.Debuffs,
		Encounter:    request.Encounter,
		SimOptions:   request.SimOptions,
		StatsToWeigh: weighedStats,
		// Hit rating as a bonus stat moves nothing here, so hit is weighed in percent.
		PseudoStatsToWeigh: []proto.PseudoStat{proto.PseudoStat_PseudoStatMainHandDps,
			proto.PseudoStat_PseudoStatMeleeHitPercent, proto.PseudoStat_PseudoStatSpellHitPercent},
		EpReferenceStat: reference,
	})
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	ep := map[string]float64{}
	for _, s := range weighedStats {
		ep[s.String()] = result.Dps.EpValues.Stats[s]
	}
	for _, s := range []proto.PseudoStat{proto.PseudoStat_PseudoStatMainHandDps, proto.PseudoStat_PseudoStatMeleeHitPercent,
		proto.PseudoStat_PseudoStatSpellHitPercent} {
		ep[s.String()] = result.Dps.EpValues.PseudoStats[s]
	}
	raw, _ := json.MarshalIndent(ep, "", "  ")
	if err := os.WriteFile(out, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s", raw)
}

// TestSpellhanceRaceMatrix runs 8/36/7 with no hard casts as an Orc, a Dwarf and a Windshaper Skyborne
// on the Forever BiS set, and writes results.csv and sources.csv to $SPELLHANCE_RACE_OUT. Racials are
// the 26 October notes'. Every race gets the same buffs, so only the racials differ.
func TestSpellhanceRaceMatrix(t *testing.T) {
	out := os.Getenv("SPELLHANCE_RACE_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_RACE_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	var runs []run
	for _, mob := range []proto.MobType{proto.MobType_MobTypeUnknown, proto.MobType_MobTypeElemental, proto.MobType_MobTypeBeast} {
		for _, race := range raceRows {
			for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute} {
				for _, reaction := range []int32{150, 10} {
					if mob != proto.MobType_MobTypeUnknown && reaction != 150 {
						continue
					}
					runs = append(runs, run{Build: melee8367, Gear: foreverBisGear(), Duration: d, ReactionMs: reaction,
						Iterations: iterations, Seed: 7, Race: race, MobType: mob})
				}
			}
		}
	}
	runMatrix(t, runs, out)
}
