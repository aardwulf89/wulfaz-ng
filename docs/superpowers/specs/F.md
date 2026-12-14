# F: Whole-Box Clicks in Dice Use

## Intent

In the rolling phase, a click anywhere on a player unit's box (die or panel)
toggles its lock (spec B). Once all dice are locked, only the small die rect
selects; the rest of the box only targets. Make the whole box the click target
in the dice-use phase too, so selecting, targeting and unlocking don't need a
precise hit on the die.

## Goals

- Left-click anywhere on a player unit's box selects, targets, switches or
  deselects, by the rules below.
- Right-click anywhere on a player unit's box unlocks its die.
  *Amended 2026-12-13 (spec R): right-click never unlocks; it cancels a
  selection, else opens the unit's die panel. `DieUnlocked` is gone.*
- Hints name the unit, not the die.

## Non-goals

- Keyboard input (spec D) is unchanged.
- Enemy-box clicks and empty-space clicks are unchanged.
- No `tea` or `model` change: no new Msgs, no guard changes. Update already
  validates every Msg the clicks send.

## Constraints

- `internal/app` only. Hit regions stay as `renderer` produces them (`"die"`,
  `"unit"`); locked dice draw inside their panel, so die ⊂ unit in this phase.

## Decided

Left-click on a player unit's box (its `"die"` or `"unit"` region), all dice
locked, evaluated in order:

1. **Nothing selected:** select the unit if selectable (not activated, has a
   non-blank die).
2. **A die selected, box is a legal shield/heal target** (selected unit has an
   unfired shield or heal die; target alive and not a commander; the selected
   unit itself counts): `DiceActivated` on it.
   *Locked (Q1).* Rejected: the die rect stays a re-select zone inside the box.
   Why: one meaning per box at a time, no misclick trap when aiming at a unit
   to shield it, matches the keyboard (a selection makes keys target).
3. **A die selected, box not a legal target, another unit:** switch the
   selection to it (`DieSelected`) if selectable.
   *Locked (Q2).* Rejected: fall through to the empty-space rule. Why: that
   click has only one useful meaning, and it saves a cancel.
4. **A die selected, box not a legal target, the selected unit itself:**
   `DieDeselected`.
   *Locked (Q3).* Rejected: do nothing. Why: matches the existing die toggle
   and lock toggle; deselecting loses nothing.
5. **Otherwise** (clicked unit not selectable): the existing empty-space rule —
   deselect if the selected unit has no unfired non-blank dice, else keep.

Right-click: a selection is cancelled first (unchanged). Otherwise, with rerolls
left, a right-click anywhere on a non-activated player unit's box sends
`DieUnlocked`.
*Locked (Q4).* Rejected: die rect only. Why: same small-target fix; right-click
with a selection cancels first, so it can't clash with targeting.
*Amended 2026-12-13 (spec R): the unlock is gone, as in Slice & Dice, where
nothing unlocks one die once dice use begins; right-click only cancels a
selection, and with none it opens the unit's die panel (spec M D3).*

## Open

None.

## Left to the builder

- *My call:* pull the left-click decision into a pure helper beside
  `lockToggleTarget` (e.g. `activationClick(regions, pt, combat, now)
  (model.Msg, bool)`) and the unlock target into another (or reuse the
  die-or-unit match), tested in `internal/app/click_test.go`.
- *My call:* hint wording — rolling: "LClick unit or 1-5/\` to lock/unlock";
  dice use: "LClick unit or 1-5/\` to select", "LClick unit or 1-5 to target",
  "RClick unit to unlock".
  *Amended 2026-12-13 (spec R): the unlock line is gone.*
