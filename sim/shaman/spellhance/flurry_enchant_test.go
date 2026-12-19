package spellhance

import (
	"os"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

// TestNov10FlurryEnchants puts each two-hand enchant on the Flurry 29/22's Demolisher, bolt-chain with its own
// Windfury Totem. It writes results.csv under $SPELLHANCE_NOV10_FLURRY_ENCHANT_OUT.
func TestNov10FlurryEnchants(t *testing.T) {
	out := os.Getenv("SPELLHANCE_NOV10_FLURRY_ENCHANT_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_NOV10_FLURRY_ENCHANT_OUT to run the comparison")
	}
	iterations := matrixIterations(t)
	shaman.SetNov10Hotfix(true)
	defer shaman.SetNov10Hotfix(false)
	var runs []run
	for _, e := range []struct {
		name string
		id   int32
	}{{"none", 0}, {"Mighty Spell Power +55", 8211}, {"Spellblasting +65", 7662}, {"Grand Arcanist", 7941}, {"Revelation", 8217}, {"Crusader", 1900},
		{"Strength +25", 8215}, {"Agility +25", 2646}} {
		for _, d := range []time.Duration{2 * time.Minute, 5 * time.Minute, 10 * time.Minute} {
			runs = append(runs, run{Build: build{e.name, weave2922AK.Talents, "apls/chain.apl.json", false}, Gear: foreverHybBisGear(),
				Duration: d, ReactionMs: 150, Iterations: iterations, Seed: 7, Air: "own", MainHand: &proto.ItemSpec{Id: 23455, Enchant: e.id}})
		}
	}
	runMatrix(t, runs, out)
}
