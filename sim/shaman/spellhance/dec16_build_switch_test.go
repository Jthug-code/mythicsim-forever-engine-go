package spellhance

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/shaman"
)

// talentsEle31416 is the 31/4/16 Jesse weighed against his 35/5/11 on 16 December: it drops Eye of the Storm, one
// point of Elemental Reach and one of Thundering Strikes for Natural Grace 1, Healing Focus 3 and Mana Tide Totem.
const talentsEle31416 = "5500331020111351-04-050150031001"

// talentsEle31416Mind is the same 31/4/16 with Mindfulness 3/3 where Jesse's link has Healing Focus 3/3.
const talentsEle31416Mind = "5500331020111351-04-053150001001"

// TestDec16BuildSwitch runs the 35/5/11 and the 31/4/16 side by side on the Elemental set. With SPELLHANCE_BUFFS=none
// it is the dungeon case (three targets for 3 minutes, and one target for 5); otherwise the raid boss for 5 and 10
// minutes. The sim has no spell pushback, so Eye of the Storm costs nothing here; what shows is the 1% crit lost and
// the Mana Tide Totem gained. It writes to $SPELLHANCE_BUILD_SWITCH_OUT.
func TestDec16BuildSwitch(t *testing.T) {
	out := os.Getenv("SPELLHANCE_BUILD_SWITCH_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_BUILD_SWITCH_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	// SPELLHANCE_MANA_TIDE=dec15 adds the 15 December buff: 25% more mana from the totem.
	buffs.ManaTideDec15 = os.Getenv("SPELLHANCE_MANA_TIDE") == "dec15"
	defer func() { buffs.ManaTideDec15 = false }()
	type scene struct {
		apl     string
		targets int
		d       time.Duration
	}
	scenes := []scene{{"apls/ws/lb_fs_pct40.apl.json", 1, 5 * time.Minute}, {"apls/ws/lb_fs_pct40.apl.json", 1, 10 * time.Minute}}
	if noBuffs() {
		scenes = []scene{{"apls/ws/caster_aoe_pct80.apl.json", 3, 3 * time.Minute}, {"apls/ws/lb_fs_pct80.apl.json", 1, 5 * time.Minute}}
	}
	var runs []run
	for _, s := range scenes {
		for _, b := range []struct{ name, talents string }{{"35/5/11", talentsEle35511}, {"31/4/16", talentsEle31416},
			{"31/4/16 Mindfulness", talentsEle31416Mind}} {
			runs = append(runs, run{Build: build{b.name, b.talents, s.apl, true}, Gear: "testdata/forever-ele35-bis-fullbuffs.gear.json",
				Duration: s.d, ReactionMs: 150, Iterations: iterations, Seed: 7, Targets: s.targets})
		}
	}
	runMatrix(t, runs, out)
}

// TestDec16Ele31416Weights is TestDec7Ele35511Weights on the 31/4/16, with the 15 December Mana Tide Totem: one bump of
// each stat on the raid boss (or, with SPELLHANCE_BUFFS=none, the unbuffed three-target pack). It writes to
// $SPELLHANCE_ELE31416_WEIGHTS_OUT.
func TestDec16Ele31416Weights(t *testing.T) {
	out := os.Getenv("SPELLHANCE_ELE31416_WEIGHTS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_ELE31416_WEIGHTS_OUT to run the weights")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	buffs.ManaTideDec15 = true
	defer func() { buffs.ManaTideDec15 = false }()
	apl, targets, d := "apls/ws/lb_fs_pct40.apl.json", 1, 5*time.Minute
	if noBuffs() {
		apl, targets, d = "apls/ws/caster_aoe_pct80.apl.json", 3, 3*time.Minute
	}
	hasteBump := 20.0
	if os.Getenv("SPELLHANCE_WEIGHTS_SCENE") == "pack" {
		// A raid pack: three targets with full buffs, Chain Lightning on cooldown and spammed during Lightning Mastery.
		// Haste is bumped by 100, past the step at about 20 where one more Chain Lightning fits in Lightning Mastery,
		// so the weight is its value over a stretch and not that one step.
		apl, targets, hasteBump = "apls/ws/lb_fs_pct40_cl.apl.json", 3, 100
	}
	bumps := []struct {
		name  string
		bonus stats.Stats
	}{
		{"base|0", stats.Stats{}},
		{"Intellect|50", stats.Stats{stats.Intellect: 50}},
		{"Spell power|50", stats.Stats{stats.SpellDamage: 50}},
		{"Crit rating|28", stats.Stats{stats.SpellCritRating: 28}},
		{"Hit rating|-20", stats.Stats{stats.SpellHitRating: -20}},
		{fmt.Sprintf("Haste rating|%.0f", hasteBump), stats.Stats{stats.SpellHasteRating: hasteBump}},
		{"Mana per 5|20", stats.Stats{stats.MP5: 20}},
		{"Spell piercing|20", stats.Stats{stats.SpellPiercing: 20}},
	}
	var runs []run
	for _, bump := range bumps {
		runs = append(runs, run{Build: build{"weights|" + bump.name, talentsEle31416, apl, true}, Gear: "testdata/forever-ele35-bis-fullbuffs.gear.json",
			Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Targets: targets, Bonus: bump.bonus})
	}
	runMatrix(t, runs, out)
}

// TestDec19SpiritcallerStorm prices the bonuses of The Spiritcaller's Storm on the 31/4/16 with full buffs. The
// five-piece bonus brings Lightning Mastery back 30 seconds sooner, and Lightning Mastery's worth is Chain Lightning
// without its cooldown, so three rotations are run: bolts and Flame Shock only (the rotation the weights use, which
// never casts Chain Lightning), the same with Chain Lightning spammed while Lightning Mastery is up, and with Chain
// Lightning on cooldown as well. Each on one and three targets, for 5 minutes, without and with the bonus, plus 50
// spell power for scale. $SPELLHANCE_SET_OUT gets plain/ and five/.
func TestDec19SpiritcallerStorm(t *testing.T) {
	out := os.Getenv("SPELLHANCE_SET_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_SET_OUT to run the set bonus")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	buffs.ManaTideDec15 = true
	defer func() { buffs.ManaTideDec15 = false }()
	for _, five := range []bool{false, true} {
		shaman.SetSpiritcallerStorm5(five)
		var runs []run
		for _, targets := range []int{1, 3} {
			for _, apl := range []string{"lb_fs_pct40", "lb_fs_pct40_lmcl", "lb_fs_pct40_cl"} {
				for _, b := range []struct {
					name  string
					bonus stats.Stats
				}{{"none", stats.Stats{}}, {"spell power 50", stats.Stats{stats.SpellDamage: 50}}} {
					runs = append(runs, run{Build: build{fmt.Sprintf("%s|%d targets|%s", apl, targets, b.name), talentsEle31416, "apls/ws/" + apl + ".apl.json", true},
						Gear: "testdata/forever-ele35-bis-fullbuffs.gear.json", Duration: 5 * time.Minute, ReactionMs: 150, Iterations: iterations,
						Seed: 7, Targets: targets, Bonus: b.bonus})
				}
			}
		}
		name := "plain"
		if five {
			name = "five"
		}
		runMatrix(t, runs, out+"/"+name)
	}
	shaman.SetSpiritcallerStorm5(false)
}

// TestDec19HasteStacking asks what haste is worth as it is stacked on the 31/4/16 with full buffs, and whether
// Lightning Mastery changes that. Lightning Mastery already takes half a second off Lightning Bolt, so while it is
// up a bolt sits near the global cooldown and more haste may add nothing. Haste rating 0 to 250 in steps of 50, on
// one target casting bolts and on three targets with Chain Lightning (spammed during Lightning Mastery, and on
// cooldown too), for 5 minutes. $SPELLHANCE_HASTE_OUT gets results.csv.
func TestDec19HasteStacking(t *testing.T) {
	out := os.Getenv("SPELLHANCE_HASTE_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_HASTE_OUT to run the haste ladder")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	buffs.ManaTideDec15 = true
	defer func() { buffs.ManaTideDec15 = false }()
	var runs []run
	for _, sc := range []struct {
		apl     string
		targets int
	}{{"lb_fs_pct40", 1}, {"lb_fs_pct40_lmcl", 3}, {"lb_fs_pct40_cl", 3}} {
		step, top := 50, 250
		if os.Getenv("SPELLHANCE_HASTE_FINE") != "" { // 10-point steps to 120, to see where one more cast fits in Lightning Mastery
			step, top = 10, 120
		}
		for haste := 0; haste <= top; haste += step {
			for _, extra := range []stats.Stats{{}, {stats.SpellDamage: 50}} {
				bonus := extra
				bonus[stats.SpellHasteRating] = float64(haste)
				runs = append(runs, run{Build: build{fmt.Sprintf("%s|%d|%d|%.0f", sc.apl, sc.targets, haste, extra[stats.SpellDamage]), talentsEle31416,
					"apls/ws/" + sc.apl + ".apl.json", true}, Gear: "testdata/forever-ele35-bis-fullbuffs.gear.json", Duration: 5 * time.Minute,
					ReactionMs: 150, Iterations: iterations, Seed: 7, Targets: sc.targets, Bonus: bonus})
			}
		}
	}
	runMatrix(t, runs, out)
}

// TestDec19SetBonusWithHaste asks whether the five-piece bonus of The Spiritcaller's Storm is worth more as haste is
// stacked: more casts fit in each Lightning Mastery, and the bonus brings more of them. Haste rating 0, 100, 200,
// 300 and 500 (the bolt reaches the 1 second floor at 50% during Lightning Mastery), without and with the bonus, on
// one target casting bolts and on three with Chain Lightning spammed during Lightning Mastery.
// $SPELLHANCE_SET_HASTE_OUT gets plain/ and five/.
func TestDec19SetBonusWithHaste(t *testing.T) {
	out := os.Getenv("SPELLHANCE_SET_HASTE_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_SET_HASTE_OUT to run it")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	buffs.ManaTideDec15 = true
	defer func() { buffs.ManaTideDec15 = false }()
	for _, five := range []bool{false, true} {
		shaman.SetSpiritcallerStorm5(five)
		var runs []run
		for _, sc := range []struct {
			apl     string
			targets int
		}{{"lb_fs_pct40", 1}, {"lb_fs_pct40_lmcl", 3}} {
			for _, haste := range []float64{0, 100, 200, 300, 500} {
				for _, sp := range []float64{0, 50} {
					runs = append(runs, run{Build: build{fmt.Sprintf("%s|%d|%.0f|%.0f", sc.apl, sc.targets, haste, sp), talentsEle31416,
						"apls/ws/" + sc.apl + ".apl.json", true}, Gear: "testdata/forever-ele35-bis-fullbuffs.gear.json", Duration: 5 * time.Minute,
						ReactionMs: 150, Iterations: iterations, Seed: 7, Targets: sc.targets,
						Bonus: stats.Stats{stats.SpellHasteRating: haste, stats.SpellDamage: sp}})
				}
			}
		}
		name := "plain"
		if five {
			name = "five"
		}
		runMatrix(t, runs, out+"/"+name)
	}
	shaman.SetSpiritcallerStorm5(false)
}

// TestDec19PackWeights measures stat weights on a raid pack for all three Elemental builds: three targets with full
// buffs for 5 minutes, Chain Lightning on cooldown and spammed during Lightning Mastery (the rotation of
// SPELLHANCE_WEIGHTS_SCENE=pack). The harness's race is Windshaper Skyborne, so Wind Blessed's 2% haste and
// Elemental Insight are in every run. $SPELLHANCE_PACK_WEIGHTS_OUT gets one folder a build.
func TestDec19PackWeights(t *testing.T) {
	out := os.Getenv("SPELLHANCE_PACK_WEIGHTS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_PACK_WEIGHTS_OUT to run the pack weights")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	buffs.ManaTideDec15 = true
	defer func() { buffs.ManaTideDec15 = false }()
	bumps := []struct {
		name  string
		bonus stats.Stats
	}{
		{"base|0", stats.Stats{}},
		{"Intellect|50", stats.Stats{stats.Intellect: 50}},
		{"Spell power|50", stats.Stats{stats.SpellDamage: 50}},
		{"Crit rating|28", stats.Stats{stats.SpellCritRating: 28}},
		{"Hit rating|-20", stats.Stats{stats.SpellHitRating: -20}},
		{"Haste rating|100", stats.Stats{stats.SpellHasteRating: 100}},
		{"Mana per 5|20", stats.Stats{stats.MP5: 20}},
		{"Spell piercing|20", stats.Stats{stats.SpellPiercing: 20}},
	}
	for _, b := range []struct{ dir, talents string }{{"35-11-5", "5500331023121351-055000001-05"}, {"35-5-11", talentsEle35511}, {"31-4-16", talentsEle31416}} {
		var runs []run
		for _, bump := range bumps {
			runs = append(runs, run{Build: build{"weights|" + bump.name, b.talents, "apls/ws/lb_fs_pct40_cl.apl.json", true},
				Gear: "testdata/forever-ele35-bis-fullbuffs.gear.json", Duration: 5 * time.Minute, ReactionMs: 150, Iterations: iterations,
				Seed: 7, Targets: 3, Bonus: bump.bonus})
		}
		runMatrix(t, runs, out+"/"+b.dir)
	}
}

// TestDec19ElementalTarget puts the 31/4/16 against an Elemental, as most of Molten Core is, to see what the
// Skyborne's Elemental Insight (5% more damage to Elementals) does to the worth of spell power: the default target
// and an Elemental, on one target casting bolts and on the three-target pack, at base and with 50 spell power.
// $SPELLHANCE_ELEMENTAL_OUT gets results.csv.
func TestDec19ElementalTarget(t *testing.T) {
	out := os.Getenv("SPELLHANCE_ELEMENTAL_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_ELEMENTAL_OUT to run it")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	buffs.ManaTideDec15 = true
	defer func() { buffs.ManaTideDec15 = false }()
	var runs []run
	for _, sc := range []struct {
		apl     string
		targets int
	}{{"lb_fs_pct40", 1}, {"lb_fs_pct40_cl", 3}} {
		for _, mob := range []proto.MobType{proto.MobType_MobTypeUnknown, proto.MobType_MobTypeElemental} {
			for _, sp := range []float64{0, 50} {
				runs = append(runs, run{Build: build{fmt.Sprintf("%s|%d|%s|%.0f", sc.apl, sc.targets, mob, sp), talentsEle31416,
					"apls/ws/" + sc.apl + ".apl.json", true}, Gear: "testdata/forever-ele35-bis-fullbuffs.gear.json", Duration: 5 * time.Minute,
					ReactionMs: 150, Iterations: iterations, Seed: 7, Targets: sc.targets, MobType: mob, Bonus: stats.Stats{stats.SpellDamage: sp}})
			}
		}
	}
	runMatrix(t, runs, out)
}

// TestDec19SpellhancePackWeights is the raid pack for the caster-first 29/22 the Spellhance gear page ranks for:
// three targets with full buffs for 5 minutes on a staff, the page's bolts-and-shocks rotation with Chain Lightning
// on cooldown (the build has no Lightning Mastery). One bump of each stat the page weighs.
// $SPELLHANCE_29_22_PACK_OUT gets results.csv.
func TestDec19SpellhancePackWeights(t *testing.T) {
	out := os.Getenv("SPELLHANCE_29_22_PACK_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_29_22_PACK_OUT to run the pack weights")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	bumps := []struct {
		name  string
		bonus stats.Stats
	}{
		{"base|0", stats.Stats{}},
		{"Intellect|50", stats.Stats{stats.Intellect: 50}},
		{"Spell power|50", stats.Stats{stats.SpellDamage: 50}},
		{"Crit rating|28", stats.Stats{stats.SpellCritRating: 28, stats.MeleeCritRating: 28}},
		{"Hit rating|20", stats.Stats{stats.SpellHitRating: 20, stats.MeleeHitRating: 20}},
		{"Hit rating down|-20", stats.Stats{stats.SpellHitRating: -20, stats.MeleeHitRating: -20}},
		{"Haste rating|100", stats.Stats{stats.SpellHasteRating: 100, stats.MeleeHasteRating: 100}},
		{"Strength|50", stats.Stats{stats.Strength: 50}},
		{"Agility|50", stats.Stats{stats.Agility: 50}},
		{"Attack power|100", stats.Stats{stats.AttackPower: 100}},
		{"Mana per 5|20", stats.Stats{stats.MP5: 20}},
		{"Spell piercing|20", stats.Stats{stats.SpellPiercing: 20}},
	}
	var runs []run
	for _, apl := range []string{"caster_no_ss", "caster_no_ss_cl"} {
		for _, bump := range bumps {
			runs = append(runs, run{Build: build{apl + "|" + bump.name, talents2922Convection, "apls/" + apl + ".apl.json", false},
				Gear: foreverHybBisGear(), Duration: 5 * time.Minute, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own",
				MainHand: &proto.ItemSpec{Id: 19884, Enchant: 8211}, Targets: 3, Bonus: bump.bonus})
		}
	}
	runMatrix(t, runs, out)
}

// TestDec27Flasks asks which flask an Enhancement shaman should drink on the 13/33/5 (the page's build): Flask of
// Supreme Power (+150 spell power anywhere) or Flask of Natural Aggression (+30 Stamina, and 2% crit only in Mount
// Hyjal, Hyjal Summit and the Barrow Deeps). One, three and five targets for 5 minutes with full buffs, instants only
// on one target and Chain Lightning on cooldown on packs. $SPELLHANCE_FLASK_OUT gets <targets>/.
func TestDec27Flasks(t *testing.T) {
	out := os.Getenv("SPELLHANCE_FLASK_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_FLASK_OUT to run it")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	buffs.ManaTideDec15 = true
	defer func() { buffs.ManaTideDec15 = false }()
	flasks := []struct {
		name  string
		bonus stats.Stats
	}{
		{"none", stats.Stats{}},
		{"Supreme Power", stats.Stats{stats.SpellDamage: 150}},
		{"Natural Aggression", stats.Stats{stats.SpellCritRating: 28, stats.MeleeCritRating: 28}},
	}
	for _, targets := range []int{1, 3, 5} {
		apl := "melee_free"
		if targets > 1 {
			apl = "melee_cl_aoe"
		}
		var runs []run
		for _, f := range flasks {
			runs = append(runs, run{Build: build{f.name, talents13335EDev, "apls/" + apl + ".apl.json", false}, Gear: "testdata/forever-mw13335-bis-fullbuffs.gear.json",
				Duration: 5 * time.Minute, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: targets, Bonus: f.bonus})
		}
		runMatrix(t, runs, fmt.Sprintf("%s/%d", out, targets))
	}
}

// Jesse's two Enhancement builds of 27 December: the 8/33/10 he plays (Convection, Tidal Focus, Mindfulness) and the
// 18/33/0 he is weighing (Concussion, Call of Flame, Trial by Fire, Elemental Alacrity, no Restoration).
const (
	talentsEnh8_33_10 = "503-052030311051212151-053002"
	talentsEnh18_33_0 = "05303310201-052030311051212151"
	// The middle option: no Trial by Fire (it needs 15 Elemental points above it), so Tidal Focus's 5% hit stays and the
	// Elemental points go to Concussion, Elemental Devastation, Call of Flame and two of Elemental Alacrity.
	talentsEnh13_33_5 = "053023-052030311051212151-5"
)

// TestDec27EnhBuilds runs both on the Enhancement best-in-slot set with full buffs for 5 minutes, on one target
// (instants only), three and five targets (instants with Magma Totem and Fire Nova, and with Chain Lightning on
// cooldown as well). The 18/33/0 loses Tidal Focus's 5% hit, so it is run as it stands and with 50 hit rating found
// in gear. $SPELLHANCE_ENH_BUILDS_OUT gets <targets>/.
func TestDec27EnhBuilds(t *testing.T) {
	out := os.Getenv("SPELLHANCE_ENH_BUILDS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_ENH_BUILDS_OUT to run it")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	for _, targets := range []int{1, 3, 5} {
		rotations := [][2]string{{"instants", "melee_free"}}
		if targets > 1 {
			rotations = [][2]string{{"instants and totems", "melee_free_aoe"}, {"with Chain Lightning", "melee_cl_aoe"}}
		}
		var runs []run
		for _, rot := range rotations {
			for _, b := range []struct {
				name, talents string
				hit           float64
			}{{"8/33/10", talentsEnh8_33_10, 0}, {"13/33/5", talentsEnh13_33_5, 0}, {"18/33/0", talentsEnh18_33_0, 0}, {"18/33/0 +50 hit", talentsEnh18_33_0, 50}} {
				runs = append(runs, run{Build: build{b.name + ", " + rot[0], b.talents, "apls/" + rot[1] + ".apl.json", false}, Gear: foreverBisGear(),
					Duration: 5 * time.Minute, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: targets,
					Bonus: stats.Stats{stats.SpellHitRating: b.hit, stats.MeleeHitRating: b.hit}})
			}
		}
		runMatrix(t, runs, fmt.Sprintf("%s/%d", out, targets))
	}
}

// TestDec28EnhBuildWeights measures stat weights for the two Enhancement builds on the gear page, on the Enhancement
// best-in-slot set with full buffs for 5 minutes: a lone boss (instants only) and a pack of three (instants with
// Magma Totem and Fire Nova). The 18/33/0 has no Tidal Focus, so it runs with 50 hit rating added (the gear it needs to
// reach the cap) and hit is bumped down from there. $SPELLHANCE_ENH_WEIGHTS_OUT gets <build>-<scene>/.
func TestDec28EnhBuildWeights(t *testing.T) {
	out := os.Getenv("SPELLHANCE_ENH_WEIGHTS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_ENH_WEIGHTS_OUT to run it")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	bumps := []struct {
		name  string
		bonus stats.Stats
	}{
		{"base|0", stats.Stats{}},
		{"Attack power|100", stats.Stats{stats.AttackPower: 100}},
		{"Strength|50", stats.Stats{stats.Strength: 50}},
		{"Agility|50", stats.Stats{stats.Agility: 50}},
		{"Intellect|50", stats.Stats{stats.Intellect: 50}},
		{"Spell power|50", stats.Stats{stats.SpellDamage: 50}},
		{"Crit rating|28", stats.Stats{stats.SpellCritRating: 28, stats.MeleeCritRating: 28}},
		{"Hit rating|-20", stats.Stats{stats.SpellHitRating: -20, stats.MeleeHitRating: -20}},
		{"Haste rating|20", stats.Stats{stats.SpellHasteRating: 20, stats.MeleeHasteRating: 20}},
		{"Spell piercing|20", stats.Stats{stats.SpellPiercing: 20}},
	}
	for _, b := range []struct {
		dir, talents string
		hit          float64
	}{{"13-33-5", "0534001-055030310051202051-05", 0}, {"18-33-0", talentsEnh18_33_0, 50}} {
		for _, sc := range []struct {
			dir, apl string
			targets  int
		}{{"boss", "melee_free", 1}, {"pack", "melee_free_aoe", 3}} {
			var runs []run
			for _, bump := range bumps {
				bonus := bump.bonus
				bonus[stats.SpellHitRating] += b.hit
				bonus[stats.MeleeHitRating] += b.hit
				runs = append(runs, run{Build: build{"weights|" + bump.name, b.talents, "apls/" + sc.apl + ".apl.json", false}, Gear: foreverBisGear(),
					Duration: 5 * time.Minute, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: sc.targets, Bonus: bonus})
			}
			runMatrix(t, runs, out+"/"+b.dir+"-"+sc.dir)
		}
	}
}
