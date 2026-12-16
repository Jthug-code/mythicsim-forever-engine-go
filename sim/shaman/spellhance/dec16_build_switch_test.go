package spellhance

import (
	"os"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/stats"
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
	bumps := []struct {
		name  string
		bonus stats.Stats
	}{
		{"base|0", stats.Stats{}},
		{"Intellect|50", stats.Stats{stats.Intellect: 50}},
		{"Spell power|50", stats.Stats{stats.SpellDamage: 50}},
		{"Crit rating|28", stats.Stats{stats.SpellCritRating: 28}},
		{"Hit rating|-20", stats.Stats{stats.SpellHitRating: -20}},
		{"Haste rating|20", stats.Stats{stats.SpellHasteRating: 20}},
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
