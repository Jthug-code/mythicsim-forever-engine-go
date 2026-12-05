"""Generates the Spellhance weave APLs (SpellhanceWeaveHelper rules). Usage: python gen_apls.py sim/shaman/spellhance/apls"""
import json
import os
import sys

OUT = sys.argv[1]

LB, LVB, SS, FS, ES, CL = 15208, 1326047, 17364, 29228, 10414, 10605
SOE, GOA, SEARING = 25361, 25359, 10438
MAGMA, FIRE_NOVA = 10587, 408345
MAELSTROM = 408505
WINDOW = "0.4s"


def const(v):
    return {"const": {"val": str(v)}}


def cmp(op, lhs, rhs):
    return {"cmp": {"op": op, "lhs": lhs, "rhs": rhs}}


def math(op, lhs, rhs):
    return {"math": {"op": op, "lhs": lhs, "rhs": rhs}}


def and_(*vals):
    return {"and": {"vals": list(vals)}}


def or_(*vals):
    return {"or": {"vals": list(vals)}}


def not_(v):
    return {"not": {"val": v}}


def spell(sid):
    return {"spellId": {"spellId": sid}}


def cast(sid, condition=None):
    action = {"castSpell": spell(sid)}
    if condition is not None:
        action["condition"] = condition
    return {"action": action}


time_to_swing = {"autoTimeToNext": {"autoType": "MainHandAuto"}}
swing_time = {"autoSwingTime": {"autoType": "MainHand"}}
since_swing = {"autoTimeSinceLast": {"autoType": "MainHandAuto"}}
# Time since the swing timer last restarted: a swing landed or a hard cast completed.
since_restart = math("OpSub", swing_time, time_to_swing)
reaction = {"inputDelay": {}}


def fire_delay(sid):
    # The engine queues a spell up to 0.4 s before its cooldown or the GCD is ready, and fires it
    # then without asking again, so every timing condition is checked at that moment.
    return {"max": {"vals": [{"gcdTimeToReady": {}}, {"spellTimeToReady": spell(sid)}]}}


def in_window(elapsed, sid=None, after_reaction=True):
    # CAST is lit for 0.4 s after the restart; a player presses after their reaction time.
    at_fire = elapsed if sid is None else math("OpAdd", elapsed, fire_delay(sid))
    if not after_reaction:
        return cmp("OpLe", elapsed, const(WINDOW))
    return and_(cmp("OpGe", elapsed, reaction), cmp("OpLe", at_fire, const(WINDOW)))


def gcd_fits(sid):
    # INSTANT: its GCD ends before the swing lands. Otherwise WAIT.
    gcd = {"spellGcdHastedDuration": spell(sid)}
    fits = cmp("OpGe", time_to_swing, math("OpAdd", gcd, fire_delay(sid)))
    # A weapon that swings faster than the GCD plus the 0.4 s window can't fit any GCD between
    # swings, so the light drops WAIT and shows INSTANT throughout.
    fast = cmp("OpLt", swing_time, math("OpAdd", gcd, const(WINDOW)))
    return or_(fits, fast)


def cast_window(variant, sid=None, after_reaction=True):
    if variant == "weave":
        # Hard casts only in the window after a swing lands.
        return in_window(since_swing, sid, after_reaction)
    if variant == "chain":
        # Also in the window after a hard cast completes, for one chained cast per swing: the
        # first cast after a swing ends at most 0.4 s + one bolt after it, the chained one later.
        one_bolt_after_swing = math("OpAdd", math("OpAdd", const(WINDOW), const(WINDOW)), {"spellCastTime": spell(LB)})
        return or_(
            in_window(since_swing, sid, after_reaction),
            and_(in_window(since_restart, sid, after_reaction), cmp("OpLe", since_swing, one_bolt_after_swing)),
        )
    raise ValueError(variant)


def build(variant, hard_casts=True, maelstrom=False, lava_burst=False, chain_lightning=False, spend_at=5,
          flame_shock=True, earth_shock=True, aoe=False, free_instants=False):
    # free_instants: press instants whenever the GCD is free, not only when it ends before the swing. That rule
    # protects the next hard cast's window, so a build with no hard casts gains nothing from it. The 5-stack bolt
    # also moves ahead of Stormstrike, so stacks aren't lost at the cap.
    # aoe: for two or more targets. Magma Totem stands in Searing Totem's place and Fire Nova goes on cooldown,
    # after Stormstrike.
    fire_totem = MAGMA if aoe else SEARING

    # Only name spells and auras the build has: the APL drops an action whose value it can't resolve.
    hard_ready = {"spellCanCast": spell(LB)}
    if chain_lightning:
        hard_ready = or_({"spellCanCast": spell(CL)}, hard_ready)
    if lava_burst:
        hard_ready = or_(and_({"dotIsActive": spell(FS)}, {"spellCanCast": spell(LVB)}), hard_ready)
    # While CAST is lit and a hard cast can go, the player waits for it rather than press an instant.
    cast_pending = and_(cast_window(variant, after_reaction=False), hard_ready)
    instant_ok = not_(cast_pending) if hard_casts else None

    def instant(sid, extra=None):
        conds = [] if free_instants else [gcd_fits(sid)]
        if instant_ok is not None:
            conds.append(instant_ok)
        if extra is not None:
            conds.append(extra)
        if not conds:
            return cast(sid)
        return cast(sid, and_(*conds))

    priority = [{"action": {"autocastOtherCooldowns": {}}}]
    if hard_casts:
        if lava_burst:
            priority.append(cast(LVB, and_(cast_window(variant, LVB), {"dotIsActive": spell(FS)})))
        if chain_lightning:
            priority.append(cast(CL, cast_window(variant, CL)))
        if maelstrom:
            # A 5-stack bolt is an instant; it goes with the instants below.
            priority.append(cast(LB, and_(cast_window(variant, LB), cmp("OpLt", {"auraNumStacks": {"auraId": {"spellId": MAELSTROM}}}, const(5)))))
        else:
            priority.append(cast(LB, cast_window(variant, LB)))
    priority += [
        instant(SOE, cmp("OpLe", {"totemRemainingTime": {"totemType": "Earth"}}, const("0s"))),
        instant(GOA, cmp("OpLe", {"totemRemainingTime": {"totemType": "Air"}}, const("0s"))),
        instant(SS),
    ]
    if maelstrom and free_instants:
        priority.insert(1, instant(LB, cmp("OpGe", {"auraNumStacks": {"auraId": {"spellId": MAELSTROM}}}, const(spend_at))))
    if aoe:
        priority.append(instant(FIRE_NOVA))
    if maelstrom and not free_instants:
        # Spend the charges at spend_at: 5 makes the bolt instant and free; Soulcrusher's Rage 6 stacks
        # to 10, where the bolt does +100% and casts twice.
        priority.append(instant(LB, cmp("OpGe", {"auraNumStacks": {"auraId": {"spellId": MAELSTROM}}}, const(spend_at))))
    # The shocks can be left out, to see whether their mana buys more as bolts.
    if flame_shock:
        priority.append(instant(FS, not_({"dotIsActive": spell(FS)})))
    if earth_shock:
        priority.append(instant(ES))
    priority += [
        instant(fire_totem, and_(cmp("OpLe", {"totemRemainingTime": {"totemType": "Fire"}}, const("0s")),
                              cmp("OpGe", {"remainingTime": {}}, const("20s")))),
    ]
    return {
        "type": "TypeAPL",
        "prepullActions": [
            {"action": {"castSpell": spell(SOE)}, "doAtValue": const("-4.5s")},
            {"action": {"castSpell": spell(GOA)}, "doAtValue": const("-3s")},
            {"action": {"castSpell": spell(fire_totem)}, "doAtValue": const("-1.5s")},
        ],
        "priorityList": priority,
    }



WF_TOTEM = 10614
SWAP1 = {"activeItemSwapSet": {"swapSet": "Swap1"}}
ON_MAIN = not_(SWAP1)


def swap_to(which, condition):
    return {"action": {"itemSwap": {"swapSet": which}, "condition": condition}}


def ready_in(sid):
    return {"spellTimeToReady": spell(sid)}


# A GCD that started this instant: the swap goes in at its first moment, so it never lengthens it.
GCD_JUST_STARTED = cmp("OpGe", {"gcdTimeToReady": {}}, const("1.3s"))
ONE_GCD = const("1.5s")


def totems(fire, extra=None):
    out = []
    for sid, kind in ((SOE, "Earth"), (GOA, "Air"), (fire, "Fire")):
        down = cmp("OpLe", {"totemRemainingTime": {"totemType": kind}}, const("0s"))
        out.append(cast(sid, down if extra is None else and_(down, extra)))
    return out


def ss_loop(wait_for_cooldown, swap):
    """Stormstrike on a fixed loop of bolts, with a shock as the last GCD before it.

    wait_for_cooldown: loop A, which idles so Stormstrike goes exactly on cooldown (two bolts, 8 s). Otherwise
    loop B, which fits a third bolt and lets Stormstrike slip a second (9 s).
    swap: Main is the caster weapon and Swap1 the two-hander. The swap to Swap1 rides the shock's GCD and the
    swap back rides Stormstrike's, so neither costs a GCD of its own.
    """
    ss_soon = cmp("OpLe", ready_in(SS), ONE_GCD)
    priority = [{"action": {"autocastOtherCooldowns": {}}}]
    if swap:
        # Stormstrike within a GCD and a bit: a hasted GCD (1.46 s) is shorter than the 1.5 s the cover waits for.
        priority.append(swap_to("Swap1", and_(ON_MAIN, GCD_JUST_STARTED, cmp("OpLe", ready_in(SS), const("1.7s")))))
        priority.append(cast(SS, SWAP1))
        priority.append(swap_to("Main", and_(SWAP1, cmp("OpGt", ready_in(SS), const("2s")))))
    else:
        priority.append(cast(SS))
    keep = ON_MAIN if swap else None
    priority += totems(SEARING, and_(not_(ss_soon), keep) if keep is not None else not_(ss_soon))
    # The cover: one shock in the GCD before Stormstrike. Flame Shock when it has fallen off, Earth Shock otherwise.
    cover = and_(ss_soon, keep) if keep is not None else ss_soon
    priority.append(cast(FS, and_(cover, not_({"dotIsActive": spell(FS)}))))
    priority.append(cast(ES, cover))
    room = math("OpAdd", {"spellCastTime": spell(LB)}, ONE_GCD) if wait_for_cooldown else ONE_GCD
    bolt = cmp("OpGe" if wait_for_cooldown else "OpGt", ready_in(SS), room)
    priority.append(cast(LB, and_(bolt, keep) if keep is not None else bolt))
    # Loop A's idle second needs no action: with nothing ready the rotation looks again after the reaction time.
    return {"type": "TypeAPL", "prepullActions": [
        {"action": {"castSpell": spell(SOE)}, "doAtValue": const("-4.5s")},
        {"action": {"castSpell": spell(GOA)}, "doAtValue": const("-3s")},
        {"action": {"castSpell": spell(SEARING)}, "doAtValue": const("-1.5s")}], "priorityList": priority}


def caster_no_ss(earth_shock=True):
    """29/22 with no Stormstrike: bolts, Flame Shock kept up, Earth Shock on cooldown. Swings land only by chance."""
    priority = [{"action": {"autocastOtherCooldowns": {}}}] + totems(SEARING)
    priority.append(cast(FS, not_({"dotIsActive": spell(FS)})))
    if earth_shock:
        priority.append(cast(ES))
    priority.append(cast(LB))
    return {"type": "TypeAPL", "prepullActions": [
        {"action": {"castSpell": spell(SOE)}, "doAtValue": const("-4.5s")},
        {"action": {"castSpell": spell(GOA)}, "doAtValue": const("-3s")},
        {"action": {"castSpell": spell(SEARING)}, "doAtValue": const("-1.5s")}], "priorityList": priority}


def caster_aoe():
    """29/22 casting on a pack from melee range: Chain Lightning and Stormstrike on cooldown, Fire Nova, Flame Shock
    kept up, Lightning Bolt to fill. No waiting on the swing."""
    priority = [{"action": {"autocastOtherCooldowns": {}}}] + totems(MAGMA)
    priority += [cast(CL), cast(SS), cast(FIRE_NOVA), cast(FS, not_({"dotIsActive": spell(FS)})), cast(LB)]
    return {"type": "TypeAPL", "prepullActions": [
        {"action": {"castSpell": spell(SOE)}, "doAtValue": const("-4.5s")},
        {"action": {"castSpell": spell(GOA)}, "doAtValue": const("-3s")},
        {"action": {"castSpell": spell(MAGMA)}, "doAtValue": const("-1.5s")}], "priorityList": priority}


def ss_then_cl(earth_shock, hold, aoe=False):
    """Stormstrike on cooldown with Chain Lightning as the cast that takes its +20%, then bolts.

    earth_shock: Earth Shock on cooldown as well as Flame Shock kept up.
    hold: no bolt that would still be casting when Stormstrike comes off cooldown.
    """
    fire = MAGMA if aoe else SEARING
    after_ss = cmp("OpGt", ready_in(SS), const("6s"))
    priority = [{"action": {"autocastOtherCooldowns": {}}}] + totems(fire)
    priority += [cast(SS), cast(CL, after_ss)]
    if aoe:
        priority.append(cast(FIRE_NOVA))
    priority.append(cast(FS, not_({"dotIsActive": spell(FS)})))
    if earth_shock:
        priority.append(cast(ES))
    priority.append(cast(LB, cmp("OpGe", ready_in(SS), {"spellCastTime": spell(LB)})) if hold else cast(LB))
    return {"type": "TypeAPL", "prepullActions": [
        {"action": {"castSpell": spell(SOE)}, "doAtValue": const("-4.5s")},
        {"action": {"castSpell": spell(GOA)}, "doAtValue": const("-3s")},
        {"action": {"castSpell": spell(fire)}, "doAtValue": const("-1.5s")}], "priorityList": priority}


CLEARCASTING = {"auraIsActive": {"auraId": {"spellId": 16246}}}


def clearcast_combo(earth_shock, ss_on_cooldown):
    """Bolts until Elemental Focus gives Clearcasting, then Stormstrike into Chain Lightning, so the dear cast is the
    cheap one and takes the +20%. Stormstrike does not spend Clearcasting; the shocks would, so they wait for it to go.

    ss_on_cooldown: Stormstrike whenever it is ready as well, not only to open the combo.
    """
    cl_soon = cmp("OpLe", ready_in(CL), ONE_GCD)
    priority = [{"action": {"autocastOtherCooldowns": {}}}] + totems(SEARING)
    priority.append(cast(SS, None if ss_on_cooldown else and_(CLEARCASTING, cl_soon)))
    priority.append(cast(CL, CLEARCASTING))
    priority.append(cast(FS, and_(not_({"dotIsActive": spell(FS)}), not_(CLEARCASTING))))
    if earth_shock:
        priority.append(cast(ES, not_(CLEARCASTING)))
    priority.append(cast(LB))
    return {"type": "TypeAPL", "prepullActions": [
        {"action": {"castSpell": spell(SOE)}, "doAtValue": const("-4.5s")},
        {"action": {"castSpell": spell(GOA)}, "doAtValue": const("-3s")},
        {"action": {"castSpell": spell(SEARING)}, "doAtValue": const("-1.5s")}], "priorityList": priority}


def boss_adds(stormstrike, fire_nova, hold=False):
    """A boss with adds: Chain Lightning on cooldown, Flame Shock kept up on the boss, bolts to fill.

    stormstrike: "" for none, "cd" for on cooldown after Chain Lightning, "first" for Chain Lightning only as the
    cast after a Stormstrike. fire_nova adds Fire Nova and Magma Totem, for adds that stand in melee range.
    """
    fire = MAGMA if fire_nova else SEARING
    priority = [{"action": {"autocastOtherCooldowns": {}}}] + totems(fire)
    if stormstrike == "first":
        priority += [cast(SS), cast(CL, cmp("OpGt", ready_in(SS), const("6s")))]
    else:
        priority.append(cast(CL))
        if stormstrike == "cd":
            priority.append(cast(SS))
    if fire_nova:
        priority.append(cast(FIRE_NOVA))
    priority.append(cast(FS, not_({"dotIsActive": spell(FS)})))
    # hold: no bolt that would still be casting when Stormstrike comes up, so the pair goes every 8 s exactly:
    # Stormstrike's 8 s and Chain Lightning's cast plus 6 s end together.
    priority.append(cast(LB, cmp("OpGe", ready_in(SS), {"spellCastTime": spell(LB)})) if hold else cast(LB))
    return {"type": "TypeAPL", "prepullActions": [
        {"action": {"castSpell": spell(SOE)}, "doAtValue": const("-4.5s")},
        {"action": {"castSpell": spell(GOA)}, "doAtValue": const("-3s")},
        {"action": {"castSpell": spell(fire)}, "doAtValue": const("-1.5s")}], "priorityList": priority}


REVELATION = {"auraIsActive": {"auraId": {"spellId": 1323418}}}


def revelation_combo(aoe, hold):
    """Enchant Weapon - Revelation (the next direct spell crits) kept for Chain Lightning, after Stormstrike when
    that is ready. hold: how long a bolt waits for Chain Lightning's cooldown while Revelation is up; "0s" spends it
    on whatever is next. On one target Chain Lightning is cast only under Revelation or Clearcasting.
    """
    holding = and_(REVELATION, cmp("OpLe", ready_in(CL), const(hold)))
    priority = [{"action": {"autocastOtherCooldowns": {}}}] + totems(SEARING)
    priority.append(cast(SS))
    priority.append(cast(CL) if aoe else cast(CL, or_(REVELATION, CLEARCASTING)))
    priority.append(cast(FS, not_({"dotIsActive": spell(FS)})))
    priority.append(cast(LB, not_(holding)))
    return {"type": "TypeAPL", "prepullActions": [
        {"action": {"castSpell": spell(SOE)}, "doAtValue": const("-4.5s")},
        {"action": {"castSpell": spell(GOA)}, "doAtValue": const("-3s")},
        {"action": {"castSpell": spell(SEARING)}, "doAtValue": const("-1.5s")}], "priorityList": priority}


def melee_cl(swap, maelstrom=True):
    """Melee with every instant on a free GCD (Magma Totem, Fire Nova), and Chain Lightning hard cast on cooldown.

    swap: Main is the two-hander and Swap1 the caster weapons. The swap to Swap1 rides the instant before Chain
    Lightning; the swap back rides the first instant after it lands, and Stormstrike waits for the two-hander.
    """
    priority = [{"action": {"autocastOtherCooldowns": {}}}]
    main = ON_MAIN if swap else None

    def on_main(condition=None):
        if main is None:
            return condition
        return main if condition is None else and_(main, condition)

    if swap:
        priority.append(swap_to("Swap1", and_(ON_MAIN, GCD_JUST_STARTED, cmp("OpLe", ready_in(CL), const("1.7s")))))
        priority.append(cast(CL, SWAP1))
        # After the cast has landed (its cooldown is then at most its own length), under the next instant's GCD.
        landed = and_(cmp("OpGt", ready_in(CL), const("2s")), cmp("OpLe", ready_in(CL), const("6s")))
        priority.append(swap_to("Main", and_(SWAP1, GCD_JUST_STARTED, landed)))
    else:
        priority.append(cast(CL))
    priority += totems(MAGMA)
    if maelstrom:
        priority.append(cast(LB, cmp("OpGe", {"auraNumStacks": {"auraId": {"spellId": MAELSTROM}}}, const(5))))
    priority.append(cast(SS, on_main()))
    priority.append(cast(FIRE_NOVA))
    priority.append(cast(FS, not_({"dotIsActive": spell(FS)})))
    priority.append(cast(ES))
    return {"type": "TypeAPL", "prepullActions": [
        {"action": {"castSpell": spell(SOE)}, "doAtValue": const("-4.5s")},
        {"action": {"castSpell": spell(GOA)}, "doAtValue": const("-3s")},
        {"action": {"castSpell": spell(MAGMA)}, "doAtValue": const("-1.5s")}], "priorityList": priority}


def melee_mw_cl(aoe):
    """melee_free with Chain Lightning hard cast right after Stormstrike: with adds always, on one target only while
    Maelstrom Weapon is below 5 stacks (at 5 the instant bolt goes first)."""
    apl = build("weave", hard_casts=False, maelstrom=True, free_instants=True, aoe=aoe)
    after_ss = cmp("OpGt", ready_in(SS), const("4s"))
    cond = after_ss if aoe else and_(after_ss, cmp("OpLt", {"auraNumStacks": {"auraId": {"spellId": MAELSTROM}}}, const(5)))
    at = next(i for i, a in enumerate(apl["priorityList"]) if a["action"].get("castSpell", {}).get("spellId", {}).get("spellId") == SS)
    apl["priorityList"].insert(at + 1, cast(CL, cond))
    return apl


os.makedirs(OUT, exist_ok=True)
for name, apl in {
    "weave": build("weave"),
    "chain": build("chain"),
    "weave_maelstrom": build("weave", maelstrom=True, lava_burst=False),
    "melee_maelstrom": build("weave", hard_casts=False, maelstrom=True, lava_burst=False),
    "weave_cl": build("weave", chain_lightning=True),
    "chain_cl": build("chain", chain_lightning=True),
    "weave_maelstrom10": build("weave", maelstrom=True, lava_burst=False, spend_at=10),
    "melee_maelstrom10": build("weave", hard_casts=False, maelstrom=True, lava_burst=False, spend_at=10),
    "weave_no_es": build("weave", earth_shock=False),
    "weave_no_fs": build("weave", flame_shock=False),
    "weave_no_shocks": build("weave", flame_shock=False, earth_shock=False),
    "chain_no_es": build("chain", earth_shock=False),
    "chain_no_fs": build("chain", flame_shock=False),
    "chain_no_shocks": build("chain", flame_shock=False, earth_shock=False),
    "caster_aoe": caster_aoe(),
    "ss_cl": ss_then_cl(False, False),
    "ss_cl_hold": ss_then_cl(False, True),
    "ss_cl_es": ss_then_cl(True, False),
    "ss_cl_aoe": ss_then_cl(False, False, aoe=True),
    "cc_combo": clearcast_combo(False, False),
    "cc_combo_es": clearcast_combo(True, False),
    "cc_combo_ss_cd": clearcast_combo(True, True),
    "adds_cast": boss_adds("", False),
    "adds_ss": boss_adds("cd", False),
    "adds_ss_first": boss_adds("first", False),
    "adds_ss_first_hold": boss_adds("first", False, hold=True),
    "adds_ss_first_hold_nova": boss_adds("first", True, hold=True),
    "adds_ss_first_nova": boss_adds("first", True),
    "adds_cast_nova": boss_adds("", True),
    "adds_ss_nova": boss_adds("cd", True),
    "rev_adds_hold0": revelation_combo(True, "0s"),
    "rev_adds_hold2": revelation_combo(True, "2s"),
    "rev_adds_hold4": revelation_combo(True, "4s"),
    "rev_one_hold0": revelation_combo(False, "0s"),
    "rev_one_hold4": revelation_combo(False, "4s"),
    "caster_no_ss": caster_no_ss(),
    "caster_no_ss_no_es": caster_no_ss(False),
    "ss_loop_a": ss_loop(True, False),
    "ss_loop_b": ss_loop(False, False),
    "ss_loop_a_swap": ss_loop(True, True),
    "ss_loop_b_swap": ss_loop(False, True),
    "melee_cl_aoe": melee_cl(False),
    "melee_cl_aoe_swap": melee_cl(True),
    "mw_cl": melee_mw_cl(False),
    "mw_cl_aoe": melee_mw_cl(True),
    "melee_free": build("weave", hard_casts=False, maelstrom=True, free_instants=True),
    "melee_free_aoe": build("weave", hard_casts=False, maelstrom=True, free_instants=True, aoe=True),
    "melee_maelstrom_aoe": build("weave", hard_casts=False, maelstrom=True, aoe=True),
    "weave_cl_aoe": build("weave", chain_lightning=True, aoe=True),
    "chain_cl_aoe": build("chain", chain_lightning=True, aoe=True),
    "weave_maelstrom_cl_aoe": build("weave", maelstrom=True, chain_lightning=True, aoe=True),
}.items():
    with open(os.path.join(OUT, name + ".apl.json"), "w", newline="\n") as f:
        json.dump(apl, f, indent=2)
        f.write("\n")
    print("wrote", name)
