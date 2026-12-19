package spellhance

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// talentsEle35511 is the 35/11/5 with Ancestral Knowledge and Shamanistic Focus given up for Totemic Focus and Water
// Shield (7 December), for mana in chain-pulled dungeons and long bosses.
const talentsEle35511 = "5500331023121351-05-050050001"

// TestDec7EleSustain puts the 35/5/11 against the 35/11/5 on the Elemental BiS set after the 4 December hotfix, on one
// and three targets. The 35/5/11 keeps Water Shield up, recasts it only below 70% mana, or never casts it. It writes <targets>/ under $SPELLHANCE_DEC7_SUSTAIN_OUT.
func TestDec7EleSustain(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC7_SUSTAIN_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC7_SUSTAIN_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	gear := "testdata/forever-ele35-bis-fullbuffs.gear.json"
	for _, targets := range []int{1, 3} {
		apl := "caster_no_ss"
		durations := []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute}
		if targets > 1 {
			apl = "caster_aoe"
			durations = durations[:3]
		}
		var runs []run
		for _, b := range []build{
			{"Elemental 35/11/5", "5500331023121351-055000001-05", "apls/" + apl + ".apl.json", true},
			{"Elemental 35/5/11, Water Shield", talentsEle35511, "apls/" + apl + "_ws.apl.json", true},
			{"Elemental 35/5/11, Water Shield below 70% mana", talentsEle35511, "apls/" + apl + "_ws70.apl.json", true},
			{"Elemental 35/5/11, no Water Shield cast", talentsEle35511, "apls/" + apl + ".apl.json", true},
		} {
			for _, d := range durations {
				runs = append(runs, run{Build: b, Gear: gear, Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Targets: targets})
			}
		}
		runMatrix(t, runs, filepath.Join(out, fmt.Sprint(targets)))
	}
}

// TestDec7EleBoltOnly is the same comparison on one target with Lightning Bolt alone: no Flame Shock or Earth Shock,
// which Jesse holds back for interrupts. Two more rows keep Flame Shock up and still hold Earth Shock, and two
// swap Searing Totem for Magma Totem on top of that. It writes to $SPELLHANCE_DEC7_BOLT_OUT.
func TestDec7EleBoltOnly(t *testing.T) {
	out := os.Getenv("SPELLHANCE_DEC7_BOLT_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_DEC7_BOLT_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	defer afterDec4()()
	gear := "testdata/forever-ele35-bis-fullbuffs.gear.json"
	var runs []run
	for _, b := range []build{
		{"Elemental 35/11/5, bolts and shocks", "5500331023121351-055000001-05", "apls/caster_no_ss.apl.json", true},
		{"Elemental 35/11/5, bolts only", "5500331023121351-055000001-05", "apls/lb_only.apl.json", true},
		{"Elemental 35/5/11, bolts only, Water Shield", talentsEle35511, "apls/lb_only_ws.apl.json", true},
		{"Elemental 35/5/11, bolts only, Water Shield below 70% mana", talentsEle35511, "apls/lb_only_ws70.apl.json", true},
		{"Elemental 35/5/11, bolts only, no Water Shield cast", talentsEle35511, "apls/lb_only.apl.json", true},
		{"Elemental 35/11/5, bolts and Flame Shock", "5500331023121351-055000001-05", "apls/lb_fs.apl.json", true},
		{"Elemental 35/5/11, bolts and Flame Shock, Water Shield below 70% mana", talentsEle35511, "apls/lb_fs_ws70.apl.json", true},
		{"Elemental 35/11/5, bolts and Flame Shock, Magma Totem", "5500331023121351-055000001-05", "apls/lb_fs_magma.apl.json", true},
		{"Elemental 35/5/11, bolts and Flame Shock, Magma Totem, Water Shield below 70% mana", talentsEle35511, "apls/lb_fs_ws70_magma.apl.json", true},
	} {
		for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute} {
			runs = append(runs, run{Build: b, Gear: gear, Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Targets: 1})
		}
	}
	runMatrix(t, runs, out)
}
