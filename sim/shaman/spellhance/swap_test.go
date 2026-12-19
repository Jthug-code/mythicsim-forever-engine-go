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

// Weapons for the swap runs, from the engine's item data. The caster ones carry the caster enchant the 29/22 BiS set
// uses (8211), the two-handers Crusader (1900).
var (
	ironbarkStaff   = &proto.ItemSpec{Id: 20069, Enchant: 8211} // 3.4 speed, 88 spell power, 15 Int, 28 crit
	jindosJudgement = &proto.ItemSpec{Id: 19884, Enchant: 8211} // 3.3 speed, 94 spell power, 20 hit, 14 mana per 5
	arcaniteReaper  = &proto.ItemSpec{Id: 12784, Enchant: 1900} // 3.8 speed, 53.8 DPS, 62 attack power
	darkEdge        = &proto.ItemSpec{Id: 21134, Enchant: 1900} // 3.5 speed, 86.6 DPS, 35 Str: the Enhancement BiS weapon
	edwardsHand     = &proto.ItemSpec{Id: 2243, Enchant: 8211}  // one-hand mace, 90 spell power, 13 Int
	therazanesTouch = &proto.ItemSpec{Id: 19315}                // off hand, 31 spell power
)

// TestNov10Swap is the weapon-swap question under the hotfix.
//
// One target: 29/22 on its BiS set with a caster staff, the current rotation (bolt-chain) against a fixed
// Stormstrike loop, with and without a two-hander swapped in for Stormstrike (apls/ss_loop_*). Loop A keeps
// Stormstrike on cooldown and idles a second; loop B fits a third bolt and lets it slip a second.
//
// Three targets: 29/22 and 8/36/7 in the Enhancement BiS set, melee with Magma Totem and Fire Nova, then with
// Chain Lightning hard cast on cooldown, then with caster weapons swapped in for that cast (apls/melee_cl_aoe*).
//
// It writes 1/ and 3/ under $SPELLHANCE_NOV10_SWAP_OUT; SPELLHANCE_BUFFS=full picks the full raid buffs.
func TestNov10Swap(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_SWAP_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_SWAP_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	// SPELLHANCE_SWAP_KEEPS_SWING=1 reruns it with a swap leaving the swing timer alone.
	if os.Getenv("SPELLHANCE_SWAP_KEEPS_SWING") != "" {
		core.ItemSwapRestartsSwing = false
		defer func() { core.ItemSwapRestartsSwing = true }()
	}
	talents := weave2922AK.Talents
	var runs []run
	add := func(label, tal, apl, gear string, main, swapMH, swapOH *proto.ItemSpec, targets int, ds []time.Duration) {
		for _, d := range ds {
			runs = append(runs, run{Build: build{label, tal, "apls/" + apl + ".apl.json", false}, Gear: gear, Duration: d, ReactionMs: 150,
				Iterations: iterations, Seed: 7, Air: "own", Targets: targets, MainHand: main, SwapMH: swapMH, SwapOH: swapOH})
		}
	}
	long := []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
	add("29/22 bolt-chain, BiS set as it is (Demolisher)", talents, "chain", foreverHybBisGear(), nil, nil, nil, 1, long)
	add("29/22 loop B, Demolisher, no swap", talents, "ss_loop_b", foreverHybBisGear(), nil, nil, nil, 1, long)
	for _, pair := range []struct {
		name          string
		staff, twoH   *proto.ItemSpec
		staffN, twoHN string
	}{
		{"pre-raid", ironbarkStaff, arcaniteReaper, "Ironbark Staff", "Arcanite Reaper"},
		{"raid", jindosJudgement, darkEdge, "Jin'do's Judgement", "Dark Edge of Insanity"},
	} {
		tag := " [" + pair.staffN + " / " + pair.twoHN + "]"
		add("29/22 bolt-chain, staff only"+tag, talents, "chain", foreverHybBisGear(), pair.staff, nil, nil, 1, long)
		add("29/22 bolt-chain, two-hander only"+tag, talents, "chain", foreverHybBisGear(), pair.twoH, nil, nil, 1, long)
		add("29/22 loop A, staff only"+tag, talents, "ss_loop_a", foreverHybBisGear(), pair.staff, nil, nil, 1, long)
		add("29/22 loop B, staff only"+tag, talents, "ss_loop_b", foreverHybBisGear(), pair.staff, nil, nil, 1, long)
		add("29/22 loop A, swap for Stormstrike"+tag, talents, "ss_loop_a_swap", foreverHybBisGear(), pair.staff, pair.twoH, nil, 1, long)
		add("29/22 loop B, swap for Stormstrike"+tag, talents, "ss_loop_b_swap", foreverHybBisGear(), pair.staff, pair.twoH, nil, 1, long)
	}
	runMatrix(t, runs, filepath.Join(out, "1"))

	for _, targets := range []int{2, 3, 5} {
		runs = nil
		short := []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute}
		for _, b := range []struct{ name, tal string }{{"29/22", talents}, {"8/36/7", talents8367}} {
			add(b.name+" melee, Magma + Fire Nova, no Chain Lightning", b.tal, "melee_free_aoe", foreverBisGear(), nil, nil, nil, targets, short)
			add(b.name+" melee + Chain Lightning on the two-hander", b.tal, "melee_cl_aoe", foreverBisGear(), nil, nil, nil, targets, short)
			add(b.name+" melee + Chain Lightning, swap to a caster staff", b.tal, "melee_cl_aoe_swap", foreverBisGear(), nil, jindosJudgement, nil, targets, short)
			add(b.name+" melee + Chain Lightning, swap to caster one-hand and off-hand", b.tal, "melee_cl_aoe_swap", foreverBisGear(), nil, edwardsHand, therazanesTouch, targets, short)
		}
		add("29/22 weave Chain Lightning in its own BiS set", talents, "weave_cl_aoe", foreverHybBisGear(), nil, nil, nil, targets, short)
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}

// TestNov10Externals asks what an Innervate and a Power Infusion from the group do to 29/22's rotations: bolt-chain
// on the BiS set as it is, and loops A and B with a caster staff. It writes results.csv to
// $SPELLHANCE_NOV10_EXTERNALS_OUT; SPELLHANCE_BUFFS=full picks the full raid buffs.
func TestNov10Externals(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_EXTERNALS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_EXTERNALS_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	talents := weave2922AK.Talents
	var runs []run
	for _, ext := range []struct {
		name          string
		innervate, pi int32
	}{{"no externals", 0, 0}, {"Innervate", 1, 0}, {"Power Infusion", 0, 1}, {"Innervate + Power Infusion", 1, 1}} {
		for _, row := range []struct {
			name, apl string
			main      *proto.ItemSpec
		}{{"bolt-chain, Demolisher", "chain", nil}, {"loop A, staff", "ss_loop_a", jindosJudgement}, {"loop B, staff", "ss_loop_b", jindosJudgement}} {
			for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
				runs = append(runs, run{Build: build{"29/22 " + row.name + " [" + ext.name + "]", talents, "apls/" + row.apl + ".apl.json", false}, Gear: foreverHybBisGear(),
					Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", MainHand: row.main, Innervates: ext.innervate, PowerInfusions: ext.pi})
			}
		}
	}
	runMatrix(t, runs, out)
}

// TestNov10StormstrikeOrNot asks whether 29/22 should press Stormstrike at all, and whether it should be Elemental
// instead: loop B and bolt-chain against the same talents casting with no Stormstrike, and the Elemental preset's
// rotations on the Elemental BiS set, each with and without an Innervate and a Power Infusion. It writes
// results.csv to $SPELLHANCE_NOV10_SS_OUT; SPELLHANCE_BUFFS=full picks the full raid buffs.
func TestNov10StormstrikeOrNot(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_SS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_SS_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	talents := weave2922AK.Talents
	var runs []run
	for _, ext := range []struct {
		name string
		n    int32
	}{{"no externals", 0}, {"Innervate + Power Infusion", 1}} {
		add := func(b build, gear string, main *proto.ItemSpec, air string) {
			b.Label += " [" + ext.name + "]"
			for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
				runs = append(runs, run{Build: b, Gear: gear, Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: air,
					MainHand: main, Innervates: ext.n, PowerInfusions: ext.n})
			}
		}
		add(build{"29/22 loop B, staff", talents, "apls/ss_loop_b.apl.json", false}, foreverHybBisGear(), jindosJudgement, "own")
		add(build{"29/22 loop A, staff", talents, "apls/ss_loop_a.apl.json", false}, foreverHybBisGear(), jindosJudgement, "own")
		add(build{"29/22 bolt-chain, Demolisher", talents, "apls/chain.apl.json", false}, foreverHybBisGear(), nil, "own")
		add(build{"29/22 no Stormstrike, staff", talents, "apls/caster_no_ss.apl.json", false}, foreverHybBisGear(), jindosJudgement, "own")
		add(build{"29/22 no Stormstrike or Earth Shock, staff", talents, "apls/caster_no_ss_no_es.apl.json", false}, foreverHybBisGear(), jindosJudgement, "own")
		add(elePreset, foreverEleBisGear(), nil, "")
		add(eleGate5, foreverEleBisGear(), nil, "")
		add(eleGate10, foreverEleBisGear(), nil, "")
		add(eleES, foreverEleBisGear(), nil, "")
	}
	runMatrix(t, runs, out)
}

// talents2922Convection is Jesse's caster-first 29/22 (wowforevertalent.com, 30 November 2026): Convection 5 and
// Elemental Reach in place of Elemental Devastation and Eye of the Storm, and Ancestral Knowledge 5 and Improved Ghost
// Wolf 2 in place of Flurry 4.
const talents2922Convection = "5500331020111340-055032031000102"

// TestNov10Convection runs that build against the 29/22 the other runs use and against Elemental: the Stormstrike
// loops and bolt-chain on one target, and three ways to fight three targets. It writes 1/ and 3/ under
// $SPELLHANCE_NOV10_CONVECTION_OUT; SPELLHANCE_BUFFS=full picks the full raid buffs.
func TestNov10Convection(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_CONVECTION_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_CONVECTION_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	builds := []struct{ name, tal string }{{"29/22 Flurry + Elemental Devastation", weave2922AK.Talents}, {"29/22 Convection", talents2922Convection}}
	for _, targets := range []int{1, 3} {
		var runs []run
		durations := []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
		if targets > 1 {
			durations = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute}
		}
		for _, ext := range []struct {
			name string
			n    int32
		}{{"no externals", 0}, {"Innervate + Power Infusion", 1}} {
			add := func(b build, gear string, main *proto.ItemSpec, air string) {
				b.Label += " [" + ext.name + "]"
				for _, d := range durations {
					runs = append(runs, run{Build: b, Gear: gear, Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: air, Targets: targets,
						MainHand: main, Innervates: ext.n, PowerInfusions: ext.n})
				}
			}
			for _, b := range builds {
				if targets == 1 {
					add(build{b.name + ", loop B, staff", b.tal, "apls/ss_loop_b.apl.json", false}, foreverHybBisGear(), jindosJudgement, "own")
					add(build{b.name + ", loop A, staff", b.tal, "apls/ss_loop_a.apl.json", false}, foreverHybBisGear(), jindosJudgement, "own")
					add(build{b.name + ", bolt-chain, Demolisher", b.tal, "apls/chain.apl.json", false}, foreverHybBisGear(), nil, "own")
					add(build{b.name + ", no Stormstrike, staff", b.tal, "apls/caster_no_ss.apl.json", false}, foreverHybBisGear(), jindosJudgement, "own")
				} else {
					add(build{b.name + ", cast everything, staff", b.tal, "apls/caster_aoe.apl.json", false}, foreverHybBisGear(), jindosJudgement, "own")
					add(build{b.name + ", weave Chain Lightning, Demolisher", b.tal, "apls/weave_cl_aoe.apl.json", false}, foreverHybBisGear(), nil, "own")
				}
			}
			add(eleGate5, foreverEleBisGear(), nil, "")
			add(eleGate10, foreverEleBisGear(), nil, "")
			add(elePreset, foreverEleBisGear(), nil, "")
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}

// TestNov10StormstrikeChain is Stormstrike on cooldown with Chain Lightning as the cast that spends its +20%
// (apls/ss_cl*), on the caster-first 29/22 and the Flurry one, against bolts with no Stormstrike and the loops; one
// target and three. It writes 1/ and 3/ under $SPELLHANCE_NOV10_SSCL_OUT.
func TestNov10StormstrikeChain(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_SSCL_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_SSCL_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	builds := []struct{ name, tal string }{{"Convection", talents2922Convection}, {"Flurry", weave2922AK.Talents}}
	for _, targets := range []int{1, 3} {
		var runs []run
		durations := []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute}
		rotations := [][2]string{{"Stormstrike then Chain Lightning, bolts", "ss_cl"}, {"Stormstrike then Chain Lightning, bolts, never late", "ss_cl_hold"},
			{"Stormstrike then Chain Lightning, bolts, Earth Shock", "ss_cl_es"}, {"bolts and shocks, no Stormstrike", "caster_no_ss"},
			{"loop A", "ss_loop_a"}, {"loop B", "ss_loop_b"},
			{"bolts, then Stormstrike into Chain Lightning on Clearcasting", "cc_combo"},
			{"bolts and Earth Shock, then Stormstrike into Chain Lightning on Clearcasting", "cc_combo_es"},
			{"Stormstrike on cooldown, Chain Lightning on Clearcasting, Earth Shock", "cc_combo_ss_cd"}}
		if targets > 1 {
			durations = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute}
			rotations = [][2]string{{"Stormstrike then Chain Lightning, Fire Nova, bolts", "ss_cl_aoe"}, {"Chain Lightning first, Stormstrike, Fire Nova, bolts", "caster_aoe"}}
		}
		for _, ext := range []struct {
			name string
			n    int32
		}{{"no externals", 0}, {"Innervate + Power Infusion", 1}} {
			for _, b := range builds {
				for _, rot := range rotations {
					for _, d := range durations {
						runs = append(runs, run{Build: build{b.name + ": " + rot[0] + " [" + ext.name + "]", b.tal, "apls/" + rot[1] + ".apl.json", false}, Gear: foreverHybBisGear(),
							Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: targets, MainHand: jindosJudgement, Innervates: ext.n, PowerInfusions: ext.n})
					}
				}
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}

// TestNov10BossAdds is a boss with one or two adds for the caster-first 29/22: Chain Lightning on cooldown and bolts,
// with and without Stormstrike, with Chain Lightning held for Stormstrike, and with Fire Nova and Magma Totem for adds
// in melee range. It writes 2/ and 3/ under $SPELLHANCE_NOV10_ADDS_OUT.
func TestNov10BossAdds(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_ADDS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_ADDS_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	for _, targets := range []int{2, 3} {
		var runs []run
		for _, ext := range []struct {
			name string
			n    int32
		}{{"no externals", 0}, {"Innervate + Power Infusion", 1}} {
			for _, rot := range [][2]string{{"Chain Lightning and bolts, no Stormstrike", "adds_cast"}, {"Chain Lightning, Stormstrike on cooldown, bolts", "adds_ss"},
				{"Stormstrike, then Chain Lightning, bolts", "adds_ss_first"}, {"Stormstrike, then Chain Lightning, bolts, pair every 8 s", "adds_ss_first_hold"},
				{"Fire Nova + Magma: Stormstrike, then Chain Lightning, bolts", "adds_ss_first_nova"},
				{"Fire Nova + Magma: Stormstrike, then Chain Lightning, bolts, pair every 8 s", "adds_ss_first_hold_nova"},
				{"Fire Nova + Magma: Chain Lightning and bolts, no Stormstrike", "adds_cast_nova"},
				{"Fire Nova + Magma: Chain Lightning, Stormstrike on cooldown, bolts", "adds_ss_nova"}} {
				for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
					runs = append(runs, run{Build: build{rot[0] + " [" + ext.name + "]", talents2922Convection, "apls/" + rot[1] + ".apl.json", false}, Gear: foreverHybBisGear(),
						Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: targets, MainHand: jindosJudgement, Innervates: ext.n, PowerInfusions: ext.n})
				}
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}

// TestNov10MentalQuickness prices Mental Quickness on the caster-first 29/22 by taking its two points out, and
// against the two points spent the other way: Elemental Fury's fifth point and Lightning Mastery (31/20). It writes
// results.csv to $SPELLHANCE_NOV10_MQ_OUT.
func TestNov10MentalQuickness(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_MQ_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_MQ_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	var runs []run
	for _, b := range []struct{ name, tal string }{
		{"29/22 with Mental Quickness 2/2", talents2922Convection},
		{"29/20, the same without Mental Quickness", "5500331020111340-055032031000100"},
		{"31/20, Elemental Fury 5/5 and Lightning Mastery, no Mental Quickness", "5500331020111351-055032031000100"},
	} {
		for _, rot := range [][2]string{{"bolts and shocks", "caster_no_ss"}, {"Clearcasting combo", "cc_combo"}} {
			for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
				runs = append(runs, run{Build: build{b.name + ": " + rot[0], b.tal, "apls/" + rot[1] + ".apl.json", false}, Gear: foreverHybBisGear(),
					Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", MainHand: jindosJudgement})
			}
		}
	}
	runMatrix(t, runs, out)
}

// TestNov10Capstones takes the cooldown capstones out, Lightning Mastery from the Elemental preset and Rage of the
// Farseer from 8/36/7, to see how much of each spec's number rests on a cooldown a player may save for the boss. It
// writes results.csv to $SPELLHANCE_NOV10_CAPSTONES_OUT.
func TestNov10Capstones(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_CAPSTONES_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_CAPSTONES_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	var runs []run
	add := func(b build, gear, air string, main *proto.ItemSpec) {
		for _, d := range []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
			runs = append(runs, run{Build: b, Gear: gear, Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: air, MainHand: main})
		}
	}
	add(eleGate5, foreverEleBisGear(), "", nil)
	add(build{"Ele 32/0/19 gate 5, Lightning Mastery never used", "5505331000001350--553302001", eleGate5.APL, true}, foreverEleBisGear(), "", nil)
	add(free8367, foreverBisGear(), "own", nil)
	add(build{"8/36/7 free instants, Rage of the Farseer never used", "053-055032031005112250-050002", free8367.APL, false}, foreverBisGear(), "own", nil)
	add(build{"29/22 Convection, bolts and shocks", talents2922Convection, "apls/caster_no_ss.apl.json", false}, foreverHybBisGear(), "own", jindosJudgement)
	runMatrix(t, runs, out)
}

// TestNov10Revelation puts Enchant Weapon - Revelation (8217) on the caster-first 29/22's staff in place of the BiS
// set's caster enchant (8211), and asks whether the buff should be kept for a Stormstrike into Chain Lightning. It
// writes 1/, 2/ and 3/ under $SPELLHANCE_NOV10_REVELATION_OUT.
func TestNov10Revelation(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_REVELATION_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_REVELATION_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	plain := jindosJudgement
	revelation := &proto.ItemSpec{Id: jindosJudgement.Id, Enchant: 8217}
	for _, targets := range []int{1, 2, 3} {
		rows := []struct {
			name, apl string
			staff     *proto.ItemSpec
		}{
			{"caster enchant: Chain Lightning, Stormstrike, bolts", "adds_ss", plain},
			{"Revelation: Chain Lightning, Stormstrike, bolts, spent on whatever is next", "adds_ss", revelation},
			{"Revelation: bolts never take it while Chain Lightning is ready", "rev_adds_hold0", revelation},
			{"Revelation: bolts wait up to 2 s for Chain Lightning", "rev_adds_hold2", revelation},
			{"Revelation: bolts wait up to 4 s for Chain Lightning", "rev_adds_hold4", revelation},
		}
		if targets == 1 {
			rows = []struct {
				name, apl string
				staff     *proto.ItemSpec
			}{
				{"caster enchant: bolts and shocks, no Stormstrike", "caster_no_ss", plain},
				{"Revelation: bolts and shocks, no Stormstrike", "caster_no_ss", revelation},
				{"caster enchant: Clearcasting combo", "cc_combo", plain},
				{"Revelation: Clearcasting combo, Revelation spent on whatever is next", "cc_combo", revelation},
				{"Revelation: Stormstrike on cooldown, Chain Lightning under Revelation or Clearcasting", "rev_one_hold0", revelation},
				{"Revelation: the same, bolts wait up to 4 s for Chain Lightning", "rev_one_hold4", revelation},
			}
		}
		var runs []run
		for _, row := range rows {
			for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
				runs = append(runs, run{Build: build{row.name, talents2922Convection, "apls/" + row.apl + ".apl.json", false}, Gear: foreverHybBisGear(),
					Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", Targets: targets, MainHand: row.staff})
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}
