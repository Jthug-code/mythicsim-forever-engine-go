package shaman

import "time"

// The shaman changes in "WoW: Forever Hotfixes - December 4, 2026", as far as a damage sim reads them. Off by
// default; SetDec4Hotfix(true) applies them over whatever else is set (use it with SetNov10Hotfix).
//
//   - "Call of Thunder talent now also reduces the mana cost of Lightning Bolt and Chain Lightning by 50%": added to
//     the same cost bucket as Convection and Maelstrom Weapon.
//   - "Lightning Mastery cooldown reduced to 2 minutes (was 3 minutes)".
//   - "Maelstrom Weapon now also increases Spell Hit chance by 1/3/5/7/9% and increases damage done by Lightning Bolt
//     per stack of Maelstrom by 3/6/9/12/15%": the hit is taken as passive, by rank; the damage as that much per stack
//     held when the bolt lands, by rank (5 points and 5 stacks: +75%). Neither reading is confirmed by a log.
var dec4Hotfix, dec4CallOfThunderCost, dec4LightningMastery bool

// SetDec4Hotfix applies or undoes the hotfix. Call it between sims, never while one is being built.
func SetDec4Hotfix(on bool) { dec4Hotfix, dec4CallOfThunderCost, dec4LightningMastery = on, on, on }

// SetDec4Parts applies the hotfix's two Elemental changes one at a time, to see what each is worth. It leaves the
// Maelstrom Weapon change as SetDec4Hotfix last set it.
func SetDec4Parts(callOfThunderCost, lightningMastery bool) {
	dec4CallOfThunderCost, dec4LightningMastery = callOfThunderCost, lightningMastery
}

// spiritcallerStorm5 is the five-piece bonus of The Spiritcaller's Storm, Forever's first Elemental raid set:
// "Reduces the cooldown of your Lightning Mastery spell by 30 sec." Off by default; set it between sims.
var spiritcallerStorm5 bool

// SetSpiritcallerStorm5 applies or undoes the set bonus.
func SetSpiritcallerStorm5(on bool) { spiritcallerStorm5 = on }

func dec4LightningMasteryCooldown(d time.Duration) time.Duration {
	if dec4LightningMastery {
		d = 2 * time.Minute
	}
	if spiritcallerStorm5 {
		d -= 30 * time.Second
	}
	return d
}
