package spellhance

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/shaman"
)

// talents2922Flurry3 is the caster-first 29/22 with three of Ancestral Knowledge's five points moved into Flurry:
// Ancestral Knowledge 2, Flurry 3 (talents2922Convection has 5 and 0).
const talents2922Flurry3 = "5500331020111340-052032031003102"

// sunderer is the PvP two-hander the swap rotations melee with: Grand Marshal's Sunderer, 3.8 speed, Crusader.
var sunderer = &proto.ItemSpec{Id: 18830, Enchant: 1900}

// TestPackTalents checks the two builds parse to the points the comment above says.
func TestPackTalents(t *testing.T) {
	for _, c := range []struct {
		talents     string
		ak, flurry  int32
		description string
	}{{talents2922Convection, 5, 0, "caster-first 29/22"}, {talents2922Flurry3, 2, 3, "Flurry moved back"}} {
		tal := &proto.ShamanTalents{}
		core.FillTalentsProto(tal.ProtoReflect(), c.talents, shaman.TalentTreeSizes)
		if tal.AncestralKnowledge != c.ak || tal.Flurry != c.flurry {
			t.Errorf("%s: Ancestral Knowledge %d and Flurry %d, want %d and %d", c.description, tal.AncestralKnowledge, tal.Flurry, c.ak, c.flurry)
		}
	}
}

// packRun is one pack fight configuration.
type packRun struct {
	label    string
	talents  string
	apl      string
	swap     bool // the two-hander is the item swap set
	reaction int32
	targets  int
	// reach and reachFrom limit Magma Totem and Fire Nova to the first reach mobs from reachFrom on (see core.MobDeathConfig).
	reach     int
	reachFrom time.Duration
	startMana float64 // fraction of mana at the pull; 0 is full
}

// packResult is what a batch of pack fights measured.
type packResult struct {
	clears, fights            int
	meanClear, spread, mana   float64
	wastedPerFight, wastedSec float64
}

// runPack runs it for iterations fights split over shards, with each mob holding health. MobDeath and its tally are
// package state, so only one configuration runs at a time; the shards share it.
func runPack(t *testing.T, p packRun, health float64, iterations int32, duration time.Duration) packResult {
	core.MobDeath = &core.MobDeathConfig{Health: health, GroundSpells: []int32{10587, 408345}, GroundReach: p.reach, GroundReachFrom: p.reachFrom, StartMana: p.startMana}
	core.MobDeathStats = &core.MobDeathTally{}
	defer func() { core.MobDeath = nil }()
	const shards = 8
	per := max(iterations/shards, 1)
	var wg sync.WaitGroup
	for s := 0; s < shards; s++ {
		wg.Add(1)
		go func(seed int64) {
			defer wg.Done()
			r := run{Build: build{p.label, p.talents, p.apl, false}, Gear: foreverHybBisGear(), Duration: duration, ReactionMs: p.reaction,
				Iterations: per, Seed: seed, Air: "own", MainHand: &proto.ItemSpec{Id: 19884, Enchant: 8211}, Targets: p.targets}
			if p.swap {
				r.SwapMH = sunderer
			}
			res := core.RunRaidSim(r.request())
			if res.Error != nil {
				t.Errorf("%s: %s", p.label, res.Error.Message)
			}
		}(int64(7 + s))
	}
	wg.Wait()
	tot := core.MobDeathStats.Snapshot()
	fights := int(per) * shards
	out := packResult{clears: tot.Clears, fights: fights}
	if tot.Clears > 0 {
		n := float64(tot.Clears)
		out.meanClear = tot.ClearSeconds / n
		out.spread = math.Sqrt(max(tot.ClearSecondsSq/n-out.meanClear*out.meanClear, 0))
		out.mana = tot.ManaAtClear / n
	}
	out.wastedPerFight = float64(tot.WastedHardCasts) / float64(fights)
	out.wastedSec = tot.WastedHardCastSeconds / float64(fights)
	return out
}

func packEnvInt(name string, def int) int {
	if s := os.Getenv(name); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			return n
		}
	}
	return def
}

// packHealth finds the mob health at which the first configuration clears the pack in the target time.
func packHealth(t *testing.T, base packRun, target float64, iterations int32) float64 {
	h := 30000.0
	for i := 0; i < 6; i++ {
		res := runPack(t, base, h, iterations, 5*time.Minute)
		t.Logf("calibration: health %.0f clears in %.2fs (%d of %d)", h, res.meanClear, res.clears, res.fights)
		if res.clears == 0 {
			h /= 2
			continue
		}
		if math.Abs(res.meanClear-target) < 0.4 {
			return h
		}
		h *= target / res.meanClear
	}
	return h
}

// TestPackFights runs the pack comparison: five mobs, health set so the page's rotation on the current 29/22 clears
// them in $SPELLHANCE_PACK_CLEAR seconds (45). $SPELLHANCE_PACK_OUT is the CSV; $SPELLHANCE_PACK_VARIANTS is a
// comma list of the apls/pack files to run (all by default). SPELLHANCE_BUFFS picks the buffs as everywhere else.
func TestPackFights(t *testing.T) {
	out := os.Getenv("SPELLHANCE_PACK_OUT")
	if out == "" {
		t.Skip("set SPELLHANCE_PACK_OUT to run the pack fights")
	}
	iterations := int32(packEnvInt("SPELLHANCE_PACK_ITER", 800))
	clear := float64(packEnvInt("SPELLHANCE_PACK_CLEAR", 45))
	defer afterDec4()()

	pageRotation := "apls/caster_no_ss_cl.apl.json"
	const mobs = 5
	base := packRun{"page rotation, caster-first 29/22", talents2922Convection, pageRotation, false, 150, mobs, 0, 0, 0}
	health := float64(packEnvInt("SPELLHANCE_PACK_HEALTH", 0))
	if health == 0 {
		health = packHealth(t, base, clear, iterations)
	}
	t.Logf("mob health %.0f", health)

	runs := []packRun{base,
		{"page rotation, Flurry 3 / Ancestral Knowledge 2", talents2922Flurry3, pageRotation, false, 150, mobs, 0, 0, 0}}
	files, _ := filepath.Glob("apls/pack/*.apl.json")
	want := map[string]bool{}
	for _, v := range strings.Split(os.Getenv("SPELLHANCE_PACK_VARIANTS"), ",") {
		if v != "" {
			want[v] = true
		}
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".apl.json")
		if len(want) > 0 && !want[name] {
			continue
		}
		swap := !strings.Contains(name, "noswap")
		runs = append(runs,
			packRun{name + " | Flurry 3", talents2922Flurry3, filepath.ToSlash(f), swap, 150, mobs, 0, 0, 0},
			packRun{name + " | caster-first", talents2922Convection, filepath.ToSlash(f), swap, 150, mobs, 0, 0, 0})
	}
	// SPELLHANCE_PACK_REACH="2@8": from 8 seconds in, Magma Totem and Fire Nova reach only the first 2 mobs.
	if spec := os.Getenv("SPELLHANCE_PACK_REACH"); spec != "" {
		n, from, _ := strings.Cut(spec, "@")
		reach, _ := strconv.Atoi(n)
		secs, _ := strconv.ParseFloat(from, 64)
		for i := range runs {
			runs[i].reach, runs[i].reachFrom = reach, time.Duration(secs*float64(time.Second))
		}
	}
	// SPELLHANCE_PACK_START_MANA=40: every fight starts with 40% of the mana (a second pack pulled on what the first left).
	if m := packEnvInt("SPELLHANCE_PACK_START_MANA", 0); m > 0 {
		for i := range runs {
			runs[i].startMana = float64(m) / 100
		}
	}
	var csv strings.Builder
	csv.WriteString("run,health,fights,clears,mean clear s,sd,mana at clear %,wasted hard casts per fight,wasted cast seconds per fight\n")
	for _, p := range runs {
		res := runPack(t, p, health, iterations, 5*time.Minute)
		line := fmt.Sprintf("%s,%.0f,%d,%d,%.2f,%.2f,%.1f,%.3f,%.2f\n", strings.ReplaceAll(p.label, ",", ";"), health, res.fights, res.clears,
			res.meanClear, res.spread, res.mana*100, res.wastedPerFight, res.wastedSec)
		csv.WriteString(line)
		t.Log(strings.TrimSpace(line))
	}
	if err := os.WriteFile(out, []byte(csv.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestPackDebug prints the first iteration's log of one pack fight: SPELLHANCE_PACK_DEBUG=apl-file,health.
func TestPackDebug(t *testing.T) {
	spec := os.Getenv("SPELLHANCE_PACK_DEBUG")
	if spec == "" {
		t.Skip("set SPELLHANCE_PACK_DEBUG")
	}
	defer afterDec4()()
	parts := strings.Split(spec, ",")
	health, _ := strconv.ParseFloat(parts[1], 64)
	core.MobDeath = &core.MobDeathConfig{Health: health}
	core.MobDeathStats = &core.MobDeathTally{}
	defer func() { core.MobDeath = nil }()
	r := run{Build: build{"debug", talents2922Flurry3, parts[0], false}, Gear: foreverHybBisGear(), Duration: 90 * time.Second, ReactionMs: 150,
		Iterations: 1, Seed: 7, Air: "own", MainHand: &proto.ItemSpec{Id: 19884, Enchant: 8211}, Targets: 5, Debug: true, SwapMH: sunderer}
	res := core.RunRaidSim(r.request())
	if res.Error != nil {
		t.Fatal(res.Error.Message)
	}
	lines := strings.Split(res.Logs, "\n")
	for i, l := range lines {
		if i > packEnvInt("SPELLHANCE_PACK_DEBUG_LINES", 150) {
			break
		}
		t.Log(l)
	}
	t.Logf("tally %+v", core.MobDeathStats.Snapshot())
}

// TestPackMobsDie guards the mob-death model: every iteration of a pack fight must end with the pack dead (the mobs
// come back for each iteration, and two dying in one event still clear it), and with MobDeath unset nothing is tallied.
func TestPackMobsDie(t *testing.T) {
	defer afterDec4()()
	base := packRun{"page rotation", talents2922Convection, "apls/caster_no_ss_cl.apl.json", false, 150, 5, 0, 0, 0}
	res := runPack(t, base, 8000, 64, 5*time.Minute)
	if res.clears != res.fights {
		t.Errorf("%d of %d fights cleared the pack", res.clears, res.fights)
	}
	if res.meanClear < 20 || res.meanClear > 90 {
		t.Errorf("mean clear %.1fs for five 8000-health mobs", res.meanClear)
	}
	// With the mobs mortal, an area spell limited to the first mob lengthens the clear.
	narrow := base
	narrow.reach, narrow.reachFrom = 1, 0
	apl := packRun{"policy", talents2922Convection, "apls/pack/policy.apl.json", true, 150, 5, 0, 0, 0}
	full, cut := runPack(t, apl, 8000, 64, 5*time.Minute), runPack(t, packRun{apl.label, apl.talents, apl.apl, true, 150, 5, 1, 0, 0}, 8000, 64, 5*time.Minute)
	if cut.meanClear <= full.meanClear {
		t.Errorf("limiting Magma Totem and Fire Nova to one mob gave %.1fs against %.1fs for all five", cut.meanClear, full.meanClear)
	}
	core.MobDeathStats = &core.MobDeathTally{}
	r := run{Build: build{"off", talents2922Convection, "apls/caster_no_ss_cl.apl.json", false}, Gear: foreverHybBisGear(), Duration: 30 * time.Second,
		ReactionMs: 150, Iterations: 4, Seed: 7, Air: "own", MainHand: &proto.ItemSpec{Id: 19884, Enchant: 8211}, Targets: 5}
	core.RunRaidSim(r.request())
	if got := core.MobDeathStats.Snapshot(); got.Clears != 0 || got.WastedHardCasts != 0 {
		t.Errorf("mobs tallied with MobDeath unset: %+v", got)
	}
}
