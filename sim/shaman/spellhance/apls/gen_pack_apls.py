"""Generates the pack rotations for the caster-first 29/22 against a pack of mortal mobs (core.MobDeath).

Usage: python gen_pack_apls.py sim/shaman/spellhance/apls/pack

The rotation is the one Jesse described on 20 December 2026:

- Open with Stormstrike on the intended primary Chain Lightning target, Magma Totem and Fire Nova while the pack is
  on the tank, then keep clear of the pack for `reposition` seconds before the first hard cast.
- Cast Lightning Bolt and Chain Lightning at the healthiest mob, and move to a healthier one when the current one
  is `margin` below it. Keep Magma Totem down and Fire Nova on cooldown while two or more mobs live.
- Flame Shock on every mob with at least `fs_min` of its health that does not carry it, as often as the GCD allows.
- A hard cast is started only if some mob has at least `floor` of its health left (the sim's stand-in for "this cast
  would land before it dies"). Below that, or below `low` mana, swap to the slow two-hander and fight with the
  instants and swings; swap back only with `resume` mana, a mob worth casting at, and at least `back_total` of one
  mob's health left across the pack.
"""
import json
import os
import sys

OUT = sys.argv[1]

LB, SS, FS, CL = 15208, 17364, 29228, 10605
SOE, GOA, SEARING, MAGMA, FIRE_NOVA = 25361, 25359, 10438, 10587, 408345
MOBS = 5


def const(v):
    return {"const": {"val": str(v)}}


def cmp(op, lhs, rhs):
    return {"cmp": {"op": op, "lhs": lhs, "rhs": rhs}}


def and_(*vals):
    return {"and": {"vals": list(vals)}}


def or_(*vals):
    return {"or": {"vals": list(vals)}}


def not_(v):
    return {"not": {"val": v}}


def math(op, lhs, rhs):
    return {"math": {"op": op, "lhs": lhs, "rhs": rhs}}


def spell(sid):
    return {"spellId": sid}


def mob(i):
    return {"type": "Target", "index": i}


def hp(i=None):
    """A mob's health as a fraction of its pool; None is the current target."""
    ref = {"type": "CurrentTarget"} if i is None else mob(i)
    return {"currentHealthPercent": {"sourceUnit": ref}}


def total_hp():
    out = hp(0)
    for i in range(1, MOBS):
        out = math("OpAdd", out, hp(i))
    return out


def best_hp():
    out = hp(0)
    for i in range(1, MOBS):
        out = {"max": {"vals": [out, hp(i)]}}
    return out


def cast(sid, condition=None, target=None):
    action = {"castSpell": {"spellId": spell(sid)}}
    if target is not None:
        action["castSpell"]["target"] = target
    if condition is not None:
        action["condition"] = condition
    return {"action": action}


def change_target(i, condition):
    return {"action": {"changeTarget": {"newTarget": mob(i)}, "condition": condition}}


def swap_to(which, condition):
    return {"action": {"itemSwap": {"swapSet": which}, "condition": condition}}


SWAP1 = {"activeItemSwapSet": {"swapSet": "Swap1"}}
ON_MAIN = not_(SWAP1)
GCD_JUST_STARTED = cmp("OpGe", {"gcdTimeToReady": {}}, const("1.3s"))
MANA = {"currentManaPercent": {}}
NOW = {"currentTime": {}}
ALIVE2 = cmp("OpGe", {"numberTargets": {}}, const(2))
# The Stormstrike debuff on the current target: its next bolt or Chain Lightning takes +20%, so the target is kept.
SS_PENDING = {"auraIsActive": {"sourceUnit": {"type": "CurrentTarget"}, "auraId": {"spellId": 17364}}}


def totem_down(kind):
    return cmp("OpLe", {"totemRemainingTime": {"totemType": kind}}, const("0s"))


def pack_policy(reposition=3.0, floor=0.10, low=0.20, resume=0.50, margin=0.10, fs_min=0.15, back_total=1.0,
                swap=True, cleanup_swap=True, free_swap=True, target_bias=True, flame_shock=True, melee_below=True, ground=True, ground_until=None, nova_mana=0.0):
    """melee_below: False keeps casting however little a mob has left (the other rules stay)."""
    pri = [{"action": {"autocastOtherCooldowns": {}}}]
    casting = [ON_MAIN] if swap else []
    # --- the weapon ---
    if swap:
        reasons = [cmp("OpLt", MANA, const(low))]
        if cleanup_swap and melee_below:
            reasons.append(cmp("OpLt", best_hp(), const(floor)))
        ride = [GCD_JUST_STARTED] if free_swap else []
        pri.append(swap_to("Swap1", and_(ON_MAIN, or_(*reasons), *ride)))
        back = and_(SWAP1, cmp("OpGe", MANA, const(resume)), cmp("OpGe", best_hp(), const(floor)),
                    cmp("OpGe", total_hp(), const(back_total)), *ride)
        pri.append(swap_to("Main", back))
    # --- the target ---
    if target_bias:
        for i in range(MOBS):
            others = [cmp("OpGe", hp(i), hp(j)) for j in range(MOBS) if j != i]
            # Casting: the healthiest mob, once it is `margin` above the current one.
            pri.append(change_target(i, and_(*casting, not_(SS_PENDING), cmp("OpGt", hp(i), const(0)),
                                             cmp("OpGe", hp(i), math("OpAdd", hp(), const(margin))), *others)))
        if swap:
            for i in range(MOBS):
                # Fighting in melee: the weakest live mob, to thin the pack.
                weaker = [or_(cmp("OpLe", hp(j), const(0)), cmp("OpLe", hp(i), hp(j))) for j in range(MOBS) if j != i]
                pri.append(change_target(i, and_(SWAP1, cmp("OpGt", hp(i), const(0)),
                                                 cmp("OpLe", math("OpAdd", hp(i), const(margin)), hp()), *weaker)))
    # --- instants ---
    pri.append(cast(SS))
    # Magma Totem and Fire Nova only reach what stands near the totem: ground_until closes them after the opening
    # (the pack on the tank), nova_mana keeps Fire Nova off low mana.
    # Fighting in melee to get mana back: nothing costly is cast until there is enough to go back to casting.
    spend = [or_(ON_MAIN, cmp("OpGe", MANA, const(resume)))] if swap else []
    if ground:
        window = [cmp("OpLt", NOW, const("%ss" % ground_until))] if ground_until is not None else []
        pri.append(cast(MAGMA, and_(ALIVE2, totem_down("Fire"), *window, *spend)))
        pri.append(cast(SEARING, and_(totem_down("Fire"), not_(and_(ALIVE2, *window)) if window else not_(ALIVE2))))
    else:
        pri.append(cast(SEARING, totem_down("Fire")))
    pri.append(cast(SOE, totem_down("Earth")))
    pri.append(cast(GOA, totem_down("Air")))
    if ground:
        nova = [cmp("OpLt", NOW, const("%ss" % ground_until))] if ground_until is not None else []
        if nova_mana:
            nova.append(cmp("OpGe", MANA, const(nova_mana)))
        pri.append(cast(FIRE_NOVA, and_(ALIVE2, *nova, *spend)))
    if flame_shock:
        # The current target (the healthiest, when casting) first, then the others in order.
        pri.append(cast(FS, and_(cmp("OpGe", hp(), const(fs_min)), not_({"dotIsActive": {"spellId": spell(FS)}}))))
        for i in range(MOBS):
            pri.append(cast(FS, and_(cmp("OpGe", hp(i), const(fs_min)),
                                     not_({"dotIsActive": {"spellId": spell(FS), "targetUnit": mob(i)}})), target=mob(i)))
    else:
        pri.append(cast(FS, not_({"dotIsActive": {"spellId": spell(FS)}})))
    # --- hard casts ---
    ready = and_(cmp("OpGe", NOW, const("%ss" % reposition)),
                 cmp("OpGe", hp(), const(floor if melee_below else 0.0)), *casting)
    pri.append(cast(CL, ready))
    pri.append(cast(LB, ready))
    return {"type": "TypeAPL",
            "prepullActions": [{"action": {"castSpell": {"spellId": spell(SOE)}}, "doAtValue": const("-4.5s")},
                               {"action": {"castSpell": {"spellId": spell(GOA)}}, "doAtValue": const("-3s")}],
            "priorityList": pri}


VARIANTS = {}


def add(name, **kw):
    VARIANTS[name] = pack_policy(**kw)


# The first batch's named variants.
add("policy")
add("policy_nowait", reposition=0.0)
add("policy_wait45", reposition=4.5)
add("policy_open12", ground_until=12.0)
add("policy_open12_noswap", ground_until=12.0, swap=False)
add("policy_open20", ground_until=20.0)
add("policy_novamana50", nova_mana=0.5)
add("policy_noswap_novamana50", swap=False, nova_mana=0.5)
add("policy_wait70", reposition=7.0)
add("policy_wait90", reposition=9.0)
add("policy_noswap", swap=False)
add("policy_nobias", target_bias=False)
add("policy_nofs", flame_shock=False)
add("policy_noground", ground=False)
add("policy_noground_nobias_noswap", ground=False, target_bias=False, swap=False)
add("policy_nomelee", melee_below=False, cleanup_swap=False)
add("policy_costly_swap", free_swap=False)
add("policy_keep_casting", cleanup_swap=False)
for f in (0.0, 0.05, 0.20, 0.30):
    add("policy_floor%02d" % round(f * 100), floor=f)
for lo, re in ((0.10, 0.35), (0.30, 0.60), (0.40, 0.70)):
    add("policy_mana%02d_%02d" % (round(lo * 100), round(re * 100)), low=lo, resume=re)
for fm in (0.0, 0.30):
    add("policy_fsmin%02d" % round(fm * 100), fs_min=fm)

os.makedirs(OUT, exist_ok=True)
for name, apl in VARIANTS.items():
    with open(os.path.join(OUT, name + ".apl.json"), "w", newline="\n") as f:
        json.dump(apl, f, indent=1)
        f.write("\n")
    print("wrote", name)
