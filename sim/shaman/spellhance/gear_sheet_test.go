package spellhance

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

// TestGearSheet writes what the gear pages need to turn a set's stat totals into a character sheet: for each page's
// build with no gear, its final stats unbuffed, in the harness's light buffs and in full raid buffs, and again with 100
// of each stat the pages count added, so the pages can scale and add their own totals. It writes JSON to
// $SPELLHANCE_GEAR_SHEET_OUT. Run it without SPELLHANCE_BUFFS.
func TestGearSheet(t *testing.T) {
	out := os.Getenv("SPELLHANCE_GEAR_SHEET_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_GEAR_SHEET_OUT to write the sheet data")
	}
	defer afterDec4()()
	probes := []struct {
		key   string
		bonus stats.Stats
	}{
		{"base", stats.Stats{}},
		{"str", stats.Stats{stats.Strength: 100}}, {"agi", stats.Stats{stats.Agility: 100}}, {"int", stats.Stats{stats.Intellect: 100}},
		{"sp", stats.Stats{stats.SpellDamage: 100}}, {"ap", stats.Stats{stats.AttackPower: 100}},
		{"crit", stats.Stats{stats.SpellCritRating: 100, stats.MeleeCritRating: 100}},
		{"hit", stats.Stats{stats.SpellHitRating: 100, stats.MeleeHitRating: 100}},
		{"haste", stats.Stats{stats.SpellHasteRating: 100, stats.MeleeHasteRating: 100}},
		{"mp5", stats.Stats{stats.MP5: 100}}, {"pen", stats.Stats{stats.SpellPiercing: 100}},
	}
	builds := map[string]build{
		"spellhance": {"29/22 caster-first", talents2922Convection, "apls/caster_no_ss.apl.json", false},
		"ele":        {"Elemental 35/11/5", "5500331023121351-055000001-05", "apls/caster_no_ss.apl.json", true},
		"ele35511":   {"Elemental 35/5/11", talentsEle35511, "apls/caster_no_ss.apl.json", true},
		"ele31416":   {"Elemental 31/4/16", talentsEle31416, "apls/caster_no_ss.apl.json", true},
		"enh":        {"13/33/5 Elemental Devastation", talents13335EDev, "apls/melee_free.apl.json", false},
		"enh18330":   {"Enhancement 18/33/0", talentsEnh18_33_0, "apls/melee_free.apl.json", false},
	}
	sheet := map[string]map[string]map[string]map[string]float64{}
	for page, b := range builds {
		sheet[page] = map[string]map[string]map[string]float64{}
		for _, level := range []string{"none", "light", "full"} {
			sheet[page][level] = map[string]map[string]float64{}
			os.Unsetenv("SPELLHANCE_BUFFS")
			if level == "full" {
				os.Setenv("SPELLHANCE_BUFFS", "full")
			}
			for _, probe := range probes {
				r := run{Build: b, Gear: "testdata/empty.gear.json", Duration: time.Minute, ReactionMs: 150, Iterations: 1, Seed: 7, Bonus: probe.bonus}
				raid := r.request().Raid
				if level == "none" {
					player := raid.Parties[0].Players[0]
					player.Consumables, player.Buffs = &proto.ConsumesSpec{}, &proto.IndividualBuffs{}
					raid.Buffs, raid.Parties[0].Buffs, raid.Debuffs = &proto.RaidBuffs{}, &proto.PartyBuffs{}, &proto.Debuffs{}
				}
				final := core.ComputeStats(&proto.ComputeStatsRequest{Raid: raid}).RaidStats.Parties[0].Players[0].FinalStats
				row := map[string]float64{}
				for i, v := range final.Stats {
					if v != 0 {
						row[stats.Stat(i).StatName()] = v
					}
				}
				for i, v := range final.PseudoStats {
					if v != 0 {
						row[proto.PseudoStat(i).String()] = v
					}
				}
				sheet[page][level][probe.key] = row
			}
		}
	}
	os.Unsetenv("SPELLHANCE_BUFFS")
	data, err := json.MarshalIndent(sheet, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
