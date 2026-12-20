package core

import (
	"slices"
	"sync"
	"time"

	"github.com/wowsims/forever/sim/core/stats"
)

// MobDeathConfig gives every enemy target a health pool that the player's damage drains. A target at zero health is
// disabled (it leaves the active target list, its auras expire, spells still in flight at it are lost) and the fight
// ends the moment the last one falls. It is nil by default and nothing in the engine changes while it is: the
// Spellhance pack runs set it for the length of one batch.
type MobDeathConfig struct {
	// Health is each target's health. Every target in the encounter gets the same pool.
	Health float64
	// GroundSpells are the player's ground-placed area spells (a totem's pulse, a nova) whose radius is limited.
	// From GroundReachFrom on they reach only the first GroundReach targets by index; zero reach means all of them.
	GroundSpells    []int32
	GroundReach     int
	GroundReachFrom time.Duration
	// StartMana, when above zero, is the fraction of its mana the player starts each fight with.
	StartMana float64
}

// MobDeath is the active configuration, or nil.
var MobDeath *MobDeathConfig

// MobDeathTally is what a batch of pack fights recorded. Iterations run on several goroutines, so it is locked.
type MobDeathTally struct {
	mu sync.Mutex
	// Clears is the fights that ended with every target dead; ClearSeconds and ManaAtClear sum over them.
	Clears       int
	ClearSeconds float64
	// ClearSecondsSq sums the squares, for the spread.
	ClearSecondsSq float64
	ManaAtClear    float64 // as a fraction of maximum mana
	// WastedHardCasts counts hard casts whose damage landed on a target that had died while it was casting.
	WastedHardCasts int
	// WastedHardCastSeconds sums the cast time of those.
	WastedHardCastSeconds float64
}

// MobDeathStats is filled while MobDeath is set; the caller replaces it with a fresh tally before a batch.
var MobDeathStats = &MobDeathTally{}

func (t *MobDeathTally) cleared(seconds, mana float64) {
	t.mu.Lock()
	t.Clears++
	t.ClearSeconds += seconds
	t.ClearSecondsSq += seconds * seconds
	t.ManaAtClear += mana
	t.mu.Unlock()
}

func (t *MobDeathTally) wasted(castSeconds float64) {
	t.mu.Lock()
	t.WastedHardCasts++
	t.WastedHardCastSeconds += castSeconds
	t.mu.Unlock()
}

// Totals is a copy of the tally's numbers.
type MobDeathTotals struct {
	Clears                                    int
	ClearSeconds, ClearSecondsSq, ManaAtClear float64
	WastedHardCasts                           int
	WastedHardCastSeconds                     float64
}

// Snapshot returns the totals under the lock.
func (t *MobDeathTally) Snapshot() MobDeathTotals {
	t.mu.Lock()
	defer t.mu.Unlock()
	return MobDeathTotals{t.Clears, t.ClearSeconds, t.ClearSecondsSq, t.ManaAtClear, t.WastedHardCasts, t.WastedHardCastSeconds}
}

// mobDeathSetup is called as a target is built.
func (target *Target) mobDeathSetup() {
	if MobDeath == nil {
		return
	}
	target.stats[stats.Health] = MobDeath.Health
	target.EnableHealthBar()
}

// mobDeathOutOfReach reports whether a ground area spell misses this target because the pack has moved out of its
// radius.
func mobDeathOutOfReach(sim *Simulation, spell *Spell, target *Unit) bool {
	if MobDeath == nil || MobDeath.GroundReach <= 0 || sim.CurrentTime < MobDeath.GroundReachFrom {
		return false
	}
	return int(target.Index) >= MobDeath.GroundReach && slices.Contains(MobDeath.GroundSpells, spell.ActionID.SpellID)
}

// mobDeathSkips reports whether a result is aimed at a target that is already dead: the spell was lost.
func (spell *Spell) mobDeathSkips(result *SpellResult) bool {
	if MobDeath == nil || result.Target.Type != EnemyUnit || spell.Unit.Type == EnemyUnit {
		return false
	}
	if result.Target.IsEnabled() && result.Target.CurrentHealth() > 0 {
		return false
	}
	if result.Damage > 0 && spell.DefaultCast.CastTime > 0 {
		MobDeathStats.wasted(spell.DefaultCast.CastTime.Seconds())
	}
	return true
}

// mobDeathDamage takes the result's damage off its target and handles a death.
func (spell *Spell) mobDeathDamage(sim *Simulation, result *SpellResult) {
	if MobDeath == nil || result.Target.Type != EnemyUnit || spell.Unit.Type == EnemyUnit || result.Damage <= 0 {
		return
	}
	unit := result.Target
	if !unit.HasHealthBar() || unit.CurrentHealth() <= 0 {
		return
	}
	unit.RemoveHealth(sim, result.Damage)
	if unit.CurrentHealth() > 0 {
		return
	}
	target := sim.Encounter.AllTargets[unit.Index]
	alive := 0
	for _, other := range sim.Encounter.AllTargets {
		if other.HasHealthBar() && other.CurrentHealth() > 0 {
			alive++
		}
	}
	if alive == 0 {
		// The last one: the pack is cleared. The event loop stops at its next step.
		var mana float64
		if len(sim.Raid.AllPlayerUnits) > 0 {
			mana = sim.Raid.AllPlayerUnits[0].CurrentManaPercent()
		}
		MobDeathStats.cleared(sim.CurrentTime.Seconds(), mana)
		sim.endOfCombatDamage = -1
		return
	}
	// Take it off the active list once the event that killed it has finished, so an area spell that is still
	// walking the list is not disturbed. A player who had it targeted moves to the next live one.
	sim.AddPendingAction(&PendingAction{
		NextActionAt: sim.CurrentTime,
		Priority:     ActionPriorityAuto,
		OnAction: func(sim *Simulation) {
			if !target.IsEnabled() || len(sim.Encounter.ActiveTargets) <= 1 || sim.endOfCombatDamage < 0 {
				return
			}
			target.Disable(sim, true)
			// Whoever had it targeted moves to the next live one; everyone else keeps their target.
			for _, unit := range sim.Raid.AllPlayerUnits {
				if unit.CurrentTarget == &target.Unit {
					unit.CurrentTarget = &target.NextActiveTarget().Unit
				}
			}
		},
	})
}
