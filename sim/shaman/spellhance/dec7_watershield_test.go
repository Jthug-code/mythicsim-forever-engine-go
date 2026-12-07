package spellhance

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/stats"
)

// noBuffs is SPELLHANCE_BUFFS=none: a dungeon group with no buffs or consumables.
func noBuffs() bool {
	return os.Getenv("SPELLHANCE_BUFFS") == "none"
}

// TestDec7WaterShieldRule looks for the best moment to recast Water Shield on the Elemental 35/5/11. Every run puts the
// shield up before the pull. The rules in apls/ws recast it when it is down and either mana is at or under a share of
// the pool (pct100 always recasts, pct0 never does) or mana is under what the rest of the fight needs at so many mana
// a second (need10 to need60, which uses the time left and so is a bound a player can only estimate). Three rotations:
// Lightning Bolt only, bolts with Flame Shock kept up, and the pack rotation on three targets. It writes
// <rotation>/ under $SPELLHANCE_WS_RULE_OUT; SPELLHANCE_BUFFS picks none, light (unset) or full.
func TestDec7WaterShieldRule(t *testing.T) {
	out := os.Getenv("SPELLHANCE_WS_RULE_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_WS_RULE_OUT to run the study")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	gear := "testdata/forever-ele35-bis-fullbuffs.gear.json"
	files, err := filepath.Glob("apls/ws/*.apl.json")
	if err != nil || len(files) == 0 {
		t.Fatal("no rules in apls/ws", err)
	}
	for _, rot := range []string{"lb_only", "lb_fs", "caster_aoe"} {
		targets := 1
		if rot == "caster_aoe" {
			targets = 3
		}
		var runs []run
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".apl.json")
			if !strings.HasPrefix(name, rot+"_") {
				continue
			}
			for _, m := range []int{1, 2, 3, 5, 8, 12} {
				runs = append(runs, run{Build: build{strings.TrimPrefix(name, rot+"_"), talentsEle35511, f, true}, Gear: gear,
					Duration: time.Duration(m) * time.Minute, ReactionMs: 150, Iterations: iterations, Seed: 7, Targets: targets})
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(rot)))
	}
}

// TestDec7Ele35511Weights measures stat weights for the Elemental 35/5/11 as Jesse plays it: one bump of each caster
// stat on the BiS set. SPELLHANCE_BUFFS=full is a raid boss (bolts with Flame Shock kept up, Water Shield under 40%
// mana, 5 minutes); none is a dungeon (the pack rotation on three targets, Water Shield under 80%, 3 minutes). It
// writes results.csv under $SPELLHANCE_ELE35511_WEIGHTS_OUT.
func TestDec7Ele35511Weights(t *testing.T) {
	out := os.Getenv("SPELLHANCE_ELE35511_WEIGHTS_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_ELE35511_WEIGHTS_OUT to run the weights")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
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
		runs = append(runs, run{Build: build{"weights|" + bump.name, talentsEle35511, apl, true}, Gear: "testdata/forever-ele35-bis-fullbuffs.gear.json",
			Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Targets: targets, Bonus: bump.bonus})
	}
	runMatrix(t, runs, out)
}
