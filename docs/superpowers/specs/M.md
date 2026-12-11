# M: Recallable enemy targeting arrows

## Intent

Enemy intent arrows vanish before the player can use them. Today they are
drawn only in `DicePhasePreview` (`ui/renderer/derive.go`), and the first click
anywhere ends preview (`internal/app/app.go`, `pollCombatInput`). So the arrows
disappear exactly when the player starts choosing dice, and there is no way to
bring them back. The player needs to see who each enemy will hit while
deciding what to do.

## Reference behaviour (Slice & Dice 3.3.14, via the oracle)

- The arrows flash when a monster's die lands and fade in about 1.3 s. They are
  not persistent, and no setting makes them persistent.
- While the player is rolling or targeting, they come back at full strength
  with no fade:
  - holding Tab, or holding the red on-screen "target button", shows all of
    them;
  - opening an enemy's die panel shows that monster's arrows;
  - opening a hero's panel shows the arrows aimed at that hero.
- They are redrawn every frame from the current state, and dead monsters get no
  arrow.
- The target button is shown only when heroes share a colour, unless a "target
  button" option is on. It is greyed out in phases that don't allow targeting
  display.

## Goals

- During `DicePhasePlayerCommand`, enemy intent arrows can be recalled at any
  time:
  - **Hold Tab** shows all enemy intent arrows, dashed, the same set preview
    shows.
  - **Hold the target button** does the same.
  - **Hover an enemy** (panel or die) shows that enemy's intent arrows.
  - **Hover a hero** (panel or die) shows the enemy attack arrows aimed at that
    hero.
- The preview phase is unchanged: all intent arrows until the first click.
  This is our equivalent of the Slice & Dice flash.
- The player's own solid arrows from the schedule keep drawing as today,
  alongside any recalled intent arrows.
- Arrows whose source or target has died are still hidden (`arrowEnds`).

## Non-goals

- Always-on arrows, and an "always show" setting (options 2 and 3 were
  rejected).
- A fade animation on the preview arrows.
- Re-targeting when a target dies, and live prediction of the attack outcome.
  We have no redirects, and `EnemyTargets` is fixed for the round.
- Recall during execution or round end. Slice & Dice allows it only while
  rolling or targeting.

## Anti-goals

- Arrows appearing while the player isn't asking for them in the command
  phase. That is the clutter that hold-to-show avoids.
- Putting hold or hover state in the TEA Model. It is presentation input, like
  `hoveredUnitID`, and stays in `App`.

## Approaches

1. **Slice & Dice style (picked):** hold Tab or the button for all arrows;
   hover for one unit's arrows. It is faithful to the reference and keeps the
   board clean.
2. **Always on:** simplest, but busy with many enemies, and it departs from the
   reference.
3. **Option 1 plus an "always show" setting:** more surface than is needed now.

The user picked 1.

## Design

- **Renderer:** `Arrows` takes a small view value, `ArrowFocus{All bool;
  UnitID string}`. In `DicePhasePlayerCommand` it appends the intent arrows:
  - all of them when `All` is set;
  - when `UnitID` is an enemy, the ones whose source is that enemy;
  - when `UnitID` is a hero, the attack arrows whose target is that hero.

  The intent set is built with the existing `previewArrows` logic. Preview
  behaviour is unchanged. Execution and the other phases ignore the focus.
- **App:**
  - `All` is true while Tab is held or the left mouse button is held on the
    target button.
  - `UnitID` is the existing `hoveredUnitID`.
  - The focus is passed to `RenderEbiten` next to `diceOut` and `bump`.
- **Target button:** a small red "target" control in the combat centre area,
  shown throughout combat. It is red and active in `DicePhasePlayerCommand`,
  and grey otherwise. Pressing it must not count as a board click: no die
  deselect, no execution advance. It is always shown because we have no
  duplicate-colour rule and no options for it.

## Left to the builder

- The button's exact position and size, and its hit region. Read the ebitenui
  widgets or follow the existing spell-bar hit-region pattern.
- Whether `ArrowFocus` lives in `renderer` or joins an existing view struct.
- Test layout: derive tests for each focus case, plus an app test that Tab and
  the button set `All`.
