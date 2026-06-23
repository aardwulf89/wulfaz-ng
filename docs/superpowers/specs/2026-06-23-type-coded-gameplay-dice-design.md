# Type-coded Gameplay Dice

## Goal

Board dice (rendered per unit per roll during combat) should show a **type
letter + value, colored by type** — `D3` red, `H2` green, `S1` blue — matching
the cosmetic right panel, instead of the current plain white number. Blank faces
keep the existing red X graphic. The die box outline continues to encode
**state** (locked / selected / fired / blank), independent of type color.

## Background / Current State

- **Right panel** (`ui/layout/dicenet.go`) already renders type-coded faces:
  `formatDieFaceLabel` → `"D3"/"H2"/"S1"/"x"` and `getDieFaceColor` →
  damage `#FF5050`, heal `#50FF8C`, shield `#508CFF`, blank gray `#646464`.
  These are private to `ui/layout`.
- **Board dice** (`ui/renderer/ebiten.go`) draw via a single path:
  `drawUnitDice` → `drawDieBox` → `drawPips`. `drawPips` (a misnomer) draws the
  face **value as a white number**; blank faces draw a red X via `drawRedX`. The
  box outline color comes from `getDieState` and encodes state, not type. Result:
  a damage `3` and a heal `3` are visually identical on the board.
- Neither UI package imports the other; `ui` is unconstrained per CLAUDE.md.
- `DrawTextColor` already exists in `ui/renderer/font.go`, so colored text on the
  board is already supported.

## Design Decisions

- **Color placement:** type color goes on the **letter+number text only**. The
  box outline keeps showing state. Both pieces of information stay visible.
- **Blank faces:** keep the existing **red X graphic** on the board (the panel's
  gray `"x"` is unchanged in the panel).
- **Single source of truth:** the type→letter and type→color mapping is defined
  **once** and shared by board and panel, so they cannot drift. The panel's
  values are canonical.

## Components

### 1. Shared die cosmetics — `ui/renderer/dieface.go` (new)

Single source of truth, exported:

- `DieFaceLabel(face entity.DieFace) string`
  - `DieDamage` → `"D" + value` (e.g. `"D3"`)
  - `DieHeal`   → `"H" + value`
  - `DieShield` → `"S" + value`
  - `DieBlank`  → `"x"`
  - default    → `"?"`
  - (Identical behavior to the panel's current `formatDieFaceLabel`.)
- `DieTypeColor(t entity.DieType) color.Color`
  - `DieDamage` → `#FF5050`
  - `DieHeal`   → `#50FF8C`
  - `DieShield` → `#508CFF`
  - `DieBlank` / default → gray `#646464`

The canonical type color constants live in this file.

### 2. Board rendering — `ui/renderer/ebiten.go`

`drawDieBox` content branch:
- **Blank** → `drawRedX` (unchanged).
- **Non-blank** → draw `DieFaceLabel(face)` centered in the 24px box using
  `DrawTextColor(..., DieTypeColor(face.Type))`.

Replace `drawPips` (which draws a plain white number) with `drawDieLabel`, a
helper that centers the colored label in the box. `"D3"` is ~12px wide at the
12px font, so it fits in the 24px box with centering. `getDieState` and the
outline-drawing logic are **untouched**.

### 3. Panel refactor — `ui/layout/dicenet.go`

- Add import of `wulfaz/ui/renderer`.
- Replace `formatDieFaceLabel` calls with `renderer.DieFaceLabel`.
- Replace `getDieFaceColor` calls with `renderer.DieTypeColor`.
- Delete the now-duplicate private color vars (`colorDiceNetDmg`,
  `colorDiceNetHeal`, `colorDiceNetShld`, `colorDiceNetBlank`) and the two
  private functions.
- Panel-only colors (`colorDiceNetBg`, `colorDiceNetCell`, `colorDiceNetGrid`)
  stay local.

## Data Flow

Unchanged: `model.CombatModel.RolledDice[unitID]` → `RolledDie.CurrentFace()` →
`drawDieBox`. Only the pixels drawn inside the box change. No model, msg, or
layer changes. `ui` stays unconstrained.

## Testing

- **Unit test** `DieFaceLabel`: table-driven over each type + a couple of values
  → expected string (including blank → `"x"` and an unknown type → `"?"`).
- **Unit test** `DieTypeColor`: each type → expected `color.Color` (and default
  → gray).
- **Visual verification:** run the app and confirm board dice show colored
  letter+number matching the panel; blanks still show the red X; outline still
  reflects locked/selected/fired state.
- `go build ./...` and `go vet ./...` clean.

## Out of Scope

Box tinting by type, restyling blank faces, dice animations, and any combat-logic
or model changes.
