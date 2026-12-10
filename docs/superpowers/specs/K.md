# K: Mana and Burst

## Intent

Port Slice & Dice's mana and casting loop (3.3.14, per the snd-oracle) as a
faithful baseline, cut down to one spell, Burst. Creative divergence comes in
later specs; this one copies the reference's rules.

The party gains mana by using mana faces during dice use, and spends it on
Burst: pick a target, 2 shield to a hero or 2 damage to an enemy. Two existing
heroes get mana faces so the loop shows up in real runs.

## Goals

- A shared party mana pool, per fight, with the reference's gain, carry and cap
  rules.
- Burst castable from the dice-use phase by mouse and keyboard, undoable like
  any other action.
- Mana faces on two heroes (cleric, archer), at all three levels.
- The sim bot uses mana faces and casts Burst, so balance reports reflect the
  feature.

## Non-goals

- Any spell other than Burst; a multi-spell list UI.
- Spell keywords: cooldown (once per turn), once per fight, deplete, channel,
  refund-if-saves.
- Cost modifiers (flat, multipliers, fixed, "Nth spell costs N").
- Mana keywords on faces: cantrip, boned, growth, decay, death, pain, bloodlust,
  pair, trio, duplicate, single-use, potion; the pool-doubling face; "gain N
  mana" riders on damage/shield/heal faces.
- Max-mana modifiers; mana from items, monsters, blessings or deaths.
- New heroes (Mage, Healer, ...).
- Enemy mana or enemy spells.
- Curses that disable or limit Burst.

## Anti-goals

- Mana credited on lock or at end of roll phase (the reference credits on use).
- Mana leaking between fights.
- Burst bypassing the normal target rules (dead units, commanders) or shield
  absorption.
- Model state that breaks `json.Marshal(model)` or undo replay.

## Reference rules being ported

From the oracle (S&D 3.3.14):

1. One mana pool for the party. Each fight starts at 0.
2. A mana face gives mana equal to its value, credited when the die is used in
   the dice-use phase. Locking credits nothing.
3. The pool may exceed 3 during the player's turn. At the end of the player's
   turn it is cut to the max stored mana, 3.
4. Ending the turn with more than 3 mana shows a confirm warning: "You can only
   keep 3 max mana".
5. Undoing a mana die removes its mana.
6. Spells are cast only in the dice-use phase, in any order with dice. Tap the
   spell, then a target. Cost is paid first, then the effect resolves at once.
   Not enough mana → cannot cast ("Not enough mana").
7. Burst: the default spell, owned by no hero. Cost 2. On a hero: +2 shield. On
   an enemy: 2 damage, normal damage and shield rules. Castable repeatedly while
   mana lasts.
8. Burst appears when the pool is above 0 or any party hero has a mana face.
9. UI: mana as icons, one per point; icons beyond the max struck out. Spell cost
   as pips, filled for mana held, outlined for mana missing.

## Approaches

- **A. Pool on `CombatModel`, Burst hard-coded in `tea` (picked).** One `Mana`
  int and a `SelectedSpell` string on the combat model; Burst's cost and value
  are constants; casting reuses the dice effect path. Smallest change that
  ports the rules faithfully; the spell id string leaves room for B later.
- **B. Spells as KDL templates.** A `spells/` template dir with id, cost,
  target kind and effect. Generalizes, but it designs a spell schema from one
  example, and the non-goals rule out every other spell.
- **C. Burst through the trigger pipeline (`event`/`effect`/`resolve`).** Most
  general, but that pipeline is outside dice use today (spec G left it alone)
  and it would make one fixed spell the heaviest path in combat.

Picked A (builder's call, the user handed over the how: "port for
functionality, creative divergence later").

## Design

### Data

- `entity`: new `DieType` `DieMana = "mana"`. Templates accept `face "mana" N`
  for units and items (`validFaceType`).
- `model.CombatModel` gains:
  - `Mana int`: the pool. 0 at fight start.
  - `SelectedSpell string`: `""` or `"burst"`. Mutually exclusive with
    `SelectedUnitID`: selecting one clears the other.
- `model` constants: `MaxStoredMana = 3`, `SpellBurst = "burst"`,
  `BurstCost = 2`, `BurstValue = 2`.

### Msgs (all in `model`, `KindInput`, past tense)

- `ManaDieUsed{UnitID string; Timestamp int64}`: the player used a unit's
  mana face. Fires every unfired mana die on the unit, adds their values to
  `Mana`, logs "<unit> +N mana". If that leaves all non-blank dice fired, the
  unit is activated (same rule as `DiceActivated`). Rejected outside
  `DicePhasePlayerCommand`, for a used unit, or a unit with no unfired mana
  die.
- `SpellSelected{Spell string}`: rejected if the spell is unknown, Burst is not
  shown (rule 8), outside dice use, or `Mana < BurstCost`. Rejection is the
  "Not enough mana" case (no feedback beyond the dimmed button; matches spec D's
  "no feedback for no-op presses").
- `SpellDeselected{}`.
- `SpellCast{Spell, TargetUnitID string; Timestamp int64}`: requires
  `SelectedSpell == Spell`, `Mana >= cost`, and a target that passes the
  existing `CanTargetUnit` as it stands (alive and not a commander; commanders
  on either side are never targets, spec E Q1).
  Deducts the cost, clears `SelectedSpell`, then resolves through the same
  effect path as a die (`ApplyCompatibleDiceEffects` or a sibling that takes a
  synthetic face): damage with shield absorption on an enemy, `+2` shields on a
  player unit. Wulfaz has no rows, so there is no front-row restriction.
- `ManaDieUsed`, `SpellSelected` and `SpellCast` also require
  `AllPlayerDiceLocked`, enforced in Update (not only in the app), matching dice
  use. This keeps mana out of the rolling step: a mana die can't be used and
  then rerolled, and carried mana can't be cast before dice use starts.
- All four are logged for undo (`logUndo`), so undo restores the pool, the
  fired mana dice and Burst's effects. All four are blocked while the end-turn
  prompt is up (`blockedByEndTurnPrompt`).

### Turn end

- Auto-advance: today `PlayerCommandDone` fires on its own when
  `allPlayerDiceActivated` holds (after the last die resolves in
  `handleUnitDiceEffectsApplied`, and on all-blank rolls in `handlePreviewDone`
  and `handleRerollRequested`). Each of those sites, and `ManaDieUsed` when it
  activates the last unit, now auto-advances only if `Mana < BurstCost` too.
  Otherwise the turn stays open so the player can cast, and ends by End Turn as
  usual. A `SpellCast` that leaves all dice used and `Mana < BurstCost` also
  auto-advances. One helper (e.g. `turnSpent(combat)`) owns the condition.
- A mana die counts as a usable die for the end-turn prompt, as any non-blank
  face does.
- `EndTurnRequested` also enters the confirm state when `Mana > MaxStoredMana`,
  even with 0 usable dice. The prompt adds the line "You can only keep 3 max
  mana".
- On `PlayerCommandDone` the pool is cut to `min(Mana, MaxStoredMana)`. It is
  not touched at round end otherwise. A new fight (combat start) sets it to 0.

### Heroes

Each hero's mana face replaces a blank (or the weak sixth face).

| Hero | L1 | L2 | L3 |
|------|----|----|----|
| cleric | blank → mana 1 | heal 1 → mana 1 | heal 2 → mana 2 |
| archer | first blank → mana 1 | first blank → mana 1 | first blank → mana 2 |

Values are a starting point; the sim baseline delta is reported, not tuned to.

### UI (`internal/app`, `ui/`)

- Face label `M<N>`; face color violet (`#B070FF`), distinct from shield blue.
- Mana readout near the reroll/end-turn controls: one violet pip per point,
  pips beyond 3 drawn struck out, with "(max 3)" next to them. Shown only
  when Burst is shown (rule 8).
- A Burst button beside it: the name plus 2 cost pips, filled for mana held and
  outlined for missing. Dimmed when unaffordable; highlighted when selected.
- Mouse: clicking a unit whose die shows a mana face sends `ManaDieUsed`
  instead of `DieSelected`. Clicking Burst toggles selection. With Burst
  selected, clicking a valid unit (either side) sends `SpellCast`; right-click
  deselects.
- Keys: number keys / `` ` `` on a mana-face unit send `ManaDieUsed`. `Q`
  toggles Burst (the reference's first spell key). With Burst selected, keys
  pick a target as in spec D, default side enemy, Left Shift flips to the
  party. Backspace deselects.
- Hover-to-preview and targeting arrows for Burst: builder's call, keep
  consistent with dice targeting where cheap.
- Burst's presentation: impact and floating text on the target; there is no
  source unit, so no action bump.
- All Ebitenui/Ebitengine calls checked against the module cache, per CLAUDE.md.

### Sim

- `tea.Actions` lists `ManaDieUsed`, `SpellSelected`, `SpellDeselected`, and
  `SpellCast` candidates, so the shared action list, the bot and the cheats see
  them.
- The greedy bot uses mana faces and casts Burst when affordable, picking
  targets by the same scoring it uses for a damage or shield die of value 2.
  It need not reason about saving mana across turns.
- The report gains mana gained and Burst casts per run. Run
  `-save-baseline` before and `-baseline` after; include the delta in the PR.

## Constraints

- TEA rules in CLAUDE.md: Update pure, collections cloned, new Msgs
  past-tense, sealed and serializable, rejection tests as rows in
  `internal/tea/guard_test.go` built from `commandModel()`.
- Layers: changes sit in `entity`, `template`, `model`, `tea`, `sim`, `app`,
  `ui`; no new packages, no new import edges.
- KDL 1.0 templates.

## Left to the builder

- Whether Burst's effect reuses `ApplyCompatibleDiceEffects` with a synthetic
  face or a small sibling Cmd.
- Exact placement and sizes of the mana readout and Burst button in the
  combat layout.
- Bot scoring details beyond "treat Burst like a value-2 die".
- Log wording beyond the strings quoted above.
