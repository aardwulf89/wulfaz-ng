# Q contract: unported keywords, side types and their host systems

Scope:
- everything in [Q-deferred.md](Q-deferred.md);
- every keyword in [Q-reference.md](Q-reference.md) §2 that Q1–Q4 didn't ship;
- every side effect type and targeting mode on base sides that Wulfaz lacks;
- the host systems all of these need.

One JSON entry per feature. IDs are stable: never delete an entry, change its `status` instead.

- `deps`: IDs that must be `verified:*` before this entry can be.
- `status`: `not_started` | `verified:<phase>` | `deferred:<reason>` | `closed:<reason>` | `merged:<id>`.
- `wz`: Wulfaz state on 2026-12-14 (main @ 21b4afa).
- `facts`: Slice & Dice 3.3.14 behaviour. Tags: [V] verified, [L] likely, [U] unsure. Sources: `Ref§n` = Q-reference; `O1`–`O6` = the oracle rounds of 2026-12-14 (one conversation, later rounds supersede earlier ones).
- `src`: where S&D content carries it ("base" means S&D's base game, not Wulfaz content).
- `host: free`: needs no system Wulfaz lacks, only engine work. D1 was widened on 2026-12-14 so that these ship.
- Side types are not keywords: a side has exactly one type plus a keyword list. "Pips" means the side's number; a pipless type rejects pip-needing keywords (Q4 fact 1 fit rules) [L O4].

## Corrections to existing docs (O1–O4)

1. **Dodge, redirect and undying are side types, not traits.** Q-deferred's damage-step table calls all three traits; they come from hero sides, items and a spell [V O2–O4]. Traits supply armour, the immunities, and stone, ghost, resist and death pips.
2. **Ref§12's damage order is superseded** by STEP-ORDER below (O3) [V].
   - Vulnerable comes **before** armour. This settles Ref§18 unknown 1.
   - The engine's reserved pass-throughs put armour-style before vulnerable, so they need reordering.
3. **Fled heroes return at half hp in Wulfaz, full hp in S&D.** Q-deferred's fierce row says `rosterAfterWin` would drop a fled hero. It keeps it, but the hero is missing from `combatUnits`, so it is flagged died and returns at half hp. In S&D a fled hero returns at full hp and doesn't count as died [V O2]. See HOST-FLEEHERO.
4. **Fierce isn't restricted by team.** Q3 fact 22 stands; O1's "enemies only" was retracted in O2 [V].
5. **Boned and hyper boned have a single base source each.**
   - Boned on base hero sides: only Meddler (blue), with 2 Mana 1 cantrip boned sides [V O3].
   - Hyper boned: one spell only [V O3].
6. **Back row is a per-unit passive, not a position** [V O1].
7. **Q-deferred's no-base-side list is incomplete.** It is missing:
   - rainbow, evil, minus flesh, minus era, treble, squared, group growth;
   - the named combos;
   - the halve, anti and swap variants.

   Each has a KW-* entry here.
8. **Madness is unresolved** [U]. O1 says possessed and mandatory go on the top non-magic hero *side*. O2 says *every side* of the top non-magic hero. Ref§3 says "top non-magic sides". Re-ask before building TRAIT-GRANT.
9. **Ref leans on mechanics Wulfaz lacks.** Ref §1.1, §8.1 and §13.3 assume:
   - group, self, top, bottom and untargeted targeting (HOST-TARGETMODE);
   - stun (SIDE-STUN), behind Ref§12 "stunned dice auto-lock" and Ref§13.2 "skipped if stunned";
   - resurrect (SIDE-RESURRECT).
10. **Wulfaz removes dead units at round end** (`removeDeadUnits`). S&D keeps dead heroes in the line: Ref§13.2 (the start-of-round line), and resurrect revives "the first dead allies in line order". See HOST-DEADSLOT.

## Dependency graph (edges: dep → dependent)

```
STEP-ORDER → STEP-* → SIDE-DODGE, SIDE-REDIRECT, SIDE-UNDYING, TRAIT-HPTYPE, TRAIT-IMMUNE
HOST-TARGETMODE → SIDE-GROUP, SIDE-TARGETONLY, TRAIT-ONDEATH(Tinder), TRAIT-MISC(Banshee), HOST-SPELLS, KW-POSSESSED
SIDE-STUN → TRAIT-HPPIP (Wizz, Cyclops self-stun)
HOST-DEADSLOT → SIDE-RESURRECT → KW-REBORN, HOST-POTION(Revive Potion)
HOST-TRAIT → TRAIT-* , KW-DISPEL, STEP-ABILIMM, STEP-DMGIMM, STEP-ARMOUR, STEP-MULT, STEP-POSTHIT
TRAIT-ROW → HOST-ROW → KW-RANGED ← TRAIT-ONHIT ; HOST-ROW → SIDE-HEADSHOT, KW-POSSESSED
HOST-SUMMON → SIDE-SUMMON ; HOST-SUMMON + UNIT-BONES(← TRAIT-ONDEATH) → KW-BONED → KW-INFLICTBONED, KW-HYPERBONED(← HOST-SPELLS)
HOST-GRANT → HOST-ITEMKW, HOST-MOD, TRAIT-GRANT, KW-PERMISSIVE
TRAIT-GRANT | HOST-ITEMKW → KW-POSSESSED → KW-FIERCE-ALLY ← HOST-FLEEHERO
HOST-SPELLS → HOST-SPELLKW → KW-SPELLONLY
HOST-TACTIC → KW-TACTICAL ; HOST-ITEMTIER → KW-FASHIONABLE ; HOST-POTION → KW-POTION
HOST-RANDKW → KW-RANDOM → KW-SHIFTER ← every other KW-* (except KW-SPELLONLY)
host-free (no edges in): KW-COND, KW-SEQ, KW-PIPBONUS, KW-REWRITE, KW-KVIEW, KW-AFTERUSE, KW-GROUP, KW-SELF, KW-INFLICT, KW-TARGET, KW-EFFECT, KW-USE, KW-COPY, KW-SURVIVE, KW-DEATHLINK, KW-MANACOST, SIDE-STUN, SIDE-REROLL, SIDE-RECHARGE, SIDE-DOUBLEMANA, SIDE-GIVEKW, SIDE-KILL
```

## Cut points (suggested phase order; each cut is closed under deps)

| Cut | Ships | Needs | Size |
|---|---|---|---|
| C1 | Host-free KW-* batches, split by family: C1a conditions, sequences, combos, treble; C1b pip bonuses, rewriters, keyword view; C1c after-use, self, group, inflict, target, effect, use, copy, survive, death-link, mana cost. In scope: D1 widened 2026-12-14 | — | large, parallel |
| C2 | HOST-FLEEHERO | — | trivial |
| C3 | STEP-ORDER, STEP-DODGE, STEP-REDIRECT, STEP-UNDYING, SIDE-DODGE, SIDE-REDIRECT, SIDE-UNDYING | — | medium |
| C4 | HOST-RANDKW, KW-RANDOM (activates D14), SIDE-BLANKVAR (fumbled) | — | small |
| C5 | HOST-TARGETMODE, SIDE-GROUP, SIDE-TARGETONLY | — | medium (+UI: group target preview) |
| C6 | SIDE-STUN, SIDE-REROLL, SIDE-RECHARGE, SIDE-DOUBLEMANA, SIDE-GIVEKW, SIDE-KILL | — | medium, parallel |
| C7 | HOST-DEADSLOT, SIDE-RESURRECT, KW-REBORN | — | medium |
| C8 | HOST-TRAIT, TRAIT-HPTYPE, TRAIT-IMMUNE, TRAIT-TURN, TRAIT-ONHIT, TRAIT-ONDEATH, TRAIT-OTHERDEATH, TRAIT-HPPIP, remaining STEP-*, KW-DISPEL | C3, C5, C6 | large |
| C9 | TRAIT-ROW, HOST-ROW, KW-RANGED, SIDE-HEADSHOT | C8 | medium (+UI: back row) |
| C10 | HOST-SUMMON, SIDE-SUMMON, UNIT-BONES, KW-BONED, KW-INFLICTBONED | C8 | medium |
| C11 | HOST-GRANT, HOST-ITEMKW, TRAIT-GRANT, KW-PERMISSIVE, KW-POSSESSED, KW-FIERCE-ALLY | C2, C5, C8, C9 | large |
| C12 | HOST-SPELLS, HOST-SPELLKW, KW-SPELLONLY, KW-HYPERBONED | C5, C10 | large |
| C13 | HOST-MOD, HOST-TACTIC, KW-TACTICAL, HOST-ITEMTIER, KW-FASHIONABLE, HOST-POTION, KW-POTION, TRAIT-MISC | C7, C11 | large, splittable |
| C14 | KW-SHIFTER | all | small, last |

- C1 through C7 don't depend on each other.
- C8 (traits) is the main gate. C11 (the shared keyword-grant pipeline) is the second.
- Monster content that needs a gate:
  - group damage (stomp, sprays…) needs C5;
  - summon needs C10;
  - The Hand's kill needs C6;
  - Wizz and Cyclops need C6 and C8.

## Wulfaz baseline

```json
{
  "has": ["side types damage, shield, heal, mana, blank (entity.DieType); single-target or self/untargeted only, no group/all/top/bottom modes",
          "items: set_side/add_pips/max_hp, positions top left middle right rightmost bottom all, match blank|damage|shield|heal, no keyword grants (internal/template/item.go)",
          "item bag (model.ItemLocBag)", "mana + one spell Burst (spec K)", "level-up lines with Level int (template.UnitLine)",
          "enemy column height budget template.ColumnHeight=10, combat_width attribute, no queue", "inflicted keywords per turn (Q4)",
          "statuses with first-tick skip rules (Q4)", "seeded-random rule D14, no consumer", "history, cantrip, statuses, upkeep, projection (Q2–Q4)"],
  "lacks": ["traits/passives (entity/pilot.go: POST-MVP)", "back row", "summons/reinforcements", "group targeting modes",
            "side types: stun, dodge, redirect, undying, headshot, kill, summon, resurrect, reroll, recharge, double mana, give-keyword, target-only",
            "dead units kept in the line (removeDeadUnits at round end)",
            "keyword grants from any source but inflicts", "multiple spells, spell keywords", "modifiers (curses/blessings/tweaks)",
            "tactics", "item tiers", "potions"]
}
```

## STEP: per-hit damage chain (O3, all [V] unless marked)

```json
[
  {"id":"STEP-ORDER","deps":[],"status":"not_started","facts":["Order: ability-immunity → dodge → redirect → damage immunity → shields → vulnerable → armour → other taken-multipliers → resist pips → stone pips → undying (leave at 1) → hp loss → on-hit passives, trigger pips, ghost pips, death pips","If shields absorb all, steps after shields do nothing (vulnerable adds 0)","Redirect restarts the chain on the user from ability-immunity; the original target's shields and vulnerable don't apply; never loops back"],"cut":"Reorder the reserved pass-throughs (armour after vulnerable); no behaviour change until filled"},
  {"id":"STEP-ABILIMM","deps":["STEP-ORDER","HOST-TRAIT"],"status":"not_started","facts":["Blocks spells only, on a target immune to abilities","src: Thorn"]},
  {"id":"STEP-DODGE","deps":["STEP-ORDER"],"status":"not_started","facts":["Cancels hostile or damaging effects"],"cut":"Filled by SIDE-DODGE"},
  {"id":"STEP-REDIRECT","deps":["STEP-ORDER"],"status":"not_started","facts":["Before damage immunity: the original target's immunity doesn't stop the move; the user's immunity applies"],"cut":"Filled by SIDE-REDIRECT"},
  {"id":"STEP-DMGIMM","deps":["STEP-ORDER","HOST-TRAIT"],"status":"not_started","facts":["Cancels all damage; ghost-pip immunity lives here"]},
  {"id":"STEP-SHIELD","deps":[],"status":"verified:Q2"},
  {"id":"STEP-VULN","deps":[],"status":"verified:Q4","facts":["Before armour and stone; stone caps the boosted damage"]},
  {"id":"STEP-ARMOUR","deps":["STEP-ORDER","HOST-TRAIT"],"status":"not_started","facts":["src: Gnoll armour 1"]},
  {"id":"STEP-MULT","deps":["STEP-ORDER","HOST-TRAIT"],"status":"not_started","facts":["e.g. 'double damage taken'; base users not itemised [U]"]},
  {"id":"STEP-RESIST","deps":["STEP-ORDER","TRAIT-HPTYPE"],"status":"not_started"},
  {"id":"STEP-STONE","deps":["STEP-ORDER","TRAIT-HPTYPE"],"status":"not_started"},
  {"id":"STEP-UNDYING","deps":["STEP-ORDER"],"status":"not_started","facts":["Damage that would kill leaves 1 hp; overrides death pips","Ref§12 'survive at 1' is the same mechanism; no separate source [L O2]"],"cut":"Filled by SIDE-UNDYING; also TRAIT-HPTYPE forever young"},
  {"id":"STEP-POSTHIT","deps":["STEP-ORDER","HOST-TRAIT"],"status":"not_started","facts":["After hp loss: on-hit passives, trigger pips, ghost pips, death pips; before the death check","Ghost vs other triggers on the same hit: order [U]"]},
  {"id":"STEP-HEALIMM","deps":["TRAIT-IMMUNE"],"status":"not_started","facts":["Heal-immune ignores heal and regen (Ref§12)"]},
  {"id":"STEP-POISONIMM","deps":["TRAIT-IMMUNE"],"status":"not_started","facts":["Poison-immune target gets a message instead of stacks (Ref§8.2)"]},
  {"id":"STEP-OVERHEAL","deps":["TRAIT-IMMUNE"],"status":"not_started"}
]
```

## SIDE: side effect types and targeting modes (O4 unless marked)

```json
[
  {"id":"HOST-TARGETMODE","deps":[],"status":"not_started","wz":"single target, self, untargeted (mana) only","facts":[
    "Group is a targeting mode, not a keyword [V]: all living units of the target team; hostile group on heroes hits those alive at turn start; friendly group hits all allies",
    "all: every hero and monster (plague, burning-flail style) [V]",
    "top, bottom, middle, top-and-bottom: fixed positions [V]; ignore the back-row rule (O1)",
    "Cleave can't sit on group sides (needs a single target) [V]",
    "Group, self, top, bottom, untargeted resolve at once on their set (Ref§1.1); monsters pick no target for them (Ref§13.3)",
    "Possessed group damage on friends also reaches dead heroes, harmlessly (Ref§8.3)"],
   "cut":"Also the UI preview of a group hit and of the incoming damage from a group monster attack"},
  {"id":"SIDE-GROUP","deps":["HOST-TARGETMODE"],"status":"not_started","facts":["Group damage: 4 hero sides; monsters: stomp, bat swarm, rock spray, spike spray, flame, chill, deafen [V]","Group shield: 2 hero sides + a cantrip version; group heal: 2 hero sides [V]"]},
  {"id":"SIDE-TARGETONLY","deps":["HOST-TARGETMODE"],"status":"not_started","facts":["A side that only picks a target and delivers its keyword (poison, damage, shield, cleanse); pips = that keyword's value [V]","Variants ally, enemy, any, self, all [V]; one green hero (which one [U])"],"host":"free once HOST-TARGETMODE ships"},

  {"id":"SIDE-DODGE","deps":["STEP-DODGE"],"status":"not_started","facts":["Self, pipless, lasts the round (covers the following enemy turn) [V]","Blocks damage, hostile enemy effects and self pain; not end-of-turn poison [V]","Checked before redirect and shields [V]","src: ~13 hero sides (mostly orange; some green, red, blue), 1 cantrip dodge; items Cloak (middle), Ethereal Cloak (all), one more (left); no monster dodges [L]","Keywords: pipless rules; no single-target or enemy-only keywords on a self side [L]"]},
  {"id":"SIDE-REDIRECT","deps":["STEP-REDIRECT"],"status":"not_started","facts":["One ally; until round end, hits aimed at that ally land on the user, debuffs included [V]","Pips = self shield the user gains (built in), not damage [V]","The redirected hit re-runs on the user (STEP-ORDER) [V]","src: Squire, Monk, Stoic, ~6 sides; item Red Flag: pipless version with cleave [V]"]},
  {"id":"SIDE-UNDYING","deps":["STEP-UNDYING"],"status":"not_started","facts":["One ally, pipless, until round end; lethal damage leaves 1 hp [V]","src: 4 heroes 1 side each (Granite, Wallop, Pilgrim, Valkyrie); items Pentagram (first 5 turns), Determination (first turn); spell Touch; 3 curses/tweaks give it to monsters [V O2]","Pip-needing keywords excluded; full fit list [U]"]},
  {"id":"SIDE-STUN","deps":[],"status":"not_started","host":"free","facts":[
    "Single enemy target, pipless; target hp must be ≤ the user's current hp [V]; frozen at action start or live [U]",
    "Wand of Stun item and one generated side: no hp restriction, single use [V]",
    "Stunned monster: its queued action does nothing; a hero's stun cancels the telegraphed action [V]; an inert action isn't run, used or recorded (Ref§20)",
    "Stunned hero: die auto-locks, unusable that turn, keeps its roll [V/L]; no base monster or passive stuns heroes [L]",
    "Lasts one round; a monster's stun on a hero skips the first tick (Q4 timing rule); a hero's stun on a monster covers its next action, ends that turn's upkeep [L]",
    "src: ~6 heroes (green, yellow, grey), 1–2 sides each; no monster stun side [V]",
    "Keywords [L]: no pip-needing (growth, pain, mana gain, poison, weaken, vulnerable, fierce, self shield, pip bonuses); allowed: cantrip, single use, death, exert, stasis, sticky, cleave"],
   "cut":"A new status on the Q4 timer model, plus a guard in enemy resolution and in dice use"},
  {"id":"SIDE-REROLL","deps":[],"status":"not_started","host":"free","facts":["Pips = rerolls added to the shared pool at once; all base reroll sides are cantrips that fire at roll time [V]","src: 6 hero sides; items give it on 5 sides [V]","Kept out of content: growth with a reroll cantrip (Ref§14)"]},
  {"id":"SIDE-RECHARGE","deps":[],"status":"not_started","host":"free","facts":["Targets an ally whose die is used; makes it usable again; pipless [V]","src: 4 hero sides + items [V]","Forbidden with cleave (Ref§14)","Resets a multi-use die's use count, like rampage and rescue (Q3 fact 10) [V partner 2026-12-14]"]},
  {"id":"SIDE-DOUBLEMANA","deps":[],"status":"not_started","host":"free","facts":["Doubles current mana; 1 hero [V]"]},
  {"id":"SIDE-GIVEKW","deps":[],"status":"not_started","host":"free","facts":["Pipless; adds a keyword (self shield, poison…) to the target's sides for a turn [L]","src: ~5 hero sides, items [L]"],"cut":"Reuses the Q4 inflicted-keyword layer, friendly direction"},
  {"id":"SIDE-KILL","deps":[],"status":"not_started","host":"free","facts":["Non-ranged pipped kill: no base hero uses it [V]","The Hand (monster): pipless kill of the topmost hero [V]","Kill can't take cleave or recharge-style keywords (Ref§14)"]},
  {"id":"SIDE-HEADSHOT","deps":["HOST-ROW","SIDE-KILL"],"status":"not_started","facts":["Ranged kill of one target with hp ≤ pips; ranged built in [V]","src: Trapper 4, Sharpshot 6 [V O2]"]},
  {"id":"SIDE-SUMMON","deps":["HOST-SUMMON"],"status":"not_started","facts":["Monster side; pips = number summoned; no target [V]","~20 monster types; hatch/grow variants (Caw Egg, Seed, Dragon Egg) carry death [V]","Cantrip can't sit on it [V]"]},
  {"id":"SIDE-HEROSUMMON","deps":[],"status":"closed:no_base_user","facts":["Engine supports it: summoned heroes join with die already used, cap 20 living heroes; no base hero side [L]; cantrip excluded (Ref§10)","A 'generic summon' placeholder side does nothing [L]"]},
  {"id":"HOST-DEADSLOT","deps":[],"status":"not_started","wz":"removeDeadUnits drops dead units at round end","facts":["Dead heroes keep their line slot (Ref§13.2, §20); resurrect revives in line order"],"cut":"Keep dead allies in the line (or an ordered dead list) for the fight"},
  {"id":"SIDE-RESURRECT","deps":["HOST-DEADSLOT"],"status":"not_started","facts":["No target; pips = dead allies revived, first in line order; cap 20 living heroes [V]","Returns at full hp, in its own slot; buffs cleared except persistent [V]","Revived hero: die marked used that turn; revived monster skips its next turn (Ref§13.2: one-turn no-action buff) [V]","Pays the wild tactic token (Ref§1.4); cantrip can't sit on it [V]","src: 5 hero sides + 1 with mana gain; item Revive Potion [V]"]},
  {"id":"SIDE-BLANKVAR","deps":[],"status":"not_started","facts":["Blank variants (exerted, fumbled, stasis, sticky, others): blank with no effect, differ only in side behaviour [V]","wz: exerted and petrified blanks verified in Q4; fumbled arrives with KW-RANDOM; stasis/sticky blanks: Q2 keywords on a blank [U fit]"]}
]
```

## HOST: other systems

```json
[
  {"id":"HOST-FLEEHERO","deps":[],"status":"not_started","wz":"rosterAfterWin (internal/tea/run.go) flags a unit missing from combatUnits as died → half hp","facts":["Fled hero: dead for the rest of the fight, not counted as died, returns next fight at full hp [V O2]","Died hero returns at max(1, floor(max/2)) [V O2] (matches startingHP)","No base route makes a hero flee: needs fierce with possessed (Madness, Monster Grin) or a friendly fierce side [L O2]","Nothing loses a hero for the run [L O2]"],"cut":"Carry a fled flag out of combat; startingHP(died=false) for fled"},

  {"id":"HOST-TRAIT","deps":[],"status":"not_started","wz":"none; entity/pilot.go marks Traits POST-MVP; D18 removed core.Trigger/Ability","facts":["Per-unit passive list; hooks below (TRAIT-*)"],"cut":"Traits declared in unit KDL, closed Go set, unknown = load error (D8 shape)"},
  {"id":"TRAIT-ONHIT","deps":["HOST-TRAIT","STEP-POSTHIT"],"status":"not_started","facts":["Damage back: Imp 1, Spiker 2, Thorn 5, hero Spine 1; Basilisk petrifies the attacker; Hexia mirrors the hit [V O1]","Fires for die-side or simple non-ranged damage; ranged skips it; spells don't trigger it [L]; tactics [U]"]},
  {"id":"TRAIT-ONDEATH","deps":["HOST-TRAIT","HOST-TARGETMODE"],"status":"not_started","facts":["Bones 1 and Barrel 5 to adjacent allied units; hero Tinder 1 to a group [V O1]","Not on flee (Ref§14)"]},
  {"id":"TRAIT-OTHERDEATH","deps":["HOST-TRAIT"],"status":"not_started","facts":["Rotten (plague), Zombie (rotten 4) [U O1]","cowardly and flee-if-only-remain fire on a flee too; effect-on-another's-death skips fled units (Ref§14)"]},
  {"id":"TRAIT-TURN","deps":["HOST-TRAIT"],"status":"not_started","facts":["Regen: Troll 1, Troll King 2; chip: Basalt; Carrier starts poisoned 2 [O1, mixed V/U]"]},
  {"id":"TRAIT-HPPIP","deps":["HOST-TRAIT","STEP-POSTHIT","SIDE-STUN"],"status":"not_started","facts":["Marks on the hp bar counted from the bottom; pip k is lost when hp ≤ k [V O2]","Each fires once, when the lowest hp so far first crosses it; healing doesn't re-arm; one hit crossing several fires each [V]","Fires right after damage, before the death check [V]","~12 monsters: mana (Wisp, Fountain, Baron), self buff (Ogre), hex damage (Chomp, Magrat, Gytha, Agnes), summon (Slimer, Slime Queen, Lich), kill top unit (Tarantus), self-stun [L O1]","Self-stun: Wizz at hp ≤ 3, Cyclops at hp ≤ half, first time each; on the player's turn it cancels that monster's coming action [V/L O4]","No base hero has trigger pips [L O2]"]},
  {"id":"TRAIT-HPTYPE","deps":["HOST-TRAIT","STEP-ORDER"],"status":"not_started","facts":[
    "stone pips: a hit is capped to stop on the next stone pip; on a stone pip, 1 hp per hit; healing doesn't restore removed stone pips [V O2]; Grave, Slate, Boar, Chest, Sarcophagus, Quartz, hero Granite",
    "ghost pips: when lost, immune to all damage incl. poison for one turn [V O2]; Shade, Ghost, Inevitable, hero Presence",
    "resist pips: stone's cap, but dice-only or spell-only damage passes [V O2]; Demon",
    "death pips: kill when a hit leaves hp exactly there; skipping past to >0 doesn't; undying overrides; Quartz at 2 only [V O3]",
    "Hydra dies after 5 hits; Housecat forever young; Chest/Sarcophagus flee instead of dying [O1]"]},
  {"id":"TRAIT-IMMUNE","deps":["HOST-TRAIT"],"status":"not_started","facts":["Hooks exist: heal immunity, poison immunity, overheal, keep shields; no base monster user found [U O1]","Thorn: immune to abilities (spells)"],"cut":"Ship only with content that uses it, or close as no_base_user"},
  {"id":"TRAIT-ROW","deps":["HOST-TRAIT"],"status":"not_started","facts":["Back row = per-unit passive; static on Archer, Sniper, Wizz, Lich [V O1]","Caw gains it for one turn after first taking damage each turn [V]; curses Flighty, Barricade give it to damaged enemies [V]","No base hero in back row [L]"],"cut":"A static template flag is observably equal for the 4 static units; Caw and the curses need the trait"},
  {"id":"TRAIT-GRANT","deps":["HOST-TRAIT","HOST-GRANT"],"status":"not_started","facts":["Madness: possessed + mandatory on the top non-magic hero (side vs all sides: [U], Correction 8)","Bramble: single use on hero sides [V O1]","Warchief, The Hand: +1 pip to heroes' sides [V O1] (team looks odd: re-ask)","Jumble: fluctuate; Dice: lucky; on every side where legal (green heroes) [V O2]","era on every side of one monster (Ref§3)"]},
  {"id":"TRAIT-MISC","deps":["HOST-TRAIT","HOST-TARGETMODE"],"status":"not_started","facts":["Banshee: group damage 1 after use; Robot: 2 item slots; Twin/Tw1n copy items; Berserker dying shout; Coffin/Tainted/Vessel add draft choices [O1]"]},

  {"id":"HOST-ROW","deps":["TRAIT-ROW"],"status":"not_started","facts":["Non-ranged single-target can't pick a back-row unit while any same-team front unit lives; group, fixed-position and untargeted effects ignore it [V O1]","eliminate/heavy pools are front-only unless ranged [V O1,O2]","Deaths never move units back; when no front unit lives, back-row units are normal targets [V]","Cleave neighbours skip the back-row rule (Ref§8.3); possessed applies it to the new team (Ref§8.3)"],"cut":"Also UI: show the back row in the enemy column"},

  {"id":"HOST-SUMMON","deps":[],"status":"not_started","wz":"ColumnHeight=10 validated per encounter, no queue","facts":[
    "Capacity 165; small 16, regular 24, big 30, huge 64; dead and fled free space [V O1]; read fresh each check; only Horde ×1.5 and Double Monsters ×2 change it, both run-level [V/L O3]",
    "Fight start: enter in order while each fits; the first misfit stops the line [V]",
    "Space opens: only the queue head is tried, enters at the top of the line; a big head blocks smaller ones [V]",
    "Summon side: placed directly below the summoner, else to the end of the queue [V]; a queued summon can enter later in the same fight, at the top [V O2]",
    "Summoned: no die until the next enemy roll (Ref§13.4); entering triggers start-of-fight effects [L]; surrender clears the queue [V]",
    "Monster summoners (~20) [L]: sides Wisp, Grave, Chest, Wizz, Demon, Agnes, Alpha, Baron, Basalt, Bell, Hexia, Lich, Rotten, Sarcophagus, Tarantus, The Hand; hp pips Slimer, Slime Queen, Lich"],
   "cut":"A height budget matches fits-or-queues [L O3]; adopting 165/16/24/30/64 is a content choice"},
  {"id":"UNIT-BONES","deps":["TRAIT-ONDEATH"],"status":"not_started","facts":["max hp 4; sides damage 4,4,4,4,3,3, no keywords; on death 1 damage to each adjacent allied monster; small (16) [V Ref§20,O2]"]},

  {"id":"HOST-GRANT","deps":[],"status":"not_started","wz":"Q4 inflicts add keywords per turn; items have no keyword grants","facts":[
    "Selectors used by base content: top, left, middle, right, rightmost, bottom, left two, right two, right three, right five, middle two, middle four, middle row, middle column, wings (top+bottom), all [V O1]; most common: left 51, middle 40, wings 29, rightmost 28, left two 24, right two 22",
    "Predicate selectors (modifiers): odd pips, exactly 3 pips, damage sides, highest, lowest, blank, top non-magic, heroes at low hp, from turn 3 [V O1]",
    "Fit, dedup and priority insertion per Ref§4.1, §15; a non-fitting grant is dropped silently; stasis blocks later changes"],
   "cut":"One pipeline shared by items, modifiers, traits, inflicts and SIDE-GIVEKW"},
  {"id":"HOST-ITEMKW","deps":["HOST-GRANT"],"status":"not_started","facts":["~470 items: ~35% add keywords, ~28% replace a side, ~17% flat pips, ~7% max hp, ~6% spells/tactics [L O1]","e.g. Fletching left ranged; Shuriken right two ranged+chain; Gizmo right two shifter; Lion left two fierce; Clef left two treble; Economancy squared; Botany group growth; Monster Grin top+bottom possessed","Items that set new side types (Cloak dodge, Wand of Stun, Red Flag redirect, reroll sides) need the SIDE-* entry, not this one"]},
  {"id":"HOST-ITEMTIER","deps":[],"status":"not_started","wz":"spec G non-goal: item tiers","facts":["fashionable counts total tier of equipped items (Ref§6)"]},
  {"id":"HOST-POTION","deps":["SIDE-RESURRECT"],"status":"not_started","facts":["potion keyword discards the topmost potion item; none held → 'fraud' message, nothing else (Ref§9)","Revive Potion carries resurrect [V O4]"]},
  {"id":"HOST-MOD","deps":["HOST-GRANT"],"status":"not_started","facts":[
    "Run-level modifiers picked between fights [L O3]",
    "Curses: odd-pip single use; 3-pip pain; Wanded (left two single use); Sticky Fingers (wings sticky); Heavy Weapons (damage heavy); Highest Pain; Lowest Exert; blank sticky/stasis; Left Sticky; low-hp heroes pain; turn ≥3 death; Hefty (top monster side heavy); Horde; Double Monsters; Flighty, Barricade (back row) [V O1]",
    "Blessings: Pipe Dream (middle two sprint); Me First (all first); Middle Shield (middle self shield); monster: Left Pain, Right Pain, MidDeath [V O1]",
    "Tweaks: Loan (all hero pain); Huge Plague (huge monsters poison+pain); Fingers Crossed (right critical+fumble); Threesy Street (rightmost threesy); High Roller (top lucky +2); middle two rampage; Archer/Sniper ranged; Insidious Whispers enduring [V O1,O2]",
    "Some monsters start vulnerable via a blessing (Ref§3); 3 curses/tweaks grant undying to monsters [O2]"]},
  {"id":"HOST-SPELLS","deps":["HOST-TARGETMODE"],"status":"not_started","wz":"Burst only (spec K)","facts":["Spells are hero traits on ~43 heroes (21 red, 22 blue, a few grey/orange) [V O2]","~46 hero spells + ~25 library, 71 distinct titles; items carry ~25 [L]","Same effect/keyword engine, a subset of keywords allowed; no meta keywords (copycat, echo…) [V O1]; many are area (group) effects","Mana: shared pool, starts 3, cap 3 by default [V O1]","Spells aren't dice uses: no history (Q3 fact 8); don't trigger on-hit [L]"]},
  {"id":"HOST-SPELLKW","deps":["HOST-SPELLS"],"status":"not_started","facts":["Hero-spell counts: cooldown 9, single cast 8, deplete 4, future 2, spell rescue 1, channel 0 (1 library spell, 1 item) [V O2]","future fires before the turn-start shield clear (Q5 quirk)"]},
  {"id":"HOST-TACTIC","deps":[],"status":"not_started","facts":["Ref§1.4 payment rules; wild token paid by a resurrect side","Sources: ~9 hero types (mostly yellow, grey) and some items [V O1]; other routes (level-up) [U]","Tactics count for fizz"]},
  {"id":"HOST-RANDKW","deps":[],"status":"not_started","wz":"D14 rule, no consumer","facts":["Seeded by level, turn, modifiers, party, side position; reroll and undo stable (Ref§7)"]}
]
```

## KW: keywords

```json
[
  {"id":"KW-RANGED","deps":["HOST-ROW","TRAIT-ONHIT"],"status":"not_started","facts":["Reach back row; skip the target's on-hit passives; dodge and redirect still apply [V O1]","Fits only enemy-targeting effects [V O2]","No back-row enemy → nothing observable [V O2]","src heroes: Thief, Lost, Ranger (5 sides), Trapper, Assassin, Sharpshot, Venom, Robot [V/L O2]; items Fletching, Shuriken; tweak Archer/Sniper; built into SIDE-HEADSHOT"]},
  {"id":"KW-BONED","deps":["HOST-SUMMON","UNIT-BONES"],"status":"not_started","facts":["Summons 1 enemy bones; no summoner, so first in the monster line; no fit → queue [V O3]","src: Meddler 2× Mana 1 cantrip boned [V O3] (die positions [U]); fires at roll time, bones acts next round [L]"]},
  {"id":"KW-HYPERBONED","deps":["KW-BONED","HOST-SPELLS"],"status":"not_started","facts":["Summons pips bones; only source: one spell (area damage 2, cooldown) [V O3]"]},
  {"id":"KW-INFLICTBONED","deps":["KW-BONED"],"status":"not_started","facts":["No base source [L O2]"]},
  {"id":"KW-POSSESSED","deps":["HOST-ROW","HOST-TARGETMODE","HOST-FLEEHERO"],"status":"not_started","facts":["Flips team; the new team's restrictions apply; group damage on friends reaches dead heroes harmlessly (Ref§8.3)","src: Madness trait (with mandatory), item Monster Grin (top+bottom) [V O2]"],"cut":"Reachable only via TRAIT-GRANT or HOST-ITEMKW"},
  {"id":"KW-FIERCE-ALLY","deps":["HOST-FLEEHERO","KW-POSSESSED"],"status":"not_started","facts":["Fierce on an ally-hitting effect flees the ally at hp ≤ pips [V O2]; base route only via possessed [L]; no base fierce side targets allies [V]"]},
  {"id":"KW-DISPEL","deps":["HOST-TRAIT"],"status":"not_started","facts":["Removes innate traits for the fight, before the base effect; no traits = no-op (Ref§8.2)","src: spells; side definition unused by base units [O2]"]},
  {"id":"KW-TACTICAL","deps":["HOST-TACTIC"],"status":"not_started"},
  {"id":"KW-REBORN","deps":["SIDE-RESURRECT"],"status":"not_started","facts":["x2 if the user died at least once this fight; a resurrected unit still counts [L O4]; src items [O2]"]},
  {"id":"KW-FASHIONABLE","deps":["HOST-ITEMTIER"],"status":"not_started","facts":["No base content [L O2]"]},
  {"id":"KW-POTION","deps":["HOST-POTION"],"status":"not_started","facts":["src items [O2]"]},
  {"id":"KW-PERMISSIVE","deps":["HOST-GRANT"],"status":"not_started","facts":["Any keyword may be added; src items [O2]"]},
  {"id":"KW-SPELLONLY","deps":["HOST-SPELLKW"],"status":"not_started","keywords":["single cast","cooldown","deplete","channel","spell rescue","future"]},
  {"id":"KW-RANDOM","deps":["HOST-RANDKW"],"status":"not_started","keywords":["lucky","critical","fumble","fluctuate"],"facts":["src: lucky Dice trait + High Roller; critical + fumble Fingers Crossed; fumble items; fluctuate Jumble trait [O2]","fumble makes a fumbled blank (SIDE-BLANKVAR)","fluctuate's random-side pool [U]"]},
  {"id":"KW-SHIFTER","deps":["*every KW-* except KW-SPELLONLY*","HOST-RANDKW"],"status":"not_started","facts":["Each turn after the first: up to 20 uniform picks from the whole list (variants and combos included, spell-only excluded); first that fits is added [V Ref§20,O1]","No subset version [V]; src: Agent 2× damage 3, item Gizmo right two [V O1]","The fit check covers every side type, so SIDE-* types change which picks fit"]},

  {"id":"KW-COND","deps":[],"status":"not_started","host":"free","keywords":["armoured","wham","terminal","century","serrated","tall","underdog","overdog","dog","hyena","patient","first","sixth","duel","ego","moxie","bully","squish","uppercut","sloth"],"facts":["Ref§5.1","patient: turn ≥ 2 and the unit used no die in the previous round; always false on turn 1; cantrips and multi-use repeats count as uses [V O6]; monsters can read it and count as unused on turn ≥ 2, since the window is bounded by hero end-of-turn markers [L O6]","serrated: per target; holds if the target has no shield now and absorbed no damage this turn, from any source; reset each turn [V O6]","No base content: uppercut, squish, armoured, moxie, bully, hyena, sloth [L O2]; others item-sourced; first from Me First"]},
  {"id":"KW-SEQ","deps":[],"status":"not_started","host":"free","keywords":["step","run","sprint","quin","sept"],"facts":["Ref§5.2; step, run: no base content; sprint: Pipe Dream; quin, sept: items [O2]"]},
  {"id":"KW-COMBO","deps":["KW-COND","KW-SEQ"],"status":"not_started","host":"free","keywords":["engine","underocus","priswish","paxin","engarged","cruesh","pristeel","deathlust","trill","duegue","halve engage","halve deathwish","halve duel","anti engage","anti pristine","anti dog","anti deathwish","anti pair","swap deathwish","swap cruel","swap engage","swap terminal"],"facts":["Ref§5.3, §4.1 halve arithmetic, Q8","No base source except swap terminal (Relic item, tier 3, no side restriction) [V O5]; no automatic merge of parent keywords into a combo [L O5]"]},
  {"id":"KW-TREBLE","deps":["KW-COND","KW-SEQ","KW-COMBO"],"status":"not_started","host":"free","facts":["Ref§4.1, E5, Q7; src item Clef (left two)"]},
  {"id":"KW-PIPBONUS","deps":[],"status":"not_started","host":"free","keywords":["fizz","skill","flesh","minus flesh","minus era","rainbow","hoard","acidic","vigil","flurry","affected","buffed","equipped","rite"],"facts":["Ref§6; frozen at action start","skill = hero tier (base 1–3, +1 per level-up), 0 on monsters [V O2]; wz UnitLine.Level","hoard: wz has a bag","fizz counts spells+tactics; counting spells alone is parity while no tactics exist","rite: + living not-yet-used allies other than the user [V]; locked-but-unused and stunned count [L]; after use every other living hero is marked used, with no after-use keywords and no history [V O6]","QUIRK (port, record loudly in Ref§17): on a monster, rite counts unused monsters, but marks living heroes used [V O6]","flurry: only the user's own dice used earlier this turn, multi-use repeats included [V O6]","buffed: one per status entry (per stack), e.g. poison, regen, stun, dodge, undying, growth, exerted, inflicted, max-hp change; shields don't count [V O6]","affected: all active effects on the unit: own traits, modifier-linked, item effects, every buff and its linked effects; duplicate singular effects counted once [V O6]","No base content: fashionable, equipped, buffed, affected, flurry, minus flesh, minus era [V O5]","rainbow: Prism item, middle side [V O5]"]},
  {"id":"KW-REWRITE","deps":[],"status":"not_started","host":"free","keywords":["rev diff","doub diff"],"facts":["Ref§7; no base content [L O2]"]},
  {"id":"KW-KVIEW","deps":[],"status":"not_started","host":"free","keywords":["fault","plus","doubled","squared","onesie","threesy","zeroed"],"facts":["Ref§4.2","fault: other keywords read −1 (a setter, in keyword order) [V]; heal −1 does nothing [V]; poison −1 merges, −1 stack, and with no poison leaves net negative that acts like regen [L]; shield −1 removes 1, with no floor found [U] — OPEN for the plan writer [O6]","src: squared Economancy, threesy one spell + Threesy Street, zeroed items; fault, plus, doubled, onesie none [O2]"]},
  {"id":"KW-AFTERUSE","deps":[],"status":"not_started","host":"free","keywords":["lead","double growth","hyper growth","undergrowth"],"facts":["Ref§9; lead Sceptre, undergrowth Wild Seeds; double/hyper growth none [O2]","lead: after use, every other living ally gets a one-round buff: their sides of the same effect type +this side's final pips; used dice gain nothing; leads stack [V O6]","undergrowth opposite: top↔bottom, left↔right, middle↔rightmost [V O6]"]},
  {"id":"KW-GROUP","deps":[],"status":"not_started","host":"free","keywords":["group growth","group decay","group single use","group exert","group groooooowth"],"facts":["Ref§9; group growth item Botany; the rest none [O2]","Unrelated to the group targeting mode (HOST-TARGETMODE)"]},
  {"id":"KW-SELF","deps":[],"status":"not_started","host":"free","keywords":["self repel","self petrify","self poison","self regen","self vulnerable"],"facts":["None in base content [L O2]","Amount = keyword-view pips (after fault etc.); applied to the user right after the die is marked used, before other self effects (self shield, mana, bones) and before targets [V O6]","self repel: N damage to every enemy queued to attack the user [V O6]"]},
  {"id":"KW-INFLICT","deps":[],"status":"not_started","host":"free","keywords":["inflict nothing","inflict inflict nothing","inflict inflict death","inflict self shield"],"facts":["inflict-inflict nothing/death: one item each; others none [O2]"]},
  {"id":"KW-TARGET","deps":[],"status":"not_started","host":"free","keywords":["generous","scared","picky"],"facts":["Ref§8.3; picky items; scared none [V O5]; generous: the Backstab side, via items Backstab (forced equip) and Sleeper Agent [V O5]"]},
  {"id":"KW-EFFECT","deps":[],"status":"not_started","host":"free","keywords":["hypnotise","wither","share","annul"],"facts":["Ref§8.2; none in base content [L O2]","share, annul, hypnotise: one-round buffs on either team; monster→hero skips the first tick; hero→monster lasts through its coming action [V O6]","wither: −pips max hp for the fight, adds up [V]","share: all the user's keywords except share; stacks as a union [V]","annul: strips keywords when its buff applies in side-calculation order; later-added keywords survive [L]","hypnotise: damage sides to 0 for the round, so a monster's queued damage does nothing [V]","None are cleansable [V O6]"]},
  {"id":"KW-USE","deps":[],"status":"not_started","host":"free","keywords":["hyper use","unusable","nothing"],"facts":["Ref§10; hyper use: Taboo item; nothing: Paper item (left); unusable none [V O5]","unusable blocks manual use only; cantrips fire [V]; a monster's unusable side likely still acts [L O6] — OPEN for the plan writer"]},
  {"id":"KW-COPY","deps":[],"status":"not_started","host":"free","keywords":["dejavu","spy","resonate"],"facts":["Ref§10; resonate Bronze Bell, spy items, dejavu none [O2]","dejavu: union of keywords from every die the unit used in the previous hero round (cantrips and repeats included); none last round or turn 1 → adds nothing [V O6]","spy: first enemy in line order, skipping dead or stunned, with any queued attack; none → nothing [V]; on a monster side [U] — OPEN for the plan writer [O6]","resonate: becomes the previous used die's whole side (type, keywords), then restores its own pips and keeps resonate; blank previous → blank; no previous → unchanged; its own enduring/dogma/resilient apply [V O6]; every SIDE-* type is a possible result"]},
  {"id":"KW-SURVIVE","deps":[],"status":"not_started","host":"free","keywords":["enduring","dogma","resilient"],"facts":["When a side is replaced: keeps keywords / all but pips / pips (Ref§10)","Only if the side already has the keyword when replaced [V]. Counted replacements: replace-with items, duplicate/copy, flip/rotate/shift, change-type, exert blank, single-use blank, grass and start-petrified blanks, fumble, fluctuate, resonate, monster passives [V O6]","Petrify (keyword) bypasses them [V]","dogma keeps old effect, keywords and art, takes the replacement's pips (0 if pipless); enduring adds the old keywords; resilient keeps old pips (0 if pipless) and itself [V]","Start-of-fight items aren't special: replacements apply in side-calculation priority order; the keyword must be added earlier [L] (fits D21's fold)","single use + dogma/resilient: the used-up blank gets the old pips [L]","enduring: Insidious Whispers only; dogma, resilient items [O2]"]},
  {"id":"KW-DEATHLINK","deps":[],"status":"not_started","host":"free","keywords":["evil"],"facts":["If the action saved a hero, the user dies (Ref§9)","src: Corruption item (heal sides get evil +1), Insidious Whispers tweak (left, with enduring) [V O5]"]},
  {"id":"KW-MANACOST","deps":[],"status":"not_started","host":"free","keywords":["mana cost"],"facts":["Ref§9, Q9, E8","The mana check is UI-only ('Not enough mana') [V]; negative-mana display [U] — OPEN for the plan writer: display, and whether hero use is gated in Update [O6]","src: item-only sides Mana Bomb, Infused Herbs; Hidden Strength item (bottom, damage 10 to all); no base hero or monster side [V O5]"]}
]
```
