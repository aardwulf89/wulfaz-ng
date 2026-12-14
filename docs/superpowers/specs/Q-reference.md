# Slice & Dice keyword system: clean-room observable spec

**Source:** the Slice & Dice reference oracle, version 3.3.14. The installed game matches the reference.

**What this is:** observable behaviour only. It holds no code, no identifiers and no internal structure. It was assembled from five oracle rounds on one conversation:
- the initial spec;
- the dice-use and monster follow-up;
- reconciliation items 1–21;
- loose ends A–D, plus the vulnerable check;
- the contradiction resolution.

Later rounds supersede earlier ones. Where an earlier verified claim and the oracle's lossy consolidation disagreed, the oracle re-read the game and ruled. Every such ruling is applied below.

**Confidence tags:**
- **[V]** verified, read directly from the game's rules or its own tests.
- **[L]** likely, deduced or from a static scan.
- **[U]** unsure.

Nothing was observed in live play.

**Rationale** paragraphs are the oracle's inference about design intent, and are always **[L]**.

---

## 1. Actions and the round

### 1.1 Dice are used one at a time [V]
- Using a die is one action. It spends that die, and its current side resolves once.
- Single-target sides need one legal target picked. Group, self, top, bottom and untargeted sides resolve at once on their own set of units.
- Two dice never resolve as one merged action. Each use is separate and is evaluated on the state left by the previous use. Uses can be undone one at a time, most recent first.
- One action can hit several units (cleave, descend, group, top-and-bottom sides). The targets are hit one after another inside the action. Deaths are only decided after the whole action finishes.
- Double use, quad use and hyper use let one die be used 2, 4 or N times before it counts as used. Each use is its own action with its own target.
- A cantrip fires as its own action when the die lands. It doesn't spend the die and can't be undone on its own.
- Tactics are the only multi-die action (see 1.4). Spells use no dice. They cost mana and are cast one at a time.
- Without a multi-use keyword, a die can't be used twice in a turn.

### 1.2 Round structure [V]
1. The previous round's resolution and upkeep finish. If the fight goes on, a possible surrender prompt appears.
2. The turn counter advances. Turn 0 is the pre-fight setup, and the first real turn is 1.
3. Future (delayed) effects fire.
4. Per-unit start-of-turn work: all shields are cleared, except on the first turn or where a trait keeps them. Per-turn counters reset, dice become ready, and rerolls reset to 2.
5. **Enemy rolling phase.** Monsters roll before heroes. A monster die that lands blank locks at once. When every monster die has stopped, they lock one at a time in line order; the delay between them is presentation only. As each die locks, that monster commits to a target (section 13) and its action is queued. Queued actions show as intended attacks, and their projected damage shows as incoming on the heroes.
6. **Hero phase.** Heroes roll, reroll, lock and use dice. Cantrips fire as dice land. Queued monster actions don't resolve yet.
7. **End of turn**, in this order:
   - The player's end-of-turn step caps stored mana at the maximum. The cap is an upper limit only.
   - Each queued monster action resolves, in line order (section 13).
   - End-of-round upkeep runs for all units, monsters before heroes: poison and regen are netted, and one-turn buff timers tick.

### 1.3 The dice-use history [V]
- Every die use this turn is recorded in order: hero dice, monster dice, cantrip firings, and each use of a multi-use die.
- The history is cleared only at the start of a turn, not between the hero and enemy phases. A monster's pair-style check therefore sees hero dice used earlier that turn, then earlier monsters. If no hero used a die, "first" is true for the first monster.
- The "dice used" count behind sixth and flurry also resets at turn start.
- Earlier dice count at the pips they had when used.
- Base monsters have no pair-style sides, so monster use of the history is latent. [L]
- A monster's side can show one value during the hero turn and a different value at resolution, because the history is recomputed. [L]

### 1.4 Tactics [V]
- A tactic is an ability whose cost is paid in dice. When it's used, the paying dice are marked used, then its effect resolves once.
- Payment:
  - Unused hero dice are scanned from the top of the line down. Each die whose current side matches a still-unpaid cost token pays for it.
  - A damage, shield, heal or mana side supplies as many tokens of its kind as it has pips.
  - A wild token is paid by a resurrect side.
  - Other tokens are paid by blank sides, exact pip counts, or sides with 1, 2 or 4 keywords.
  - The scan stops once the cost is paid. A die's surplus tokens are wasted.
- A side with **tactical** counts twice toward a tactic's cost.
- *Example [L]:* a tactic costs 2 sword tokens. Heroes A, B and C have 1-, 1- and 3-pip damage sides. A and B pay, and C is untouched. If A had 2 pips, A alone would pay.

---

## 2. Keyword inventory (all keywords)

The groups are for reading only. Section 3 lists what base die sides actually carry.

- **Extra effects on each target:** heal, shield, damage, poison, regen, vulnerable, weaken, boost, smith, perma boost, petrify, hypnotise, dispel, vitality, wither, fierce, repel, cleanse, share, annul.
- **Self effects:**
  - self heal, self shield, self repel, self petrify, self poison, self regen, self cleanse, self vulnerable
  - mana gain, mana cost, pain, boned, hyper boned, death, exert, potion
- **Inflict effects** (the target's sides gain the named keyword for a turn): inflict pain, inflict death, inflict exert, inflict single use, inflict nothing, inflict inflict nothing, inflict inflict death, inflict self shield, inflict boned.
- **Targeting:** cleave, descend, ranged, possessed, eliminate, heavy, generous, scared, picky.
- **Conditional multipliers:**
  - User conditions: pristine, deathwish, armoured, moxie, bully, reborn, sixth, patient, first, ego.
  - Previous-die conditions: chain, inspired, focus.
  - Target conditions: engage, cruel, wham, squish, uppercut, terminal, century, serrated, tall, duel, underdog, overdog, dog, hyena, sloth.
  - Sequences: step, run, sprint, pair, trio, quin, sept.
  - Combos: engine, underocus, priswish, paxin, engarged, cruesh, pristeel, deathlust, trill, duegue.
  - Variants: halve engage, halve deathwish, halve duel; anti engage, anti pristine, anti dog, anti deathwish, anti pair; swap deathwish, swap cruel, swap engage, swap terminal.
- **Pip bonuses (+1 per thing):**
  - fizz, skill, bloodlust, defy, charged, steel, flesh, rainbow, hoard, plague, acidic, vigil
  - flurry, fashionable, equipped, buffed, affected, rite, era
  - minus flesh, minus era
- **Pip rewriting:**
  - rev diff, doub diff, lucky, critical, echo, treble
  - Keyword-view only: fault, plus, doubled, squared, onesie, threesy, zeroed.
- **Reuse and death-linked:** rampage, rescue, guilt, evil.
- **Dice handling:** cantrip, sticky, stasis, mandatory, unusable, double use, quad use, hyper use, single use.
- **After-use side changes:** growth, double growth, hyper growth, undergrowth, groooooowth, decay, lead, duplicate, group growth, group decay, group single use, group exert, group groooooowth.
- **Copying and rewriting the side:** copycat, dejavu, spy, resonate, shifter, fluctuate, fumble, permissive, enduring, dogma, resilient, nothing, tactical.
- **Spell-only:** single cast, cooldown, deplete, channel, spell rescue, future.

## 3. Keywords on base die sides

From a static scan of hero and monster side definitions, including shared side libraries, not a runtime enumeration. **[L]**

**Hero sides (60):**
- bloodlust, boned, boost, cantrip, chain, charged, cleanse, cleave, copycat, cruel
- damage, death, deathwish, decay, defy, descend, double use, duplicate, echo, engage
- era, exert, fierce, focus, groooooowth, growth, guilt, heavy, inflict exert, inflict pain
- inflict single use, inspired, mana gain, mandatory, pain, pair, perma boost, plague, poison, pristine
- quad use, rampage, ranged, regen, repel, rescue, self cleanse, self heal, self shield, shield
- shifter, single use, smith, stasis, steel, sticky, trio, vitality, vulnerable, weaken

**Monster sides (19):** bloodlust, cleave, death, descend, eliminate, exert, heavy, inflict death, inflict exert, inflict pain, inflict single use, pain, petrify, poison, self heal, self shield, steel, vitality, weaken.

**Added by traits or passives rather than side definitions [L]:**
- Era goes on every side of one monster.
- Fluctuate and lucky go on green heroes' sides.
- Monster passives put keywords on *hero* sides:
  - single use, from the "bark" passive;
  - possessed with mandatory, on a hero's top non-magic sides;
  - death, pain and decay, from the sigil monsters.

**On no base side [L]:** lead, hyper growth, undergrowth, critical, flesh, serrated, terminal, resonate, uppercut, squish, armoured, moxie, bully, fashionable, equipped, buffed, affected, group exert, swap cruel, and most combo variants.

Other notes:
- No base monster side has vulnerable. Some monsters start a fight vulnerable through a blessing modifier. [L]
- Treble comes only from the item Clef, which gives it to the left two sides. [L]
- Plus and doubled are on no base side. Squared comes from the item Economancy. Threesy comes from one spell and one modifier. [L]
- Generated, level-up and modifier content is out of scope for this list.

---

## 4. Pips

### 4.1 What a side's pips are [V]
- A side's pips are computed before use, from the current state, and clamped to −999 to 999.
- A side with 0 or fewer pips is unusable. It can't be chosen, and a command on it does nothing.
- **The pip pipeline, in order:**
  1. Side-changing effects in order: items, buffs, weaken, boost, growth and so on. Stasis skips side-changing effects that come after it.
  2. Copy-type keywords: copycat, echo, resonate, dejavu, spy, shifter, fumble, fluctuate. Up to 5 passes, so a keyword copied in can itself run.
  3. Rewriters: lucky, critical, rev diff, doub diff.
  4. Every pip bonus and multiplier whose condition concerns the user or the turn's history.
  5. Per target, at the moment it is hit: target-condition multipliers.
- The pips shown on the die include steps 1–4.
- **Keyword order:**
  - Keywords authored on a side keep their authored order.
  - Keywords added later are slotted by priority: copy-type first, then user-condition keywords and rewriters, then target-condition multipliers last.
  - Within a priority, order of addition decides.
- **Arithmetic:**
  - Additive bonuses and multipliers both build on the running total, in keyword order.
  - A multiplier xK adds value × (K − 1), so two x2s give x4.
  - Halve subtracts the value and adds back the truncated half, rounding toward zero: 1 → 0, 3 → 1, 5 → 2.
  - A source-condition halve that reaches 0 makes the side unusable. A target-condition halve that reaches 0 makes that hit do nothing, including its keyword effects.
- **Treble** turns every x2 bonus on its own side into x3. That covers engage, cruel, pair, step, terminal, century, every "x2 if" condition, and the anti and swap variants. It doesn't change trio, run, sprint, quin, sept, engine, underocus, priswish, paxin, halve, or the bonus combos (engarged, cruesh, pristeel, deathlust, trill, duegue).

### 4.2 The keyword view [V]
- A keyword that needs a number uses the side's pips as read through the keyword-view rewriters: fault, plus, doubled, squared, onesie, threesy, zeroed.
- Those rewriters change only the value keywords see (poison amount, the heal keyword, vulnerable, growth, pain, the hyper use count and so on). They never change the main effect's pips.
- They apply in list order. A later setter (fault, zeroed, onesie, threesy) overrides an earlier one.
- Fault makes keyword effects use −1. The effect of negative poison is untested. [L]

---

## 5. Conditions

### 5.1 Exact conditions [V]

| Keyword | Holds when | In-game text (where quoted) |
|---|---|---|
| engage | the target's hp equals its max | |
| pristine | the user's hp equals its max | |
| cruel | the target's hp ≤ half its max, rounded down | |
| deathwish | the user is projected dead after the enemy actions queued this turn | |
| armoured | the user has any shield | |
| wham | the target has any shield | |
| terminal | the target has exactly 1 hp | |
| century | the target has ≥ 100 hp | |
| serrated | the target has no shield and has blocked nothing this turn | |
| reborn | the user has died at least once this fight | |
| tall | the target is first in its team's line | |
| underdog / overdog / dog | the user's hp is lower / higher / equal to the target's | |
| hyena | the two hp values share no common factor | |
| patient | turn ≥ 2 and the user used no die in the previous hero phase | |
| first | no die has been used yet this turn | |
| sixth | exactly 5 dice have been used this turn | |
| duel | the target is among units planning to act against the user this turn | |
| ego | the target is the user | |
| chain | the previous die used this turn shares ≥ 1 keyword with this side | |
| inspired | the previous die used this turn had strictly more pips | |
| focus | the target is the previous die's target; or the previous die targeted its own user and the target is that user | |
| moxie | the user has the least hp of every living unit on **both** teams, ties count | "x2 if I have the least hp of all" |
| bully | the user has the most hp of all, same scope | "x2 if I have the most hp of all" |
| squish | the target has the least hp of all, same scope | "x2 vs targets with the least hp of all" |
| uppercut | the target has the most hp of all, same scope | "x2 vs targets with the most hp of all" |
| sloth | the **user has at least 2 more blank sides than the target** (see quirk Q1) | "x2 vs targets with fewer blank sides" |

- For sloth, both blank counts are taken after calculation. Petrified and exerted sides count as blank.
- Whether patient applies to monster sides is **[U]**.

### 5.2 Sequences [V]
- **pair, trio, quin, sept:**
  - This side's pips must equal the effective pips of the previous 1, 2, 4 or 6 dice used this turn. The multiplier is x2, x3, x5 or x7.
  - It fails if fewer dice have been used.
- **step, run, sprint:**
  - Take the previous 1, 2 or 4 dice in order of use, oldest first, with this die last. All pips must be distinct.
  - The first two pips set the direction, and each later pip must be exactly 1 further in that direction. The multiplier is x2, x3 or x5.

| Order of use | Run? |
|---|---|
| 1, 2, 3 | yes |
| 3, 2, 1 | yes |
| 2, 1, 3 | no (direction change) |
| 1, 3, 2 | no (first step is +2) |
| 2, 2, 3 | no (repeat) |

- Sprint example: 2,3,4,5,6 and 5,4,3,2,1 both qualify.

### 5.3 Combos and variants [V]
- **engine, underocus, priswish:** x4 if both conditions hold. Engine is engage + pristine.
- **paxin:** x3 if exactly one of pair and chain holds.
- **engarged, cruesh, pristeel, deathlust, trill, duegue:** if the first keyword's condition holds, gain the second keyword's bonus.
- **halve X:** divides by 2 when the condition holds. **anti X:** the condition is inverted. **swap X:** the condition is checked on the other party.

---

## 6. Pip bonuses [V]

Each bonus adds +1 per unit counted. All of them are frozen at the start of the action (section 11).

| Keyword | Counts |
|---|---|
| fizz | spells or tactics used this turn |
| skill | the hero's level (0 for monsters) |
| bloodlust | living enemies currently below max hp, the target included if already damaged |
| defy | damage currently projected to reach the user |
| charged | stored mana |
| steel | the user's shield |
| flesh | the user's hp |
| rainbow | keywords on this side, itself included |
| hoard | unequipped items in the bag |
| plague | total poison per turn across all living units on both teams |
| acidic | the user's poison per turn |
| vigil | dead or fled allies |
| flurry | times the user's dice were already used this turn |
| era | turns the user has taken part in |
| affected | active effects on the user |
| buffed | buffs on the user |
| equipped | items equipped |
| fashionable | total tier of equipped items |
| rite | unused living allies other than the user |

- **minus flesh** and **minus era** subtract instead.
- After a rite die resolves, every other living ally's die is marked used, with no effect from those dice.

## 7. Pip rewriters [V]

- **rev diff and doub diff:**
  - The change is the current pips minus the side's original (printed) pips.
  - Rev diff adds −2 × the change. Doub diff adds the change once more. A change of 0 does nothing. They work only on sides with pips.
  - The change is measured at the keyword's position in order, so later keywords' bonuses aren't part of it. [L]
  - Original 2, current 5: rev diff gives −1 (unusable), doub diff gives 8.
  - Original 2, current 1: rev diff gives 3, doub diff gives 0 (unusable).
- **lucky:** pips become a random value from 0 to the current pips.
- **critical:** 50% chance of +1.
- **echo:** takes the previous die's pips, or 0 if it has none.
- **Randomness and seeding:**
  - Random keywords are seeded by level, turn, modifiers, party and side position. Re-viewing or undoing gives the same result, and rerolling dice doesn't change it.
  - They are active from turn 1, so always in real fights. [L]

---

## 8. Effects on targets [V]

### 8.1 Order of one action

The full order for one die:
1. The die is marked used.
2. Duplicate fires.
3. Self effects fire, including self shield.
4. If the side is delayed (future), everything stops here.
5. Untargeted effects fire.
6. Self-target effects fire.
7. Each target is hit: the base effect, then that target's keyword effects in keyword order.
8. Bonus effects fire.
9. Pain.
10. Self heal.
11. After-use changes (growth and the rest).
12. After the whole command, death checks, with up to 50 re-checks for chains.

A target that dodges, or whose hit is redirected, skips the whole per-target step.

### 8.2 Keywords that land on a target

**Extra effects and resource stacks**
- **heal, shield, damage:** that effect, worth the keyword-view pips. The damage keyword also makes the side count as an attack for dodging and redirecting.
- **poison:** adds permanent poison stacks. Poison-immune targets get a message instead.
- **regen:** adds permanent regen stacks. Heal-immune targets get none.

**Damage taken**
- **vulnerable:**
  - Gives the target a one-turn buff worth N, the keyword-view pips. Stacks add, capped at ±999.
  - Each later damage instance from dice or spells takes +N, applied after shields and only if some damage got through.
  - It doesn't apply to the vulnerable side's own hit, to pain, to poison, or to damage-immune units.
  - It lasts until end-of-round upkeep.

**Changes to the target's sides**
- **weaken:** −N to every side's pips on the target for the turn. Stacks.
- **boost:** +N to every side's pips for the turn.
- **smith:** +N to damage and shield sides only, for the turn.
- **perma boost:** like boost, but for the whole fight.
- **petrify:**
  - Turns N sides to stone (blank) for the fight.
  - The fill order is 1st, 3rd, 5th, 4th, 6th, 2nd, in the die's own order. Points beyond six add empty entries: the list has no cap (Q4 fact 10).
  - Cleansable, one point per cleanse point, newest first (Q4 facts 5, 11).
- **hypnotise:** sets the target's damage sides to 0 for the turn.
- **dispel:** removes all the target's innate traits for the fight. It resolves *before* the base effect, so the damage lands on a unit already stripped. On a unit with no traits it does nothing.

**Max hp**
- **vitality:** +N max hp that starts empty.
- **wither:** −N max hp.
- Max hp can't fall below 1.

**Removing units and punishing attackers**
- **fierce:** after the hit, the target flees if its hp is ≤ N. A flee is not a kill (section 14).
- **repel** (on an ally target):
  - Deals N damage at once to every enemy with an action queued against that ally.
  - The damage counts as coming from the user's die, and follows redirects.

**Debuff and keyword control**
- **cleanse:**
  - Each turn, removes up to N from each debuff type separately: poison, weaken, petrify and inflict.
  - It also shrinks or blocks new debuffs of those types arriving the same turn. The counters reset each turn.
- **share:** the target's sides gain all of the user's other keywords this turn. Not usable on self.
- **annul:** the target's sides lose all keywords this turn.
- **inflict X:** the target's sides gain keyword X for a turn. Cleansable.

### 8.3 Targeting keywords [V]

**Shape**
- **cleave:** also hits both living neighbours of the target. The neighbours aren't checked against the side's restrictions or the back-row rule.
- **descend:** hits the target and the next living unit below. It can't be added to a side that has cleave.

**Reach**
- **ranged:** can hit back-row enemies, and skips the target's on-hit passives.
- A non-ranged side can hit the back row only when no forward unit of that team is alive.
- **possessed:** flips whether the side targets friends or enemies. The new team's restrictions then apply: generous, eliminate and heavy among that team, scared, picky, and the back row for non-ranged sides. Group damage against friends also reaches dead heroes, harmlessly.

**Target restrictions**
- **eliminate / heavy:** the target must have the least or most hp among targetable units. Ties all qualify. Neighbours added by cleave aren't checked.
- **generous:** can't target the user.
- **scared:** the target has ≤ N hp.
- **picky:** the target has exactly N hp.
- Restrictions combine as "all must hold".

---

## 9. Self effects, after-use effects and costs [V]

**Mana**
- **mana gain:** gain the keyword-view pips of mana.
- **mana cost:**
  - Lose that much mana.
  - The side can be chosen only if stored mana ≥ its base cost. A target-condition doubling of the self amount can push mana below 0 (quirk Q9).
  - Gaining mana has no floor.

**Self effects**
- **pain:** the user takes the pips as damage. It comes after all target hits and before self heal. It can be blocked by shield, dodged, or redirected.
- **self shield:** applies before the target hits.
- **self heal:** applies last.
- **boned / hyper boned:** summon 1 or N enemy bones (section 13.4). If the board is full they queue as reinforcements.

**Costs to the user**
- **death:** the user is killed after the effect resolves. Undying prevents it and shows "Undying".
- **exert:** all the user's sides become blank until the end of next turn, and the die auto-locks.
- **potion:** discards the topmost potion item permanently. With none held, a "fraud" message shows and nothing else changes.

**Changes to the side after use**
- **single use:** this side becomes blank for the rest of the fight.
- **growth:** this side gets +1 pip for the fight after each use. With one use per turn, it grows once per turn.
- **double growth:** +2 per use.
- **hyper growth:** +(keyword-view pips) per use.
- **decay:** −1 per use.
- **undergrowth:** the opposite side gains +1.
- **groooooowth:** all of the user's sides gain +1.
- **group variants:** the underlying keyword fires for every living ally, the user included; dead allies are skipped.
  - Group growth, group decay and group single use hit each ally's side at the same position as the side just used. In-game text: "activates for all allies (on this side)".
  - Group exert and group groooooowth aren't tied to a position.
  - Example: A, B and C are alive and D is dead, each with a heal side at position 4. A uses a group growth side there. A, B and C each get +1 on their position-4 side for the fight, and D gets nothing.

**Effects on other dice**
- **lead:** after use, other heroes' sides of the same effect type get +pips this turn.
- **duplicate:** every allied side becomes a copy of this side for the turn. Each copy still needs its own use. Not allowed on cantrip sides.

**Reuse and death-linked**
- **rampage:** if the action killed any unit that didn't flee, allies included, the die becomes ready again. Re-checked up to 50 times.
- **rescue:** if a unit queued to die is no longer queued to die after the action, the die becomes ready again.
- **guilt:** if the action killed anything, the user dies.
- **evil:** if it saved a hero, the user dies.

## 10. Dice handling, copy keywords, spells [V]

**Dice handling**
- **cantrip:**
  - When the die lands face-up while rolling, the side fires at once without using the die.
  - Targets are random from the recommended ones, otherwise from any valid one. With none, nothing happens and the die stays.
  - The die can still be rerolled and used normally.
  - It counts as a die use for first, sixth, flurry, the history, copycat and echo. It doesn't mark the die used, so rite is unaffected. After-use keywords such as growth still fire.
  - Not available on resurrect or hero-summon sides.
- **sticky:** the die locks when it lands and can't be rerolled.
- **stasis:** side-changing effects after it are skipped. A blank with stasis can't be replaced.
- **mandatory:** must be used if possible. The end-turn screen warns about unused mandatory dice.
- **unusable:** can't be used manually. A cantrip on it still fires.
- **double use / quad use / hyper use:** the die becomes used after 2, 4 or N uses. Each use counts separately for every counter and the history.

**Copying**
- **copycat:**
  - Adds the keywords of the most recently used die. Keywords that don't fit are silently dropped.
  - Example: a copycat side next to a wand side with 3 keywords ended up with those 3 keywords after the wand was used.
- **dejavu:** adds the keywords from sides the user used last turn.
- **spy:** adds the keywords of the first enemy attack planned this turn.
- **resonate:** becomes the previous die's effect, keeping its own pips and resonate.

**Randomness**
- **shifter:** adds a random extra keyword that changes each turn.
- **fumble:** 50% chance to be blank.
- **fluctuate:** changes to a random side, keeping pips and keywords.

**Side survival**
- When a side is replaced: **enduring** keeps the keywords, **dogma** keeps everything but the pips, and **resilient** keeps the pips.

**Other**
- **permissive:** any keyword may be added.
- **nothing:** does nothing.
- **tactical:** counts twice toward tactic costs.

**Spell-only**
- **single cast:** once per fight.
- **cooldown:** once per turn.
- **deplete / channel:** +1 or −1 cost per cast, for the fight. The minimum cost of 1 is from the keyword text. [L]
- **spell rescue:** refunds the mana cost if the spell saves a hero.
- **future:** the effect is delayed to the start of next turn (see Q5).

---

## 11. Frozen versus live [V]

| Value | When fixed |
|---|---|
| The side's pips, including every user, global and history bonus (bloodlust, charged, steel, defy, vigil, fizz, flurry, pair…) | frozen at the start of the action |
| The keyword list and effect | frozen at the start of the action |
| Self-effect amounts (self heal, self shield, mana gain or cost, pain), including the all-targets check | frozen at the start of the action |
| Target hp, shields and state | live at each hit |
| Target-condition multipliers (engage, cruel, squish, sloth…) | live at each hit, on the running value |
| Vulnerable and other incoming-damage modifiers | live at each hit, after shields |
| After-use keywords (growth…) | use the pips from before the use |
| Monster side, chosen target | fixed when its die locks (section 13) |
| Monster pips, conditions, target shields, line position | evaluated when the action resolves |

- Bloodlust is never evaluated per hit.
- Previous targets' effects in the same action can change the next target's live state.
- Displayed values and the incoming previews are recomputed from the action sequence after every action. Undo works by recomputing.

**The all-targets rule** (quirk Q2):
- Before any hit lands, a target condition is checked against every unit the action will hit, cleave neighbours included, in their pre-action state.
- The self amount gets the bonus only if the condition holds for all of them, with the bonus size computed from the first target. The check isn't redone as hits land.
- Each target's own hit is judged separately, live.

---

## 12. Core resources

**Taking damage [V]**
- Damage order: dodge → redirect → damage immunity → shield absorption → armour-style modifiers → vulnerable → the damage-prevention check.
- How vulnerable orders against armour is **[U]**.
- Damage of 0 or less does nothing.
- **Shields:**
  - Shields soak hit damage before modifiers. Pain can be shielded, and poison skips shields.
  - All shields are cleared at turn start except on turn 1 or where a trait keeps them.

**Healing and status [V]**
- **Healing:** capped at max hp. Overheal is trimmed unless a trait allows it. Dead units can't be healed. Heal-immune units ignore heal and regen.
- **Poison and regen:**
  - Permanent stacks for the fight.
  - At end-of-round upkeep, monsters then heroes: net = regen − poison. Positive heals, and negative is direct damage that ignores shields.
  - Only cleanse reduces stacks.
- **Timed buffs (weaken, boost, smith, vulnerable):**
  - They last one turn and tick at end-of-round upkeep.
  - Placed by a monster on a hero, weaken and boost skip their first tick, so they last through the hero's next turn. Vulnerable doesn't skip it (Q3).
  - Placed by a hero on a monster, they end at that round's upkeep.

**Mana, dice and death [V]**
- **Mana:** see section 9. Stored mana above the maximum is lost at the player's end of turn.
- **Rerolls:** 2 per turn by default. The reroll effect adds more, and cantrip reroll sides add them at once.
- **Locks:** sticky, exerted and stunned dice auto-lock.
- **Blank sides:** most keywords can't be put on blanks. Permissive and some items change that.
- **Death:**
  - Decided after the action, with up to 50 re-checks. A unit at ≤ 0 hp still receives later hits in the same action, and later healing in that action can save it.
  - Undying and "survive at 1" effects can stop death.

---

## 13. Monsters

### 13.1 Commitment [V]
- A monster's side and target are fixed when its die locks. It doesn't re-pick when things change during the hero turn.
- Everything else is evaluated at resolution: pips, conditions, target shields, line position.

### 13.2 Resolution [V]
- Queued actions resolve top to bottom in the line order of living units at resolution time, which is the order the dice locked in.
- Each action sees the state left by the previous one. Deaths are decided after each action.
- When an enemy uses cleave, the hero line is the heroes alive at the start of the round. A hero who died earlier in the round still holds a place.
- Skipped:
  - a monster that is dead or stunned when its turn comes;
  - a monster killed during the hero turn, whose queued attack vanishes;
  - a monster that was resurrected, which gets a one-turn no-action buff.

### 13.3 Targeting [V]
- **Sides with no target:** group, self and untargeted sides pick nothing. Single-target heal and summon sides get no chosen target either; base monsters have none [L]. If one existed, the die would be marked used, after-use keywords would fire, and the effect would do nothing [L].
- **Eliminate / heavy:**
  - They pick the living hero with the lowest or highest projected hp, ignoring the side's other targeting restrictions.
  - Projected hp is hp after all queued actions, minus the net poison loss at end of round. Net regen healing is excluded.
  - A hero projected to die still counts (hp ≤ 0), so eliminate can pick a doomed hero.
  - Ties are uniform random.
- **Everything else: up to four passes.**
  - Each pass picks uniformly at random among what it leaves. A pass that leaves nothing falls through to the next.
  - **Pass 1:** exclude heroes projected to die (judged after all queued actions, including end-of-round poison). A cleave side then needs ≥ 3 legal heroes, and the first and last of *that legal list* are excluded. A descend side needs ≥ 2, and the last of the list is excluded. With both, the descend check runs on the list already trimmed by cleave.
  - **Pass 2:** allow projected-dead heroes, but keep the cleave and descend requirements.
  - **Pass 3:** drop the cleave and descend requirements, but still exclude projected-dead heroes.
  - **Pass 4:** drop both preferences.
  - Legality holds in every pass: scared, picky, generous, and the back-row rule.
  - Because monsters lock in order and each sees the projections from earlier ones, attacks tend to spread and avoid overkill.

### 13.4 Summons and reinforcements [V]
- A unit summoned mid-turn, including bones from a hero's boned or hyper boned side, appears at once as a normal living monster that can be targeted and killed.
- It has no rolled die and no queued action. It rolls in the next enemy rolling phase and first acts at the end of the next hero turn.
- Reinforcements that waited for space behave the same when they enter.
- The "just summoned" flag is display-only.
- Bones from a hero side have no summoner and are placed first in the monster line. [L]

---

## 14. Edge cases [V]

**Fleeing**
- Fled units count as removed but not killed.
- Kill triggers don't fire: guilt, rampage, and kill traits or items. The fled unit's own death triggers don't fire either.
- Vigil counts a fled ally as defeated. Bloodlust excludes fled enemies.
- Other units' "when another unit dies" traits react: cowardly and flee-if-only-remain fire, while traits that run an effect on another's death skip fled units.

**Targets and pips**
- **No valid target:** a single-target side can't be used. A cantrip with no valid target does nothing and the die stays. Growth and self shield sides stay usable on a pointless target.
- **Zero or negative pips:** unusable. Weaken or halving can push a side to 0 or below, and negatives are stored down to −999 but never act.

**Self-targeting**
- ego, generous and share follow the rules above.
- A cantrip on a self-targeted side fires on the user.

**Keywords that don't fit**
- A granted or copied keyword that doesn't fit the side is dropped silently.

**Forbidden combinations (rules)**
- cleave with descend;
- kill or recharge effects with cleave.

**Kept out of content**
- growth with quad use;
- duplicate with cantrip;
- growth with a reroll cantrip.

## 15. Composition [V]

- **Dedup:** a keyword already on the side is rejected, including when an item or buff grants it again.
- **Fit:** each keyword has allowed shapes:
  - needs pips;
  - needs a target;
  - needs an enemy or ally target;
  - not on a blank.
- A grant that doesn't fit is skipped silently. Permissive accepts anything.
- **Order:**
  - Copy keywords run before conditional keywords, so a copied multiplier joins the same calculation.
  - User-condition additive bonuses and user-condition multipliers share one priority and run in order of addition.
  - Target-condition multipliers run last, on the already-boosted pips.
- **Doublers stack multiplicatively:** pair + engage on 3 pips against a full-hp target gives 3 → 6 → 12.
- Keywords on one side that conflict in other ways resolve by the order above. [L]

---

## 16. Worked examples (corrected)

### Pips and multipliers

**E1. Bloodlust with cleave [V]**
- Start: a 1-pip cleave side with bloodlust. Enemies A and B are at full hp; C is damaged.
- Action: use it on A.
- End: the side has 1 + 1 = 2 pips, so A, B and C each take 2. The first hit doesn't raise later hits in the same action.
- A second die with the same side then has 1 + 3 = 4 pips.

**E2. Bloodlust in sequence [V]**
- Start: three goblins at full hp, and four separate 1-pip bloodlust sides (or a multi-use die).
- Hit A: 1 damage.
- Hit A again: 2 damage, so A is down 3.
- Hit B: 2 damage.
- Hit C: 3 damage.
- Hit order matters.

**E3. Engage twice [V]**
- Start: a 1-pip engage side, used twice by two dice or a double use, against a full-hp target.
- First use: 2 damage. Second use, target now damaged: 1 damage. Total 3.

**E4. Growth [V]**
- Start: a 1-pip shield + mana side with growth.
- Per-use pips are 1, 2, 3, one use per turn. The running totals are 1, 3, 6.

**E5. Treble [V]**
- Start: a 2-pip side with treble, engage and pair. The previous die was 2 pips, and the target is at full hp.
- Pair: 2 + 2×2 = 6. Engage: 6 + 6×2 = 18.
- Without treble: 2 → 4 → 8.

**E6. Sloth [V]**
- Start: the user has 3 blanks and a 2-pip damage side.
- Targets with 3, 2, 1 and 0 blanks take 2, 2, 4 and 4.

### All-targets and costs

**E7. All-targets rule [V]**
- Start: a 2-pip cleave side with engage and self heal.

| Chosen target | Left neighbour | Right neighbour | Damage dealt | Self heal |
|---|---|---|---|---|
| full hp | damaged | damaged | 4, 2, 2 | 2 |
| damaged | full hp | damaged | 2, 4, 2 | 2 |
| full hp | full hp | full hp | 4, 4, 4 | 4 |

**E8. Negative mana [V]**
- Start: a 2-pip damage side with engage and mana cost 2. Stored mana is 2, and the target is at full hp.
- End: the cost becomes 4, and mana ends at −2.

### Status effects

**E9. Vulnerable [V]**
- Start: monster M has 10 hp. Hero die 1 is a 2-pip damage side with vulnerable; die 2 is a 3-pip damage side; die 3 is a 2-pip damage side.
- Die 1: M takes 2 and is at 8, then gains vulnerable 2.
- Die 2: M takes 5 and is at 3.
- Die 3: M takes 4 and dies.
- Variant, M has 3 shield before die 2: the 3 damage is fully absorbed, there's no bonus, and M stays at 8.

### Self effects and reuse

**E10. Pain then self heal [V]**
- Start: a hero with self heal granted uses a 30-pip pain side.
- End: the hero is at full hp and alive.

**E11. Rescue [V]**
- Start: a hero 1 below max, with lethal damage queued. A 1-pip heal + rescue side is used on them.
- End: the hero is no longer doomed, and the die is ready again. A second use saves nothing, and the die is spent.

**E12. Repel [V]**
- Start: a hero on 1 hp with a monster attack queued against them uses a 1-pip shield + repel side on themselves.
- End: the monster takes 1, and the hero stays at 1.

**E13. Group growth:** see section 9.

### Dice and tactics

**E14. Cleave is one action [V]**
- Start: monsters A, B and C with 5 hp each, and a 3-pip cleave side.
- Action: use it on B.
- End: all three take 3. One die is spent, and it counts once in the history.

**E15. Double use [V]**
- Start: a 2-pip damage double-use side against monsters 1 and 2.
- Action: use it on 1, then on 2.
- End: the die shows as used after the second use. Each use is a separate action, undoable separately.

**E16. Tactic:** see section 1.4.

### Monster targeting and resolution

**E17. Spreading attacks [L for the random picks]**
- Start: monsters M1, M2 and M3 with single-target attacks of 4, 3 and 3. Heroes H1 (3 hp), H2 (5) and H3 (5).
- M1 picks uniformly from H1, H2 and H3 — say H1, who is now projected to die.
- M2 avoids H1 — say it picks H2, projected at 2.
- M3 avoids H1 and picks H2 or H3.
- They resolve in the order M1, M2, M3.

**E18. All heroes doomed [V]**
- Start: every hero is already projected to die.
- Pass 1 finds nothing. Pass 2 picks uniformly among them.

**E19. Cleave monster [V]**
- Start: H1 (projected dead), then H2, H3 and H4, top to bottom.
- Pass 1: the legal heroes are H2, H3 and H4. Excluding the first and last leaves H3.
- Variant, H4 also projected dead: pass 1 has only 2 legal heroes and fails. Pass 2's legal heroes are H1, H2 and H3; excluding the first and last leaves H2.
- With only two living heroes, pass 3 picks either at random. If the top hero is picked, it and the one below are both hit.

**E20. Eliminate [V]**
- Start: H1 has 5 hp and net poison 2. H2 has 4 hp and net regen 3. H3 has 6 hp.
- Projected hp: 3, 4 and 6. It picks H1.
- Variant, a hero projected at −2 who has the lowest projection: it is still picked.

**E21. Queue changes mid-turn [V]**
- Start: M1 is locked onto H1, and M2 onto H2.
- Action: the heroes kill M1 and shield H2.
- End: M1 never acts. M2 hits H2's shield. Neither re-picks.

**E22. Bones [V]**
- Start: round 1, and a hero uses boned.
- The bones appears and does nothing at the end of round 1. It rolls in round 2's enemy phase and acts at the end of hero turn 2.

---

## 17. Quirks: final status

| # | Quirk | Status |
|---|---|---|
| Q1 | sloth's text says "fewer blank sides" but needs ≥ 2 more on the user | confirmed [V], text and behaviour disagree |
| Q2 | self amounts get a target-condition bonus only if every target qualifies, from pre-action state; each hit is judged separately | confirmed [V] |
| Q3 | vulnerable on a hero placed by a monster doesn't skip its first tick, unlike weaken and boost, so it expires at that same upkeep | confirmed [V]; latent, since no base monster side has vulnerable [L] |
| Q4 | moxie, bully, squish and uppercut compare all living units on both teams | confirmed [V]; the text "of all" is accurate |
| Q5 | a future effect fires before the start-of-turn shield clear, so a future shield is wiped | confirmed [V]; latent, since no base future spell gives shields [L] |
| Q6 | a fierce flee isn't a kill (no rampage or guilt), but vigil counts it | confirmed [V] |
| Q7 | x2 + x2 = x4; treble upgrades only x2 bonuses (pair included) | corrected and confirmed [V] |
| Q8 | halving 1 pip gives 0 (unusable or no-op) | confirmed [V] |
| Q9 | mana goes negative when a target-condition doubling raises the cost after the base-cost check | confirmed [V] |
| Q10 | many keywords exist but are on no base side | confirmed [L] (section 3) |
| — | the monster "skips first action" flag | corrected: display-only; the real cause is that no action is queued |
| — | example artefacts where one die was reused | corrected (E2, E3) |

## 18. Unknowns

- How vulnerable orders against armour and other incoming-damage modifiers.
- How the interface shows negative mana.
- Whether patient applies to monster sides.
- Negative keyword pips (fault) on poison.
- The petrify cleanse detail: settled by Q4 facts 5 and 11 (one point per cleanse point).
- Whether a monster summoned mid-hero-turn ever gets a die early (the resolved answer is no for bones [V]; other summon paths are unchecked).
- How hidden or fled monsters interact with the queue. How line order is defined for units added mid-round.
- Luck, bank and invest spell timings.

## 19. Rationale [L]

- Target conditions are per target, so one die can be great against one unit and plain against the next.
- User conditions are folded into the shown pips, so the player can plan before using a die.
- Death is resolved after the whole action, so a "pain then heal" side can never kill its user by ordering alone.
- Monsters commit at lock and show their intents, so the hero turn is a readable puzzle of answering queued threats.
- Seeded randomness makes undo and re-viewing stable, so players can't fish for lucky rolls.

---

## 20. Builder-check facts (oracle, after the design review)

All [V] unless marked.

**A monster's committed target is dead when it acts.**
- The game checks only that the *acting* unit is alive. The action doesn't fizzle or re-target: it resolves against the dead hero's slot.
- The hit on the dead hero does nothing: no new death, no on-damage triggers.
- The monster's own effects still happen: self shield, self heal, pain, mana, summons, and any other targets.
- The die counts as used, after-use keywords fire, and the use enters the dice-use history.
- **Cleave:**
  - The neighbours are the adjacent heroes in the start-of-turn line. Dead neighbours aren't skipped: a dead neighbour is hit but gets nothing, and the cleave doesn't reach past it.
  - Heroes already dead before the turn began aren't in the line, and they are skipped when finding neighbours.
- **Example:** H1, H2 and H3 are alive at the start of the enemy phase. Monster 1 kills H2. Monster 2's 2-damage cleave locked on H2 then gives H1 2 and H3 2, and nothing to H2. Monster 2's die is used and recorded.

**A queued monster that is dead, fled or unable to act.**
- Its action is inert: it isn't run, doesn't mark the die used, doesn't fire after-use keywords, and doesn't enter the history.
- This covers a monster killed or fled during the hero turn, one killed earlier in the enemy phase, and one with a no-action buff.
- Whether any base effect brings such a monster back into action, which would make its action run again, is [U].

**Inflict keywords.**
- Each inflict is a one-turn debuff that adds the named keyword to every one of the hero's sides. It doesn't apply the effect at once.
- **Timing:**
  - Placed by a monster die on a hero, its first end-of-round tick is skipped. It is live for the hero's whole next turn and ends at that turn's end-of-round step.
  - Two debuffs of the same kind don't stack. One point of cleanse removes an inflict entirely.
- **When the hero uses any side:**
  - inflict pain: damage equal to the side's pips;
  - inflict single use: that side becomes blank for the fight;
  - inflict death: the hero dies;
  - inflict exert: the hero is exerted.

**Exert on oneself.**
- All of the user's sides become blank at once.
- The first tick is skipped, so the blanks last through the next hero turn and end at the upkeep after it; the sides are back the turn after that.
- **Example:** exerted in round 2 means blank through round 3, and back in round 4.

**Cleanse against petrify.**
- Petrified sides form an ordered list in fill order (§8.2). Cleanse N removes N entries from the end, so the most recently petrified side comes back first.
- Petrify beyond the free sides adds empty entries at the end. Cleanse removes those first, so it can restore nothing.
- Cleanse is limited per turn. A cleansed unit also resists new petrify up to the remaining budget [L].
- **Examples:**
  - Petrified top, left, middle, then cleanse 2: middle and left come back.
  - 5 petrified, then petrify 2 gives the last free side plus 1 empty entry, then cleanse 1 restores nothing.

**Shifter.**
- Each turn it makes up to 20 uniform picks from the *entire* keyword list, variants and combos included, excluding spell-only keywords and the placeholder.
- The first pick that fits the side (not already present, shape allowed; permissive accepts anything) is added for that turn. If all 20 fail, nothing is added.
- The pick is fixed per turn: it depends on the turn, the side position, the monsters in the fight and the modifiers. It doesn't apply in pre-fight setup.
- An added copy keyword can act the same turn [L].

**Bones.**
- A small monster with max hp 4. Its six sides are plain damage: four 4-pip sides and two 3-pip sides, with no keywords.
- One trait: when it dies, it deals 1 damage to each adjacent allied monster.
- It is the same unit whether a hero's boned side or a monster's summon makes it.

**Q2 facts (oracle, 2026-12-13).** The numbers are the ones the Q2 plan cites.
1. Damage takes hp below 0. There is no floor during an action, and a dead unit keeps its negative hp.
2. Targeting a living team's line skips dead units: a dead unit has no slot, and neighbours close up around it.
3. A monster's hit on heroes uses the start-of-round line: heroes who died this round keep their slot, take nothing and block.
4. era counts completed turns: + (round − 1) for a unit present from the start of the fight.
5. cleave and descend: descend can't be added to a side that already has cleave. cleave can be added to a side that has descend.
6. repel hits every living enemy whose queued action hits the repelled target, in line order, with the side's pips. Shields absorb it.
7. A side whose base side has stasis ignores every change to it for the fight.
8. A pip change skips blank sides, and pips have no floor.
9. rescue readies the die when the action leaves alive an ally who was going to die to the queued enemy actions and is not going to any more.
10. defy adds the user's projected hp loss from the queued enemy actions, after shields, overkill included.
11. deathwish on a monster reads the same projection: it doubles when the projection has the monster at 0 hp or less [L].
12. While a mandatory side is unused, the hero turn can't end.
13. A sticky die stays locked through unlock and unlock-all.
14. Shields absorb pain, including shields the same side's self shield just gave.
15. bloodlust adds the number of living opposing units below max hp.
16. Rampage counts the source's own death as a kill.

**Q3 facts (oracle, 2026-12-13).** The numbers are the ones the Q3 plan cites.
1. The history records each use's side as it stood just before the use: its pips after side changes, copies, and user and history bonuses, before any per-target multiplier, and its keyword list including copies. Cantrip and monster uses are recorded the same way.
2. pair and trio compare the side's running value at their position in the keyword list, not its printed pips. Authored sides keep their authored order. A blank previous die never matches [L].
3. inspired uses the same running value and holds only if the previous die's recorded pips are strictly greater.
4. chain compares keyword lists: the previous die's recorded list against this side's current list, copies included. The effect type is not a keyword, so a plain side never chains. chain itself counts.
5. focus is a per-target multiplier: a target qualifies if it was the previous die's chosen target (cleave and descend count only the chosen one; a self-targeted die matches its user). An untargeted previous die, or none, matches nothing.
6. echo runs before every pip bonus: it sets the pips to the previous die's recorded pips, overwriting items and growth. With no previous die it does nothing. After a blank or 0-pip die it sets 0, so the side is unusable.
7. copycat copies the previous die's recorded keyword list and stays on the side. Added keywords go in by priority: effect keywords before conditionals, user and history bonuses after the existing user ones, target conditions last. The copies are live.
8. Spells are not dice uses: they enter no history and don't change the previous die.
9. Monster uses enter the same history, which clears only at turn start. A monster's chain, inspired, focus and first may read the last hero die instead of the monster before it [L]; no base monster side has them.
10. Readying a multi-use die (rampage, rescue) resets its use count: it gets all its uses again, on any use.
11. A multi-use die's later use reads its side as it is then: growth applies, and the history counts its own earlier use, so its pair compares against its first use. With single use the side blanks after the first use.
12. copycat copying double or quad use gives the copycat die the extra uses.
13. A cantrip picks uniformly from its recommended targets, or from every valid target if none: damage, every enemy; shield, allies projected to take damage; heal, allies below max hp; a side with the damage or mana gain keyword (and others Q doesn't ship), any valid target. cleave and descend add the legal neighbours of the recommended targets.
14. Cantrips fire in the order the dice stop moving, each on the state the ones before it left. A locked die doesn't roll, so doesn't re-fire.
15. Cantrips fire on the initial roll and on every reroll, after the monsters have committed.
16. A cantrip with no valid target does nothing: no after-use keywords, no history. One that fires enters the history with its chosen target, and doesn't use the die.
17. Only hero dice fire cantrips [L]; no base monster side has one.
18. After-use keywords run after a cantrip: a single-use cantrip side blanks for the fight.
19. fierce compares the target's current hp with N, that target's own value after its multipliers, right after each target's hit. A hit fully absorbed by shields still flees a target already at or below N.
20. A fierce hit that leaves the target at 0 hp or less kills it: flee needs hp above 0.
21. A fled unit counts as dead from then on and leaves the line when the action ends. The fight is won when no monster remains, fled and dead alike.
22. No base monster side has fierce [L]. A fierce side isn't restricted by team, and a fled hero counts as dead; base fierce sides all target enemies.
23. When a monster flees, its queued action is skipped and the incoming-damage preview updates at once.
24. Base hero sides (a static scan of side slots [L]): pair and trio on mana sides; copycat on 1-pip damage and shield sides; cantrip on 1-pip damage and mana sides, among others; double use on 2-pip damage and heal sides; quad use on 1-pip damage; fierce on one 2-pip damage single-use side.

**Q4 facts (oracle, 2026-12-13).** The numbers are the ones the Q4 plan cites.
1. Fits: poison, regen, vulnerable, weaken, boost, smith, perma boost, petrify, vitality and cleanse need pips and a target; self cleanse needs pips and no target; exert and duplicate fit any non-blank side; the four inflicts need a target and no pips; plague needs pips. None restricts the target's team: the side picks it. Base sides [L]: poison and weaken on low hero damage and many monster damage sides, petrify and inflict death on monsters only, regen, boost, smith, vitality and cleanse on hero heal and shield sides, exert on big damage of both teams.
2. N is each target's own value after its target multipliers (engage poison on a full-hp enemy: damage 4, poison 4). Self keywords use the frozen self amount, applied with the self effects before the hits. Plague adds the poison stacks (not net of regen) on every living unit of both teams, the user included, fled units excluded, frozen at action start.
3. Status keywords land even when shields absorb the whole hit, on a target already at 0 hp or less in the same action, and on a heal or shield side that healed or shielded nothing. They don't land on a dodged hit or a target value of 0 or less.
4. Upkeep, per unit: net poison and regen, then end-of-turn effects, then that unit's timers tick. Monsters first, then heroes, each in line order [L]. Deaths are decided once, after the whole upkeep. If the last monster and the last hero die together, it is a win. Poison placed at that round's enemy phase counts at that upkeep.
5. Buffs merge only with the same duration and the same first-tick skip: same-status weakens sum into one entry with one timer, and vulnerable merges the same way. Boost and smith never merge. Only poison, petrify, weaken and inflicts are cleansable.
6. Only a monster die placing a finite buff on a hero skips that buff's first tick. A hero's buff on another hero expires at that round's upkeep. A hero cantrip acts as any hero die.
7. Weaken, boost and perma boost skip blank and stasis sides, and change the pips that keywords read (a boosted 1-pip poison side poisons 2). Smith matches sides of damage or shield type, or carrying the damage or shield keyword.
8. A committed side at 0 pips or less does nothing at all (no use, self effects or after-use) but still enters the history. A side turned blank has no pips, so it runs: the die is used and after-use fires, and nothing else happens.
9. Vulnerable adds to each damage instance the unit itself takes after shields, repel and monster attacks included. Two vulnerable 2 merge to +4. Cleave neighbours use their own vulnerable.
10. Petrify adds exactly its amount to the list, surplus as empty entries; the list can grow past 6. A natively blank or stasis side still takes an entry; on stasis the stone never shows.
11. The cleanse budget resets at the unit's turn start and lasts until that round's upkeep, so leftover budget blocks debuffs a monster places in the same round's enemy phase. Two cleanses add. Weaken drops by N; one inflict costs 1, newest first. Cleanse can't remove exert blanks. Self cleanse is cleanse on the user, before the hits.
12. An exerted hero's die locks itself when it lands blank, and can still be unlocked by hand. A monster that exerts itself is blank through its next round [L]. Stasis sides are immune [L]. Exert mid multi-use ends the uses.
13. Duplicate changes every side of every living hero, the user included, until that round's upkeep. The copy carries the used side's frozen pips and keywords, minus static bonuses, and keeps duplicate [L]. Used dice stay used; dead heroes and stasis sides are unaffected. Single use or growth after the use change the user's own side at that position [L].
14. An inflict that doesn't fit a side, or meets a stasis side, is dropped. A second inflict of the same kind does nothing and doesn't refresh. A hero's inflict on a monster works that round: inflict pain hurts it by its side's pips when it acts, inflict single use blanks that side for the fight. Inflict death kills the hero when it uses a die, as a kill by the action.
15. Vitality applies after the side's own heal, so the heal caps at the old max. The extra max hp lasts the fight. It has no dead check [L].
16. Plague: see 2.
17. The projection covers the queued monster actions plus the upkeep, so poison a queued action places counts. Deathwish, rescue and pass 1 use it; eliminate and heavy use hp after net poison. Defy and the incoming-damage number exclude poison [L for other displays].
18. Slice & Dice shows vulnerable, weaken, regen, petrified, inflicted, exerted, boost and smith as per-unit entries with numbers; poison isn't a panel buff [L].
19. Surprises restated: only poison, petrify, weaken and inflict cleanse; weaken and boost change keyword reads; buffs with different first-tick skip never merge; a 0-pip side acts as nothing but enters the history; the petrify list grows past 6; duplicate overwrites every side of every living hero; victory beats loss.

## 21. Unknowns: policy for the port

Spec Q's rule: when a fact matters to a shipped keyword and the oracle can't settle it, the builder rules a best guess, logs it as a ruling in the phase plan, and marks it here as "unknown, ruled X".

Q2's unknowns (rulings in [the Q2 plan](../plans/Q2.md), Design, "Departures and rulings"):
- **Hit order of a multi-target action** (ruling 2). Unknown, ruled: the chosen target first, then the other targets top to bottom.
- **Projection inside a projection** (ruling 3). Unknown, ruled: in a nested projection deathwish is false, defy is 0 and rescue never fires.
- **cleave + descend on one side** (ruling 4). Unknown, ruled: the side hits the union of both shapes.
- **Stored hp of a unit killed above 0 hp** by death or guilt (ruling 6). Unknown, ruled: its health is set to 0.
- **Ref §13.3's E19 example** (ruling 10). Example inconsistency, ruled: pass 2 keeps projected-dead heroes as the rule says. The golden test pins Ref's numbers with H4 actually dead, and a second row has H4 only projected dead.

Q3's unknowns (rulings in [the Q3 plan](../plans/Q3.md), Design, "Departures and rulings"):
- **Cantrip order within one roll** (ruling 1). Slice & Dice fires cantrips in the order the dice stop moving (Q3 fact 14), which is physical. Unknown, ruled: heroes top to bottom.
- **Monster history reads** (ruling 2). Unknown, ruled: a monster's chain, inspired and focus read the previous entry of the history, like a hero's (Q3 fact 9's [L] says they may read the last hero die). No monster side has them.
- **Cantrip with descend** (ruling 5). Unknown, ruled: the unit directly above a recommended target joins the pool, since its descend reaches the target (Q3 fact 13 says "neighbours").

Q4's unknowns (rulings in [the Q4 plan](../plans/Q4.md), Design, "Departures and rulings"):
- **Order of side changes** (ruling 2). Unknown, ruled: fight layers, duplicate, petrify, exert, pip deltas, then inflicted keywords. A petrified or exerted side stays blank under a duplicate.
- **Duplicate's copy** (ruling 3, amended by the Q4 final review). Unknown, ruled: the used side with its fight layers, any duplicate it held and copycat's copies, but without the user's own turn-scoped pip deltas, smith and inflicted keywords; every holder, the user included, then applies its own statuses and user bonuses once. Q4 fact 13 [L] says "frozen pips minus static bonuses". A single use or growth on the used side changes the user's own side under the copy, which the copy hides until it ends (fact 13 [L] says it shows at once; follows ruling 2's order).
- **A second duplicate in one turn** (ruling 4). Unknown, ruled: it replaces the first.
- **A second exert with the same tick status** (ruling 9). Unknown, ruled: it does nothing.
- **Repel against a committed side gone blank or to 0 pips** (Q4 final review). Unknown, ruled: no repel damage, since that side does nothing when it acts (Q4 fact 8) and so would hit nobody.
