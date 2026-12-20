# Spellhance comparison results

All single target (`MakeSingleTargetEncounter`, no duration variation), 10,000 iterations per row, seed 7, using the
measured swing rule. Engine: `mythicsim/oct21-release` (62b7445d1c) plus this branch.

## Pack fights with mortal mobs (20 December 2026)

Every run above fights targets that never die. `core.MobDeath` (`sim/core/mob_death.go`, off unless a test sets it) gives
each target a health pool the player's damage drains; a dead mob leaves the target list, a hard cast still in flight at
it is lost, and the fight ends when the last one falls. Runs that do not set it are unchanged (`go test ./sim/core/
./sim/shaman/...` passes). `TestPackFights` runs the comparison; `apls/gen_pack_apls.py` writes the rotations in
`apls/pack/`; the CSVs are `pack-*.csv`.

**Setup.** Caster-first 29/22 (`talents2922Convection`, Ancestral Knowledge 5, Flurry 0) against the same build with
three points moved back: Ancestral Knowledge 2, Flurry 3 (`talents2922Flurry3`). Forever hybrid BiS set, Jin'do's
Judgement, Windfury Totem as the air totem, light buffs, 3,000 iterations per row, seed 7 on every row. Five mobs at
7,889 health each, the health at which the page's rotation (`caster_no_ss_cl`) clears them in 45.0 s. The swap set is
Grand Marshal's Sunderer (3.8 speed, Crusader). Numbers are the mean seconds to kill all five, so lower is better.
A "3x" fight has three times the health (about 123 s for the page's rotation) and is where mana runs short.

**The policy** (`policy`): Stormstrike on the primary target, Magma Totem and Fire Nova while the pack is on the tank,
Flame Shock on every mob above 15% health (current target first), then Lightning Bolt and Chain Lightning at the
healthiest mob, moving once another is 10% healthier and never off a Stormstrike debuff that is still waiting for its
bolt. No hard cast at a mob under 10% health, and a swap to the two-hander for cleanup (every mob under 10%) or under
20% mana, back at 50% mana. Hard casts wait for 3 s of repositioning (it never binds: the opening instants take 5 s).

| Run | Pack, all in reach | Reach 2 mobs from 8 s | Reach 1 mob from 0 s | 3x | 3x, reach 2 from 8 s | 3x, 40% mana | 3x, 40% mana, reach 2 |
|---|---|---|---|---|---|---|---|
| Page rotation, caster-first | 45.2 | 45.2 | 45.2 | 122.3 | 122.3 | 129.7 | 129.7 |
| Page rotation, Flurry 3 / AK 2 | 45.5 | 45.5 | 45.5 | 122.8 | 122.8 | 131.6 | 131.6 |
| Policy, caster-first | 25.0 | 31.8 | 39.0 | 71.1 | 99.1 | 115.7 | 141.2 |
| Policy, Flurry 3 / AK 2 | 25.0 | 31.4 | 38.9 | 70.7 | 100.2 | 113.1 | 137.8 |
| Policy, no swap, Flurry 3 | 24.8 | 31.1 | 38.5 | 69.4 | 94.7 | 100.9 | 134.3 |
| Policy, magma and nova only in the first 12 s, no swap | 26.7 | 31.5 | 37.6 | 92.1 | 100.7 | 104.4 | 121.3 |
| Policy, no swap, Fire Nova only above 50% mana | 24.8 | 31.1 | 38.5 | 73.8 | 94.2 | 93.4 | 121.5 |

"Reach" limits Magma Totem and Fire Nova to the first mobs by index from that time on (the sim otherwise hits every
live mob); it is how the limited radius shows. The other rows are in the CSVs.

- **The three points change nothing measurable.** 45.2 vs 45.5 s on the page's rotation, 25.0 vs 25.0 on the policy,
  122.3 vs 122.8 on the long fight. Ancestral Knowledge's intellect and Flurry's haste cancel for a build that casts.
- **Most of the gain is Stormstrike, Magma Totem and Fire Nova, and it depends on the radius.** The policy without
  them (`policy_noground`) clears in 35.8 s; with them 25.0 s while the pack stands in reach, 31.4 s once it spreads to
  two mobs after 8 s, 38.9 s if only one is in reach from the start. The page's rotation casts none of them.
- **Casting at the healthiest mob is worth 4 to 8 s on one pack and 11 to 25 s on the long fight** (`policy_nobias`: 29.1, 39.5, 45.2 against 25.0, 31.4, 38.9 on the pack; 82.2 and 125.0 against 70.7 and 100.2 on the 3x).
- **The "will it land" rule saves casts, not time.** Hard casts lost to a dying mob drop from 0.52 per fight (page) to
  0.14 (policy) and 0.03 at a 30% floor, but each higher floor costs clear time: floor 5% 25.0, 10% 25.0, 20% 25.4,
  30% 26.3 s. A floor of 5 to 10% is as fast as any.
- **Flame Shock on every mob helps only when mana is short.** No difference in the one-pack fights (24.8 against
  25.0 s); 7% faster in the 3x fight at 40% mana (113.1 against 122.2 s without).
- **Swapping to the two-hander for cleanup changes nothing** (it happens in the last second), and **swapping for mana
  costs time**: in the 3x fights at 40% mana, 113.1 s with the swap rules against 100.9 s casting on. The melee phase
  only ends at 50% mana and Sunderer's swings do less than the instants and bolts it gives up. The cost of the swap
  GCD (`policy_costly_swap`) is 0.2 s, because the swaps are rare.
- **In the long, low-mana fights the ground spells are the problem.** Fire Nova at 375 mana and Magma Totem at 650
  empty the bar for hits that miss once the pack has spread. Keeping Magma Totem and Fire Nova to the opening, or
  Fire Nova to above 50% mana, is the fastest there without the swap (121.3 and 121.5 s against 137.8 s with the
  full policy).

**Limits.** Mobs never move: reach is a stand-in for the totem's radius, not a position model. Earthbind Totem is not
castable in the sim, so the root before the first Chain Lightning costs nothing here, and a longer repositioning
(`policy_wait70`, 7 s) costs 3 s on one pack (28.1 against 25.0 s). A mob's "will it land" is a health floor, not a
time-to-die estimate. Damage taken and the healer are not modelled: a pack that dies sooner is also a pack that deals
less damage, and the tank's threat is assumed to hold. One buff level and one gear set.

**Run 8 is the current state for Enhancement and 29/22**, in its own `nov10-*.csv` files at 5,000 iterations per row. Run 7's CSVs are untouched and still describe the 2 November numbers.

**Run 7 is the state before the 10 November hotfix.** Every CSV except `results-run1.csv` now holds run 7's numbers; run 6's are in git
(commit 1b2bc75279). The run 2–6 sections further down are kept as written.

| Run | Gear | Files | Section |
|---|---|---|---|
| 8 | The 10 November 2026 hotfix: Enhancement, Elemental and 29/22 on launch gear and the Forever BiS sets | `nov10-*.csv` | Run 8, first below |
| 7 | Everything again under the 2 November 2026 shaman changes, plus a Forever BiS set for Elemental | all CSVs; `forever-bis-*.csv` and `ele-rotation-results.csv` are new | Run 7 |
| 6 | Runs 2–5 again with mana potions and runes actually drunk, at both buff levels, plus Elemental Fury buffs | all CSVs; `-fullbuffs` = full raid buffs | Run 6 |
| 5 | Runs 2–4 again with full raid buffs and consumables | `*-fullbuffs.csv` | Run 5 |
| 4 | A Forever BiS set from Wowhead's Forever item data; Orc, Dwarf and Skyborne | `race-results.csv`, `race-sources.csv` | Run 4 |
| 3 | The repo's Forever launch-gear presets | `forever-results.csv`, `forever-sources.csv` | Run 3 |
| 2 | Season of Discovery Phase 8 BiS, set bonuses on and off | `results.csv`, `sources.csv` | Run 2 |
| 1 | SoD BiS, no set bonuses, with the old-swing-rule reference rows | `results-run1.csv` | Run 1 references, at the end |

Rerun everything at one buff level with `bis_tools/rerun_all.sh light|full <work dir>`, run from this folder. It runs
the BiS search, then the race, Elemental mana, Water Shield Enhancement, fight-length, Forever-launch and SoD matrices.
The Elemental Fury variants run with `SPELLHANCE_FURY_OUT=<dir> go test --tags=with_db . -run TestEleFuryBuff`.

# Run 8: the 10 November 2026 hotfix (2026-11-11)

**Source:** "WoW: Forever Hotfixes - November 10, 2026" (Blizzard news 24315281), read through mirrors of the notes.

**How it's applied** (`sim/shaman/nov10_notes.go`, off by default, pinned by `TestNov10Hotfix` in `sim/shaman`):
- **Stormstrike:** 100% weapon damage on an 8 s cooldown. The two 2 November Stormstrike changes undone.
- **Mental Dexterity:** 33/67/100% of Intellect. The 2 November change undone. This figure comes from a mirror whose
  wording is garbled; check it against the tooltip.
- **Maelstrom Weapon:** 20% cast time and mana a stack at every rank, and 6/7/8/9/10 procs a minute by rank (the notes'
  example: 5 points on a 3.6 s weapon is 60% a swing).
- **Windfury Weapon and Windfury Totem stack:** the imbue no longer takes the totem's category. Each can proc off the
  other's extra attacks, inside their own internal cooldowns. That is an assumption, not a measurement.
- **Not modelled:** "Lightning Overload now deals the correct amount of damage for Lightning Bolt" (the notes don't say
  what was wrong) and Rage of the Storm's stats.

**Air totem.** Every earlier run had the shaman drop Grace of Air. Run 8 has three cases: `[air: own]` drops Windfury
Totem instead, `[air: party]` keeps Grace of Air and takes another shaman's Windfury Totem, and no tag is Grace of Air
alone. The tables use `[air: own]` for every build that melees.

**Gear.** The BiS sets are run 7's, searched before the hotfix.

**Run it:** `SPELLHANCE_NOV10_OUT=<dir> go test --tags=with_db ./sim/shaman/spellhance/ -run TestNov10Hotfix`, and the
same with `SPELLHANCE_NOV10_STATE_OUT` and `TestNov10State`, or `SPELLHANCE_NOV10_MW1_OUT` and `TestNov10MW1`.
`SPELLHANCE_BUFFS=full` picks the full raid buffs. The committed CSVs carry a leading `state` column (`nov2` or `nov10`).

## Run 8 findings

**Read this first: Windfury Totem now rolls off auto attacks only (2026-11-12).** No log yet shows Windfury Weapon and
Windfury Totem together. The community engine (sage3648/mythicsim-forever-engine, `docs/mechanics.md`) has measured
on Forever logs that the totem rolls only off main-hand autos, extra swings and abilities flagged for the main hand,
that the swing firing the proc spends no charge, and that Flametongue Totem fires once a swing and never off Windfury
Weapon's strikes. The hotfix switch now takes Windfury Totem to behave as Flametongue Totem does
(`buffs.WindfuryTotemAutosOnly`): no Windfury Weapon strike and no Stormstrike rolls it. Everything below this block
was run with the totem rolling off every main-hand melee hit and is 3-5% high for the builds that melee.
`nov10-final-*.csv` (`TestNov10Final`) has the current numbers, DPS at 2 / 5 / 10 min on the BiS sets:

| Build | Full raid | Lighter | Launch gear, full raid |
|---|---|---|---|
| 8/36/7, free instants | 997 / 987 / 982 | 905 / 894 / 851 | 668 / 662 / 662 |
| 8/32/11 Water Shield, free instants | 989 / 979 / 974 | 898 / 890 / 886 | 665 / 659 / 658 |
| Enhancement preset talents, free instants | 948 / 940 / 936 | 866 / 859 / 827 | 686 / 680 / 680 |
| 25/26, one point in Maelstrom Weapon | 922 / 928 / 923 | 841 / 831 / 786 | 669 / 670 / 669 |
| 29/22 bolt-chain | 950 / 933 / 892 | 882 / 737 / 649 | 652 / 630 / 599 |
| 29/22 weave | 869 / 853 / 852 | 802 / 737 / 666 | 656 / 659 / 644 |
| Elemental, rank 10 gate 5 (gate 10 lighter) | 952 / 941 / 914 | 878 / 802 / 739 | 650 / 635 / 602 |

- **The hotfix costs 8/36/7 about 14%** (1163 / 1154 / 1149 before) **and 29/22 about 8%** (1026 / 1012 / 996).
- **Windfury Totem is worth 8% to 8/36/7** (915 with Grace of Air, 987 with the totem, 1024 with both) **and 2% to
  29/22** (915 to 933).
- **Three targets, full raid, 1 / 2 / 5 min:** 29/22 weave with Chain Lightning 1629 / 1535 / 1248, Elemental preset
  1751 / 1456 / 1261, 8/36/7 1312 / 1226 / 1223.

**Stormstrike's two hotfix changes, one at a time** (`nov10-stormstrike-*-fullbuffs.csv`, `TestNov10Stormstrike`):
each put back to its 2 November value with the rest of the hotfix in place. Full raid, BiS sets, Windfury Totem, DPS
at 2 / 5 / 10 min:

| Stormstrike | 8/36/7, free instants | Enhancement preset talents | 29/22 bolt-chain |
|---|---|---|---|
| 100%, 8 s (the hotfix) | 997 / 987 / 982 | 948 / 940 / 936 | 950 / 933 / 892 |
| 100%, 6 s | 1065 / 1060 / 1055 | 988 / 981 / 975 | 991 / 964 / 912 |
| 150%, 8 s | 1049 / 1038 / 1033 | 996 / 988 / 983 | 977 / 961 / 921 |
| 150%, 6 s | 1136 / 1130 / 1125 | 1051 / 1045 / 1039 | 1033 / 1005 / 953 |

- **For 8/36/7 the cooldown costs more than the damage cut:** the 6 s cooldown back is worth 7%, 150% back 5%. The
  cooldown alone is 41-44% of 8/36/7's whole loss (1163 / 1154 / 1149 before the hotfix). For the preset talents it is
  4% against 5%, and for 29/22 2-4% against 3%.
- **Stormstrike is most of the loss:** with both back, 8/36/7 does 1130 at 5 minutes against 1154 before, so the two
  Stormstrike changes are 86% of what it lost.

**29/22's weapon under the hotfix** (`nov10-weapons-*-fullbuffs.csv`, `TestNov10Weapons`): its BiS set with only the
main hand swapped, each two-hander with the caster enchant (8211). Full raid, Windfury Totem, DPS at 2 / 5 / 10 min:

| Main hand | Speed, weapon DPS, caster stats | Bolt-chain | Weave |
|---|---|---|---|
| Grand Marshal's Demolisher (the BiS mace) | 3.8, 77, Int 27 SP 27 mp5 7 | 950 / 933 / 892 | 869 / 853 / 852 |
| Sulfuras, Hand of Ragnaros | 3.7, 80, none (Str 12) | 882 / 874 / 853 | 870 / 855 / 857 |
| Amberseal Keeper (staff) | 3.3, 57, Int 20 SP 44 mp5 12 | 880 / 869 / 852 | 848 / 840 / 842 |
| Spinal Reaper (axe) | 3.4, 75, AP 34 | 870 / 858 / 836 | 851 / 841 / 842 |
| Staff of Dominance | 2.9, 57, Int 37 SP 40 | 862 / 849 / 834 | 882 / 870 / 867 |
| Grand Marshal's Stave | 3.0, 59, Int 23 SP 71 | 859 / 848 / 834 | 877 / 864 / 862 |
| Hyperthermically Insulated Lava Dredger (mace) | 2.9, 67, Int 24 mp5 9 | 842 / 830 / 820 | 868 / 857 / 855 |

- **The BiS mace wins by 6-11% at 5 minutes, and not for being a mace:** the engine has no Two-Handed Axes and Maces
  talent. It is the slowest weapon here and carries caster stats as well; Sulfuras, nearly as slow with more weapon
  damage but no caster stats, loses 6%.
- **Weapon speed picks the rotation:** bolt-chain wins with the 3.3-3.8 weapons, the weave with the 2.9-3.0 ones.
- **Without the PvP mace, every weapon here is within 2% at its better rotation** (857-874 at 5 minutes), and the
  staves are level with the maces and the axe. The rotations weren't retuned per weapon.

**Stat weights for 29/22 under the hotfix** (`nov10-weights.csv`, `TestNov10Weights`, 10,000 iterations): DPS gained
per point from one bump of each stat on the 29/22 BiS set, bolt-chain, 5 minutes, as a multiple of a point of spell
power. Gear hit and crit count for melee and spells alike.

| Stat | Full raid | Lighter |
|---|---|---|
| Spell Piercing | 4.5 | 4.4 |
| Hit rating | 1.7 (melee hit is capped in this set) | 3.1 |
| Crit rating | 1.2 | 1.5 |
| Spell power | 1.0 | 1.0 |
| Intellect | 0.9 (1.2 at 10 minutes) | 1.7 |
| Mana per 5 | 0.1 | 3.2 |
| Strength | 0.4 | 0.6 |
| Agility | 0.25 | 0.5 |
| Attack power | 0.2 | 0.3 |

Haste reads negative for bolt-chain in a full raid (-4.5): the chain rotation's timing conditions lose casts to a faster
swing, so it is a fault of the rotation, not a weight. The weave gives it 1.7. The set was searched before the hotfix.

**Correction, same day: the melee rotations were holding instants back.** `melee_maelstrom` presses an instant only
when its GCD ends before the next swing, the weave light's rule. With no hard cast to protect, that only wastes GCDs
(Earth Shock 3.5 a minute instead of 5.1). `melee_free` presses instants whenever the GCD is free, and the 5-stack bolt
first; it is worth 3-4% to every melee build (`nov10-free-*.csv`, `TestNov10FreeInstants`). The Enhancement rows in the
two tables below use it. The melee-hybrid and target tables further down still show the restricted rotation, with the
free numbers given beside them. Runs 1-7 used the restricted rotation for "8/36/7 no hard casts" throughout, so they
understate it by about the same amount.

**Maelstrom Weapon bolts are capped by stacks, not by the rotation.** 8/36/7 on the BiS set, 5 minutes: 48.6 landed
melee hits a minute (22.7 swings, 12.2 Windfury Weapon strikes, 6.9 Windfury Totem swings, 6.9 Stormstrikes) at 58%
is 28.3 stacks, enough for 5.7 bolts; it casts 5.1 and loses the rest at the 5-stack cap. 25/26's one point: 43 hits
at 35%, 15 stacks, 3.0 bolts possible, 2.8 cast.

**Forever BiS, full raid buffs, DPS at 2 / 5 / 10 min:**

| Build | 2 November | 10 November | Change |
|---|---|---|---|
| 8/36/7, free instants | 1163 / 1154 / 1149 | 1052 / 1042 / 1037 | -10% |
| Enhancement preset talents, free instants | 1075 / 1070 / 1064 | 994 / 986 / 980 | -8% |
| 29/22 (AK3), its own set | 1026 / 1012 / 996 (weave) | 975 / 958 / 922 (bolt-chain) | -5 to -7% |
| Elemental 32/0/19, rank 10 gate 5 | 952 / 941 / 914 | 952 / 941 / 914 | none |

**Forever BiS, lighter buffs, 10 November:**

| Build | DPS at 2 / 5 / 10 min | Out of mana, 5 min |
|---|---|---|
| 8/36/7, free instants | 955 / 942 / 899 | 8 s |
| 8/32/11 Water Shield, free instants | 946 / 938 / 934 | 0 s |
| Enhancement preset talents, free instants | 904 / 900 / 866 | 1 s |
| Elemental, rank 10 gate 10 | 878 / 802 / 739 | 4 s |
| 29/22 bolt-chain | 904 / 759 / 670 | 87 s |
| 29/22 weave | 828 / 762 / 690 | 48 s |

- **Enhancement still leads at every fight length and buff level.** The Stormstrike cut costs more than the second
  Windfury gives back.
- **Windfury Totem replaces Grace of Air.** 8/36/7 with free instants at 5 minutes on the BiS set, full raid: 915 with
  Grace of Air, 1042 with Windfury Totem (+14%), 1078 with both (`nov10-loose-*.csv`). For 29/22 the totem is worth 5-7%.
- **29/22 gains ground but stays behind:** 93 / 92 / 89% of 8/36/7 in a full raid, against 88 / 88 / 87% before.
- **On the BiS set bolt-chain now beats the weave** by 4-8% in a full raid (958 against 884 at 5 minutes), because a
  swing is worth less. On launch gear the weave still wins (667 against 638): chaining runs out of mana.
- **Elemental needs the looser mana gate.** The repo's preset rotation is at 952 / 850 / 806 on the same set.
- **Launch gear, full raid, 5 minutes:** Enhancement preset talents 710, 8/36/7 693, 29/22 weave 667, Elemental gate 5
  635.

**The shocks under the hotfix** (`nov10-loose-*.csv`, `TestNov10Loose`), 29/22 bolt-chain, DPS at 2 / 5 / 10 min:

| Rotation | BiS, full raid | Launch gear, full raid | BiS, lighter | Launch gear, lighter |
|---|---|---|---|---|
| Both shocks | 975 / 958 / 922 | 657 / 638 / 610 | 904 / 759 / 670 | 532 / 446 / 379 |
| No Earth Shock | 912 / 894 / 893 | 632 / 631 / 602 | 844 / 763 / 684 | 538 / 447 / 380 |
| No Flame Shock | 931 / 911 / 873 | 618 / 596 / 571 | 859 / 722 / 641 | 497 / 420 / 359 |

- **Flame Shock is worth 5-7% everywhere.**
- **Earth Shock is worth 3-7% with full raid buffs.** With lighter buffs it is worth 7% in a 2-minute fight on the BiS
  set and nothing after that: from 5 minutes, and on launch gear at any length, the mana does as much as bolts.

**Weapon swaps under the hotfix** (`nov10-swap-*.csv`, `TestNov10Swap`, 5,000 iterations). A swap that rides the
first instant of a running GCD costs no GCD. The engine restarts the swing at a swap, as measured for a Warrior; the
"leaves the swing" rows turn that off (`core.ItemSwapRestartsSwing`) to price the rule. Jesse confirmed in game on 30
November 2026 that a swap restarts a Shaman's swing too, so the "restarts" column is the live one.

One target, 29/22 on its BiS armour with Jin'do's Judgement (94 spell power) as the caster staff and Dark Edge of
Insanity as the two-hander, full raid, DPS at 2 / 5 / 10 min. Loop A is Stormstrike, two bolts, an idle second, a
shock (8 s). Loop B is Stormstrike, three bolts, a shock (about 8.8 s). The shock is the GCD the swap rides.

| Rotation | Swap restarts the swing | Swap leaves the swing |
|---|---|---|
| Bolt-chain, the BiS set's own weapon (Demolisher) | 950 / 933 / 892 | same |
| Bolt-chain, staff only | 904 / 892 / 874 | same |
| Loop A, staff only | 950 / 933 / 883 | same |
| Loop B, staff only | 997 / 932 / 867 | same |
| Loop A, two-hander for Stormstrike | 865 / 842 / 793 | 929 / 922 / 905 |
| Loop B, two-hander for Stormstrike | 966 / 893 / 828 | 1016 / 954 / 894 |

- **With a staff, the fixed loops beat bolt-chain by 5-10% up to 5 minutes.** Loop B runs out of mana (37 s of a
  5-minute fight); loop A does not. With lighter buffs bolt-chain on the Demolisher is still best (882 / 737 / 649).
- **Swapping to a two-hander for Stormstrike loses 3-10% if the swap restarts the swing, and gains about 2% if it
  does not** (loop B, 1016 / 954 / 894 against 997 / 932 / 867).

Three targets, the Enhancement BiS set (Dark Edge of Insanity), full raid, DPS at 1 / 2 / 5 min:

| Build and rotation | Swap restarts the swing | Swap leaves the swing |
|---|---|---|
| 29/22 melee, Magma Totem + Fire Nova | 1285 / 1262 / 1193 | same |
| 29/22 + Chain Lightning on the two-hander | 1390 / 1313 / 1143 | same |
| 29/22 + Chain Lightning, swap to a caster one-hand and off-hand | 1329 / 1287 / 1121 | 1366 / 1339 / 1166 |
| 29/22 + Chain Lightning, swap to a caster staff | 1284 / 1240 / 1075 | 1333 / 1303 / 1127 |
| 8/36/7 melee, Magma Totem + Fire Nova | 1312 / 1226 / 1223 | same |
| 8/36/7 + Chain Lightning on the two-hander | 1226 / 1172 / 1118 | same |
| 8/36/7 + Chain Lightning, swap to a caster one-hand and off-hand | 1195 / 1149 / 1076 | 1254 / 1206 / 1123 |
| 29/22 weave with Chain Lightning, its own BiS set | 1629 / 1535 / 1248 | same |

- **8/36/7 should not hard cast Chain Lightning at all:** it loses 4-9% to the cast, swap or no swap.
- **29/22 in Enhancement gear gains 4-8% from Chain Lightning in fights up to 2 minutes, on the two-hander.** Swapping
  to caster weapons for it is 2-8% worse than not swapping if the swap restarts the swing, and within 2% either way
  if it does not: the swap choreography costs two Chain Lightning casts a minute (6.5 to 4.4).
- **Caster gear is worth far more than a caster weapon swap:** 29/22 in its own set is 15-20% ahead of any
  Enhancement-gear variant at 1 and 2 minutes.

**Innervate and Power Infusion from the group** (`nov10-externals-results.csv`, `TestNov10Externals`). Neither buff
level above includes them. 29/22, DPS at 2 / 5 / 10 min:

| Rotation | Full raid | + Innervate and Power Infusion | Lighter | + Innervate and Power Infusion |
|---|---|---|---|---|
| Bolt-chain, Demolisher | 950 / 933 / 892 | 971 / 952 / 930 | 882 / 737 / 649 | 907 / 799 / 706 |
| Loop A, staff | 950 / 933 / 883 | 973 / 954 / 924 | 873 / 714 / 625 | 913 / 782 / 688 |
| Loop B, staff | 997 / 932 / 867 | 1021 / 997 / 927 | 875 / 705 / 610 | 953 / 762 / 665 |

- **Innervate is worth 5-7% in a 5-minute fight with lighter buffs** and almost nothing where mana already lasts.
  It makes loop B the best rotation at 5 minutes in a full raid (977 alone, 997 with Power Infusion).
- **Power Infusion is worth about 2%** to every rotation.

**Stormstrike or not, and 29/22 or Elemental** (`nov10-stormstrike-or-not-results.csv`, `TestNov10StormstrikeOrNot`).
29/22 on its BiS armour with a caster staff, Elemental 32/0/19 on its own, DPS at 2 / 5 / 10 min:

| Build and rotation | Full raid | + Innervate, Power Infusion | Lighter | + Innervate, Power Infusion |
|---|---|---|---|---|
| 29/22 loop B (Stormstrike, three bolts, shock) | 997 / 932 / 867 | 1021 / 997 / 927 | 875 / 705 / 610 | 953 / 762 / 665 |
| 29/22 bolts and shocks, no Stormstrike | 1001 / 891 / 818 | 1034 / 974 / 897 | 863 / 708 / 629 | 974 / 764 / 681 |
| Elemental, rank 10 gate 5 (gate 10 lighter) | 952 / 941 / 914 | 983 / 988 / 947 | 878 / 802 / 739 | 934 / 855 / 767 |

- **Stormstrike is even with a bolt in a 2-minute fight and 3-5% ahead from 5 minutes**, because it costs half a
  bolt's mana.
- **29/22 leads Elemental by 4-5% at 2 minutes; they are level at 5 with raid mana; Elemental leads by 5% at 10
  minutes and by 7-15% from 5 minutes with lighter buffs.**

**A caster-first 29/22** (`nov10-convection-results.csv`, `TestNov10Convection`): Convection 5 and Elemental Reach for
Elemental Devastation and Eye of the Storm, Ancestral Knowledge 5 and Improved Ghost Wolf 2 for Flurry 4
(`5500331020111340-055032031000102`). One target, staff, DPS at 2 / 5 / 10 min:

| Build and rotation | Full raid | + Innervate, Power Infusion | Lighter | + Innervate, Power Infusion |
|---|---|---|---|---|
| Convection, bolts and shocks, no Stormstrike | 1004 / 952 / 878 | 1037 / 1016 / 937 | 927 / 751 / 660 | 980 / 822 / 724 |
| Convection, loop A | 944 / 928 / 909 | 967 / 946 / 941 | 885 / 737 / 639 | 907 / 823 / 723 |
| Flurry build, loop B | 997 / 932 / 867 | 1021 / 997 / 927 | 875 / 705 / 610 | 953 / 762 / 665 |
| Elemental, rank 10 gate 5 (gate 10 lighter) | 952 / 941 / 914 | 983 / 988 / 947 | 878 / 802 / 739 | 934 / 855 / 767 |

- **With Convection the build is better without Stormstrike up to 5 minutes** (952 against 928-934), and loop A is
  its best 10-minute rotation (909).
- **Three targets, full raid, 1 / 2 / 5 min:** Convection casting everything 1697 / 1519 / 1201, the Flurry build the
  same way 1739 / 1511 / 1202, Elemental 1750 / 1457 / 1261.
- The sim has no spell pushback, so it does not price dropping Eye of the Storm.

**Stormstrike into Chain Lightning** (`nov10-stormstrike-chain-results.csv`, `TestNov10StormstrikeChain`). The
caster-first 29/22 on one target with a staff, full raid, DPS at 2 / 5 / 10 min:

| Rotation | DPS | Out of mana, 5 min |
|---|---|---|
| Bolts and shocks, no Stormstrike | 1004 / 952 / 878 | 30 s |
| Bolts, then Stormstrike into Chain Lightning on Clearcasting | 982 / 950 / 873 | 11 s |
| Loop A | 944 / 928 / 909 | 0 s |
| Stormstrike on cooldown, then Chain Lightning, then bolts | 940 / 846 / 786 | 55 s |

- **Chain Lightning after every Stormstrike loses 6-11%:** on one target it deals 145% of a bolt for 225% of its mana.
- **Saving the pair for Clearcasting is level with plain bolts** and spends a third of the time out of mana.
- On three targets Chain Lightning on cooldown beats waiting for Stormstrike first (1697 / 1519 / 1201 against
  1636 / 1453 / 1155 at 1 / 2 / 5 min).

**A boss with adds** (`nov10-boss-adds-results.csv`, `TestNov10BossAdds`): the caster-first 29/22 with a staff, Chain
Lightning on cooldown and bolts, full raid, DPS at 2 / 5 / 10 min:

| Rotation | Boss and one add | Boss and two adds |
|---|---|---|
| No Stormstrike | 1131 / 977 / 880 | 1254 / 1091 / 976 |
| Stormstrike on cooldown | 1108 / 992 / 902 | 1232 / 1110 / 1002 |
| Chain Lightning held for Stormstrike | 1093 / 973 / 886 | 1214 / 1084 / 975 |
| Fire Nova and Magma Totem, no Stormstrike | 1173 / 951 / 853 | 1457 / 1144 / 1007 |
| Fire Nova and Magma Totem, Stormstrike on cooldown | 1214 / 992 / 894 | 1519 / 1201 / 1060 |

- **Stormstrike on cooldown is 2% behind at 2 minutes and 2-3% ahead from 5 minutes** with the adds out of melee
  range, and 3-5% ahead at every length when Fire Nova and Magma Totem reach them.
- **Holding Chain Lightning for Stormstrike is 1-2% worse than casting it on cooldown.**
- With lighter buffs Stormstrike is level or 2-3% behind: both run out of mana.
- **The pair lines up every 8 s** (Stormstrike's 8 s; Chain Lightning's 2 s cast and 6 s cooldown, begun as
  Stormstrike's GCD ends), but two bolts fill only 7.3 s of it. Idling the rest gives 1047 / 948 / 879 with one add;
  a third bolt makes the pair 1.3 s late and gives 1093 / 973 / 886. Both trail Chain Lightning and Stormstrike each
  on its own cooldown (1108 / 992 / 902).

**Mental Quickness** (`nov10-mental-quickness-results.csv`, `TestNov10MentalQuickness`). Forever's turns 30% of
Intellect into spell damage at 2/2. The caster-first 29/22, bolts and shocks, staff, full raid, DPS at 2 / 5 / 10 min:

| Talents | DPS |
|---|---|
| 29/22 with Mental Quickness 2/2 | 1004 / 952 / 878 |
| 29/20, the same without it | 932 / 885 / 819 |
| 31/20, the two points in Elemental Fury 5/5 and Lightning Mastery | 985 / 923 / 847 |

- **Mental Quickness is worth 7-8%, and 2-4% more than Elemental Fury's fifth point with Lightning Mastery.**

**Cooldown capstones saved for the boss** (`nov10-capstones-results.csv`, `TestNov10Capstones`): each spec with its
capstone never pressed, full raid, DPS at 1 / 2 / 5 / 10 min:

| Build | Capstone on cooldown | Never used |
|---|---|---|
| 8/36/7 (Rage of the Farseer) | 1068 / 997 / 987 / 982 | 985 / 955 / 956 / 951 |
| Elemental 32/0/19 (Lightning Mastery) | 958 / 952 / 941 / 914 | 992 / 917 / 915 / 892 |
| Caster-first 29/22 (no capstone) | 1091 / 1004 / 952 / 878 | the same |

- Rage of the Farseer is worth 8% of a 1-minute fight and 3-4% of longer ones; Lightning Mastery 3-4% from 2 minutes.
- Elemental's 1-minute row is higher without the talent: the preset's opener spends its first seconds on the
  cooldown. That is the rotation's fault, not a reason to skip the talent.

**Enchant Weapon - Revelation** (`nov10-revelation-results.csv`, `TestNov10Revelation`) on the caster-first 29/22's
staff in place of Mighty Spell Power (+55). Full raid, DPS at 2 / 5 / 10 min: bolts and shocks 991 / 938 / 866 against
1004 / 952 / 878; with two adds 1227 / 1104 / 996 against 1232 / 1110 / 1002. At this set's crit it is about 1% behind.

The "keep it for Chain Lightning" rotations (`rev_*`) change nothing, and that is the finding: a bolt's hit lands
while the next bolt is already casting, and that cast takes the buff as it completes. Keeping it for another spell
means stopping the cast in progress, which the rotation engine cannot do, so that play is not simmed.

**Stat weights for the caster-first 29/22** (`nov10-weights-caster-results.csv`, `TestNov10WeightsCaster`, 10,000
iterations; each row's build label names the rotation, the stat and the bump). Bolts and shocks on a staff, 5
minutes, as a multiple of a point of spell power:

| Stat | Full raid | Lighter |
|---|---|---|
| Spell Piercing | 4.65 | 4.75 |
| Hit rating | 2.0 | 1.8 |
| Mana per 5 | 1.7 | 2.1 |
| Intellect | 1.2 (0.6 at 2 minutes, 1.0 at 10) | 1.33 |
| Spell power | 1.0 | 1.0 |
| Crit rating | 0.86 | 1.0 |
| Haste rating | 0.8 | 0.4 |
| Strength | 0.04 | 0.18 |
| Attack power | 0.02 | 0.09 |

**Run 9: the 4 December hotfix** (5 December 2026; `shaman.SetDec4Hotfix`, `TestDec4Hotfix`, `TestDec4Weights`,
`TestDec4WeightsCaster`, `dec4-*.csv`). Call of Thunder halves the cost of Lightning Bolt and Chain Lightning, Lightning
Mastery is on a 2 minute cooldown, and Maelstrom Weapon adds 1/3/5/7/9% spell hit and 3/6/9/12/15% Lightning Bolt
damage a stack. The hit is read as passive and the damage as per stack held (5 points, 5 stacks: +75%); no log
confirms either yet. Full raid buffs, BiS sets, Spell Piercing under the share rule, 5,000 iterations, DPS at 2, 5 and
10 minutes.

| Build | Before | After |
|---|---|---|
| 8/36/7, no hard casts | 996 / 986 / 981 | 1088 / 1077 / 1073 |
| 8/35/8 Maelstrom 5 (no Rage of the Farseer) | 954 / 955 / 950 | 1042 / 1044 / 1039 |
| Enhancement preset 19/32/0 | 947 / 939 / 934 | 1038 / 1030 / 1025 |
| 21/30 Maelstrom 5, no hard casts, Enhancement gear | 906 / 907 / 903 | 996 / 999 / 995 |
| 21/30 Maelstrom 5, no hard casts, hybrid gear | 855 / 851 / 851 | 974 / 970 / 971 |
| 21/30 Maelstrom 5, bolt-chain, hybrid gear | 778 / 770 / 768 | 863 / 854 / 853 |
| 29/22 Flurry, bolt-chain | 912 / 900 / 862 | 913 / 902 / 902 |
| 29/22 caster-first, bolts and shocks, staff | 949 / 905 / 837 | 950 / 944 / 945 |
| Elemental 32/0/19, bolts and shocks | 969 / 788 / 681 | 969 / 976 / 964 |
| Elemental 32/0/19, rank 10 gated at 5 mana/s | 903 / 898 / 872 | 896 / 898 / 903 |

Stat weights for 8/36/7 on the Enhancement set, 5 minutes, per point of attack power (20,000 iterations): Strength
2.2, Agility 2.0 to 1.9, Intellect 1.8 to 2.0, spell power 1.0 to 1.4, crit rating 3.3 to 3.3, hit rating 1.7 to 0
(the set was already at the melee cap, and Maelstrom Weapon's 9% takes spells to theirs). The 21/30 on the same set:
spell power 1.1 to 1.5, crit 3.3 to 3.6, hit 8 to 9 (it has no hit talents).

Caster-first 29/22 after the hotfix, per point of spell power, full raid: Spell Piercing 2.6, hit 1.9, haste 1.2 to
1.4, crit 0.83, Intellect 0.6, mana per 5 nothing. Lighter buffs at 10 minutes: Intellect 1.1, mana per 5 3.4.

**Run 9, Chain Lightning after Stormstrike on the Maelstrom builds** (`TestDec4Rotation`, `dec4-rotation-*.csv`,
`apls/mw_cl*`; after the hotfix, Enhancement BiS set, full raid buffs, 5,000 iterations). One target at 2, 5 and 10
minutes: instants only against Chain Lightning hard cast after Stormstrike while below 5 stacks.

| Build | Instants only | Chain Lightning below 5 stacks |
|---|---|---|
| 21/30 Call of Flame | 1000 / 1001 / 998 | 865 / 872 / 870 |
| 21/30 Reverberation | 996 / 999 / 995 | 860 / 866 / 864 |
| 8/35/8 | 1042 / 1044 / 1039 | 864 / 876 / 874 |
| 8/36/7 | 1088 / 1077 / 1073 | 890 / 893 / 896 |

Three targets at 1, 2 and 5 minutes: instants only, Chain Lightning after Stormstrike, Chain Lightning on cooldown.

| Build | Instants only | After Stormstrike | On cooldown |
|---|---|---|---|
| 21/30 Call of Flame | 1392 / 1393 / 1371 | 1347 / 1380 / 1307 | 1405 / 1402 / 1325 |
| 21/30 Reverberation | 1277 / 1227 / 1215 | 1230 / 1233 / 1174 | 1260 / 1256 / 1184 |
| 8/35/8 | 1331 / 1286 / 1296 | 1236 / 1238 / 1217 | 1262 / 1253 / 1208 |
| 8/36/7 | 1419 / 1332 / 1331 | 1299 / 1268 / 1223 | 1321 / 1270 / 1214 |

**BiS search after the 4 December hotfix** (5 December 2026; `bis_tools/search_bis.sh full mw8358|mw2130`,
`testdata/forever-mw8358-bis-fullbuffs.gear.json`, `testdata/forever-mw2130-bis-fullbuffs.gear.json`,
`dec4-rotation-<targets>-mw2130set-fullbuffs.csv`). Started from the Enhancement BiS set. The 8/35/8 search changed
nothing. The 21/30 search changed four slots: Bloodvine Goggles for Stormcaller's Diadem, Fury of the Forgotten Swarm
for Gem of Trapped Innocents, Earthweave Cloak for Cloak of the Fallen God, Gloves of Enforcement for Gauntlets of
Kalimdor. Instants only, one target, 2 / 5 / 10 minutes, on the Enhancement set and then on the 21/30 set:

| Build | Enhancement BiS | 21/30 set |
|---|---|---|
| 21/30 Call of Flame | 1000 / 1001 / 998 | 1022 / 1022 / 1016 |
| 21/30 Reverberation | 996 / 999 / 995 | 1015 / 1019 / 1014 |
| 8/35/8 | 1042 / 1044 / 1039 | 988 / 990 / 985 |
| 8/36/7 | 1088 / 1077 / 1073 | 1032 / 1023 / 1018 |

**Elemental variants on one, three and five targets** (5 December 2026; `TestEleVariants`,
`ele-variants-<targets>[-fullbuffs].csv`). After the 4 December hotfix, Elemental BiS set, share rule, 5,000
iterations. 34/12/5 is `4500331023121351-053030001-05`, 40/6/5 is `5505331023121351-15-05`. Full raid buffs; one
target at 2 / 5 / 10 minutes, three and five at 1 / 2 / 5.

| Build | 1 target | 3 targets | 5 targets |
|---|---|---|---|
| 32/0/19 preset | 969 / 976 / 964 | 1688 / 1487 / 1428 | 1941 / 1728 / 1681 |
| 34/12/5 | 1010 / 1010 / 1002 | 1841 / 1614 / 1596 | 2153 / 1914 / 1899 |
| 40/6/5 | 1010 / 992 / 944 | 1836 / 1609 / 1560 | 2146 / 1908 / 1873 |
| 35/11/5 (`5500331023121351-055000001-05`) | 1012 / 1012 / 1004 | 1846 / 1617 / 1610 | 2158 / 1919 / 1906 |

Light buffs:

| Build | 1 target | 3 targets | 5 targets |
|---|---|---|---|
| 32/0/19 preset | 910 / 791 / 686 | 1533 / 1276 / 999 | 1761 / 1467 / 1125 |
| 34/12/5 | 936 / 900 / 738 | 1651 / 1396 / 1021 | 1923 / 1652 / 1185 |
| 40/6/5 | 910 / 715 / 597 | 1646 / 1338 / 992 | 1916 / 1583 / 1150 |
| 35/11/5 | 938 / 931 / 768 | 1654 / 1442 / 1050 | 1927 / 1706 / 1219 |

**13/33/5 against 8/36/7** (5 December 2026; `TestDec5Enh`, `dec5-enh-<targets>[-fullbuffs].csv`). After the
4 December hotfix, Enhancement BiS set, instants only, 5,000 iterations. 13/33/5 is
`2505001-055032031005102051-05`: Concussion and Reverberation for Spirit Weapons, Improved Stormstrike and two points
of Restoration. One target at 1 / 2 / 5 / 10 minutes, three and five at 1 / 2 / 5.

| Fight | 8/36/7 | 13/33/5 |
|---|---|---|
| 1 target, full buffs | 1161 / 1088 / 1077 / 1073 | 1159 / 1080 / 1076 / 1070 |
| 3 targets, full buffs | 1419 / 1332 / 1331 | 1420 / 1328 / 1318 |
| 5 targets, full buffs | 1631 / 1535 / 1540 | 1637 / 1531 / 1534 |
| 1 target, light buffs | 1056 / 991 / 979 / 935 | 1061 / 989 / 980 / 935 |
| 3 targets, light buffs | 1309 / 1113 / 1014 | 1312 / 1124 / 1020 |
| 5 targets, light buffs | 1513 / 1266 / 1131 | 1518 / 1282 / 1146 |

A tie. At 5 minutes on one target the 13/33/5 gains 28 DPS of Earth Shock and loses 25 of swings and Windfury.

A third build, `0534001-055032031005102051-05`, moves Convection and a point of Reverberation into Elemental
Devastation and beats both by about 3%: one target, full buffs 1190 / 1114 / 1107 / 1102, light 1088 / 1019 / 1003 /
954; three targets 1452 / 1356 / 1344 and 1337 / 1142 / 1037; five targets 1670 / 1560 / 1560 and 1546 / 1298 / 1161.
Its BiS search at full buffs (`search_bis.sh full mw13335`, `testdata/forever-mw13335-bis-fullbuffs.gear.json`) started
from the Enhancement BiS set and changed nothing.

**Two-handers and weapon enchants on the Elemental Devastation 13/33/5** (5 December 2026; `TestDec5EnhWeapons`,
`dec5-enh-weapons-fullbuffs.csv`, `dec5-enh-weapon-enchants-fullbuffs.csv`). Enhancement BiS set, full buffs, 5
minutes. With Crusader: High Warlord's Destroyer 1111, Dark Edge of Insanity 1107, High Warlord's Battle Axe 1098,
Atiesh (crit) 1098, High Warlord's War Staff (new) 1045, Blessed Qiraji Acolyte Staff 1045, High Warlord's War Staff
(old) 1028, Ironbark Staff 1003, Jin'do's Judgement 996, Premier High Warlord's War Staff 995. Weapon damage scaled by
(speed / 3.0)^1.2 at 14 attack power per DPS fits these within 8 DPS, Dark Edge of Insanity apart (19 under). On Dark
Edge of Insanity: no enchant 1087, Crusader 1107, Spellblasting 1106, Mighty Spell Power 1104, Grand Arcanist 1099,
Strength 25 1098, Agility 25 1097, Revelation 1095; Grand Crusader is not modelled.

**The 34/12/5 Elemental against the 29/22** (5 December 2026; `bis_tools/search_bis.sh full|light ele34`,
`testdata/forever-ele34-bis[-fullbuffs].gear.json`, `TestDec5Ele34`, `dec5-ele34-<targets>[-fullbuffs].csv`). The
search started from the Elemental BiS set and changed a trinket (The Restrained Essence of Sapphiron) and the glove,
chest and bracer enchants; the result is 6 DPS ahead at 5 minutes on one target and behind on short fights and packs,
so the Elemental set stays the 34/12/5's set here. One target at 1 / 2 / 5 / 10 minutes, three and five at 1 / 2 / 5.

| Fight | 34/12/5, Elemental set | 34/12/5, searched set | 29/22 Flurry | 29/22 caster-first |
|---|---|---|---|---|
| 1 target, full | 1076 / 1010 / 1010 / 1002 | 1019 / 995 / 1016 / 1013 | 942 / 913 / 902 / 902 | 998 / 950 / 944 / 945 |
| 3 targets, full | 1841 / 1614 / 1596 | 1668 / 1594 / 1586 | 1629 / 1560 / 1438 | 1566 / 1494 / 1450 |
| 5 targets, full | 2153 / 1914 / 1899 | 1946 / 1891 / 1888 | 2003 / 1906 / 1796 | 1917 / 1825 / 1792 |
| 1 target, light | 990 / 936 / 900 / 738 | 956 / 933 / 896 / 737 | 878 / 853 / 812 / 737 | 939 / 897 / 888 / 806 |
| 3 targets, light | 1651 / 1396 / 1021 | 1573 / 1346 / 1016 | 1440 / 1148 / 939 | 1470 / 1280 / 1011 |
| 5 targets, light | 1923 / 1652 / 1185 | 1832 / 1595 / 1179 | 1778 / 1393 / 1118 | 1796 / 1560 / 1202 |

**BiS searches with haste, piercing and hit in the pool** (5 December 2026; `search_bis.sh full ele35|flurry|mw13335`
with `BIS_HIT_WEIGHTS` and `BIS_HASTE_WEIGHTS`, `TestDec5Trinket`, `dec5-trinket-<targets>-fullbuffs.csv`,
`flurry-haste-fullbuffs.csv`). The pool used to be ranked with spell haste and piercing at nothing, and hit at nothing
on a capped set. With them weighed, the 35/11/5 Elemental and the Flurry 29/22 searches both make the same two changes
to their sets: Natural Power for Minor Haste on the gloves, and The Restrained Essence of Sapphiron for Eye of Moam.
Resimmed at 1 / 2 / 5 / 10 minutes on one target and 1 / 2 / 5 on three, neither holds up across fights:

| Build and set | 1 target | 3 targets |
|---|---|---|
| Elemental 35/11/5, old set | 1078 / 1012 / 1012 / 1004 | 1846 / 1617 / 1610 |
| Elemental 35/11/5, Natural Power only | 1066 / 1007 / 1013 / 1013 | 1764 / 1628 / 1607 |
| Elemental 35/11/5, searched set | 1021 / 997 / 1018 / 1015 | 1672 / 1598 / 1602 |
| 29/22 Flurry, old set | 942 / 913 / 902 / 902 | 1629 / 1560 / 1438 |
| 29/22 Flurry, Natural Power only | 948 / 922 / 917 / 918 | 1548 / 1476 / 1357 |
| 29/22 Flurry, searched set | 922 / 918 / 920 / 919 | 1490 / 1458 / 1354 |

Haste on the Flurry 29/22's bolt-chain weave is erratic (5 minutes, one target): none 902, 10 rating to swings and casts
910, 20 to both 862, 40 to both 892, 20 to swings 851, 20 to casts 912.

**The 4 December hotfix for the casters, change by change** (5 December 2026; `shaman.SetDec4Parts`,
`TestDec4Casters`, `dec4-casters-<state>-<targets>[-fullbuffs].csv`). Elemental 32/0/19 on the Elemental BiS set
against the 29/22 on the hybrid BiS set, share rule for Spell Piercing, 5,000 iterations. Neither build has Maelstrom
Weapon, so the hotfix is Call of Thunder's cost and Lightning Mastery's cooldown only. DPS, then seconds out of mana.

One target, full raid buffs, 2 / 5 / 10 minutes:

| Build | Before | After |
|---|---|---|
| Elemental, bolts and shocks | 969 / 788 / 681 (0 / 63 / 203 s) | 969 / 976 / 964 (0 / 0 / 9 s) |
| Elemental, rank 10 gated at 5 mana/s | 903 / 898 / 872 | 896 / 898 / 903 |
| 29/22 caster-first, staff | 949 / 905 / 837 (0 / 30 / 145 s) | 950 / 944 / 945 (0 / 0 / 0 s) |
| 29/22 Flurry, bolt-chain | 912 / 900 / 862 (0 / 2 / 67 s) | 913 / 902 / 902 (0 s) |

One target, light buffs:

| Build | Before | After |
|---|---|---|
| Elemental, bolts and shocks | 737 / 554 / 456 (29 / 130 / 326 s) | 910 / 791 / 686 (0 / 43 / 156 s) |
| Elemental, gated | 832 / 759 / 715 | 835 / 859 / 819 |
| 29/22 caster-first, staff | 876 / 720 / 635 (7 / 110 / 331 s) | 897 / 888 / 806 (0 / 1 / 74 s) |
| 29/22 Flurry, bolt-chain | 846 / 717 / 633 (2 / 87 / 273 s) | 853 / 812 / 737 (0 / 24 / 147 s) |

Three targets, full raid buffs, 1 / 2 / 5 minutes:

| Build | Before | After |
|---|---|---|
| Elemental, cast everything | 1686 / 1297 / 959 (0 / 16 / 95 s) | 1688 / 1487 / 1428 (0 / 0 / 4 s) |
| 29/22 caster-first, staff | 1563 / 1441 / 1153 (0 / 9 / 94 s) | 1566 / 1494 / 1450 (0 / 0 / 7 s) |
| 29/22 Flurry, melee and Chain Lightning | 1632 / 1524 / 1246 (0 / 9 / 109 s) | 1629 / 1560 / 1438 (0 / 0 / 54 s) |

Three targets, light buffs: Elemental 1505 / 896 / 653 to 1533 / 1276 / 999; caster-first 1470 / 1040 / 838 to
1470 / 1280 / 1011; Flurry 1433 / 1034 / 861 to 1440 / 1148 / 939.

The cost change is the whole of it. The Lightning Mastery cooldown alone moves Elemental by 5 to 10 DPS on fights of
5 minutes or more and nothing shorter, and the 29/22 cannot reach the talent. After the hotfix, per point of spell
power at 5 minutes, full buffs: Elemental piercing 2.6, haste 1.0, crit 0.9, Intellect 0.3, mana per 5 0.1, hit 0
(capped); 29/22 caster-first piercing 2.6, hit 1.9, haste 1.3, crit 0.8, Intellect 0.6, mana per 5 0. Light buffs:
Elemental mana per 5 3.2, hit 1.8, Intellect 0.6, haste 0.5; 29/22 mana per 5 0.2, hit 1.95, Intellect 0.6, haste 0.6.

**Most piercing against the top-ranked set** (1 December 2026, `TestNov10PiercingSets`, `nov10-piercing-linear.csv` and
`nov10-piercing-share.csv`; caster-first 29/22, bolts and shocks, full raid buffs, no enchants on any set, 5,000
iterations). The sets are in `testdata/pen-sets`. "Share" is `core.SpellPiercingShareModel`: piercing past the
resistance adds P / (P + 8 x level + 19) to the damage, the reading in wowsims/forever issue #76 as of 27 November
(build 71037; the constant is not re-verified on the live build). "Linear" is the 1 / (5 x target level) per point
every earlier run used.

| Set | Piercing | 2 min | 5 min | 10 min | 2 min, share | 5 min, share | 10 min, share |
|---|---|---|---|---|---|---|---|
| Before raids, top-ranked | 8 | 709 | 674 | 627 | 702 | 668 | 621 |
| Before raids, most piercing | 52 | 564 | 530 | 501 | 541 | 509 | 482 |
| Raid, top-ranked | 26 | 1014 | 966 | 887 | 983 | 938 | 861 |
| Raid, most piercing | 73 | 757 | 711 | 664 | 703 | 662 | 620 |

The most-piercing set loses 20 to 21% before raids and 25 to 26% with raid gear under the linear rule, 23 to 24% and
28 to 29% under the share rule. On the BiS set, one point of piercing is worth 4.65 spell power under the linear rule
and 2.6 under the share rule.

**Two-hand caster enchants** (1 December 2026, `TestNov10WeaponEnchants`, `nov10-weapon-enchants.csv`; caster-first
29/22, bolts and shocks, Jin'do's Judgement, full raid buffs, 5,000 iterations).

| Enchant | 2 min | 5 min | 10 min |
|---|---|---|---|
| none | 971 | 920 | 851 |
| Mighty Spell Power, +55 | 1004 | 952 | 878 |
| Spellblasting, +65 | 1010 | 957 | 883 |
| Grand Arcanist | 1011 | 958 | 881 |
| Revelation | 991 | 938 | 866 |
| Mighty Intellect, +22 | 978 | 935 | 861 |

Grand Arcanist's row counts only its spell power: the time out of mana does not move, so the 350 to 450 mana a proc
restores is not in the sim's version of it.

**Two-hand enchants on the Flurry 29/22** (1 December 2026, `TestNov10FlurryEnchants`, `nov10-flurry-enchants*.csv`;
bolt-chain, Demolisher, own Windfury Totem, 5,000 iterations). Full raid buffs at 2, 5 and 10 minutes, then lighter
buffs at 5 minutes. A quarter of the build's damage is physical in a full raid, a third with lighter buffs.

| Enchant | 2 min | 5 min | 10 min | Lighter, 5 min |
|---|---|---|---|---|
| none | 925 | 909 | 869 | 720 |
| Spellblasting, +65 | 954 | 938 | 896 | 740 |
| Mighty Spell Power, +55 | 950 | 933 | 892 | 737 |
| Grand Arcanist (its mana not modelled) | 946 | 932 | 890 | 733 |
| Revelation | 938 | 923 | 884 | 731 |
| Crusader | 930 | 914 | 876 | 724 |
| Strength, +25 | 929 | 913 | 874 | 725 |
| Agility, +25 | 927 | 911 | 873 | 723 |

**Flurry 29/22: a melee-first set against a caster set** (1 December 2026, `TestNov10FlurryBurst`,
`nov10-flurry-burst-*.csv`; before raids, no enchants, own Windfury Totem, 5,000 iterations; the sets are
`testdata/pen-sets/flurry_burst` with an Arcanite Reaper and `flurry_caster` with an Ironbark Staff). Full raid buffs,
DPS at 30 seconds, 1 minute and 3 minutes.

| Targets | Rotation | Melee-first set | Caster set |
|---|---|---|---|
| 1 | Stormstrike and shocks, no hard casts | 652 / 651 / 642 | 618 / 618 / 608 |
| 1 | bolt-chain | 680 / 671 / 673 | 691 / 694 / 699 |
| 1 | Stormstrike into Chain Lightning, bolts | 611 / 617 / 591 | 682 / 696 / 666 |
| 3 | melee, Chain Lightning on cooldown | 1150 / 1131 / 990 | 1281 / 1286 / 1134 |
| 3 | Stormstrike into Chain Lightning, Fire Nova, bolts | 1107 / 1033 / 854 | 1254 / 1179 / 986 |
| 3 | melee, swap to a caster staff for Chain Lightning | 1147 / 1151 / 1005 | |

The melee-first set leads only where nothing is hard cast (5%). Swapping to the staff for Chain Lightning moves it by
0 to 2%. Lighter buffs keep the same order.

**Melee hybrids** (`nov10-state-*.csv`, `nov10-mw1-*.csv`), Enhancement BiS set, full raid, 2 / 5 / 10 min. None of
them reaches 8/36/7. With free instants they are 25/26 967 / 974 / 968, 30/21 937 / 941 / 933 and 29/22 with no hard
casts 894 / 890 / 884, so 25/26 is within about 1% of the preset talents (994 / 986 / 980). Restricted rotation:

| Build | Talents | DPS |
|---|---|---|
| 25/26, one point in Maelstrom Weapon | `15353310000013-05303003100511211` | 916 / 921 / 917 |
| 30/21 shock melee (Elemental Fury 5) | `553503130000005-0530300310051` | 882 / 884 / 879 |
| 29/22 shock melee (Elemental Fury 4) | `553503130000004-053030031004102` | 861 / 862 / 856 |
| 29/22 (AK3) with no hard casts | `053033102310134-053030031004102` | 842 / 842 / 837 |

- **Elemental Fury on shocks:** 30/21 deals 193 DPS of shocks against 8/36/7's 127, and gives up about 95 of melee and
  88 of Maelstrom Weapon bolts.
- **One point of Maelstrom Weapon:** 2.7 instant bolts a minute against 5.0 at 5/5. Lightning Overload adds about 6
  DPS at that rate.

**Two to five targets** (`nov10-targets-*.csv`, 3,000 iterations per row). Melee hits one target, Chain Lightning up
to three, Magma Totem and Fire Nova all of them. The `*_aoe` rotations drop Magma Totem and press Fire Nova on
cooldown. Best rotation per spec, BiS sets, DPS on 1 / 2 / 3 / 4 / 5 targets:

| Spec | Full raid, 1 min | Full raid, 2 min | Full raid, 5 min | Lighter, 2 min | Lighter, 5 min |
|---|---|---|---|---|---|
| 8/36/7, no hard casts | 1103 / 1193 / 1283 / 1373 / 1464 | 1031 / 1122 / 1216 / 1312 / 1406 | 1017 / 1110 / 1204 / 1301 / 1394 | 902 / 980 / 1054 / 1132 / 1209 | 844 / 904 / 959 / 1020 / 1078 |
| 29/22 weave with Chain Lightning | 1070 / 1378 / 1658 / 1838 / 2005 | 1002 / 1294 / 1567 / 1741 / 1910 | 884 / 1085 / 1286 / 1424 / 1568 | 779 / 966 / 1142 / 1260 / 1374 | 662 / 790 / 909 / 991 / 1072 |
| Elemental preset | 958 / 1396 / 1751 / 1897 / 2045 | 951 / 1183 / 1456 / 1572 / 1692 | 850 / 1038 / 1261 / 1355 / 1456 | 877 / 966 / 1153 / 1225 / 1302 | 729 / 831 / 957 / 1010 / 1063 |

- **In a full raid 29/22 is the best shaman on two or more targets at 2 minutes:** on three targets, 8% ahead of
  Elemental and 22% ahead of 8/36/7 with free instants (1282). At 5 minutes it spends 94 s out of mana and all three
  are level (1286, Elemental 1261, 8/36/7 free 1280).
- **At 1 minute Elemental leads** on two or more targets (1751 against 1658 on three).
- **With lighter buffs the lead goes with the mana:** level with Elemental at 2 minutes, behind 8/36/7 at 5 minutes on
  two and three targets.
- **25/26 doesn't find a place here either.** Melee only it tracks 8/36/7 about 6% lower (1137 on three targets at 5
  minutes, full raid); weaving Chain Lightning in the 29/22 set it reaches 29/22's 5-minute number (1269 against 1286)
  and trails it by 12% at 2 minutes.

**Maelstrom Weapon as a chance per hit.** Under the hotfix the sim now rolls the tooltip's chance directly on every
landed melee hit, Windfury strikes included: (5 + rank) x main-hand speed / 60, so 35% at one point and 58% at five on
the 3.5 s BiS weapon. The numbers are identical to the per-minute form used before, which was the same chance.
`nov10-mw1-bound-results*.csv` gives 25/26's one point the five-point chance: 948 / 951 / 946 in a full raid, still
behind the Enhancement preset (986 / 981 / 963).

# Run 7: the 2 November 2026 shaman changes (2026-11-03)

**Source:** Kaivax, "WoW Forever Beta Development Notes – Updated November 2" (Blizzard forums topic 2360696, post 9,
3 November 03:20 UTC), and the Orc line of its 27 October addendum.

**How they're applied** (`sim/shaman/nov2_notes.go`, pinned by `TestNov2Notes`):
- **No client build carries the shaman changes yet.** 1.60.1.70707 (1 November) and 1.60.1.70753 (2 November) state
  the old numbers for every shaman spell the sim reads, so they look like server hotfixes. The file patches them over
  the store; when a build carries them, regenerate and let the test name what differs.
- **Lightning Bolt:** max rank +80% (base and per-level gain). Ranks 4–9 at 78% of the Classic Era rows. Ranks 1–3
  keep Forever's numbers, because 78% of Era would lower them and the notes say every rank went up.
- **Chain Lightning:** 2.5 s cast, 145% of the same-level Lightning Bolt's damage, 225% of its mana (rank 4: 495).
  The 0.571 coefficient and 6 s cooldown are the client's.
- **Shocks:** Classic Era base damage, read from the Era client (Earth Shock rank 7 517–545, Flame Shock rank 6 292 plus
  80 a tick, Frost Shock rank 4 486–514). Coefficients, costs and cooldowns stay Forever's.
- **Elemental:** Lightning Overload 10/20/30%. Lava Burst is gone; its talent node grants Call of Thunder, +5% crit to
  Lightning Bolt, Chain Lightning and their overloads (client 16120's mask).
- **Enhancement:** Stormstrike 150% normalized weapon damage on a 6 s cooldown. Maelstrom Weapon 20 procs a minute,
  double the 10 measured from beta logs (every hit with a 3.0 s or slower weapon). Mental Dexterity 50/100/150% of
  Intellect. Flurry 6–30%.
- **Orc:** Blood Fury's cooldown is 2 minutes again; client 70707's 20572 agrees.
- **A Stormstrike bug, older than this run:** the engine rolled its strike as plain weapon damage. Client 17364 and the
  notes say normalized (attack power at 3.3 s for a two-hander), so every Enhancement number in runs 1–6 had
  Stormstrike a few percent high. `TestStormstrikeNov2` fails on the old code.
- **Not modelled:** Windfury's extra swing animation, Totemic Call, Riptide, Improved Ghost Wolf. Leader of the Pack
  and Moonkin now share one crit slot, but a shaman gets 3% melee and 3% spell crit either way. Read Ley Line's change
  is High Order Skyborne only, who can't be shamans.

**Rotations:** Lava Burst is out of every rotation. The repo's Elemental preset is otherwise unchanged; see the
rotation checks below.

## Run 7 findings

**Launch gear, full raid buffs, DPS at 2 / 5 / 10 min (run 6 → run 7):**

| Build | Run 6 | Run 7 | Share of the Enhancement preset |
|---|---|---|---|
| Enhancement preset 19/32/0 | 573 / 559 / 548 | 753 / 737 / 732 | |
| 8/36/7 no hard casts | 526 / 518 / 519 | 727 / 718 / 717 | 97 / 97 / 98% |
| 8/32/11 Water Shield | 522 / 515 / 516 | 714 / 704 / 704 | 95 / 96 / 96% |
| 29/22 weave, caster gear | 519 / 517 / 493 | 677 / 650 / 620 | 90 / 88 / 85% |
| Elemental preset 32/0/19 | 505 / 468 / 459 | 650 / 560 / 529 | 86 / 76 / 72% |
| Elemental, rank 10 gate 5 | | 650 / 635 / 602 | 86 / 86 / 82% |

**Launch gear, lighter buffs:**

| Build | Run 6 | Run 7 | Out of mana, 5 min |
|---|---|---|---|
| Enhancement preset | 474 / 458 / 445 | 623 / 610 / 592 | 91 s |
| 8/36/7 | 464 / 454 / 442 | 648 / 602 / 585 | 54 s |
| 8/32/11 Water Shield | 461 / 454 / 455 | 638 / 629 / 619 | 0 s |
| Elemental preset | 430 / 398 / 385 | 549 / 462 / 459 | 0 s |
| Elemental, rank 10 gate 10 | | 552 / 502 / 461 | 6 s |
| 29/22 weave, caster gear | 419 / 354 / 306 | 515 / 430 / 363 | 154 s |

**Forever BiS (`forever-bis-*.csv`), DPS at 2 / 5 / 10 min.** Each build wears a set searched for it from Wowhead's
Forever item data (8/36/7's for every Enhancement build), as the default Skyborne:

| Build | Full raid | Lighter |
|---|---|---|
| 8/36/7 | 1081 / 1074 / 1068 | 980 / 972 / 932 |
| Enhancement preset | 1070 / 1058 / 1044 | 961 / 926 / 896 |
| 8/32/11 Water Shield | 1067 / 1058 / 1051 | 968 / 961 / 956 |
| 29/22 weave, its own set | 1020 / 1006 / 988 | 937 / 794 / 699 |
| 29/22 weave, the Elemental set | 929 / 916 / 904 | 871 / 726 / 628 |
| Elemental preset | 951 / 850 / 806 | 876 / 729 / 726 |

- **On its own set, 29/22 is at 94 / 94 / 93% of 8/36/7 in a full raid** and 7–23% ahead of Elemental. With lighter
  buffs it still runs dry: 83 s out of mana in 5 minutes, 97 / 82 / 73% of 8/32/11.
- **Elemental is at 88 / 79 / 75% of 8/36/7** in a full raid.

- **Every build gained, Enhancement most.** Full raid, launch, 5 min: Enhancement preset +32%, 8/36/7 +39%, 29/22 +26%,
  Elemental +20%.
- **Where the gains came from** (lighter buffs, launch, 5 min, `forever-sources.csv`):
  - Enhancement preset +152 DPS: Maelstrom Lightning Bolts +63, Stormstrike +40, Earth Shock +23, melee and Windfury +25.
  - Elemental preset +64 DPS: rank 4 Lightning Bolt +34, overloads +23, Chain Lightning +22, Flame Shock +27, Lava
    Burst −69.
  - Half of the preset's 5-minute damage is its rank 4 filler, which gained 14%; rank 10 gained 80%.
- **Elemental falls behind with fight length.** Its rotation paces mana by dropping to rank 4, and in long fights it
  can't afford the bigger rank 10.
- **29/22 still beats Elemental in a full raid** (88% of the Enhancement preset at 5 minutes, against 92% in run 6).
  With lighter buffs it runs dry and trails Elemental at every length.
- **8/32/11 Water Shield leads with lighter buffs past 2 minutes** (629 against 610 and 602 at 5 minutes); in a full
  raid it's 1–2% behind 8/36/7.
- **Races, 8/36/7 on the Enhancement BiS, full raid, 2 / 5 min:** Skyborne 1081 / 1074, Orc 1070 / 1064, Dwarf
  1064 / 1056. Against elementals the Skyborne does 1135 / 1127, against beasts the Dwarf 1116 / 1109. Orc stays about
  1% behind Skyborne; Blood Fury's shorter cooldown is worth a few tenths of a percent.

## Run 7: rotation checks (`ele-rotation-results.csv`)

- **Earth Shock doesn't belong in the Elemental rotation,** even at 517–545. Adding it after the Flame Shock refresh
  loses 2–24% in 11 of the 12 cells (launch and SoD, both buff levels, 2 / 5 / 10 min); it gains 4% only in a
  10-minute full-raid fight on launch gear. Spending it only while the mana gate passes loses 0–8%. Elemental is bound
  by mana, and Earth Shock gives less damage per mana than Lightning Bolt.
- **The preset's mana gate is tuned for the old numbers.** It casts rank 10 only while mana is at least 35 a second of
  the fight left. Lower gates, launch gear, 2 / 5 / 10 min:

  | Gate (mana per second left) | Full raid | Lighter |
  |---|---|---|
  | 35 (preset) | 650 / 560 / 529 | 549 / 462 / 459 |
  | 25 | 650 / 576 / 537 | 550 / 463 / 460 |
  | 15 | 650 / 614 / 552 | 549 / 496 / 459 |
  | 10 | 650 / 627 / 569 | 552 / 502 / 461 |
  | 5 | 650 / 635 / 602 | 547 / 500 / 466 |

  - Full raid: gate 5 is +13% at 5 minutes and +14% at 10; on the SoD proxy +5% / +10%.
  - Lighter buffs: gate 10 is +9% at 5 minutes and level at 10; on the SoD proxy no gate gains more than 2%.
  - Every other table keeps the preset, as in run 6. Only these two rows use a gate picked from the sweep, so they
    flatter Elemental slightly.
- **Downranking isn't modelled.** The engine gives rank 4 Lightning Bolt full spell power. Forever reportedly cuts spell
  power on ranks well below your level, with unknown thresholds. If that applies, Elemental's long-fight numbers here
  are too high, in every run.

## Run 7: the weave light's rotation (`weave-rotations-results*.csv`, `TestWeaveRotationsNov2`)

The SpellhanceWeaveHelper light's open questions, for 29/22 with Ancestral Knowledge 3/5 on Elemental launch gear and
the 29/22 BiS set, 10,000 iterations, 2 / 5 / 10 min. "weave" is the light's rules (hard casts only in the 0.4 s after
a swing); the other rows are % against it. "bolt-chain" also starts one hard cast in the 0.4 s after a hard cast ends.
The shock rows (`gen_apls.py` `flame_shock` / `earth_shock`) drop that shock from the weave.

| Rotation | Full raid, launch | Full raid, BiS | Lighter, launch | Lighter, BiS |
|---|---|---|---|---|
| weave | 681 / 655 / 625 | 1025 / 1012 / 996 | 525 / 436 / 367 | 943 / 804 / 705 |
| bolt-chain | -3% / -3% / -3% | +2% / +0% / -4% | +2% / +0% / -0% | +1% / -3% / -3% |
| weave + CL | +1% / -4% / -5% | +0% / -4% / -8% | -10% / -9% / -8% | -7% / -8% / -7% |
| bolt-chain + CL | -3% / -8% / -9% | +3% / -6% / -11% | -10% / -10% / -9% | -8% / -10% / -9% |
| weave, no Earth Shock | -10% / -7% / -3% | -11% / -11% / -10% | +3% / +1% / +1% | -11% / -0% / +3% |
| weave, no Flame Shock | -5% / -5% / -6% | -4% / -5% / -5% | -5% / -5% / -5% | -5% / -5% / -4% |
| weave, no shocks | -22% / -19% / -15% | -23% / -23% / -21% | -8% / -7% / -5% | -23% / -11% / -4% |

- **Don't chain a second bolt after a cast.** It gains at most 2%, in 2-minute fights; past 2 minutes it is level or
  3–4% behind. The
  light now shows CAST only after a swing (`/swh chain` restores the old behaviour).
- **Chain Lightning on one target loses** 4–10% everywhere but 2-minute full-raid fights, where it is level: 2.25×
  the mana for 1.45× the base damage, at a lower coefficient.
- **Flame Shock always pays** (about 5%). **Earth Shock pays while mana lasts:** with lighter buffs it is worth
  skipping once the fight will outlast the mana (+1–3% on launch gear, +3% at 10 minutes on BiS).

## Run 7: what each change is worth (`ablation-results.csv`, `TestNov2Ablation`)

Every build ran with all the changes, then once with each change undone and the rest kept
(`shaman.SetNov2Change`; `TestNov2ChangesUndo` checks each undo lands on the client's numbers). The cells are the DPS a
build loses with that change undone, full raid, 5 min (L = launch gear, BiS = its Forever BiS set):

| Change undone | Enh preset L | 8/36/7 L | Ele L | 29/22 L | Enh preset BiS | 8/36/7 BiS | Ele BiS | 29/22 BiS |
|---|---|---|---|---|---|---|---|---|
| DPS with every change | 737 | 718 | 560 | 650 | 1058 | 1074 | 850 | 1006 |
| Lightning Bolt damage | 3.8% | 4.0% | 6.6% | 9.1% | 2.3% | 2.4% | 6.5% | 5.5% |
| Chain Lightning rework | 0 | 0 | 2.1% | 0 | 0 | 0 | 1.4% | 0 |
| Shocks at Classic Era damage | 6.6% | 6.0% | 4.3% | 6.9% | 4.5% | 3.9% | 3.2% | 5.6% |
| Lightning Overload 10/20/30% | 0 | 0 | 5.7% | 4.6% | 0 | 0 | 6.3% | 2.8% |
| Call of Thunder | 0 | 0 | 2.9% | 1.9% | 0 | 0 | 3.0% | 1.3% |
| Maelstrom Weapon procs doubled | 5.2% | 5.6% | 0 | 0 | 3.4% | 2.5% | 0 | 0 |
| Stormstrike 150% | 4.7% | 4.8% | 0 | 2.4% | 6.4% | 6.1% | 0 | 4.6% |
| Stormstrike 6 s cooldown | 5.7% | 8.0% | 0 | −3.3% | 6.7% | 5.6% | 0 | 12.7% |
| Mental Dexterity 50/100/150% | 2.1% | 2.4% | 0 | 1.8% | 3.3% | 3.6% | 0 | 2.5% |
| Flurry 6–30% | 1.5% | 3.0% | 0 | 0.1% | 1.6% | 3.2% | 0 | 1.2% |

- **Enhancement's biggest single changes are Stormstrike's two:** 150% and the 6 s cooldown are each worth 5–8%, and
  together they double Stormstrike's damage per second (1.5 × 8/6). Then Maelstrom (3–7%, more with lighter buffs and on
  launch gear).
- **The shared changes are as big as either:** Classic shocks 4–7% for every build; the Lightning Bolt buff 2–5% for
  Enhancement (its Maelstrom bolts) and 6–7% for Elemental at 5 min, 10% at 2 min.
- **Elemental's own changes add up to less:** Lightning Overload about 6%, Call of Thunder 3%, Chain Lightning 1–2%.
  Elemental also lost Lava Burst, which no row here prices: every variant runs without it.
- **The 6 s Stormstrike cooldown costs 29/22 damage on launch gear** (−3% full raid, −6% lighter): each Stormstrike costs
  8% of base mana, and 29/22 is out of mana there. On its BiS set in a full raid, where mana holds, it's 29/22's
  biggest gain (+13%).
- The changes overlap, so the cells don't add up to the total gain exactly. Lighter buffs move the same way; the CSV
  has them, and 2-minute fights.

## Run 7: shaman against the other classes (`class-compare-results.csv`, `sim/classcompare`)

**An upper bound, not a forecast.** Only shaman has the 2 November changes; every other class is as the engine had it
before them. The run:
- Every DPS spec's own launch gear, talents and rotation (the engine's presets).
- Every race the engine allows its class, both factions; each spec keeps its best.
- The same buffs as the shaman runs, at both levels.
- One consumable policy for everyone: each preset's own, with empty slots filled by its role's standard (caster or
  physical elixirs, food, and mana potions and runes for mana users).
- 10,000 iterations, seed 7.
- The shaman rows reproduce the Spellhance numbers to 0.1 DPS.

**Full raid, launch gear, 5 min, best race:**

| Spec | DPS | | Spec | DPS |
|---|---|---|---|---|
| Shadow priest | 770 | | Retribution | 564 |
| **Enhancement preset** | **737** | | **Elemental preset** | **560** |
| **8/36/7** | **718** | | Assassination | 553 |
| **8/32/11 Water Shield** | **704** | | Arcane | 549 |
| **29/22 weave** (Dwarf) | **689** | | Combat | 545 |
| Fire mage | 686 | | Beast Mastery | 544 |
| Affliction | 672 | | Frost mage | 537 |
| Fury | 641 | | Marksmanship | 490 |
| Arms | 599 | | Subtlety | 485 |
| Feral | 596 | | Smite | 477 |
| Balance | 596 | | Survival | 454 |
| Destruction | 568 | | | |

- **Enhancement is second, at 96% of Shadow; Elemental is mid-pack, at 73%.** With the re-tuned mana gate,
  Elemental's 635 would sit just below Fury (641).
- **With lighter buffs the order is similar:** Shadow 672, then the three Enhancement builds at 602–629 (90–94%),
  Affliction 585, and Elemental at 462 (69%) in the middle.
- **Before the 2 November changes** (run 6's numbers, same harness), the Enhancement preset's 559 would have sat around
  tenth, just below Retribution, and Elemental's 468 second to last.
- **How far to trust the order:**
  - Shadow is all but untouched in the notes (Shadow Word: Death self-damage, Vampiric Embrace crits), so the gap to
    it is close to exact.
  - The specs just below shaman mostly gained: Destruction's Shadow and Flame doubled, Affliction's Wrack coefficient
    doubled, and warriors got Flurry 30%, Improved Whirlwind and 6% two-handed damage. Fire lost crit (Critical Mass
    10% → 6%). Rogue's rework isn't sized.
  - Human wins most of the other rows, and the engine still gives Human 2% crit from Ruthless; the 26 October notes
    cut it to 1%. Those rows are slightly high.
  - Each spec plays the engine's preset rotation, which is tuned more for some classes than others.

## Run 7: balance candidates (`balance-candidates.csv`, `TestCandidatePackages`)

**The targets.**
- Elemental a bit ahead of Enhancement in short fights and slightly behind in long ones.
- 29/22 ahead of both in sustained fights.
- Shaman staying in reach of the other classes, not past them.

**The design rule.** 29/22 can't reach either 31-point capstone, so it trades burst for sustain. Sustained power
belongs in the mid-tree talents a hybrid reaches; burst belongs in the capstones and deep talents.

**How it was run.**
- Zero-default test knobs in `sim/shaman`, each one set per batch: `LightningOverloadBonusPerRank`,
  `StormstrikeWeaponPercent`, `StormstrikeSpellBonusPercent`, `LightningMasteryDamagePercent`,
  `RageOfTheFarseerHastePercent` and `MentalDexterityPercent`.
- The candidates also use the change switches (`SetNov2Change`) and the run 6 Elemental Fury knobs.
- Elemental is scored on the rank 10 gate 5 rotation; the preset rotation is in the CSV too.
- Every build, launch and BiS gear, 2 / 5 / 10 min, both buff levels, 10,000 iterations.

**One lever at a time, full raid, launch gear, % change at 2 / 5 / 10 min:**

| Lever | Best Enhancement build | Elemental | 29/22 |
|---|---|---|---|
| Both capstones untaken | −2.9 / −2.3 / −2.4 | −2.4 / −2.0 / −1.6 | 0 |
| Maelstrom Weapon not doubled | −4.8 / −5.2 / −5.5 | 0 | 0 |
| Lightning Overload 15/30/45% (from the overload batch) | 0 | +4.1 / +4.7 / +4.8 | +3.2 / +3.4 / +3.3 |
| Stormstrike spell bonus 40% | +3.6 / +3.9 / +4.0 | 0 | +1.7 / +2.0 / +2.7 |
| Lightning Mastery +100% bolt damage | 0 | +9.3 / +8.6 / +8.7 | 0 |
| Rage of the Farseer 60% haste | +2.0 / +1.7 / +1.7 | 0 | 0 |
| Mental Dexterity 250% | +4.3 / +4.3 / +4.3 | 0 | +3.3 / +3.6 / +4.1 |
| Elemental Fury package | +0.5 | +17.5 / +17.3 / +17.0 | +11.5 / +11.2 / +10.8 |

- **The capstones are worth 2–3% to the best build of each spec (up to 4% to 8/36/7) and aren't front-loaded:** on a 3-minute cooldown they come round as often per
  minute in a 10-minute fight as in a 2-minute one. Elemental's short-fight edge comes from its mana bar instead.
- **No tested lever pays 29/22 more than both pure specs.**
  - Stormstrike's spell bonus and Mental Dexterity pay Enhancement at least as much.
  - Lightning Overload and the Elemental Fury package pay Elemental more.
  - The only way up for the hybrid is taking sustained power out of what it can't reach.

**The verified packages** (real runs, not combined estimates; the combined estimate of A was within a point). Full
raid, % at 2 / 5 / 10 min:

| Package | Gear | Elemental vs best Enhancement | 29/22 (Ancestral Knowledge 3/5) vs the better pure spec | Best shaman, 5 min |
|---|---|---|---|---|
| 2 November | launch | 86 / 86 / 82 | 90 / 89 / 85 | 737, 96% of Shadow |
| | BiS | 88 / 88 / 86 | 95 / 94 / 93 | |
| **A: Maelstrom not doubled, Overload 20/40/60%, Stormstrike 125%** | launch | **101 / 102 / 98** | **102 / 100 / 98** | **695, 90% of Shadow** |
| | BiS | **101 / 102 / 100** | **101 / 100 / 101** | |
| A2: A with Stormstrike left at 150% | launch | 98 / 99 / 95 | 101 / 100 / 96 | 698, 91% of Shadow |
| | BiS | 98 / 99 / 97 | 101 / 101 / 100 | |

- **The 29/22 respec:** Improved Ghost Wolf moved from tier 2 to tier 4, so 29/22's two points there go to Ancestral
  Knowledge instead (1/5 → 3/5, +6% Intellect instead of +2%). Talents `053033102310134-053030031004102`. It's worth
  about +1%.
- **With lighter buffs, A doesn't fix 29/22's mana.** It's 92 / 78 / 67% of the better pure spec on launch gear and
  100 / 90 / 79% on BiS. Elemental under A is 101 / 95 / 91% on launch gear.
- **Not tested:** a mana answer for 29/22 with lighter buffs, and the other classes' 2 November changes.

## Run 7: the tuning package and resists

- **The Elemental Fury package no longer balances long fights** (`tuning-results.csv`; +1% crit per rank, 2.5×
  crits, +6% Lightning Bolt and Chain Lightning base). Elemental as a share of the Enhancement preset, 2 / 5 / 10 min:
  - Launch, full raid: 101 / 88 / 83% (run 6: 101 / 96 / 96%).
  - Launch, lighter: 102 / 86 / 89% (run 6: 103 / 98 / 98%).
  - SoD proxy, full raid, against 8/36/7 banking 10 stacks: 82 / 74 / 68%.
  - 29/22 weave with the package, launch, full raid: 100 / 97 / 93%.
- **Resists hurt Elemental less without Lava Burst** (`resist-results.csv`, launch, full raid, 5 min):
  - 300 fire resistance: Elemental −16% (run 6: −26%), Enhancement preset −4%, 29/22 −7%.
  - No Curse of the Elements: Elemental −9%, Enhancement preset −4%, 29/22 −7%.
  - ±3% spell hit: Elemental ±3.5%.

## Run 7: the SoD proxy

**It no longer stands in for Forever's high end.**
- Part of the SoD caster set is dead weight: Soulcrusher's Storm 4P (except its +10% overload chance),
  Earthshatterer's Storm 4P and Gift of the Gathering Storm 3P are Lava Burst bonuses.
- The live caster bonuses still matter (lighter buffs, 5 min, Elemental preset): the sets add +37%, against +43% in
  run 6.
- The Enhancement set's Soulcrusher's Rage 6P (10-stack Maelstrom, double cast) now pairs with doubled procs and +80%
  bolts.
- Full raid, 2 / 5 min: Elemental 1488 / 1338 against 2178 / 2159 for the Enhancement preset banking 10, which is
  68 / 62%. The best 29/22 (bolt-chain + Chain Lightning) does 1530 / 1309.
- Use the Forever BiS tables above instead.

## Run 7: the Elemental BiS search

`bis_tools/search_bis.sh light|full ele <dir>`; `BIS_BUILD=ele` makes `TestBisStatWeights` and `TestBisSearch` score
the Elemental preset as the default Skyborne, weighed against spell power, starting from the pool's EP-greedy pick.
Both buff levels found nearly the same set:
- Stormcaller's Diadem, Malice Stone Pendant, Dark Storm Gauntlets, Boots of Epiphany, Ring of the Fallen God, Band of
  the Inevitable, Eye of Moam, Neltharion's Tear, Blessed Qiraji Acolyte Staff (Mighty Spell Power) and Totem of the
  Storm.
- Several low item-level crafted or vendor pieces stayed: Ironfeather Leggings, Belt of the Archmage and Arcanoweave
  Cloak; under full buffs also Bloodvine Vest and Mantle of the Timbermaw. They carry spell hit and crit, and Elemental
  sits well below the hit cap, so the search kept them.
- It's a slot-by-slot search from a ranked pool, so a better set may exist.

**The 29/22 set** (`BIS_BUILD=hyb`, started from the Elemental set). Its stat weights on the Elemental set, EP with
spell power = 1:

| | Intellect | Spell crit | Strength | Agility | Attack power | MP5 | 1% spell hit |
|---|---|---|---|---|---|---|---|
| 29/22, full raid | 1.05 | 0.90 | 0.64 | 0.46 | 0.29 | 0.00 | 17.75 |
| 29/22, lighter | 2.15 | 0.89 | 0.66 | 0.43 | 0.33 | 2.26 | 16.92 |
| Elemental, full raid | 0.35 | 0.89 | 0 | 0 | 0 | 0.02 | 0 (capped on that set) |

- Intellect is 29/22's best stat per point: Mental Dexterity turns it into attack power at 150%, it adds mana and spell
  crit, and the build is bound by mana.
- The search kept the Elemental set's caster core and moved toward Intellect and a weapon worth swinging.
  - Both buff levels: Grand Marshal's Demolisher with Mighty Spell Power, Stormcaller's Leggings and Footguards, Major
    Intellect on the chest.
  - Lighter buffs: also Stormcaller's Pauldrons and Hauberk, Grasp of the Fallen Emperor, Band of Forced Concentration
    and Superior Intellect on the bracers.
  - Full raid: Seal of the Damned.
- On the search's 3-minute fight the set moved 29/22 from 830 to 897 DPS with lighter buffs and from 913 to 1004 in a
  full raid; the weapon alone was +50 with lighter buffs.

# Run 6: mana potions fixed, both buff levels (2026-10-29)

**The bug, from the start of run 1:**
- The engine registers potions and conjured items only from the lists the UI sends (`Potions`, `ConjuredItems`).
  `PotId` and `ConjuredId` just pick one of them.
- The harness set only the ids, so no Major Mana Potion or Demonic Rune was ever drunk.
- `request()` now fills the lists, and `TestManaPotionsAreDrunk` fails on the old harness.
- The engine's policy is sound once the items are registered. It drinks as soon as the largest roll fits under max
  mana, so each 2-minute cooldown restarts as early as it can. It isn't perfect: it waits for room for the top roll,
  not the average, and skips a last, partly wasted potion.
- Dark Rune (bind on equip, same restore and cooldown) stands in for the bind-on-pickup Demonic Rune.

**"Light" means run 4's buffs:** Battle Shout, Leader of the Pack, Mana Spring, Moonkin, Arcane Intellect,
Fortitude, Spirit, Mark of the Wild and the main debuffs. No blessings, Judgement of Wisdom or Mana Tide.

## Run 6 findings

- **With potions, Elemental barely runs out of mana.**
  - Light buffs: 6 s of a 5-minute fight, 24 s over 10 minutes.
  - The Enhancement preset still does in long, light fights: 72 s over 5 minutes, 216 s over 10.
  - 8/36/7: 14 s and 94 s.
  - Full buffs: about 0 s for everyone.
- **The Elemental gap is a damage gap at either buff level** (Elemental preset as % of the Enhancement preset, 2 / 5 /
  10 min, launch gear):

  | Buffs | Elemental preset | Enhancement preset | Elemental's share |
  |---|---|---|---|
  | Light | 430 / 398 / 385 | 474 / 458 / 445 | 91 / 87 / 86% |
  | Full | 505 / 468 / 459 | 573 / 559 / 548 | 88 / 84 / 84% |
  | SoD proxy, full (2 / 5 min) | 1225 / 1157 | 1508 / 1486 | 81 / 78% |
- **Elemental loses about 7% from 2 to 5 minutes; Enhancement loses 3%.** Both stay flat after that. Two caveats:
  - The rows with 100,000 bonus MP5 aren't a clean "unlimited mana" reference. With free mana the preset rotation casts
    more Chain Lightning, which is weaker on one target: at full buffs the 2-minute DPS goes down, 505 → 502.
  - The fall-off comes from front-loaded cooldowns and consumables plus the rotation's mana gate.
- **Water Shield is worth little once potions are drunk.**
  - Elemental + Water Shield + Mana Tide against the preset: +2% / +0.4% (light, launch, 2 / 5 min), +3% at 10 minutes,
    +2–3% on the SoD proxy. Under full buffs it's -3% / -1%.
  - 8/32/11 against 8/36/7: -0.6% / +0.2% (light, launch), +2.4% / +2.9% at 8 / 10 minutes, and -1% under full buffs.
- **The 29/22 weave in caster gear beats the Elemental preset on launch gear with full buffs:** 519 / 517 against
  505 / 468. It's still 7–9% behind the Enhancement preset (573 / 559). On the SoD proxy it trails Elemental (964 / 972
  against 1225 / 1157).
- **Races, Forever BiS, 8/36/7:**
  - Light: Skyborne 736 / 728, Orc 729 / 720, Dwarf 724 / 718. Elemental targets: Skyborne 773 / 764. Beasts: Dwarf
    760 / 754.
  - Full: Skyborne 816 / 807, Orc 809 / 800, Dwarf 803 / 796.
- **BiS:** the light search now picks the full-buff set, except a Chest: Major Intellect enchant against Greater Stats.

## Run 6: Elemental Fury buffs (`elefury-results.csv`)

**Why Elemental Fury:** it sits on row 6 of the Elemental tree, so it needs 25 Elemental points first. Neither
Enhancement build can reach it: the preset has 19 Elemental points and 8/36/7 has 8. The 29/22 hybrid has 4/5.
Lightning Overload and Lava Burst are on row 5 (20 points), which a 20/31 Enhancement build could still reach.

**How it was tested:**
- The knobs are `shaman.ElementalFuryExtraCritBonus`, `ElementalFuryCritPerRank` and `ElementalFuryDamagePerRank`, all
  zero by default.
- The Enhancement rows moved by exactly 0.0% in every variant.

**Crit talents in Forever's client data, at max rank (crits for):**
- Every caster talent stops at 2.0×: Elemental Fury, Ruin, Ice Shards, Vengeance and Pandemic.
- The physical talents go higher: Mortal Shots and Predator's Edge 2.3×, Lethality and Impale 2.2×.

**Elemental preset, full buffs, % gain (launch / SoD proxy):**

| Elemental Fury at 5/5 | Gain (launch / SoD proxy) | 5-min DPS, launch |
|---|---|---|
| Crits for 2.25× | +3.8 / +7.3% | 486 |
| Crits for 2.5× | +7.6 / +14.6% | 504 |
| +1% crit per rank | +4.3 / +3.5% | 488 |
| +2% crit per rank | +8.5 / +7.1% | 508 |
| +2% damage per rank | +10 / +10% | 515 |
| +4% damage per rank | +20 / +20% | 562 |
| +1% crit per rank, crits for 2.25× | +9.1 / +11.7% | 511 |
| **+1% crit per rank, crits for 2.5×** | **+14.0 / +19.9%** | **534** |
| +1% crit per rank, +2% damage per rank | +14.7 / +13.9% | 537 |

- **With +1% crit per rank and 2.5× crits:**
  - Launch gear: 576 / 534 against the Enhancement preset's 573 / 559, so 101% at 2 minutes and 96% at 5.
  - SoD proxy: 1468 / 1387, which is 97% / 93%.
  - The 29/22 hybrid gains 6–11% from the combined packages.

## Run 6: the tuning package (`tuning-results.csv`, `TestTuningPackage`)

**The package:**
- Elemental Fury gives +1% spell crit per rank, and its crits hit for 2.5×.
- Lightning Bolt and Chain Lightning get 6% more base damage, overloads included, before spell power
  (`shaman.LightningBaseDamageBonus`).
- Launch and SoD gear, 2 / 5 / 8 / 10 minutes, with and without the package.

**The Elemental preset as a share of the Enhancement preset, with the package:**

| Gear and buffs | 2 min | 5 min | 8 min | 10 min |
|---|---|---|---|---|
| Launch, full buffs | 581 / 574 = 101% | 537 / 560 = 96% | 96% | 96% |
| Launch, light buffs | 489 / 475 = 103% | 451 / 459 = 98% | 98% | 98% |
| SoD proxy, full buffs | 1481 / 1513 = 98% | 1395 / 1490 = 94% | 92% | 91% |
| SoD proxy, light buffs | 1223 / 1352 = 90% | 87% | 80% | 78% |

- **Elemental gains about 13–15% on launch gear and 19.5–21% on the SoD proxy.**
- **Enhancement gains +0.2% (launch) and +0.5% (SoD proxy), all from its Maelstrom bolts.**
- **On launch gear the package does what was asked:** slightly ahead of Enhancement over 2 minutes, slightly behind
  over 5–10, at both buff levels.
- **On the SoD proxy Elemental stays behind,** and by more than the table above says. The Enhancement preset's own
  rotation casts at 5 Maelstrom stacks, but the SoD set lets it bank 10.
  - Spending at 10 (`apls/enh_preset_mw10.apl.json`, `TestEnhPresetAt10`, `enh-at10-results.csv`) is worth +6–7%: 1601
    / 1583 / 1559 at 2 / 5 / 10 minutes with full buffs.
  - Against that preset, Elemental with the package is at 92% / 88% / 85% (full buffs) and 85% / 81% / 73% (light).
    Without the package it's 77% / 73% / 71%.
- **29/22 is viable only on launch gear with full buffs.**
  - The caster-gear weave does 570 / 568 / 540 at 2 / 5 / 10 minutes, which is 99% / 102% / 98% of Enhancement and
    level with or ahead of the Elemental preset.
  - With light buffs it runs out of mana: 96% at 2 minutes, 83% at 5, 73% at 10.
  - On the SoD proxy its best row is 86% / 81% (bolt-chain with Chain Lightning).
  - In Enhancement gear it stays around 86%.

## Run 6: spell hit, resists, and no warlock (`resist-results.csv`, `compensate-results.csv`, `lean-results.csv`)

**What every other run assumes:**
- A boss with no school resistances, so the only partial resists are level-based: about 6% average at level 63 on
  non-binary spells.
- A 17% base spell miss, with a 1% floor.
- **Forever's Curse of the Elements** (1311680, client data) takes 75 off every magic resistance, Nature included, and
  adds 10% magic damage taken. It's in both buff sets.

**Spell hit:** the Elemental preset has 11.0% on launch gear (cap 16%). The Enhancement preset has 9.7%, 8/36/7 has
14.7% (Tidal Focus), and 29/22 has 6.0%.

**Sensitivity at 5 minutes, launch gear, full buffs (light within about 1 point):**

| Change | Elemental | Enhancement preset | 8/36/7 |
|---|---|---|---|
| ±3% spell hit | ±3.1% | ±1% | -0.8 / +0.4% |
| No Curse of the Elements | -9.1% | -3.1% | -2.5% |
| No Curse, boss 75 nature resistance | -19% | -7% | -5% |
| Boss 300 fire resistance | -26% | -5.6% | -7.3% |

- **About 45% of the Elemental preset's damage is fire:** Lava Burst 18%, Flame Shock 14%, Fire Nova 7% and Searing
  Totem 7%.
- **The rotation doesn't adapt to fire resistance.** It keeps casting fire spells, so the fire row overstates the loss
  for a player who'd switch to Lightning, and understates a true immunity.
- **Boss nature resistance up to 75 does nothing while the curse is up.**

**Elemental Fury riders on top of the package** (`TestCompensation`): the Elemental preset as % of the Enhancement
preset, 5 minutes, launch gear, full buffs.

| Boss | Package only | + 1% hit per rank | + 5 Spell Piercing per rank | + 10 Spell Piercing per rank |
|---|---|---|---|---|
| Plain | 96 | 101 | 104 | 111 |
| No Curse | 90 | 95 | 97 | 104 |
| No Curse, 75 nature | 84 | 88 | 90 | 97 |
| 300 fire | 75 | 80 | 82 | 89 |

- Enhancement didn't move.
- Spell Piercing past zero resistance becomes extra damage taken (`SpellVulnerabilityBelowZeroResistance`, from a beta
  combat log), so it's a plain damage buff on a no-resistance boss.

**Lean package** (`TestLeanPackage`): 2.25× crits with +1% crit and +1% hit per rank, plus 6% Lightning Bolt and Chain
Lightning base damage.
- **Launch:** it matches the 2.5× package, 102 / 97 / 96% against 101 / 96 / 96% (plain boss, full buffs, 2 / 5 /
  10 minutes).
- **SoD proxy:** it's about 5 points lower (87 / 83 / 80% against 92 / 88 / 85%, against the preset spending at 10),
  because crit damage grows with gear and hit doesn't.
- **No warlock:** both packages are at 90–91%.
- **No warlock and 75 nature resistance:** both are at 84%.
- **300 fire resistance:** both are at 75–76%.

## Run 6: enchanted launch and SoD gear (`enchants-results.csv`, `TestEnchantedGear`)

The launch presets and SoD sets carry no enchants; the Forever BiS set always did. `enchant_test.go` adds one
standard Forever set per spec, by item type:
- **Caster:**
  - Vodouisant's Vigilant Embrace on head and legs.
  - Spell Power on the neck, Zandalar Signet of Mojo on the shoulders, and Major Intellect on the chest.
  - Superior Intellect on the bracers and Fire Power on the gloves.
  - Spell Power on a one-hander, Mighty Spell Power on a two-hander.
- **Melee:** the run 6 BiS search's picks for 8/36/7, with Crusader on the weapon.

| Elemental preset as % of the Enhancement preset (2 / 5 / 10 min) | Unenchanted | Enchanted |
|---|---|---|
| Launch, full buffs | 88 / 84 / 84 | 88 / 85 / 84 |
| Launch, light buffs | 91 / 87 / 86 | 91 / 88 / 88 |
| SoD, full buffs (Enhancement at 10 stacks) | 77 / 73 / 71 | 80 / 77 / 75 |
| SoD, light buffs | 71 / 68 / 61 | 75 / 73 / 65 |

- **Launch:** enchants add 9–12% to both specs, so the comparison barely moves.
- **SoD:** Elemental gains 12–15% and Enhancement 7–8%, so unenchanted SoD rows understate Elemental by 3–5 points. The
  tuning-package rows weren't rerun with enchants.
- **A harness fix came with this.** `request()` now copies the shared SoD set's items for each run. Without the copy,
  this test's own enchants leaked into its unenchanted rows. `TestRequestsDoNotShareGear` fails on the old code. No
  earlier test changed that gear, so earlier rows are unaffected.

# Notes on the rotations (runs 1–5)

**A change to the rotations since run 1 (all three runs' APLs have it now).** A weapon that swings faster than an
instant's GCD plus the 0.4 s window can't fit any GCD between swings. The addon then drops WAIT and shows INSTANT
throughout, and the APLs now do the same.

- **Why it mattered:** before the fix, the Elemental preset's 1.4 s dagger never got an instant.
- **What it moved in run 2:** only the 8/36/7 rows on the SoD Enhancement set, where Flurry, Rage of the Farseer and
  Abandoned Experiment push the swing under that line. Those rows rose 0.5% to 7.3%; 146 of 194 rows didn't change.
- **Run 1 is as it was run.** Its 8/36/7 Enhancement-set rows understate by up to about 3%.

# Run 5: everything again with full raid buffs and consumables (2026-10-29)

`SPELLHANCE_BUFFS=full` (`fullbuffs_test.go`); `bis_tools/run5_fullbuffs.sh` reruns it all. Files carry
`-fullbuffs`.

**What the full set is:**
- **Raid, individual and debuffs:** the engine's own `Full*` sets. That is all five Greater Blessings including Wisdom,
  Judgement of Wisdom, Improved Mana Spring, one party Mana Tide, Trueshot, Moonkin, Atiesh and the full debuff list.
- **No party Windfury Totem.** The Enhancement builds run their own Grace of Air.
- **Consumables:** each preset's flask, elixirs, food, potions, runes, Juju and Zanza, plus three additions:
  - Greater Mageblood Elixir (Forever, 20 MP5) for every build.
  - Brilliant Wizard Oil for Elemental.
  - Scrolls of Agility and Strength for Enhancement.
- **No world buffs.** The engine models none, and Forever's tooltips say they have no effect in raid instances (reported
  by wowdee.com and forum threads).
- **No Forever "Natural" flasks.** The engine only knows their +60 Stamina, so every build keeps Flask of Supreme Power.

**A new row everywhere: `Ele 32/0/19 Water Shield + Mana Tide`.**
- The Elemental preset takes Water Shield but its rotation never casts it. `apls/ele_watershield.apl.json` casts it
  before the pull and again whenever it drops.
- The talents trade Natural Grace 3 and Improved Reincarnation 2 for Totemic Focus 4 and Mana Tide Totem.

**The BiS set was searched again under full buffs** (`testdata/forever-enh-bis-fullbuffs.gear.json`, 800.0 DPS as an
Orc at 3 minutes). Four changes from run 4:
- Stormcaller's Diadem for the Black Dragonscale Helm.
- Cloak of the Fallen God for the Arcanoweave Cloak.
- Belt of Never-ending Agony for Grasp of the Fallen Emperor.
- Chest: Greater Stats for Major Intellect.

The buffs carry the mana, so the set moves toward melee stats.

## Run 5 findings

- **Full raid buffs remove mana as the limit in a 5-minute single-target fight.** Out-of-mana time is about 0 s for both
  specs on every gear set, down from 48–218 s.
- **What's left is a damage gap.** On launch gear, Elemental reaches 82–87% of the Enhancement preset. On the SoD proxy
  it reaches 75%.
- **Elemental still loses 8% from 2 to 5 minutes on launch gear** (496 → 455).
  - With unlimited mana it's 502 → 481. The rest is cooldowns and consumables front-loaded into the short fight.
  - The preset rotation's mana gate (max-rank Lightning Bolt only while mana ≥ 35 × seconds left) still costs about
    5% at 5 minutes. That gate is a rotation choice, not a game rule.
- **Water Shield + Mana Tide is about even with the preset under full buffs.** Launch 493 / 449 against 496 / 455; SoD
  proxy 1154 / 1119 against 1190 / 1115. Its value is all in under-buffed raids: in run 4's buff set it was +11% on
  launch gear and +32% on the SoD proxy at 5 minutes.
- **Enhancement 19/32/0 now leads 8/36/7 on launch gear** (573 / 557 against 526 / 518). The run 4 lead came from
  8/36/7's mana edge, which the full buffs make moot. On the SoD proxy they're even (1485 against 1491); Maelstrom at
  10 stacks leads with 1606.
- **The 29/22 hybrid in caster gear beats the Elemental preset over 2 minutes on launch gear** (518 against 496). It
  loses over 5 (448 against 455), when it runs out of mana (102 s). It trails Enhancement throughout.
- **Races keep the run 4 order.** On a neutral target, Skyborne 816 / 807, Orc 809 / 800, Dwarf 803 / 796.
  - Against elementals the Skyborne does 857 / 847.
  - Against beasts the Dwarf does 842 / 835.
  - Elemental by race on launch gear at 5 minutes: Skyborne 449, Dwarf 447, Orc 445, Troll 444.

| Build, 2 / 5 min DPS | Launch gear | SoD proxy (set bonuses) |
|---|---|---|
| Enhancement preset 19/32/0 | 573 / 557 | 1485 at 5 min; 1507 at 2 |
| 8/36/7 no hard casts | 526 / 518 | 1504 / 1491; 1621 / 1606 with Maelstrom at 10 |
| Elemental preset 32/0/19 | 496 / 455 | 1190 / 1115 |
| Ele 32/0/19 Water Shield + Mana Tide | 493 / 449 | 1154 / 1119 |
| 29/22 weave, caster gear | 518 / 448 | 964 / 927 |

## Run 5 addendum: the 8/32/11 Water Shield Enhancement

The build ([talent calc](https://www.wowhead.com/forever/talent-calc/shaman/v2053-051032031005112251-053002001)) is
8/36/7 with Ancestral Knowledge 5 → 1, plus Mindfulness 3 and Water Shield, cast and kept up
(`apls/melee_maelstrom_ws.apl.json`).
- **Files:** `enh-ws-results.csv` (run 4 buffs) and `enh-ws-results-fullbuffs.csv`.
- **Setup:** Windshaper Skyborne, 150 ms, 10,000 iterations, standard errors 0.2–1.3 DPS.

| Gear, 2 / 5 min DPS (out of mana at 5 min) | 8/36/7 | 8/32/11 Water Shield |
|---|---|---|
| Launch, run 4 buffs | 439 / 400 (159 s) | 459 / 419 (115 s) |
| SoD proxy, run 4 buffs | 1361 / 1269 (129 s) | 1351 / 1330 (17 s) |
| Forever BiS (run 4 set), run 4 buffs | 726 / 676 (86 s) | 719 / 710 (1 s) |
| Launch, full buffs | 526 / 518 | 522 / 515 |
| SoD proxy, full buffs | 1504 / 1491 | 1490 / 1477 |
| Forever BiS (run 5 set), full buffs | 817 / 807 | 810 / 800 |

- **With run 4's lighter buffs, Water Shield wins about 5% over 5 minutes at every gear level.**
  - On launch gear it also wins over 2 minutes, because that gear runs out of mana inside 2 minutes.
- **Under full buffs it loses about 1%.** Ancestral Knowledge multiplies Intellect, which 8/36/7 turns into attack
  power, and with full buffs the mana isn't needed.

# Run 4: Orc vs Dwarf vs Skyborne, 8/36/7 with no hard casts, Forever BiS (2026-10-28)

One build, `8/36/7 no hard casts` (`apls/melee_maelstrom.apl.json`), on one gear set worn by all three races. Buffs,
debuffs and consumables are run 3's Enhancement ones and identical for every race, so only the racials differ.

**Racials are the 26 October development notes'** (Kaivax; reported via timesaver.gg). This
branch patches `sim/core/racials.go` to match:
- **Dwarf:** Artisan's Precision, +1% hit with attacks and spells, replaces Earth Fury (2% crit damage). Beast Slaying
  (+5% damage to beasts) stays.
- **Orc:** Savage (+1% crit) removed. Blood Fury (+10% attack power and spell damage for 15 s, 3 min cooldown) stays and
  fires twice per 5-minute fight.
- **Windshaper Skyborne:** Wind Blessed drops from 3% to 2% attack and cast speed. Elemental Insight (+5% damage to
  elementals) stays. Only the Windshaper variant can be a shaman.
- Not patched: the same notes' Tauren and Human changes.

## The Forever BiS set

**The pool:** every item in Wowhead's Forever gear-planner data (`origin/data/master/wowhead-forever`, 28 October),
level 60 or lower, rare or better, mail or lighter, and usable by a shaman. Other classes' tier pieces are excluded,
including the Naxxramas tier, whose tooltips name no class.

**The data includes AQ40 and part of Naxxramas, so this is end-of-content BiS.** The data doesn't say which phase
anything arrives in.

**How it was picked:**
1. Stat weights for this build came from the sim. `TestBisStatWeights` uses attack power = 1.
2. Each slot's top candidates and enchants were ranked by those weights. Every trinket and totem with an effect was also
   included.
3. `TestBisSearch` then ran a coordinate descent: try every candidate item and enchant one slot at a time, as an Orc on a
   3-minute fight, keeping changes worth more than 0.15%.
4. It converged at 708.7 DPS.
5. A second search from that set, using weights recomputed on it, changed only the cloak (710.1).

| Slot | Item | Enchant | Source (Wowhead Forever data) |
|---|---|---|---|
| Head | Black Dragonscale Helm (252605) | Vodouisant's Vigilant Embrace | Crafted (new in Forever) |
| Neck | Gem of Trapped Innocents (23057) | Necklace: Strength | Kel'Thuzad, Naxxramas |
| Shoulder | Warlord's Mail Spaulders (16580) | Might of the Scourge | Horde PvP vendor (Lady Palanseer) |
| Back | Arcanoweave Cloak (272411) | — | Vendor, Pix Xizzix, Stranglethorn (new in Forever) |
| Chest | Stormcaller's Hauberk (21374) | Chest: Major Intellect | AQ40 quest |
| Wrist | Qiraji Execution Bracers (21602) | Bracer: Superior Intellect | Twin Emperors, AQ40 |
| Hands | Gauntlets of Kalimdor (21624) | Gloves: Superior Strength | Viscidus, AQ40 |
| Waist | Grasp of the Fallen Emperor (21607) | — | Twin Emperors, AQ40 |
| Legs | Stormcaller's Leggings (21375) | Vodouisant's Vigilant Embrace | AQ40 quest |
| Feet | Stormcaller's Footguards (21373) | Boots: Greater Agility | AQ40 quest |
| Ring | Band of Unnatural Forces (23038) | — | Loatheb, Naxxramas |
| Ring | Band of the Better Half (284716) | — | None listed (new in Forever) |
| Trinket | Kiss of the Spider (22954) | — | Maexxna, Naxxramas |
| Trinket | Slayer's Crest (23041) | — | Sapphiron, Naxxramas |
| Two-hand | Dark Edge of Insanity (21134), 3.5 s axe | Crusader | C'Thun, AQ40 |
| Totem | Totem of the Storm (23199) | — | Drop |

**Character totals (Orc):**
- About 378 Intellect and 1,500 attack power.
- 9% melee and spell hit: 4% from gear and 5% from Tidal Focus 5/5.
- 1.2% expertise.
- Three Stormcaller's pieces. The sim models the set's 3-piece Nature damage proc; the 5-piece is Chain Heal.

**Why Intellect:** in 8/36/7 Intellect feeds attack power and mana. On this set, 1 Intellect is worth 2.55 attack power,
against Strength's 2.0 and Agility's 1.55. The build is short of mana: 84–86 s of every 5-minute fight are spent out of
mana, for every race.

**Melee hit is past the cap.** The sim's base melee miss against a level-63 boss is 8%, so melee hit weighs 0 at 9%.
Spell hit is far from its 16% cap and is worth about 11 attack power per 1%.

**Caveats on the set:**
- **Band of the Better Half** has no source in the data.
  - It is half of a new two-ring set, Partners in Crime. The other ring is First Mate Band.
  - The 2-piece bonus is +22 Strength and a chance on swing for +50 Strength for 10 s. The engine doesn't model it, and
    this set wears only one ring.
- **Every piece counts as usable by both factions** (2026-10-28). The data says otherwise in two places:
  - Warlord's Mail Spaulders are Horde PvP, and the data has no Alliance shaman PvP set.
  - Stormcaller's pieces and the Earthshatter tier carry a race mask of the Classic Horde races (178), which leaves out
    both the Dwarf and the Skyborne.
  - Under this assumption every race wears the same set, and the race rows below compare racials only.

## Run 4 findings

- **Windshaper Skyborne is the best of the three on a neutral target.** It beats the Orc by 0.8–0.9% (about 6 DPS) and
  the Dwarf by 1.3–1.5%.
- **Orc is second, Dwarf third,** 0.4–0.6% apart (3–5 DPS).
  - The Dwarf's +1% hit is wasted on melee: Tidal Focus plus gear already reach the cap.
  - It only reaches spells, and Blood Fury outweighs it.
- **The slaying racials outweigh all of that against their creature type.**
  - Against elementals the Skyborne gains 5%, and leads the Orc by 5.9%.
  - Against beasts the Dwarf gains 5%, and leads the Skyborne by 3.4% and the Orc by 4.3%.
- **Every gap is real at 10,000 iterations.** Standard errors are 0.4–0.7 DPS, the gaps are 3–6 DPS on neutral
  targets, and every race shares the same seed.
- **Reaction 150 ms vs 10 ms moves nothing** (1 DPS or less), as expected for a no-hard-cast rotation.
- **Physical share is 75% at 2 minutes and 78% at 5, for every race.** The top sources are melee swings (38–40%),
  Windfury (23–24%), Stormstrike (13–14%), Maelstrom Lightning Bolts (7–8%) and Earth Shock (4–6%).
- **For reference only, since gear is assumed shared:** a Dwarf without the Horde PvP shoulders would lose another
  0.2–0.9%. The replacements, at 2 / 5 minutes, against 715.4 / 667.4 with the PvP shoulders:
  - Stormcaller's Pauldrons: 714.0 / 667.2
  - Mantle of Wicked Revenge: 712.6 / 662.5
  - Theramore Shoulderguards: 709.1 / 663.0
- **The search optimised for the Orc.** With melee hit capped for every race, the other races' best sets should differ
  little, but no per-race search was run.

## Run 4 table: DPS, reaction 150 ms

| Race | Neutral 2m | Neutral 5m | Elemental 2m | Elemental 5m | Beast 2m | Beast 5m |
|---|---:|---:|---:|---:|---:|---:|
| Windshaper Skyborne | **726.1** | **675.9** | **762.4** | **709.7** | 726.1 | 675.9 |
| Orc | 720.0 | 670.1 | 720.0 | 670.1 | 720.0 | 670.1 |
| Dwarf | 715.4 | 667.4 | 715.4 | 667.4 | **751.1** | **700.7** |

"Neutral" is the default target (Mechanical), which none of the slaying racials touch. Reaction 10 ms rows are in
`race-results.csv`.

# Run 3: Forever launch-gear presets (2026-10-27)

The repo's Forever gear presets (`ui/specs/shaman/*/gear_sets/launch.gear.json`), worn by every build. Everything else
is as in run 2: Windshaper Skyborne, both presets' buffs and debuffs together, the consumables of the preset the gear
comes from, and 150 ms and 10 ms reactions. 52 rows.

- **Elemental launch gear:** Dark Whisper Blade (20720, a 1.4 s dagger) with Scepter of Interminable Focus (22329)
  held in the off hand, and Totem of the Storm.
- **Enhancement launch gear, main hand only:** the Enhancement preset pairs Premier High Warlord's Cleaver (272592,
  2.9 s one-hand axe) with Premier High Warlord's Left Claw (272598), and the engine dual-wields them. Shamans can't
  dual wield in Forever (2026-10-27), although `docs/forever_rules.md` says they can. So run 3 drops the
  Left Claw and swings the Cleaver alone. The preset as shipped, dual-wielding, is kept as one reference row: about
  12% above main hand only, and not a set a Forever shaman can wear.
- **No Forever set bonus is active.** Every set in these presets is represented by one piece: Darkmantle Armor,
  Champion's Earthshaker, Bloodmail Regalia, Augur's Regalia and Sorcerer's Regalia.
- **Neither preset has a two-hander.** The weave the addon is built for is therefore not what these presets play. On
  the dagger, every instant is always INSTANT (see the rotation change at the top).

**No Forever best-in-slot set: skipped, because it can't be built credibly from the engine's item data.**
- **The item DB doesn't record what is obtainable at launch.** Its `phase` field is 1 for 10,581 of 10,769 items,
  including Naxxramas, Ahn'Qiraj and Blackwing Lair drops.
- **Sources are sparse.** Most Forever-only items have no source at all; 7 of the Enhancement launch preset's 17 items
  have none.
- **The repo says the data isn't in yet.** `docs/DATA_SOURCES.md`: launch is 4 Nov 2026, and the gear planner fills in
  from Wowhead uploads over launch week.
- **The repo's own "Phase 1" and "Phase 2" sets don't fit either.** They are classic Molten Core-era lists (Sulfuras,
  Staff of Dominance), not Forever launch.

## Run 3 findings

- **The gap is much narrower on Forever launch gear than on SoD gear.** The best 29/22 in the Elemental gear reaches
  78% of the best 8/36/7 in the Enhancement gear at 2 minutes (345 against 442), and 65% at 5 (264 against 403). On SoD
  gear it was 59–60% and 44–46%. Four things drive it:
  - **No haste on the Forever items.** The SoD Enhancement set's 27% melee haste was worth 15–18% to the Enhancement
    builds.
  - **No SoD set bonuses.** Soulcrusher's Rage 6 gave 8/36/7 about 15%.
  - **No expertise, and a one-hand Enhancement weapon.** The SoD Enhancement set had 6% expertise and a 4.0 s
    two-hander; here it's a 2.9 s one-hander, which shrinks Stormstrike and Windfury.
  - **Far fewer melee stats overall.**
- **Full Elemental is still the best use of caster gear.** The Elemental preset does 400 / 326; the best 29/22 does
  345 / 264. That matches run 2 with set bonuses on. In run 2 without them, the 29/22 had led.
- **8/36/7 with no hard casts is the best Enhancement-gear option again:** 442 / 403, level with the Enhancement
  preset's 439 / 404. Hard casting in melee gear still loses: the 8/36/7 weave does 357.
- **On these presets the 29/22 does about as well in Enhancement gear as in Elemental gear at 2 minutes** (349
  against 345). At 5 minutes it does clearly better in Enhancement gear (328 against 264), because casting runs it out
  of mana: the Elemental-gear weave is out for 225 of 300 s.
- **Chain Lightning loses without the Storm set's +70%** (315 against 345 in Elemental gear), as in run 2 with the
  bonuses off.
- **Physical share follows the SoD pattern.** The 29/22 in Elemental gear is 39% physical at 2 minutes and 57% at 5
  (SoD: 34% and 55%). 8/36/7 in Enhancement gear is 74% and 78%.
- **Reaction 150 ms vs. 10 ms** moves results by 2% or less.

## Run 3 tables: DPS on the Forever launch-gear presets

| Build | Ele gear 2m | Ele gear 5m | Enh gear 2m | Enh gear 5m |
|---|---:|---:|---:|---:|
| **reaction 150 ms** | | | | |
| 29/22 weave | 345 | 264 | 349 | 328 |
| 29/22 weave + CL | 315 | 252 | 345 | 326 |
| 29/22 bolt-chain | 330 | 258 | 332 | 320 |
| 8/36/7 weave | 346 | 284 | 357 | 342 |
| 8/36/7 no hard casts | 394 | 321 | 442 | 403 |
| Enh preset 19/32/0 | — | — | 439 | 404 |
| Ele preset 32/0/19 | 400 | 326 | — | — |
| **reaction 10 ms** | | | | |
| 29/22 weave | 338 | 260 | 352 | 329 |
| 29/22 weave + CL | 315 | 251 | 347 | 328 |
| 29/22 bolt-chain | 332 | 257 | 337 | 322 |
| 8/36/7 weave | 350 | 286 | 362 | 344 |
| 8/36/7 no hard casts | 394 | 321 | 442 | 403 |
| Enh preset 19/32/0 | — | — | 439 | 404 |
| Ele preset 32/0/19 | 400 | 326 | — | — |

### Run 3: the gap, reaction 150 ms

| Fight | Best 29/22, Elemental gear | Best 29/22, Enhancement gear | Best 8/36/7, Enhancement gear | 29/22 Ele gear as % of 8/36/7 |
|---|---:|---:|---:|---:|
| 2m | 345 (29/22 weave) | 349 (29/22 weave) | 442 (8/36/7 no hard casts) | 78% |
| 5m | 264 (29/22 weave) | 328 (29/22 weave) | 403 (8/36/7 no hard casts) | 65% |

### Run 3: physical vs spell DPS

Physical DPS / spell DPS (physical share).

| Build | Gear | Reaction | 2m | 5m |
|---|---|---|---|---|
| 29/22 weave | Elemental | 150 ms | 133 / 212 (39%) | 150 / 114 (57%) |
| 29/22 weave | Elemental | 10 ms | 128 / 209 (38%) | 148 / 112 (57%) |
| 29/22 weave | Enhancement | 150 ms | 251 / 98 (72%) | 263 / 65 (80%) |
| 29/22 weave | Enhancement | 10 ms | 253 / 99 (72%) | 263 / 66 (80%) |
| 29/22 weave + CL | Elemental | 150 ms | 132 / 184 (42%) | 150 / 102 (59%) |
| 29/22 weave + CL | Elemental | 10 ms | 132 / 184 (42%) | 149 / 102 (59%) |
| 29/22 weave + CL | Enhancement | 150 ms | 255 / 90 (74%) | 264 / 62 (81%) |
| 29/22 weave + CL | Enhancement | 10 ms | 257 / 91 (74%) | 265 / 63 (81%) |
| 29/22 bolt-chain | Elemental | 150 ms | 118 / 212 (36%) | 144 / 113 (56%) |
| 29/22 bolt-chain | Elemental | 10 ms | 120 / 212 (36%) | 144 / 113 (56%) |
| 29/22 bolt-chain | Enhancement | 150 ms | 234 / 98 (70%) | 255 / 65 (80%) |
| 29/22 bolt-chain | Enhancement | 10 ms | 238 / 98 (71%) | 257 / 65 (80%) |
| 8/36/7 weave | Elemental | 150 ms | 140 / 206 (40%) | 158 / 126 (56%) |
| 8/36/7 weave | Elemental | 10 ms | 142 / 208 (41%) | 158 / 127 (55%) |
| 8/36/7 weave | Enhancement | 150 ms | 254 / 103 (71%) | 265 / 77 (78%) |
| 8/36/7 weave | Enhancement | 10 ms | 257 / 104 (71%) | 267 / 77 (78%) |
| 8/36/7 no hard casts | Elemental | 150 ms | 200 / 194 (51%) | 192 / 129 (60%) |
| 8/36/7 no hard casts | Elemental | 10 ms | 200 / 194 (51%) | 192 / 129 (60%) |
| 8/36/7 no hard casts | Enhancement | 150 ms | 329 / 113 (74%) | 317 / 87 (78%) |
| 8/36/7 no hard casts | Enhancement | 10 ms | 328 / 114 (74%) | 316 / 87 (78%) |
| Enh preset 19/32/0 | Enhancement | 150 ms | 321 / 118 (73%) | 310 / 94 (77%) |
| Enh preset 19/32/0 | Enhancement | 10 ms | 320 / 119 (73%) | 310 / 94 (77%) |
| Ele preset 32/0/19 | Elemental | 150 ms | 0 / 400 (0%) | 0 / 326 (0%) |
| Ele preset 32/0/19 | Elemental | 10 ms | 0 / 400 (0%) | 0 / 326 (0%) |

### Run 3: top 5 damage sources, reaction 150 ms

- **29/22 weave, Elemental launch gear, 2m:** Lightning Bolt 82 (24%); Melee swing 76 (22%); Windfury Attack 41 (12%); Lava Burst 33 (10%); Flame Shock (ticks) 29 (8%)
- **29/22 weave, Elemental launch gear, 5m:** Melee swing 89 (34%); Windfury Attack 46 (17%); Lightning Bolt 38 (14%); Searing Totem 25 (10%); Flame Shock (ticks) 17 (6%)
- **29/22 weave + CL, Elemental launch gear, 2m:** Melee swing 76 (24%); Lightning Bolt 48 (15%); Windfury Attack 40 (13%); Lava Burst 32 (10%); Chain Lightning 28 (9%)
- **29/22 weave + CL, Elemental launch gear, 5m:** Melee swing 90 (36%); Windfury Attack 46 (18%); Searing Totem 25 (10%); Lightning Bolt 24 (10%); Stormstrike (weapon strike) 15 (6%)
- **29/22 bolt-chain, Elemental launch gear, 2m:** Lightning Bolt 106 (32%); Melee swing 67 (20%); Windfury Attack 36 (11%); Lava Burst 32 (10%); Flame Shock (ticks) 24 (7%)
- **29/22 bolt-chain, Elemental launch gear, 5m:** Melee swing 86 (33%); Lightning Bolt 48 (19%); Windfury Attack 44 (17%); Searing Totem 25 (10%); Flame Shock (ticks) 14 (6%)
- **8/36/7 weave, Elemental launch gear, 2m:** Lightning Bolt 131 (38%); Melee swing 80 (23%); Windfury Attack 44 (13%); Earth Shock 23 (7%); Searing Totem 23 (6%)
- **8/36/7 weave, Elemental launch gear, 5m:** Melee swing 95 (34%); Lightning Bolt 95 (33%); Windfury Attack 50 (17%); Stormstrike (weapon strike) 13 (5%); Searing Totem 10 (4%)
- **8/36/7 no hard casts, Elemental launch gear, 2m:** Melee swing 120 (30%); Earth Shock 69 (18%); Windfury Attack 61 (16%); Lightning Bolt 49 (12%); Flame Shock (ticks) 31 (8%)
- **8/36/7 no hard casts, Elemental launch gear, 5m:** Melee swing 116 (36%); Windfury Attack 59 (18%); Lightning Bolt 49 (15%); Earth Shock 27 (8%); Searing Totem 22 (7%)
- **Ele preset 32/0/19, Elemental launch gear, 2m:** Lightning Bolt rank 4 178 (44%); Lava Burst 62 (16%); Lightning Bolt 39 (10%); Flame Shock (ticks) 38 (10%); Searing Totem 27 (7%)
- **Ele preset 32/0/19, Elemental launch gear, 5m:** Lightning Bolt rank 4 208 (64%); Lava Burst 36 (11%); Flame Shock (ticks) 29 (9%); Searing Totem 14 (4%); Flame Shock (hit) 12 (4%)
- **29/22 weave, Enhancement launch gear, main hand only, 2m:** Melee swing 130 (37%); Windfury Attack 83 (24%); Stormstrike (weapon strike) 39 (11%); Lightning Bolt 32 (9%); Searing Totem 23 (7%)
- **29/22 weave, Enhancement launch gear, main hand only, 5m:** Melee swing 140 (42%); Windfury Attack 87 (26%); Stormstrike (weapon strike) 37 (11%); Searing Totem 22 (7%); Lightning Bolt 19 (6%)
- **29/22 weave + CL, Enhancement launch gear, main hand only, 2m:** Melee swing 132 (38%); Windfury Attack 84 (24%); Stormstrike (weapon strike) 39 (11%); Searing Totem 22 (6%); Lightning Bolt 20 (6%)
- **29/22 weave + CL, Enhancement launch gear, main hand only, 5m:** Melee swing 141 (43%); Windfury Attack 87 (27%); Stormstrike (weapon strike) 37 (11%); Searing Totem 21 (6%); Lightning Bolt 14 (4%)
- **29/22 bolt-chain, Enhancement launch gear, main hand only, 2m:** Melee swing 122 (37%); Windfury Attack 77 (23%); Lightning Bolt 42 (13%); Stormstrike (weapon strike) 35 (11%); Searing Totem 23 (7%)
- **29/22 bolt-chain, Enhancement launch gear, main hand only, 5m:** Melee swing 136 (42%); Windfury Attack 84 (26%); Stormstrike (weapon strike) 35 (11%); Lightning Bolt 24 (7%); Searing Totem 21 (7%)
- **8/36/7 weave, Enhancement launch gear, main hand only, 2m:** Melee swing 134 (38%); Windfury Attack 84 (24%); Lightning Bolt 64 (18%); Stormstrike (weapon strike) 36 (10%); Searing Totem 13 (4%)
- **8/36/7 weave, Enhancement launch gear, main hand only, 5m:** Melee swing 146 (43%); Windfury Attack 88 (26%); Lightning Bolt 52 (15%); Stormstrike (weapon strike) 32 (9%); Searing Totem 9 (3%)
- **8/36/7 no hard casts, Enhancement launch gear, main hand only, 2m:** Melee swing 174 (39%); Windfury Attack 107 (24%); Stormstrike (weapon strike) 48 (11%); Lightning Bolt 34 (8%); Earth Shock 23 (5%)
- **8/36/7 no hard casts, Enhancement launch gear, main hand only, 5m:** Melee swing 170 (42%); Windfury Attack 104 (26%); Stormstrike (weapon strike) 43 (11%); Lightning Bolt 34 (8%); Searing Totem 20 (5%)
- **Enh preset 19/32/0, Enhancement launch gear, main hand only, 2m:** Melee swing 168 (38%); Windfury Attack 104 (24%); Earth Shock 51 (12%); Stormstrike (weapon strike) 48 (11%); Lightning Bolt 32 (7%)
- **Enh preset 19/32/0, Enhancement launch gear, main hand only, 5m:** Melee swing 165 (41%); Windfury Attack 101 (25%); Stormstrike (weapon strike) 44 (11%); Lightning Bolt 32 (8%); Earth Shock 31 (8%)

### Run 3 sanity: casts, swings, out of mana (reaction 150 ms)

| Build | Gear | Fight | LB+LvB+CL casts/min | MH swings/min | OOM s | DPS ± stderr |
|---|---|---|---:|---:|---:|---:|
| 29/22 weave | Elemental | 2m | 7.5 | 35.7 | 58 | 345 ± 0.3 |
| 29/22 weave | Elemental | 5m | 3.4 | 42.7 | 225 | 264 ± 0.1 |
| 29/22 weave | Enhancement | 2m | 4.9 | 20.7 | 66 | 349 ± 0.3 |
| 29/22 weave | Enhancement | 5m | 2.7 | 22.5 | 207 | 328 ± 0.2 |
| 29/22 weave + CL | Elemental | 2m | 8.0 | 36.0 | 65 | 315 ± 0.2 |
| 29/22 weave + CL | Elemental | 5m | 3.6 | 42.8 | 232 | 252 ± 0.1 |
| 29/22 weave + CL | Enhancement | 2m | 4.6 | 21.2 | 70 | 345 ± 0.3 |
| 29/22 weave + CL | Enhancement | 5m | 2.5 | 22.7 | 211 | 326 ± 0.2 |
| 29/22 bolt-chain | Elemental | 2m | 9.7 | 32.0 | 63 | 330 ± 0.2 |
| 29/22 bolt-chain | Elemental | 5m | 4.3 | 41.2 | 230 | 258 ± 0.1 |
| 29/22 bolt-chain | Enhancement | 2m | 6.2 | 19.6 | 67 | 332 ± 0.3 |
| 29/22 bolt-chain | Enhancement | 5m | 3.3 | 22.0 | 208 | 320 ± 0.2 |
| 8/36/7 weave | Elemental | 2m | 9.5 | 35.9 | 48 | 346 ± 0.2 |
| 8/36/7 weave | Elemental | 5m | 6.6 | 42.9 | 216 | 284 ± 0.1 |
| 8/36/7 weave | Enhancement | 2m | 7.9 | 21.2 | 61 | 357 ± 0.4 |
| 8/36/7 weave | Enhancement | 5m | 6.3 | 23.1 | 205 | 342 ± 0.2 |
| 8/36/7 no hard casts | Elemental | 2m | 3.1 | 53.5 | 3 | 394 ± 0.2 |
| 8/36/7 no hard casts | Elemental | 5m | 3.2 | 52.5 | 174 | 321 ± 0.1 |
| 8/36/7 no hard casts | Enhancement | 2m | 3.8 | 27.4 | 30 | 442 ± 0.4 |
| 8/36/7 no hard casts | Enhancement | 5m | 3.8 | 26.9 | 160 | 403 ± 0.2 |
| Enh preset 19/32/0 | Enhancement | 2m | 3.8 | 27.2 | 60 | 439 ± 0.4 |
| Enh preset 19/32/0 | Enhancement | 5m | 3.8 | 26.8 | 218 | 404 ± 0.2 |
| Ele preset 32/0/19 | Elemental | 2m | 8.8 | 0.0 | 4 | 400 ± 0.2 |
| Ele preset 32/0/19 | Elemental | 5m | 3.4 | 0.0 | 51 | 326 ± 0.2 |

### Run 3 reference: the Enhancement preset as the repo ships it, dual-wielding

| Reaction | 2m | 5m | Physical share 2m / 5m |
|---|---:|---:|---|
| 150 ms | 490 | 456 | 73% / 77% |
| 10 ms | 491 | 457 | 73% / 76% |

# Run 2: SoD Phase 8 BiS with set bonuses (2026-10-27, rerun with the fast-weapon fix)

Season of Discovery set bonuses, Chain Lightning and Maelstrom-at-10 rotations, and the physical/spell split.
194 rows. The standard error of every DPS figure is at most 1.2.

- **Dropped from run 2:** the old-swing-rule reruns and the presets on their own launch gear. Neither involves the
  set bonuses. Run 3 covers the launch gear.
- **Agreement with run 1:** with the bonuses off, run 2 matches run 1 on the rows they share, except the 8/36/7
  Enhancement-set rows the fast-weapon fix moved.

## Run 2 setup

- **Gear:** Season of Discovery Phase 8 best-in-slot (`testdata/`), as custom items. `sod_gear_test.go` has the stat
  conversion and the item effects modeled.
- **Set bonuses:** modeled in `sod_sets_test.go`, worded as Wowhead's item-set pages 1951, 1952 and 1889 have them.
  "Set bonuses on" means the set pieces name their sets.
- **Character and buffs:** Windshaper Skyborne; both presets' buffs and debuffs together; the consumables of the preset
  that matches the set.

### Set bonuses modeled

Each bonus applies to any build wearing the set, so it does nothing without the talent or spell.

- **Soulcrusher's Storm 2 (caster set):** when Lava Burst, Chain Lightning or Lightning Bolt lands on a target with
  your Flame Shock, it deals one extra Flame Shock tick (`Dot.TickOnce`).
  - **Casts only, not overloads.** Forever's overloads are separate proc spells, and the bonus names the three spells.
  - **Every rank counts.** The Elemental preset spams Lightning Bolt rank 4, and each of those bolts pulses.
  - **The pulses are booked under "Flame Shock (ticks)"**, so they get Earthshatterer's Storm's +40%.
- **Soulcrusher's Storm 4:**
  - +10% Overload chance, through a new `Shaman.BonusOverloadChance` that `GetOverloadChance` adds. It is nothing
    without the Lightning Overload talent.
  - Lava Burst damage +(your spell crit chance)%, from the character sheet.
  - Each Lightning Bolt or Chain Lightning that deals damage (casts, not overloads) gives the next Lava Burst within
    15 s +10%, stacking to 5.
  - The two Lava Burst bonuses add together into one multiplier.
- **Soulcrusher's Storm 6:** Chain Lightning +35% per target under 3, so +70% on one target. Overloads included,
  since they are Chain Lightning damage too.
- **The Earthshatterer's Storm 2 (caster set):** Flame Shock periodic damage +40%.
- **Soulcrusher's Rage 6 (Enhancement set):** affects only 8/36/7's Maelstrom Weapon.
  - Maelstrom stacks to 10, and each gain gives 2 charges with a two-hander.
  - A cast with more than 5 charges does +20% per charge above 5.
  - A cast at 10 charges spends them all and casts twice. `TestMaelstromAtTenCastsTwice` checks this: two hits per cast.
  - Forever's −20% cast time and cost per charge keeps scaling past 5; the engine floors both at zero.
- **Soulcrusher's Rage 4, as a sensitivity only.** Its wording ("Fire Nova Totem: cooldown −60%, damage +200%, mana −60%")
  is read onto Forever's Fire Nova spell, and only the Enhancement preset's APL casts Fire Nova.
- **Not modeled:** Soulcrusher's Rage 2 and Earthshatterer's Rage 2 (they need the Static Shock rune), both
  Earthshatterer 6-pieces (Undead only), and Earthshatterer's Storm 4 (the caster set has 2 pieces).

### Rotations added

- **"+ CL":** Chain Lightning (10605) as a hard cast in the CAST window, between Lava Burst and Lightning Bolt.
- **Fast weapons:** an instant whose GCD can't fit between swings may go any time (the addon's INSTANT-only light).
- **"MW at 10":** spend Maelstrom only at 10 charges. At 5 to 9 charges the build casts no bolt; below 5 a hard bolt
  is still allowed in the window. It only exists with Soulcrusher's Rage 6.

### How damage is split into physical and spell

- **Rule:** by the school of each damage event in the engine's per-action metrics. Only plain Physical counts as
  physical; every other school counts as spell. Each row's physical + spell is checked to equal the sim's DPS within 0.5%.
- **Physical:** melee swings, Windfury Attack, Stormstrike's weapon strike, and extra attacks such as Signet of the
  Earthshatterer's. Extra attacks are swings, so they are booked as "Melee swing".
- **Spell:** everything else. That includes Searing Totem (fire, cast by the shaman), Dragonbreath Chili (a fire proc
  from the Enhancement consumables), and the Storm 2P pulses (booked under "Flame Shock (ticks)").
- **Not present:** Mirage's arcane proc isn't modeled, and Flametongue isn't used (every build runs Windfury).

## Run 2 findings

- **The gap barely moves with the set bonuses.** At 2 minutes the best 29/22 in the caster set goes from 59% to 60% of
  the best 8/36/7 in the Enhancement set. At 5 minutes it goes from 46% to 44%.
  - The 29/22 gains about 140 DPS at 2 minutes (753 → 894) and 55 at 5 minutes. Its gains are mana-bound.
  - 8/36/7 gains about 190 (1286 → 1480), all of it from Soulcrusher's Rage 6.
- **With the bonuses, full Elemental beats the 29/22 in caster gear.** The Elemental preset (32/0/19, no melee) does
  973 / 720 against the best 29/22's 894 / 602. Without the bonuses the 29/22 led, 753 / 547 to 693 / 519. The Storm
  set rewards exactly what Elemental casts: Flame Shock, Lava Burst and Chain Lightning, and a pulse on every bolt.
- **Chain Lightning only helps the 29/22 with the bonuses on.** It adds +16 at 2 minutes to the weave in caster gear;
  at 5 minutes it's a tie. With the bonuses off it loses, and in bolt-chain it loses even with them on.
- **Spending Maelstrom at 10 beats spending at 5** in every Enhancement-set case, by 7% to 8%.
- **The 29/22 in caster gear is a third physical at 2 minutes (34%), and over half at 5 (55%)**, once mana runs out and
  it mostly swings. 8/36/7 in Enhancement gear is 75% to 83% physical; the best variant (Maelstrom at 10) is 75% at 2
  minutes and 77% at 5.
- **Haste is the biggest assumption.** Taking the gear's haste off costs the top Enhancement builds 15% to 18%, and the
  caster builds 1% to 14%.

### DPS, reaction 150 ms: set bonuses on (off)

| Build | Caster 2m | Caster 5m | Enh 2m | Enh 5m |
|---|---:|---:|---:|---:|
| 29/22 weave | **878** (753) | **601** (547) | **931** (931) | **941** (941) |
| 29/22 weave + CL | **894** (726) | **602** (532) | **940** (940) | **945** (945) |
| 29/22 bolt-chain | **856** (729) | **585** (532) | **853** (853) | **908** (908) |
| 29/22 bolt-chain + CL | **848** (694) | **582** (518) | **863** (863) | **914** (914) |
| 8/36/7 weave | **762** (712) | **596** (574) | **1031** (946) | **1040** (961) |
| 8/36/7 weave, MW at 10 | — | — | **1105** (—) | **1117** (—) |
| 8/36/7 no hard casts | **706** (680) | **679** (656) | **1374** (1286) | **1281** (1188) |
| 8/36/7 no hard casts, MW at 10 | — | — | **1480** (—) | **1381** (—) |
| Enh preset 19/32/0 | — | — | **1308** (1222) | **1238** (1156) |
| Ele preset 32/0/19 | **973** (693) | **720** (519) | — | — |
| Enh preset + Rage 4P on Fire Nova (sensitivity) | — | — | **1428** | **1239** |

### DPS, reaction 10 ms: set bonuses on (off)

| Build | Caster 2m | Caster 5m | Enh 2m | Enh 5m |
|---|---:|---:|---:|---:|
| 29/22 weave | **896** (763) | **607** (550) | **944** (944) | **946** (946) |
| 29/22 weave + CL | **902** (734) | **607** (537) | **947** (947) | **947** (947) |
| 29/22 bolt-chain | **884** (744) | **598** (539) | **863** (863) | **912** (912) |
| 29/22 bolt-chain + CL | **882** (704) | **597** (523) | **878** (878) | **920** (920) |
| 8/36/7 weave | **783** (729) | **601** (579) | **1035** (954) | **1042** (964) |
| 8/36/7 weave, MW at 10 | — | — | **1105** (—) | **1120** (—) |
| 8/36/7 no hard casts | **706** (681) | **680** (656) | **1374** (1288) | **1280** (1187) |
| 8/36/7 no hard casts, MW at 10 | — | — | **1480** (—) | **1382** (—) |
| Enh preset 19/32/0 | — | — | **1306** (1223) | **1238** (1156) |
| Ele preset 32/0/19 | **973** (693) | **720** (519) | — | — |
| Enh preset + Rage 4P on Fire Nova (sensitivity) | — | — | **1427** | **1239** |

### Rotation choices (reaction 150 ms)

| Choice | Gear | Bonuses | 2m | 5m | Better |
|---|---|---|---:|---:|---|
| 29/22 weave vs CL | caster | on | 878 vs 894 | 601 vs 602 | 29/22 weave + CL |
| 29/22 weave vs CL | caster | off | 753 vs 726 | 547 vs 532 | 29/22 weave |
| 29/22 weave vs CL | Enh | on | 931 vs 940 | 941 vs 945 | 29/22 weave + CL |
| 29/22 weave vs CL | Enh | off | 931 vs 940 | 941 vs 945 | 29/22 weave + CL |
| 29/22 bolt-chain vs CL | caster | on | 856 vs 848 | 585 vs 582 | 29/22 bolt-chain |
| 29/22 bolt-chain vs CL | caster | off | 729 vs 694 | 532 vs 518 | 29/22 bolt-chain |
| 29/22 bolt-chain vs CL | Enh | on | 853 vs 863 | 908 vs 914 | 29/22 bolt-chain + CL |
| 29/22 bolt-chain vs CL | Enh | off | 853 vs 863 | 908 vs 914 | 29/22 bolt-chain + CL |
| 8/36/7 weave vs MW at 10 | Enh | on | 1031 vs 1105 | 1040 vs 1117 | 8/36/7 weave, MW at 10 |
| 8/36/7 no hard casts vs MW at 10 | Enh | on | 1374 vs 1480 | 1281 vs 1381 | 8/36/7 no hard casts, MW at 10 |

### The gap: best 29/22 in the caster set vs best 8/36/7 in the Enhancement set (reaction 150 ms)

| Bonuses | Fight | Best 29/22 caster | Best 8/36/7 Enh | 29/22 as % of 8/36/7 |
|---|---|---:|---:|---:|
| off | 2m | 753 (29/22 weave) | 1286 (8/36/7 no hard casts) | 59% |
| off | 5m | 547 (29/22 weave) | 1188 (8/36/7 no hard casts) | 46% |
| on | 2m | 894 (29/22 weave + CL) | 1480 (8/36/7 no hard casts, MW at 10) | 60% |
| on | 5m | 602 (29/22 weave + CL) | 1381 (8/36/7 no hard casts, MW at 10) | 44% |

### Physical vs spell DPS, set bonuses on

Physical DPS / spell DPS (physical share).

| Build | Gear | Reaction | 2m | 5m |
|---|---|---|---|---|
| 29/22 weave | caster | 150 ms | 299 / 579 (34%) | 328 / 272 (55%) |
| 29/22 weave | caster | 10 ms | 305 / 591 (34%) | 332 / 275 (55%) |
| 29/22 weave | Enh | 150 ms | 764 / 166 (82%) | 845 / 96 (90%) |
| 29/22 weave | Enh | 10 ms | 775 / 168 (82%) | 849 / 97 (90%) |
| 29/22 weave + CL | caster | 150 ms | 310 / 584 (35%) | 333 / 269 (55%) |
| 29/22 weave + CL | caster | 10 ms | 318 / 585 (35%) | 336 / 271 (55%) |
| 29/22 weave + CL | Enh | 150 ms | 789 / 150 (84%) | 855 / 90 (90%) |
| 29/22 weave + CL | Enh | 10 ms | 797 / 150 (84%) | 858 / 90 (90%) |
| 29/22 bolt-chain | caster | 150 ms | 259 / 598 (30%) | 312 / 274 (53%) |
| 29/22 bolt-chain | caster | 10 ms | 267 / 617 (30%) | 315 / 283 (53%) |
| 29/22 bolt-chain | Enh | 150 ms | 687 / 166 (80%) | 812 / 96 (90%) |
| 29/22 bolt-chain | Enh | 10 ms | 696 / 167 (81%) | 816 / 96 (89%) |
| 29/22 bolt-chain + CL | caster | 150 ms | 271 / 577 (32%) | 317 / 266 (54%) |
| 29/22 bolt-chain + CL | caster | 10 ms | 274 / 608 (31%) | 318 / 279 (53%) |
| 29/22 bolt-chain + CL | Enh | 150 ms | 713 / 150 (83%) | 825 / 89 (90%) |
| 29/22 bolt-chain + CL | Enh | 10 ms | 727 / 152 (83%) | 830 / 90 (90%) |
| 8/36/7 weave | caster | 150 ms | 320 / 443 (42%) | 342 / 254 (57%) |
| 8/36/7 weave | caster | 10 ms | 327 / 456 (42%) | 344 / 257 (57%) |
| 8/36/7 weave | Enh | 150 ms | 802 / 229 (78%) | 858 / 182 (82%) |
| 8/36/7 weave | Enh | 10 ms | 806 / 228 (78%) | 860 / 182 (83%) |
| 8/36/7 weave, MW at 10 | Enh | 150 ms | 844 / 261 (76%) | 890 / 227 (80%) |
| 8/36/7 weave, MW at 10 | Enh | 10 ms | 841 / 264 (76%) | 891 / 228 (80%) |
| 8/36/7 no hard casts | caster | 150 ms | 437 / 269 (62%) | 426 / 254 (63%) |
| 8/36/7 no hard casts | caster | 10 ms | 437 / 269 (62%) | 426 / 254 (63%) |
| 8/36/7 no hard casts | Enh | 150 ms | 1102 / 271 (80%) | 1060 / 221 (83%) |
| 8/36/7 no hard casts | Enh | 10 ms | 1103 / 271 (80%) | 1059 / 221 (83%) |
| 8/36/7 no hard casts, MW at 10 | Enh | 150 ms | 1105 / 375 (75%) | 1060 / 321 (77%) |
| 8/36/7 no hard casts, MW at 10 | Enh | 10 ms | 1105 / 375 (75%) | 1060 / 322 (77%) |
| Enh preset 19/32/0 | Enh | 150 ms | 1036 / 271 (79%) | 1009 / 229 (82%) |
| Enh preset 19/32/0 | Enh | 10 ms | 1036 / 270 (79%) | 1010 / 228 (82%) |
| Ele preset 32/0/19 | caster | 150 ms | 0 / 973 (0%) | 0 / 720 (0%) |
| Ele preset 32/0/19 | caster | 10 ms | 0 / 973 (0%) | 0 / 720 (0%) |
| Enh preset + Rage 4P on Fire Nova | Enh | 150 ms | 1036 / 392 (73%) | 1008 / 231 (81%) |
| Enh preset + Rage 4P on Fire Nova | Enh | 10 ms | 1036 / 391 (73%) | 1008 / 231 (81%) |

### Physical vs spell DPS, set bonuses off

Physical DPS / spell DPS (physical share).

| Build | Gear | Reaction | 2m | 5m |
|---|---|---|---|---|
| 29/22 weave | caster | 150 ms | 299 / 454 (40%) | 328 / 218 (60%) |
| 29/22 weave | caster | 10 ms | 306 / 457 (40%) | 332 / 218 (60%) |
| 29/22 weave | Enh | 150 ms | 764 / 166 (82%) | 845 / 96 (90%) |
| 29/22 weave | Enh | 10 ms | 775 / 168 (82%) | 849 / 97 (90%) |
| 29/22 weave + CL | caster | 150 ms | 309 / 417 (43%) | 332 / 199 (62%) |
| 29/22 weave + CL | caster | 10 ms | 318 / 417 (43%) | 336 / 200 (63%) |
| 29/22 weave + CL | Enh | 150 ms | 789 / 150 (84%) | 855 / 90 (90%) |
| 29/22 weave + CL | Enh | 10 ms | 797 / 150 (84%) | 858 / 90 (90%) |
| 29/22 bolt-chain | caster | 150 ms | 260 / 470 (36%) | 312 / 220 (59%) |
| 29/22 bolt-chain | caster | 10 ms | 268 / 476 (36%) | 316 / 224 (58%) |
| 29/22 bolt-chain | Enh | 150 ms | 687 / 166 (80%) | 812 / 96 (90%) |
| 29/22 bolt-chain | Enh | 10 ms | 696 / 167 (81%) | 816 / 96 (89%) |
| 29/22 bolt-chain + CL | caster | 150 ms | 271 / 423 (39%) | 317 / 201 (61%) |
| 29/22 bolt-chain + CL | caster | 10 ms | 274 / 429 (39%) | 319 / 205 (61%) |
| 29/22 bolt-chain + CL | Enh | 150 ms | 713 / 150 (83%) | 825 / 89 (90%) |
| 29/22 bolt-chain + CL | Enh | 10 ms | 727 / 152 (83%) | 830 / 90 (90%) |
| 8/36/7 weave | caster | 150 ms | 320 / 392 (45%) | 342 / 232 (60%) |
| 8/36/7 weave | caster | 10 ms | 326 / 403 (45%) | 345 / 234 (60%) |
| 8/36/7 weave | Enh | 150 ms | 771 / 175 (82%) | 840 / 121 (87%) |
| 8/36/7 weave | Enh | 10 ms | 778 / 176 (82%) | 842 / 122 (87%) |
| 8/36/7 no hard casts | caster | 150 ms | 438 / 243 (64%) | 426 / 229 (65%) |
| 8/36/7 no hard casts | caster | 10 ms | 438 / 242 (64%) | 426 / 229 (65%) |
| 8/36/7 no hard casts | Enh | 150 ms | 1098 / 188 (85%) | 1050 / 138 (88%) |
| 8/36/7 no hard casts | Enh | 10 ms | 1100 / 189 (85%) | 1049 / 138 (88%) |
| Enh preset 19/32/0 | Enh | 150 ms | 1037 / 186 (85%) | 1009 / 147 (87%) |
| Enh preset 19/32/0 | Enh | 10 ms | 1037 / 186 (85%) | 1009 / 147 (87%) |
| Ele preset 32/0/19 | caster | 150 ms | 0 / 693 (0%) | 0 / 519 (0%) |
| Ele preset 32/0/19 | caster | 10 ms | 0 / 693 (0%) | 0 / 519 (0%) |

### Top 5 damage sources, 2 min, set bonuses on, reaction 150 ms

- **29/22 weave, caster set:** Lightning Bolt 167 (19%); Lava Burst 161 (18%); Melee swing 132 (15%); Flame Shock (ticks) 108 (12%); Windfury Attack 97 (11%)
- **29/22 weave + CL, caster set:** Lava Burst 150 (17%); Melee swing 140 (16%); Chain Lightning 112 (12%); Flame Shock (ticks) 111 (12%); Windfury Attack 99 (11%)
- **29/22 bolt-chain, caster set:** Lightning Bolt 205 (24%); Lava Burst 135 (16%); Melee swing 121 (14%); Flame Shock (ticks) 110 (13%); Windfury Attack 83 (10%)
- **29/22 bolt-chain + CL, caster set:** Melee swing 128 (15%); Lava Burst 128 (15%); Lightning Bolt 125 (15%); Flame Shock (ticks) 101 (12%); Chain Lightning 88 (10%)
- **8/36/7 weave, caster set:** Lightning Bolt 250 (33%); Melee swing 143 (19%); Windfury Attack 101 (13%); Flame Shock (ticks) 88 (12%); Stormstrike (weapon strike) 76 (10%)
- **8/36/7 no hard casts, caster set:** Melee swing 221 (31%); Windfury Attack 138 (20%); Lightning Bolt 82 (12%); Stormstrike (weapon strike) 78 (11%); Flame Shock (ticks) 66 (9%)
- **Ele preset 32/0/19, caster set:** Lightning Bolt rank 4 218 (22%); Flame Shock (ticks) 210 (22%); Lightning Bolt 199 (20%); Lava Burst 180 (18%); Chain Lightning 47 (5%)
- **29/22 weave, Enhancement set:** Melee swing 382 (41%); Windfury Attack 243 (26%); Stormstrike (weapon strike) 140 (15%); Lightning Bolt 50 (5%); Searing Totem 27 (3%)
- **29/22 weave + CL, Enhancement set:** Melee swing 398 (42%); Windfury Attack 251 (27%); Stormstrike (weapon strike) 141 (15%); Searing Totem 28 (3%); Lightning Bolt 25 (3%)
- **29/22 bolt-chain, Enhancement set:** Melee swing 349 (41%); Windfury Attack 217 (26%); Stormstrike (weapon strike) 121 (14%); Lightning Bolt 66 (8%); Searing Totem 27 (3%)
- **29/22 bolt-chain + CL, Enhancement set:** Melee swing 365 (42%); Windfury Attack 225 (26%); Stormstrike (weapon strike) 122 (14%); Lightning Bolt 39 (4%); Searing Totem 26 (3%)
- **8/36/7 weave, Enhancement set:** Melee swing 419 (41%); Windfury Attack 250 (24%); Lightning Bolt 154 (15%); Stormstrike (weapon strike) 132 (13%); Searing Totem 24 (2%)
- **8/36/7 weave, MW at 10, Enhancement set:** Melee swing 440 (40%); Windfury Attack 264 (24%); Lightning Bolt 180 (16%); Stormstrike (weapon strike) 140 (13%); Searing Totem 24 (2%)
- **8/36/7 no hard casts, Enhancement set:** Melee swing 598 (44%); Windfury Attack 340 (25%); Stormstrike (weapon strike) 164 (12%); Lightning Bolt 149 (11%); Earth Shock 41 (3%)
- **8/36/7 no hard casts, MW at 10, Enhancement set:** Melee swing 599 (40%); Windfury Attack 340 (23%); Lightning Bolt 249 (17%); Stormstrike (weapon strike) 166 (11%); Earth Shock 43 (3%)
- **Enh preset 19/32/0, Enhancement set:** Melee swing 562 (43%); Windfury Attack 319 (24%); Stormstrike (weapon strike) 156 (12%); Lightning Bolt 146 (11%); Earth Shock 70 (5%)
- **Enh preset 19/32/0, Enhancement set, Rage 4P on Fire Nova:** Melee swing 562 (39%); Windfury Attack 319 (22%); Stormstrike (weapon strike) 156 (11%); Lightning Bolt 152 (11%); Fire Nova 140 (10%)

### Sensitivities, set bonuses on, reaction 150 ms

| Build | Gear | Fight | Base | Haste off | Smashbringer GCD off | Both off |
|---|---|---|---:|---:|---:|---:|
| 29/22 weave | caster | 2m | 878 | 828 | — | — |
| 29/22 weave | caster | 5m | 601 | 589 | — | — |
| 29/22 weave | Enh | 2m | 931 | 812 | 925 | 804 |
| 29/22 weave | Enh | 5m | 941 | 799 | 937 | 794 |
| 29/22 weave + CL | caster | 2m | 894 | 856 | — | — |
| 29/22 weave + CL | caster | 5m | 602 | 586 | — | — |
| 29/22 weave + CL | Enh | 2m | 940 | 818 | 933 | 813 |
| 29/22 weave + CL | Enh | 5m | 945 | 800 | 940 | 798 |
| 29/22 bolt-chain | caster | 2m | 856 | 834 | — | — |
| 29/22 bolt-chain | caster | 5m | 585 | 577 | — | — |
| 29/22 bolt-chain | Enh | 2m | 853 | 772 | 835 | 754 |
| 29/22 bolt-chain | Enh | 5m | 908 | 782 | 899 | 773 |
| 29/22 bolt-chain + CL | caster | 2m | 848 | 833 | — | — |
| 29/22 bolt-chain + CL | caster | 5m | 582 | 574 | — | — |
| 29/22 bolt-chain + CL | Enh | 2m | 863 | 768 | 850 | 755 |
| 29/22 bolt-chain + CL | Enh | 5m | 914 | 781 | 906 | 773 |
| 8/36/7 weave | caster | 2m | 762 | 702 | — | — |
| 8/36/7 weave | caster | 5m | 596 | 578 | — | — |
| 8/36/7 weave | Enh | 2m | 1031 | 899 | 1058 | 900 |
| 8/36/7 weave | Enh | 5m | 1040 | 882 | 1060 | 884 |
| 8/36/7 weave, MW at 10 | Enh | 2m | 1105 | 960 | 1138 | 960 |
| 8/36/7 weave, MW at 10 | Enh | 5m | 1117 | 948 | 1123 | 945 |
| 8/36/7 no hard casts | caster | 2m | 706 | 697 | — | — |
| 8/36/7 no hard casts | caster | 5m | 679 | 674 | — | — |
| 8/36/7 no hard casts | Enh | 2m | 1374 | 1153 | 1364 | 1152 |
| 8/36/7 no hard casts | Enh | 5m | 1281 | 1057 | 1284 | 1061 |
| 8/36/7 no hard casts, MW at 10 | Enh | 2m | 1480 | 1232 | 1465 | 1231 |
| 8/36/7 no hard casts, MW at 10 | Enh | 5m | 1381 | 1137 | 1382 | 1138 |
| Enh preset 19/32/0 | Enh | 2m | 1308 | 1110 | 1309 | 1111 |
| Enh preset 19/32/0 | Enh | 5m | 1238 | 1037 | 1244 | 1043 |
| Ele preset 32/0/19 | caster | 2m | 973 | 841 | — | — |
| Ele preset 32/0/19 | caster | 5m | 720 | 662 | — | — |

### Sanity: casts, swings, out of mana (set bonuses on, reaction 150 ms)

| Build | Gear | Fight | LB+LvB+CL casts/min | MH swings/min | OOM s | DPS ± stderr |
|---|---|---|---:|---:|---:|---:|
| 29/22 weave | caster | 2m | 12.7 | 13.6 | 5 | 878 ± 0.6 |
| 29/22 weave | caster | 5m | 5.6 | 17.2 | 169 | 601 ± 0.3 |
| 29/22 weave | Enh | 2m | 6.8 | 19.2 | 52 | 931 ± 0.9 |
| 29/22 weave | Enh | 5m | 3.1 | 22.7 | 197 | 941 ± 0.6 |
| 29/22 weave + CL | caster | 2m | 11.8 | 14.5 | 16 | 894 ± 0.6 |
| 29/22 weave + CL | caster | 5m | 5.2 | 17.6 | 180 | 602 ± 0.3 |
| 29/22 weave + CL | Enh | 2m | 6.3 | 20.0 | 58 | 940 ± 0.9 |
| 29/22 weave + CL | Enh | 5m | 2.9 | 23.0 | 203 | 945 ± 0.6 |
| 29/22 bolt-chain | caster | 2m | 14.1 | 12.6 | 32 | 856 ± 0.6 |
| 29/22 bolt-chain | caster | 5m | 6.1 | 16.8 | 196 | 585 ± 0.3 |
| 29/22 bolt-chain | Enh | 2m | 8.2 | 17.7 | 57 | 853 ± 0.8 |
| 29/22 bolt-chain | Enh | 5m | 3.7 | 22.0 | 202 | 908 ± 0.6 |
| 29/22 bolt-chain + CL | caster | 2m | 13.2 | 13.5 | 40 | 848 ± 0.6 |
| 29/22 bolt-chain + CL | caster | 5m | 5.8 | 17.2 | 204 | 582 ± 0.3 |
| 29/22 bolt-chain + CL | Enh | 2m | 7.8 | 18.5 | 61 | 863 ± 0.8 |
| 29/22 bolt-chain + CL | Enh | 5m | 3.6 | 22.4 | 206 | 914 ± 0.6 |
| 8/36/7 weave | caster | 2m | 14.2 | 14.3 | 0 | 762 ± 0.5 |
| 8/36/7 weave | caster | 5m | 9.0 | 17.9 | 147 | 596 ± 0.3 |
| 8/36/7 weave | Enh | 2m | 13.9 | 20.4 | 28 | 1031 ± 1.1 |
| 8/36/7 weave | Enh | 5m | 11.8 | 23.4 | 167 | 1040 ± 0.7 |
| 8/36/7 weave, MW at 10 | Enh | 2m | 11.8 | 21.4 | 24 | 1105 ± 1.2 |
| 8/36/7 weave, MW at 10 | Enh | 5m | 9.5 | 24.1 | 160 | 1117 ± 0.8 |
| 8/36/7 no hard casts | caster | 2m | 4.0 | 22.5 | 0 | 706 ± 0.6 |
| 8/36/7 no hard casts | caster | 5m | 4.0 | 22.1 | 42 | 679 ± 0.4 |
| 8/36/7 no hard casts | Enh | 2m | 9.4 | 28.8 | 0 | 1374 ± 1.1 |
| 8/36/7 no hard casts | Enh | 5m | 9.2 | 28.2 | 134 | 1281 ± 0.7 |
| 8/36/7 no hard casts, MW at 10 | Enh | 2m | 5.8 | 28.8 | 1 | 1480 ± 1.2 |
| 8/36/7 no hard casts, MW at 10 | Enh | 5m | 5.8 | 28.2 | 138 | 1381 ± 0.8 |
| Enh preset 19/32/0 | Enh | 2m | 9.0 | 28.5 | 45 | 1308 ± 1.1 |
| Enh preset 19/32/0 | Enh | 5m | 9.1 | 28.0 | 176 | 1238 ± 0.7 |
| Ele preset 32/0/19 | caster | 2m | 18.4 | 0.0 | 8 | 973 ± 0.5 |
| Ele preset 32/0/19 | caster | 5m | 4.5 | 0.0 | 75 | 720 ± 0.4 |

## Run 1 reference: old swing rule (no set bonuses, reaction 150 ms)

| Build | Gear | 2m old | 2m reset | Δ | 5m old | 5m reset | Δ |
|---|---|---:|---:|---:|---:|---:|---:|
| 29/22 weave | Caster set (Mirage) | 840 | 753 | -10.3% | 581 | 547 | -5.9% |
| 29/22 weave | Enh set (Smashbringer) | 991 | 931 | -6.1% | 974 | 941 | -3.4% |
| 29/22 bolt-chain | Caster set (Mirage) | 840 | 729 | -13.1% | 581 | 532 | -8.4% |
| 29/22 bolt-chain | Enh set (Smashbringer) | 960 | 853 | -11.1% | 962 | 908 | -5.6% |
| 8/36/7 weave | Caster set (Mirage) | 842 | 712 | -15.5% | 630 | 574 | -8.9% |
| 8/36/7 weave | Enh set (Smashbringer) | 983 | 918 | -6.6% | 1013 | 944 | -6.9% |
| 8/36/7 no hard casts | Caster set (Mirage) | 680 | 680 | +0.0% | 656 | 656 | +0.0% |
| 8/36/7 no hard casts | Enh set (Smashbringer) | 1270 | 1270 | +0.0% | 1181 | 1181 | +0.0% |
| Enh preset 19/32/0 | Enh set (Smashbringer) | 1222 | 1222 | +0.0% | 1156 | 1156 | +0.0% |
| Ele preset 32/0/19 | Caster set (Mirage) | 693 | 693 | +0.0% | 519 | 519 | +0.0% |


## Run 1 reference: presets on their own launch gear (repo presets.ts, 200 ms reaction)

| Build | 2m reset | 2m old | 5m reset | 5m old |
|---|---:|---:|---:|---:|
| Enh preset 19/32/0 | 473 | 473 | 442 | 442 |
| Ele preset 32/0/19 | 394 | 394 | 324 | 324 |


## 7 December: Elemental 35/5/11 for sustain (TestDec7EleSustain)

Jesse's dungeon build gives up Ancestral Knowledge 5/5 and Shamanistic Focus for Totemic Focus 5/5 and Water Shield.
Both builds on the Elemental BiS set after the 4 December hotfix, 3,000 fights per row. DPS, with seconds out of mana
in brackets. "Kept up" recasts Water Shield whenever it drops; "below 70%" recasts it only under 70% mana.

| Fight | 35/11/5 | 35/5/11, kept up | 35/5/11, below 70% | 35/5/11, never cast |
| --- | --- | --- | --- | --- |
| Light buffs, 1 target, 2 min | 926 (0) | 894 (0) | 907 (0) | 919 (1) |
| Light buffs, 1 target, 5 min | 910 (14) | 822 (30) | 818 (33) | 746 (70) |
| Light buffs, 1 target, 10 min | 748 (135) | 720 (131) | 717 (135) | 617 (223) |
| Light buffs, 1 target, 15 min | 703 (248) | 700 (217) | 699 (221) | 600 (353) |
| Light buffs, 3 targets, 2 min | 1369 (13) | 1418 (2) | 1411 (5) | 1318 (17) |
| Light buffs, 3 targets, 5 min | 1029 (93) | 1161 (54) | 1152 (56) | 1014 (96) |
| Light buffs, 3 targets, 10 min | 813 (254) | 978 (168) | 967 (169) | 812 (254) |
| Full buffs, 1 target, 5 min | 1018 (0) | 965 (0) | 986 (0) | 1012 (1) |
| Full buffs, 1 target, 10 min | 1015 (0) | 958 (0) | 970 (0) | 980 (21) |
| Full buffs, 1 target, 15 min | 1016 (0) | 959 (0) | 968 (0) | 965 (51) |
| Full buffs, 3 targets, 5 min | 1602 (1) | 1529 (0) | 1551 (0) | 1565 (5) |
| Full buffs, 3 targets, 10 min | 1473 (35) | 1509 (0) | 1519 (1) | 1422 (40) |

- **Packs with thin buffs:** the swap wins by 4% at 2 minutes, 13% at 5 and 20% at 10.
- **One target:** it loses at every length. Shocks cost 45% more without Shamanistic Focus, the mana pool is smaller
  without Ancestral Knowledge, and each Water Shield recast is a global cooldown (the sim spends a globe on a spell
  crit every 3.5 sec, so the shield lasts about 10 sec).
- **Full raid buffs:** mana is not the limit until a 10-minute pack fight, so the swap costs 3 to 6%.
- The Water Shield model (2% of maximum mana per globe, own spell crits spend globes) is from the beta notes and the
  client's proc flags; it has not been checked against a log.

### Lightning Bolt only (TestDec7EleBoltOnly)

Jesse casts only Lightning Bolt on a boss and holds shocks for interrupts. One target, same set, 3,000 fights per row.

| Fight | 35/11/5, with shocks | 35/11/5, bolts only | 35/5/11, shield kept up | 35/5/11, shield below 70% | 35/5/11, never cast |
| --- | --- | --- | --- | --- | --- |
| Light buffs, 5 min | 910 (14) | 908 (0) | 861 (0) | 889 (0) | 902 (0) |
| Light buffs, 10 min | 748 (135) | 891 (8) | 852 (0) | 873 (0) | 887 (7) |
| Light buffs, 15 min | 703 (248) | 819 (82) | 854 (0) | 873 (0) | 823 (73) |
| Full buffs, 5 min | 1018 (0) | 978 (0) | 922 (0) | 973 (0) | 973 (0) |
| Full buffs, 15 min | 1016 (0) | 972 (0) | 915 (0) | 967 (0) | 967 (0) |

- Shocks are the mana sink: bolts alone last about 10 minutes in light buffs on either build.
- Without shocks the two builds are within 1%, and Water Shield cast only when mana is low never runs dry.
- Shocks add about 4% in full raid buffs, where mana holds.

**Flame Shock kept up, Earth Shock still held** (same test): 35/11/5 does 1035 / 1029 at 5 / 15 minutes in full buffs
against 978 / 972 with bolts only, about 6% more and ahead of casting both shocks (1018 / 1016). 35/5/11 with Water
Shield below 70% mana does 1029 / 1024 in full buffs and 925 / 908 / 876 at 5 / 10 / 15 minutes in light buffs, against
889 / 873 / 873 with bolts only. In light buffs the 35/11/5 with Flame Shock runs dry after 5 minutes (962 / 871 / 802).

**Magma Totem in place of Searing Totem, one target** (same test, on top of bolts and Flame Shock): in full buffs
35/5/11 does 1058 / 1049 at 5 / 15 minutes against 1029 / 1024, about 3% more. In light buffs it is ahead to 5 minutes
(950 against 925) and behind after (853 against 908 at 10 minutes, 812 against 876 at 15): recasting every 20 seconds
drains mana. The sim always has the boss inside the totem's 8 yards.

### When to recast Water Shield (TestDec7WaterShieldRule)

The 70% above was a guess. This run tries 18 recast rules on the 35/5/11 at fight lengths of 1, 2, 3, 5, 8 and 12
minutes, three rotations and three buff levels ("no buffs" is the shaman's own Mana Spring Totem and nothing else),
2,000 fights per row. Water Shield is always up before the pull. Each cell is the rule's worst result across the six
fight lengths, as a percentage of the best rule at that length.

| Recast when down and mana is | No buffs, bolts | No buffs, bolts + Flame Shock | No buffs, 3-target pack | Light, bolts | Light, bolts + Flame Shock | Light, 3-target pack | Full, bolts | Full, bolts + Flame Shock | Full, 3-target pack | Worst |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Never | 84.2 | 85.1 | 85.8 | 96.6 | 83.3 | 83.8 | 100.0 | 100.0 | 92.4 | 83.3 |
| Under 20% | 91.4 | 93.6 | 98.0 | 99.7 | 94.4 | 96.5 | 100.0 | 100.0 | 97.4 | 91.4 |
| Under 40% | 94.5 | 96.1 | 98.8 | 99.0 | 96.8 | 96.5 | 100.0 | 100.0 | 97.4 | 94.5 |
| Under 50% | 96.3 | 97.4 | 99.5 | 98.5 | 97.7 | 96.7 | 100.0 | 100.0 | 97.4 | 96.3 |
| Under 60% | 97.6 | 99.0 | 99.7 | 98.1 | 97.6 | 98.2 | 100.0 | 100.0 | 97.4 | 97.4 |
| Under 70% | 96.7 | 98.9 | 99.7 | 97.6 | 97.1 | 98.8 | 100.0 | 100.0 | 97.4 | 96.7 |
| Under 80% | 95.9 | 98.7 | 99.5 | 97.0 | 96.4 | 97.3 | 99.9 | 98.7 | 97.2 | 95.9 |
| Under 90% | 95.8 | 98.7 | 99.5 | 95.8 | 95.6 | 96.2 | 98.1 | 96.6 | 96.2 | 95.6 |
| Always | 95.8 | 98.7 | 99.5 | 95.1 | 95.3 | 94.1 | 94.4 | 94.8 | 94.7 | 94.1 |
| Runs dry at 20 mana/sec | 95.3 | 96.8 | 98.2 | 98.1 | 100.0 | 96.3 | 97.2 | 97.4 | 97.4 | 95.3 |
| Runs dry at 30 mana/sec | 100.0 | 98.7 | 98.4 | 97.1 | 98.8 | 96.5 | 96.3 | 96.5 | 97.4 | 96.3 |

- **The answer depends on whether mana will last.** Where it will (raid buffs on one target, or any fight under about
  2 minutes), every recast is a wasted global cooldown: keeping the shield up always costs 5%. Where it will not (no
  buffs, or packs), recasting early is best and "never" loses up to 17%.
- **One number:** 60% has the best worst case of the fixed thresholds, 2.6% behind at most; 70% is 3.3% and 50% is
  3.7%. The guess was close.
- **Two numbers do better:** under 80% in a dungeon group (within 1.3% with Flame Shock or on packs, 4% behind only on
  a 1-minute bolts-only fight) and under 40% in a raid (within 1% on bosses to 8 minutes).
- "Runs dry" recasts when current mana is less than the time left in the fight times that many mana a second. It needs
  the fight's length, so it is a bound: 20 to 30 mana a second is within 5% everywhere and level with the best rule at most lengths.
- Same caveat as above: the Water Shield model has not been checked against a log.

### 35/5/11 stat weights (TestDec7Ele35511Weights)

One bump of each stat on the Elemental BiS set, 8,000 fights each, as a multiple of one point of spell power.

| Stat | Raid boss: full buffs, bolts + Flame Shock, shield under 40%, 5 min | Dungeon: no buffs, 3-target pack, shield under 80%, 3 min |
| --- | --- | --- |
| Spell power | 1.00 (0.65 DPS) | 1.00 (0.38 DPS) |
| Spell Penetration | 2.82 | 2.88 |
| Hit rating (below the cap) | 1.74 | 1.84 |
| Haste rating | 1.28 | -0.73 |
| Crit rating | 0.86 | 1.39 |
| Intellect | 0.23 | 2.75 |
| Mana per 5 sec | 0.01 | 6.41 |

The dungeon column casts flat out and is out of mana for 77 of 180 seconds, so mana stats dominate and haste only
empties the pool sooner. A player who drinks between pulls sits between the two columns.

## 35/5/11 against 31/4/16 with Mana Tide Totem (16 December)

`TestDec16BuildSwitch`, 8,000 iterations, the Elemental set. The 31/4/16 drops Eye of the Storm 3/3, one point of
Elemental Reach and one of Thundering Strikes for Mana Tide Totem and four Restoration filler points. Mana Tide needs
16 Restoration points and Lightning Mastery 31 Elemental, so Thundering Strikes 4/5 is forced. The filler is
Natural Grace 1 with Healing Focus 3 as linked, or with Mindfulness 3.

| Fight | 35/5/11 | 31/4/16, Healing Focus | 31/4/16, Mindfulness |
| --- | --- | --- | --- |
| Raid boss, full buffs, 5 min | 1028.9 | 1021.3 | 1021.0 |
| Raid boss, full buffs, 10 min | 1020.6 | 1013.0 | 1012.8 |
| Dungeon, no buffs, 3 targets, 3 min | 618.5 (out of mana 77 s) | 669.8 (68 s) | 773.0 (49 s) |
| Dungeon, no buffs, 1 target, 5 min | 455.6 (116 s) | 498.9 (96 s) | 600.1 (48 s) |

With raid buffs mana never runs out, so the switch only costs the 1% crit: 0.7%. Without buffs the totem (290 mana
every 3 seconds for 12 seconds, once per 5 minutes) is worth 8 to 10%, and Mindfulness (half of Spirit regeneration
keeps running while casting) a further 15 to 20%. The sim has no spell pushback, so Eye of the Storm costs nothing
here; in play its loss is felt whenever the shaman is being hit. Mindfulness rests on the sim's regeneration model
and has not been checked in game.

The 15 December hotfixes made Mana Tide Totem grant 25% more mana on every rank (362 a tick at level 58 and up).
With `SPELLHANCE_MANA_TIDE=dec15` the dungeon rows become:

| Fight | 35/5/11 | 31/4/16, Healing Focus | 31/4/16, Mindfulness |
| --- | --- | --- | --- |
| Dungeon, no buffs, 3 targets, 3 min | 618.5 (out of mana 77 s) | 686.0 (66 s) | 790.8 (47 s) |
| Dungeon, no buffs, 1 target, 5 min | 455.6 (116 s) | 509.6 (91 s) | 610.7 (43 s) |

The raid rows do not move: mana does not run out there. The sim scores no healing, so what the totem gives a raid's
healers is not in these numbers.

`TestDec16Ele31416Weights` (8,000 iterations, 15 December Mana Tide) puts the 31/4/16's stat weights within 0.03 of
the 35/5/11's on the raid boss: Spell Penetration 2.83, hit 1.73, haste 1.28, crit 0.88, Intellect 0.23, mana per
5 sec 0.02, at 0.65 DPS a point of spell power. Unbuffed on the three-target pack: Spell Penetration 2.90, hit 2.00,
crit 1.36, Intellect 2.95, mana per 5 sec 5.68, haste -1.52. `TestGearSheet` now also writes the 31/4/16's sheet.

## The Spiritcaller's Storm set bonuses (19 December)

`TestDec19SpiritcallerStorm`, 6,000 iterations, the 31/4/16 with full buffs for 5 minutes. The five-piece bonus
brings Lightning Mastery back 30 seconds sooner (90 seconds after the 4 December hotfix). Lightning Mastery takes
the cooldown off Chain Lightning, so what the bonus is worth depends on whether there is more than one target.

| Rotation | Targets | Without | With five pieces | Gain | In spell power |
| --- | --- | --- | --- | --- | --- |
| Bolts and Flame Shock only | 1 | 1021.2 | 1030.4 | 0.9% | 14 |
| Chain Lightning while Lightning Mastery is up | 1 | 962.0 | 960.8 | -0.1% | -2 |
| Chain Lightning on cooldown too | 1 | 958.4 | 956.7 | -0.2% | -3 |
| Bolts and Flame Shock only | 3 | 1021.3 | 1030.6 | 0.9% | 14 |
| Chain Lightning while Lightning Mastery is up | 3 | 1140.0 | 1185.5 | 4.0% | 67 |
| Chain Lightning on cooldown too | 3 | 1317.9 | 1357.8 | 3.0% | 53 |

On a lone boss Chain Lightning is a loss against Lightning Bolt in this sim, so the best single-target play keeps
casting bolts and the bonus is worth about 14 spell power. With three targets the bonus is worth 53 to 67. The
four-piece 14 spell power adds 9 DPS on one target; the two-piece 1% hit adds nothing on a set already at the cap.

## Stacking haste, and Lightning Mastery's window (19 December)

`TestDec19HasteStacking`, the 31/4/16 with full buffs for 5 minutes. In 50-point steps to +250 haste rating (25%)
haste keeps its value: 1.2 to 1.4 spell power a point on one target casting bolts, and about the same on three
targets with Chain Lightning, with no falling off.

In 10-point steps (`SPELLHANCE_HASTE_FINE=1`, 6,000 iterations) the three-target rotation that spams Chain Lightning
while Lightning Mastery is up shows one step: between +10 and +20 rating Chain Lightning's damage goes from 293 to
334 DPS and the total from 1140.7 to 1169.4, as one more Chain Lightning fits in the 15 seconds. From +20 to +120 its
damage stays at about 334: no second step is within reach of gear. On one target casting bolts there is no step.
Lightning Bolt casts in 1.5 seconds during Lightning Mastery (2.5 base, Elemental Alacrity, Lightning Mastery) and
Chain Lightning in 2.0. The sim lets haste shorten the global cooldown, to a floor of 1 second; if the game does
not, haste adds nothing to bolts cast during Lightning Mastery.

`TestDec19SetBonusWithHaste` (6,000 iterations) runs the five-piece bonus at 0, 10, 20, 30 and 50% haste. As a share
of damage it barely moves: 0.9, 1.6, 1.6, 1.1 and 1.4% on one target casting bolts, and 4.0, 4.7, 5.2, 4.4 and 4.7%
on three targets with Chain Lightning spammed during Lightning Mastery. In DPS it grows with everything else (9 to
20 on one target, 46 to 78 on three). During Lightning Mastery a bolt casts in 1.5 seconds divided by haste, so the
15 seconds hold 10 bolts at no haste, one more for each 10% haste, and 15 at the 50% where the cast reaches the one
second floor.

## Pack-fight stat weights on the 31/4/16 (19 December)

`TestDec16Ele31416Weights` with `SPELLHANCE_WEIGHTS_SCENE=pack` and full buffs, 10,000 iterations: three targets for
5 minutes, Chain Lightning on cooldown and spammed during Lightning Mastery (1318 DPS, 47% of it Chain Lightning).
One spell power is 0.76 DPS. Per point: Spell Penetration 3.12, hit 1.94, haste 1.53 (over 100 rating), crit 0.96,
Intellect 0.25, mana per 5 sec nothing. Against the lone-boss weights haste rises most (1.28 to 1.53).

`TestDec19PackWeights` runs the same pack for all three Elemental builds (10,000 iterations). The weights agree to
within 0.03: Spell Penetration 3.11 to 3.12, hit 1.90 to 1.94, haste 1.53 to 1.54, crit 0.95 to 0.96, Intellect
0.24 to 0.27. The pack's DPS is 1334.9 on the 35/11/5, 1327.9 on the 35/5/11 and 1318.0 on the 31/4/16. Every run
in this file is a Windshaper Skyborne, so Wind Blessed's 2% haste is already in all of them.

`TestDec19ElementalTarget` (8,000 iterations) makes the targets Elementals, where the Skyborne's Elemental Insight
adds 5% damage. The 31/4/16 goes from 1021.2 to 1072.2 on one target and from 1317.9 to 1383.8 on the pack, 5.0%
each, and 50 spell power is worth 5% more DPS as well (34.0 against 32.3 on one target). Every stat gains the same
5%, so the weights relative to spell power do not move.

## Pack-fight weights for the caster-first 29/22 (19 December)

`TestDec19SpellhancePackWeights`, 10,000 iterations: three targets with full buffs for 5 minutes on a staff, the
gear page's bolts-and-shocks rotation with Chain Lightning on cooldown (1170.5 DPS, against 945.6 without Chain
Lightning; the build has no Lightning Mastery). One spell power is 0.67 DPS. Per point: Spell Penetration 2.79, hit
2.01, haste 1.44 (over 100 rating), crit 0.88, Intellect 0.62; mana per 5 sec, Strength, Agility and attack power
nothing.
