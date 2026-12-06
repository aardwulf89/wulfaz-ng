# D: Number-Key and Commander Controls

## Intent

Let a player run a whole combat turn from the keyboard, the way the reference
game (Slice & Dice 3.3.14, per the snd-oracle) does: number keys act on the
player's units, counted from the left, and the backtick key (`` ` ``) acts on the
commander.

## Goals

- Rolling phase and dice-use phase are fully playable with keys.
- Key behavior follows the reference, adapted to our horizontal board.

## Non-goals

- Teams of more than 5 non-commander units (keys 1-5 only; ignore larger rosters).
- Keys outside combat's rolling and dice-use phases. Inter-combat 1/2/3 choice
  selection is unchanged.
- Rebinding Enter, R, Esc, Y/N, or adopting the reference's Z undo, Space confirm,
  or Q-I spell keys.
- An error sound or other feedback for no-op presses.

## Constraints

- TEA: input polling lives in `internal/app/app.go`, which dispatches existing
  Msgs (`DieLockToggled`, `DieSelected`, `DieDeselected`, `DiceActivated`,
  `UndoRequested`, `UnlockAllDiceRequested`). No new Msgs or model state are
  expected.
- Ebitengine key constants and Shift detection verified against the module
  cache (`ebiten/v2@v2.10.6`), per project CLAUDE.md.

## Decisions

### Q1: Reference key model, plus `` ` `` for the commander

- **Rolling (not all dice locked):** number N toggles the lock of the Nth unit.
  `` ` `` toggles the commander's lock. Shift has no effect.
- **Dice use, nothing selected:** N selects the Nth unit's die; `` ` `` selects the
  commander's. A used unit or one whose dice are all blank is ignored (same rules
  as clicks). Once a die is selected, every key is a target pick (next bullet), so
  a second press of the same key targets that slot instead of deselecting; Backspace
  (Q5) or right-click deselects. *(Builder's call: the brainstorm wording also said
  "again deselects", which conflicts with targeting; the reference's targeting
  behavior wins.)*
- **Dice use, a die selected:** keys pick a target. Each die has a default side
  (Q3); holding Left Shift flips it. On the player side N is the Nth player unit,
  `` ` `` the player commander. On the enemy side N is the Nth enemy unit, `` ` ``
  the enemy commander (targetable only when all regular enemies are dead, existing
  rule). Target validity is the same as for clicks.
- Only Left Shift is the modifier (per reference).
- *Rejected:* number = left-click, Shift+number = right-click. It leaves enemies
  mouse-only and drops the default-side rule; the reference model allows full
  keyboard play.

### Q2: Living-only numbering

Key N maps to the Nth **living** non-commander unit of that side, counted left to
right in board order. When a unit dies, the units to its right shift down one key.
A key beyond the living count does nothing.
- *Rejected:* fixed board slots (matching our dead-units-stay-drawn board). The user
  chose fidelity to the reference.

### Q3: Default side for mixed dice

While the selected unit has any unfired damage die, the default side is enemies;
otherwise it is the player's own units. Left Shift flips. A split activation plays
as select, enemy number, then friendly number, with no Shift.
- *Rejected:* friendly-first, which makes every attack need Shift.

### Q4: Silent no-ops

A key press that does nothing gives no feedback, matching mouse clicks today.
- *Rejected:* an error sound now; no asset exists and mouse and keys would differ.
  An error sound for both is a possible later change.

### Q5: Backspace cancels a selection first

With a die selected, Backspace dispatches `DieDeselected`. Otherwise it keeps its
current behavior (undo, or unlock all).
- *Rejected:* mouse-only cancel; under Q1 a keyboard player could not recover from
  a wrong selection.

## Open decisions

None.

## Left to the builder

- Wording of the on-screen hint text for the new keys.
- Code structure (a pure key-to-unit mapping helper is advisable for testing).
