# M: Enemy intent display, as in Slice & Dice

## Intent

Enemy targeting arrows vanish before the player can use them. Today:
- `ui/renderer/derive.go` draws intent arrows only in `DicePhasePreview`;
- the first click anywhere ends preview, and there is no way to bring them
  back.

The user wants the arrows to behave as they do in Slice & Dice 3.3.14 (the
reference). That means the whole intent display:
- how the lines are drawn;
- what shows them;
- how long they last;
- the panels that call them up;
- the always-on target marks.

It does not mean one convenient slice of it. Every place we knowingly differ
from the reference is listed under **Divergences** with its reason.

The first version of this spec (hover recalls arrows) was wrong. The reference
never shows arrows on hover. That version was built, rejected and deleted.
Plan id M1 is burned.

## Reference behaviour (oracle, Slice & Dice 3.3.14)

Tags as the oracle gave them: [code] or [inferred].

### R1. Intent lines
- Only monsters draw lines. A hero's selected, aimed or used die never draws
  a line. [code]
- The line is straight and dotted:
  - rectangular dashes of 5 with gaps of 2;
  - it scrolls along its length at one full period per half second;
  - there is no arrowhead. [code]
- It runs from the left-edge midpoint of the monster's panel to the
  right-edge midpoint of the target's panel. There is one line per unit the
  monster's planned action hits, and lines to one target overlap with no
  offset. [code]
- Thickness is the monster's current face value + 1, clamped to [2, 40].
  [code]
- Colour is the targeted hero's colour, with alpha equal to the panel's arrow
  strength. There is no colour per effect type. [code]
- Lines are recomputed every frame from the current plan. A dead monster
  draws nothing. Whether a line goes to a dead hero is unknown. [code /
  unknown]
- A line is drawn only to a target on the opposite side. A monster's action
  on an ally or on itself (shield, buff, heal) draws no line and no tick; the
  only sign of it is the face text in the explanation. [code]
- **Units:** every length is in virtual pixels. The game renders a virtual
  screen at an integer scale factor `s = max(1, min(floor(long/290),
  floor(short/155)))`. At 1280×720, `s` = 4 and the virtual screen is 320×180.
  A regular panel is 84×24 virtual. [code]

### R2. Arrow strength
Each panel has an arrow strength in [0, 1]:
- A monster's panel draws its own lines.
- A hero's panel draws the line from every monster targeting that hero.
- The same line can be drawn by both panels.

What sets the strength:
- **Die lands:** that monster's panel goes to 1 and fades linearly at 0.75/s,
  so it is gone in about 1.33 s. Real time, not phase. [code]
- **Tab held:** in player rolling or targeting only. Every hero panel goes to
  1 with no fade. On release every hero panel goes to 0. [code]
- **Target button held:** works in every phase, even when the button is grey.
  Every hero panel goes to 1 with no fade; on release every hero panel goes
  to 0. [code]
- **Enemy explanation opened:** that monster goes to 1 with no fade. [code]
- **Unit's die panel opened:** that unit goes to 1 with no fade. [code]
- **Explanation closed:** every unit goes to 0, unless a die panel is then the
  top panel. [code]
- **Die panel closed:** that unit goes to 0. [code]
- **Hover:** shows nothing. [code]
- **Pause menu open:** Tab does nothing, and the button is under the dimming
  layer. Releasing Tab or the button still zeroes the arrows. [code /
  inferred]
- **End-turn confirm up:** Tab still works in player targeting, and the
  button still works. [code]

### R3. Target ticks
- These are always visible, with no input and no fade. [code]
- Each is a thin vertical bar just outside the left edge of a monster's panel.
  There is one per hero the monster plans to hit, in that hero's colour.
- They sit in nested columns, and each successive bar is slightly shorter.
- Heroes have no ticks. [code]

### R4. Inputs that open and close panels

> Spec P replaces this for heroes in preview: a left-click ends preview and locks (P1).

A tap is a left click.

**Tap on a monster** (panel or die), with nothing selected, in any phase:
- If a hero panel is on top, it is closed first.
- Tapping the same monster again closes its explanation.
- Otherwise the light panels are closed and the explanation of the monster's
  current face opens. [code]

**Tap on a hero, player rolling:**
- With no panel open, it toggles the lock.
- With any panel open, it only closes panels. [code]

**Tap on a hero, player targeting:**
- A usable die is selected.
- A used or unusable die opens that hero's die panel instead. Tapping it again
  closes the panel. [code]

**Tap on a hero, other phases:** opens that hero's die panel. [code]

**Tap on empty space:** closes the light panels; if none are open, deselects.
[code]

**Selection:**
- With a die or spell selected, tapping a unit uses the selection on it and
  does not open an explanation. [code]
- Selecting a die or spell closes the open panels. [code]

**Right-click on a unit:** toggles its die panel. It never selects or
targets. [code]

**Dead units:** taps do nothing. [code]

**Panels are light, not modal.** Tapping a panel closes it. [code]

**Panels together:**
- With a monster's die panel open, tapping that monster closes it. Tapping
  another monster closes it, then opens that monster's explanation. The first
  monster's arrows go off and the second's go on. [code]
- With a hero's die panel open, tapping a monster does the same. [code]
- Tapping a face inside a die panel opens that face's explanation above the
  die panel. Tapping the same face closes it, and tapping another swaps it.
  Closing that explanation leaves the die panel and its arrows on. [code]
- Opening a die panel first closes every light panel and clears any selected
  die or spell. It never changes locks. [code]

### R5. Panel content
- **Explanation:**
  - a small picture of the face and its text description;
  - the border is in the owner's colour;
  - keywords and passive traits are listed below;
  - it is placed near the unit's panel, or centred if it would run off the
    bottom. [code]
- **Die panel:**
  - HP, the die's faces, and the unit's portrait;
  - for a hero, items and levelling;
  - for an enemy, its rolled side.
  - It is placed under the unit's panel. Big or huge enemies, or a panel with
    no room below, get it centred. It opens with a 0.4 s scale animation and
    closes with a 0.3 s one. [code]

### R6. Target button
- **When it exists:** only if two or more heroes share a colour, or the
  "target button" option is on (off by default; its description is "always
  show the red targeting button at the top to show monster targeting"). [code]
- **What it looks like:** a small square button with a reticle icon, at the
  top centre. [code]
- **Colour:**
  - red in player rolling and targeting;
  - faint grey (half strength) in other phases, where it still works. [code]
- **The option:**
  - It is saved to the settings file on every toggle and read back at
    startup.
  - It is a checkbox in the options. Its description shows in a popup on
    right-click of its label.
  - Toggling it in a fight shows or hides the button at once. [code]

### R7. Desktop help
The targeting entries are:
- "tab: show targeting"
- "1-5: select heroes"
- "1-9 (+shift): target"
- "z: undo" [code]

## How our game maps onto the reference

### Phases

| Reference phase | Our phase |
|---|---|
| Enemy rolling | `DicePhasePreview` |
| Player rolling | `DicePhasePlayerCommand`, not all dice locked (the lock phase) |
| Player targeting | `DicePhasePlayerCommand`, all dice locked (dice use) |
| Enemy resolution | `DicePhaseExecution` and `DicePhaseRoundEnd` |

### Monster plan
- An enemy's attack is `EnemyTargets[enemy]`. Its face is the first damage
  die in `RolledDice[enemy]`, as `previewArrows` takes it today.
- An enemy's defense (`EnemyDefenseTargets`) targets an ally or itself. Per
  R1 it draws no line and no tick, and shows only in the explanation text.
- Both maps are already pruned when a source or target dies. A pruned entry
  draws nothing.

### Scale
- We convert the reference's virtual pixels with its own formula, applied to
  our screen size: `s = max(1, min(W/290, H/155))`, integer division.
- So at 1280×720 the dash is 20 px, the gap 8 px, and a 3-damage line 16 px
  thick.

### Unit size
- The reference's small, regular, big and huge map to our `combat_width` 1, 2,
  3 and 4+.
- "Big or huge" is `combat_width` ≥ 3.

### Hero colour
- Our heroes have no colour of their own: every hero panel is `colorPlayer`.
  So every line and tick to a hero is `colorPlayer`.
- Because every hero shares one colour, the reference rule "two or more heroes
  share a colour" holds whenever the party has two or more living heroes. The
  target button then always exists.

### Die lands
- Our enemy dice have no landing animation. They appear when the round's
  preview first draws.
- So the moment an enemy's die lands is the first frame the app shows that
  round's preview. Its fade starts then.

## Goals

### G1. Intent lines (R1)
- Replace today's arrows with reference lines:
  - dotted and scrolling, with no arrowhead;
  - from the enemy's left-edge midpoint to the hero's right-edge midpoint;
  - thickness (value + 1, clamped to [2, 40]) × `s`;
  - dash 5×`s`, gap 2×`s`;
  - one dash-plus-gap period scrolls past every 0.5 s.
- **Colour:** `colorPlayer`, with alpha × strength.
- **Which lines:** one per planned attack (`EnemyTargets`) only. A
  defense draws none.
- **Which panels draw them:** an enemy panel with strength above 0 draws its
  own line. A hero panel with strength above 0 draws every line aimed at that
  hero.

### G2. Hero lines removed
- The solid player-activation arrows drawn from `Schedule` go. Heroes never
  draw lines (R1).

### G3. Arrow strength per panel (R2)
App view state holds a strength per unit. It is set and cleared exactly as R2
says, with our phase mapping. Tab works only in `DicePhasePlayerCommand`; the
button works in every phase.

### G4. Target ticks on enemy panels (R3)
- They are always drawn.
- Each enemy has at most one hero target (`EnemyTargets`), so it has at most
  one tick.
- The bar is in `colorPlayer` and drawn just left of the enemy panel.
- Defense targets are not heroes, so they get no tick.

### G5. Enemy explanation and die panels (R4, R5)
App view state holds the open light panels, as a stack:
- an enemy's explanation alone;
- or a die panel, optionally with a face explanation on top of it.

**Clicks inside a die panel:**
- Clicking one of its faces toggles or swaps that face's explanation on top.
- Clicking elsewhere on the die panel closes it, and the explanation on top
  with it.
- Closing only the face explanation keeps the die panel and its arrows.

**Click routing** (left click unless stated):
- **An enemy, nothing selected, any phase:**
  - If that enemy's explanation or die panel is open, it closes it.
  - Otherwise it closes every light panel and opens the enemy's explanation.
    The old panels' arrows go off and this enemy's go on.
- **A hero, lock phase:**
  - with no panel open, it toggles the lock as today;
  - with any panel open, it only closes panels.
- **A hero, dice use, nothing selected:**
  - a selectable hero is selected as today, and selecting closes panels;
  - a hero that is activated or has only blank dice toggles its die panel. A
    mana-only hero keeps today's `ManaDieUsed`.
- **A hero, preview, execution or round end:** toggles its die panel.
- **Empty board:** closes panels if any are open, and does nothing else that
  click. Otherwise it behaves as today.
- **A panel itself:** closes it.
- **Right-click on a unit:** toggles its die panel, wherever spec F's
  right-click does not already apply. See D3. Opening a die panel closes the
  light panels first and clears a selected spell; a selected die is already
  handled by D3.
- **Dead or absent units:** do nothing.
- **Selecting a die, spell or mana die**, by click or key, closes the panels.

**Panel content:**
- The **explanation** shows:
  - a small face box drawn like the unit's die;
  - one description line generated from the face, e.g. "Deal 3 damage",
    "Shield 2", "Heal 2", "Add 1 mana", "Blank";
  - the target's name, as in "Deal 3 damage to Archer".

  Its border is in the owner's colour (`colorPlayer` / `colorEnemy`).
- The **die panel** shows:
  - the unit's display name and an HP bar with shields;
  - the faces of its die, in the cross net that `RenderDiceNet` draws;
  - for an enemy, its current face, marked.

  We have no portraits or levelling.
- **Placement:** under the unit's panel, or centred on the board if there is
  no room below. Big enemies (`combat_width` ≥ 3) are centred.
  - The die panel opens with a 0.4 s scale animation and closes with a 0.3 s
    one.
  - The explanation has no animation.

### G6. Target button (R6)
- **Existence:** shown when two or more living heroes exist, or the new
  `Settings.TargetButton` is on.
- **The setting:**
  - False by default.
  - Saved to `settings.kdl` as `targetbutton <bool>` and loaded at startup.
  - A pause-menu row labelled "Target button", placed before Quit, so
    `PauseMenuItemCount` becomes 5.
  - Cycling it goes through `SettingValueCycled`.
  - While the cursor is on that row, the pause overlay shows the reference
    description under the menu (D9).
- **Hold rules:**
  - Holding counts only while combat is active, not paused.
  - Tab counts only in `DicePhasePlayerCommand`, and it does count while the
    end-turn confirm is up.
  - The checks run every frame, before any input early-return. When the hold
    ends, every hero panel goes to 0, including when pausing ends it.
- **Look and place:** a small square button with a reticle, top centre of the
  board.
  - It is red in `DicePhasePlayerCommand`;
  - otherwise it is grey at half alpha and still works.
- **Clicks:** a click on the button never reaches the board. It does not end
  preview, advance execution, deselect or toggle a lock.

### G7. Keys text (R7)
- The combat keys line gains "TAB=Targeting".
- The lock-phase and dice-use hints mention right-click for info.

## Divergences (kept on purpose)

- **D1. Preview still waits for a click.** It is our step, from spec C. The
  lines still fade 1.33 s after the round's dice appear, exactly as in the
  reference, so preview no longer shows arrows for its whole length. The
  ticks (G4), Tab, the button and the panels replace that.
- **D2. In preview, execution and round end, a click on a unit opens a panel.**
  A click on empty space with no panel open continues, as today. The
  reference has no click-to-continue to collide with.
  Spec P replaces this for heroes in preview: a left-click ends preview and locks (P1).
- **D3. Right-click keeps spec F's meaning where it applies.**
  - With a selection, it deselects (spec D/F).
  - In dice use with rerolls left, a non-activated hero's box unlocks it
    (spec F, Q4).
  - Only otherwise does it toggle the die panel.

  The reference's right-click always opens the die panel. Spec F is a
  decision the user made.
- **D4. Clicking a friendly hero with a die selected keeps spec F's switching
  and aiding.** The reference never switches selection.
- **D5. No explanation opens when a hero die is selected.** In the reference,
  selecting opens one and closing it deselects. That would undo spec F's "an
  empty-space click keeps an unfired selection".
- **D6. No target highlights, ready-to-use hint, arrow projectiles, keyword or
  passive panels, portraits, items or levelling in the die panel, or
  smartphone long-press.** Either we have no such data (keywords, passives,
  portraits, levelling), or they are separate display features (highlights,
  hints, projectiles), not the intent display. They are not this spec.
- **D7. Redirects, cleave, descend, Eliminate/Heavy targeting and re-rolling a
  target on reload.** We have no such mechanics. Enemy target choice is
  unchanged.
- **D8. The arrows' colours stay ours.** Every hero is `colorPlayer` and every
  enemy is `colorEnemy`, because we have no per-hero colours.
- **D9. The option's description.** The reference shows it in a right-click
  popup on the checkbox label. Our pause menu is driven by the keyboard, so
  the description shows under the menu while its row is selected.
- **D10. Pause stops holds at once.** In the reference, a hold that began
  before pausing lasts until release. Ours ends when the pause begins, and
  the dimmed overlay covers the board anyway.

## Non-goals

- Changing how enemies choose targets, when targets are pruned, or any Msg
  that Update handles.
- Hover behaviour. The stats sidebar stays as it is, and hover never shows
  arrows.

## Anti-goals

- Arrows that show without the input the reference requires.
- Arrows that stay on after the input that holds them ends.
- Panel or arrow state in `tea.Model`. It is view state, like
  `hoveredUnitID` and `DiceTweener`.
- A click that opens or closes a panel also changing the game state (a lock,
  a selection, a phase).

## Constraints

- TEA:
  - no new Msgs for view state;
  - `Settings.TargetButton` is game state, and changing it goes through the
    existing `SettingValueCycled` path.
- Ebitengine calls are checked against the module cache source (CLAUDE.md).
- The renderer stays pure over its inputs. Time (`now`) and view state come in
  as arguments.

## Approaches

1. **Faithful intent display with our panels (picked).**
   - Strength per panel, and lines drawn from it.
   - Ticks, Tab and the button.
   - Click and right-click open explanation and die panels, routed around
     decisions from specs C, D and F.
2. **Hold-only recall (the deleted M1).** Tab and the button only. It misses
   the per-unit recall and the ticks the reference uses, and it is what the
   user rejected as downscoped.
3. **Always-on lines.** The reference has nothing like it, and the user
   rejected it.

## Left to the builder

- The exact geometry of the tick bars, the reticle icon, and the panel sizes
  at our scale.
- Where the view state lives in `internal/app`, as one struct or a few.
- How the line-scroll phase is computed from `now`.
