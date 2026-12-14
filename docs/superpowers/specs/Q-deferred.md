# Q: Deferred keywords

Spec Q ports the Slice & Dice keywords that appear on base hero and monster die sides (see [Q-reference.md](Q-reference.md) §3). This file lists every keyword Q does *not* ship, and the Wulfaz system that has to exist before it can. A keyword ships only at full parity, never as a no-op (Q, decision D15). When a host system lands, its keywords move into a spec and come off this list.

Q2 shipped the 32 keywords on base die sides that need no missing host system: damage, shield, heal, cleave, descend, heavy, eliminate, engage, cruel, pristine, deathwish, steel, bloodlust, defy, charged, era, pain, self heal, self shield, mana gain, death, growth, decay, groooooowth, single use, rampage, rescue, guilt, repel, sticky, stasis and mandatory. None of them is deferred. Where a section below names one, only the system that grants it to dice waits.

Q3 shipped 11 more: pair, trio, chain, inspired, focus, echo, copycat, cantrip, double use, quad use and fierce. Monster history reads (Q-reference §20, Q3 fact 9's [L] quirk) are unknown, ruled: a monster reads the previous entry like a hero (Q-reference §21).

Q4 shipped 18 more, with the statuses and the end-of-round upkeep they need: poison, regen, vulnerable, weaken, boost, smith, perma boost, petrify, vitality, cleanse, self cleanse, exert, duplicate, inflict pain, inflict exert, inflict single use, inflict death and plague. Self poison, self vulnerable, wither and the other inflicts stay on the no-base-side list below.

## On base die sides, deferred

| Keyword | Missing host system |
|---|---|
| ranged | A back row; the targets' on-hit passives (traits) |
| boned | Traits: the bones unit's on-death splash (1 damage to adjacent monsters, Q-reference §20). Also a reinforcement queue or column overflow for summons into a full enemy column (`template.ColumnHeight`) |
| shifter | Every other keyword: shifter picks from the entire keyword list (Q-reference §20), so a smaller pool would be a deviation |
| fierce on a side that targets allies | A fled hero's place in the roster: a fled hero counts as dead (Q3 fact 22), but `rosterAfterWin` would drop it. Q3's fierce fits damage faces only, and no base fierce side targets an ally |

## Damage-order steps reserved as empty pass-throughs

The engine keeps these steps in Slice & Dice's damage order (Q-reference §12) and passes through them unchanged. A system that fills one never reorders the others.

| Step | Missing host system |
|---|---|
| dodge | Traits |
| redirect | Traits |
| damage immunity | Traits |
| armour-style modifiers | Traits |
| undying and survive-at-1 (death prevention) | Traits |
| heal immunity, poison immunity | Traits |
| overheal allowance | Traits |

## Granted by other sources (out of scope, D1)

These keywords reach dice only through items, spells, curses, blessings, monster passives, traits or tactics. They wait for that source to grant keywords.

| Source | Keywords (Q-reference §2–§3) |
|---|---|
| Items | Most of the inventory. Examples: treble (Clef), squared (Economancy), group growth (Botany), and the combo and variant multipliers that items use |
| Spells | single cast, cooldown, deplete, channel, spell rescue, future, and threesy (one spell) |
| Curses and blessings | Keywords that curses and blessings grant (pain, death, sticky, stasis, single use, exert, cooldown, single cast) once they target dice; vulnerable as a fight-start state |
| Monster passives | single use from "bark"; possessed with mandatory; death, pain and decay from the sigil monsters |
| Traits | era on every side of one monster; fluctuate and lucky from the green-hero trait |
| Tactics | tactical; dice spent paying for a tactic |

## In the game but on no base side

lead, hyper growth, double growth, undergrowth, critical, flesh, minus flesh, serrated, terminal, resonate, uppercut, squish, armoured, moxie, bully, fashionable, equipped, buffed, affected, hoard, skill, fizz, vigil, acidic, rite, flurry, first, sixth, patient, reborn, ego, tall, duel, century, wham, underdog, overdog, dog, hyena, sloth, step, run, sprint, quin, sept, lucky, fumble, fluctuate, dejavu, spy, rev diff, doub diff, fault, plus, doubled, onesie, threesy, zeroed, mana cost, hyper use, hyper boned (as boned), unusable, permissive, enduring, dogma, resilient, nothing, potion, possessed, dispel, hypnotise, wither, share, annul, generous, scared, picky, self repel, self petrify, self poison, self regen, self vulnerable, group exert, group decay, group single use, group groooooowth, inflict nothing, inflict inflict nothing, inflict inflict death, inflict self shield, inflict boned, and the halve, anti and swap variants and combos.

The ported quirks whose keywords sit here (sloth Q1, treble Q7, negative mana from mana cost Q9) take effect when those keywords arrive.
