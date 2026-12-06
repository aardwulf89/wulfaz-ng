# E: Party Convergence

## Intent

Bring the party structure closer to Slice & Dice (3.3.14, per the snd-oracle):
a fixed party of 5 same-size units that never die permanently, HP that resets
every fight, level-ups as the main progression, and a vertical two-column
battle layout. Source note: `docs/notes/CONVERGENCE.md`.

Wulfaz keeps what is its own: commanders (as dice sources), the tiered fight
choice, and multiple enemy sizes.

## Goals

- The player always has exactly 5 units. No permadeath. The run is lost when
  all 5 die in one fight.
- Each fight starts at full HP; a unit that died in the previous fight starts at
  half.
- Rewards are level-ups and die-face upgrades; repair and recruit are gone.
- Combat is drawn as vertical columns: player on the left, enemies on the right.

## Non-goals

- Items. Equipment does nothing to dice today. A later spec makes items work and
  replaces face upgrades with them (the user's stated growth path).
- Reinforcements (enemies queued beyond the column budget).
- A run length or final fight. The run stays endless.
- Slice & Dice's random hero swap event, spells, keywords, or skip option on
  level-up screens.
- Player unit sizes other than medium.

## Constraints

- TEA rules in `CLAUDE.md`: Model stays serializable, Update pure, new Msgs
  past-tense and defined in `internal/model`.
- Changed or added Update guards get a row in `internal/tea/guard_test.go`, and
  `scripts/guard-mutants` must report 0 survived.
- Templates are KDL 1.0.
- UI calls are checked against the Ebitenui v0.7.3 / Ebitengine v2.10.6 module
  cache source.

## Current state (facts the design builds on)

- A fight ends only when a commander dies (`checkCombatEnd`,
  `internal/tea/model.go`). A dead player commander is revived at 1 HP (spec A
  D12). The enemy commander is targetable only after all its regular units die
  (F-167, `internal/tea/targeting.go`).
- Dead units are removed from combat at round end (F-152). After a win,
  `syncRosterAfterWin` keeps only survivors, so permadeath is real today. Damage
  carries between fights.
- Between fights: `PicksForTier` gives 1/2/3 reward screens for easy/medium/hard
  wins. Each screen draws up to 3 eligible events from `data/templates/events/`
  (`repair`, `recruit`, `upgrade_die`). Then the player picks the next fight
  from one encounter per tier. If no event is eligible, the screen is skipped
  and still uses a pick (spec A D10).
- The player can drag units to reorder between fights (`DragState`,
  `UnitDrag*` Msgs, `reorderRoster`, `computeInsertionIndex`).
- The board is horizontal, 10 spaces per side; `combat_width` (small 1,
  medium 2, large 3) sets a unit's width and, today, its dice count. The content
  validator rejects encounters wider than `BoardWidth` (10).
- Enemy AI picks targets uniformly at random, which already matches the reference.
- Starting roster: `player_command`, one `medium_mech`, one `small_mech`.
- Die face types: damage, shield, heal, blank.

## Decisions (the user's, locked in brainstorming)

**Q1. Commanders are dice-only.** On both sides a commander keeps its dice (and
the player's commander its reroll role) but has no HP and can never be targeted,
by enemies or by friendly heal/shield. A fight is lost when all 5 player units
are dead and won when all enemy (non-commander) units are dead.
- Rejected: commander as a 6th body with HP. It needs rules for "commander dead,
  units alive" and contradicts the note's loss rule.
- Reverses: spec A D12 (command revive; mutual command kill is a win); F-167
  (enemy commander targetable last); spec D Q1's `` ` `` targeting of the enemy
  commander (that key no longer has an enemy-side target).

**Q2. HP resets every fight.** Every player unit starts every fight at full max
HP. A unit that died during the previous fight (even if healed back mid-fight,
should that ever become possible) starts the next fight at floor(max HP / 2),
minimum 1. The penalty lasts one fight only.
- Rejected: ceil(max/2) (the note's wording; the user chose to match Slice &
  Dice); carrying damage over (current behavior).

**From the note (not separately questioned):** exactly 5 player units at all
times; no permadeath; drag reordering removed; all player units are medium size
(8 HP, `combat_width` 2, 2 dice).

**Q3. Five distinct role templates.** The 5 player units are 5 different
medium-size templates with different face mixes, one per role. The starting
roster is one of each, plus `player_command`, with no equipment.
- Rejected: 5 identical `medium_mech` copies; every unit would be interchangeable
  and damage-only at fight 1.

**Q4. Enemy column height budget.** The enemy column holds a total height of 10,
where each enemy's existing `combat_width` is its height (small 1, medium 2,
large 3). The existing validator check stays as is. No reinforcements.
- Rejected: Slice & Dice-style reinforcements (new mechanics; a later spec).
- Changes: `BoardWidth` becomes a height budget (same value 10; renaming is the
  builder's call). Spec A D11 "packed board order, left to right" becomes top to
  bottom.

**Q5. Tiered fight choice stays.** Easy/medium/hard still give 1/2/3 reward
picks. Only the reward pool changes.
- Rejected: Slice & Dice's single reward per win; it removes the run's main
  between-fight decision.

**Q6. Reward pool: level-ups and face upgrades.** Repair and recruit are deleted
(templates `repair.kdl`, `recruit.kdl`; kinds `EffectRepair`, `EffectRecruit`).
Face upgrades (`upgrade_die`) stay until a later items spec replaces them.
- Rejected: small stat rewards (fill a blank, +max HP); units never change
  identity. Deferred: working items.

**Q7. Level-up lines.** Each role has levels 1, 2, 3. Each (role, level) is a
pool of templates, starting with one template per pool, so later variety is
content-only. A level-up replaces a unit with a template drawn from its role's
next-level pool. Lowest-level-first: level-up options come only from units at
the party's lowest level among units that can still level, so all reach level 2
before any reaches 3. Ten new templates (5 roles x levels 2 and 3).
- Rejected: level 2 only (caps after 5 level-ups); a fixed successor field per
  template (can't grow into random candidates without changing the format).

**Q8. Reward screens alternate type.** Across the whole run, reward screens
alternate: level-up screen (2 options, each a distinct unit and its candidate;
pick 1), then face-upgrade screen (3 options; pick 1), and so on. The run's first
screen is a level-up. If the due type has nothing eligible, the screen uses the
other type; if neither is eligible, the existing D10 skip applies.
- Rejected: mixed screens (random cadence; a screen may offer no level-up).

**Q9. Face upgrades survive level-ups.** A unit records each face upgrade it has
received (die index, face index, amount). After a level-up, each is re-applied to
the new template: same die and face slot, or, if that slot is blank or missing,
the weakest non-blank face of that die (if the die has none, the upgrade is kept
in the record but has no effect).
- Rejected: overwriting with the new template's faces (makes a face upgrade a
  hidden penalty before a level-up).

## Proposed (designer's calls; the user may adjust while reading)

- **Died-last-fight flag survives a level-up** (as in Slice & Dice), so the next
  fight starts at floor(new max / 2).
- **Mutual wipe:** if both sides' last units die in the same step, the player
  wins (keeps DESIGN.md's "player wins ties").
- **Commander templates** drop `health`, `max_health`, `shields`
  (`IsAlive` already treats a unit without `health` as alive). Their dice are
  unchanged. Commander dice may still target units, as today.
- **Role templates** (level 1, all 8 HP, `combat_width` 2, two 6-face dice;
  "D" = damage, "S" = shield, "H" = heal, "-" = blank):

  | Role | Die 1 | Die 2 |
  |---|---|---|
  | Brawler | D1 D2 D2 D3 - - | D1 D2 D2 D3 - - |
  | Gunner | D2 D3 D4 - - - | D2 D3 D4 - - - |
  | Guardian | S1 S2 S2 S3 - - | D1 D1 D2 D2 - - |
  | Medic | H1 H2 H2 H3 - - | D1 D1 D2 D2 - - |
  | Vanguard | D1 D2 D2 D3 - - | S1 S1 S2 S2 - - |

  Level 2: 10 HP, every non-blank face +1, one blank per die becomes that die's
  main type at 1. Level 3: 12 HP, every non-blank face +1 again (relative to
  level 2). Names are placeholders the builder may choose; numbers are tuned by
  play. Enemy templates (`small_mech`, `medium_mech`, `large_mech`) are
  unchanged and stay enemy-only.
- **Face-upgrade screen:** 3 options. The two existing events (+1, +2) may both
  appear, and the same event may appear twice with different targets, so a screen
  reaches 3 options when enough distinct (unit, die, face) targets exist. Target
  selection stays as today (random unit, that die's lowest non-blank face), so
  the player commander remains an eligible upgrade target. Some face is always
  upgradeable, so the face-upgrade type is always eligible; the only fallback in
  practice is face upgrades on every screen once all 5 units are level 3.
- **Level-up screen with one eligible unit:** offers 1 option (pools have one
  template, so a second candidate for the same unit can't differ).
- **Layout** (follows the note's sketch):

  ```
  C 1 D . E C
  . 2 D . E .
  . 3 D . E .
  . 4 D . E .
  . 5 D . E .
  ```

  Columns: player commander, player units, player dice, gap, enemy units, enemy
  commander. Commanders sit beside the top row. Player rows are equal height
  (2 units each); the enemy column is laid out top to bottom by height
  (`combat_width`), so a medium enemy lines up with a player row.
  An unlocked player die sits in the D column, to the right of its unit; a locked
  die tucks into the unit's panel (spec B's in/out tween, turned 90°). Commander
  dice sit beside the commander panel by the same rule. Enemy dice sit inside the
  enemy panel on the side facing the player.
  Dead units leave their column and the survivors close the gap (as in Slice &
  Dice). This keeps spec D's living-only numbering; keys 1–5 count top to bottom.
  A unit stops being drawn as soon as it dies (renderer only); the model's
  round-end removal (F-152) is unchanged. This replaces today's greyed-out
  red-X dead card (F-124).
- **DESIGN.md** "Permadeath: Yes" and the single-row positioning text are
  updated to match.

## UI engine notes (for E3)

### Facts (read from the code and the pinned module sources)

- **Ebitenui (v0.7.3) owns only the frame.** `ui/layout/layout.go` builds a root
  3-column `GridLayout`: left sidebar (20% of window width), a center wrapper
  (header / center panel / footer rows), right sidebar (20%). The center panel
  is an empty passthrough container. After `UI.Update()` its `Widget.Rect` is
  cached as `GameUI.CenterRect`. The left sidebar shows round, keys and hint
  text; inter-combat choices are listed there as text. The right sidebar shows
  the hovered unit's stats, a dice net, and the log.
- **The board is drawn with raw Ebitengine `vector` calls** (`FillRect`,
  `StrokeRect`, `StrokeLine` in `ebiten/v2@v2.10.6/vector/util.go`) plus the text
  helpers in `ui/renderer/font.go` (`FontSize` 12), into the center rect. No
  Ebitenui widgets are on the board.
- **Fixed pixel constants** in `ui/renderer/ebiten.go`: `SlotWidth` 64,
  `SlotHeight` 112, `DieBoxSize` 24, command card 128×112, `enemyBoardY` 150,
  `playerBoardY` 430. `boardShiftY` centers the board vertically only when the
  center area is taller than 720 px.
- **Window:** resizable, minimum 1120×630 (`cmd/wulfaz/main.go`), presets
  1280×720, 1280×800, 1920×1080 (`internal/model/settings.go`). Logical size
  equals window size. The center area is 60% of the window width: 672 px at the
  minimum, 768 at 1280, 1152 at 1920. Its height is the window height minus the
  header and footer rows.
- **Geometry is computed separately in six places that must agree:**
  `drawUnitsOnBoard`, the commander placement in `renderCombat`,
  `getUnitCenter` (arrows), `getUnitBounds` (floating text), `renderInterCombat`,
  and `app.computeInsertionIndex` (deleted in E1 with drag).
- **Input follows the drawing.** `RenderEbiten` returns `[]HitRegion` each frame
  (`Type` "unit" or "die"). Clicks, lock toggles, targeting and hover stats
  (`internal/app/stats.go`) all hit-test those regions, so moving the drawing
  moves the input with it.
- **Animations are view-side only:**
  - `DiceTweener` (`ui/renderer/dicetween.go`) produces a per-unit out-ness
    0..1. `dieRestY` maps it from "centered in the card" to "straddling the
    card's top edge".
  - `BumpOffsets` (`ui/renderer/presentation.go`) lunges a source unit by
    `model.BumpDistance` (10 px). `bumpedY` moves the player side up and the
    enemy side down.
  - `PresentedCombat` shows pre-impact HP until an action lands.
  - Floating text scrolls upward inside the unit's bounds.
- Dead units are drawn greyed with a red X (F-124) until the round-end
  removal.

### Proposed

- **Keep the board as raw `vector` drawing** and leave the Ebitenui frame
  unchanged. Ebitenui layouts don't help with tweens, lunges, arrows drawn
  over panels, or the hit regions, which already work.
- **One geometry function replaces the six.** Add a pure function in
  `ui/renderer`, for example
  `CombatLayout(center image.Rectangle, players, enemies []entity.Unit) Layout`.
  It returns, per unit ID, the panel rect and the dice anchor (in and out
  positions), plus the commander rects. It is computed once per frame from the
  presented combat. Drawing, arrows, floating text and hit regions all read it.
  The inter-combat screen uses the same function for the player column. It
  depends only on `image` and `entity`, so it can be table-tested without
  Ebitengine:
  - five equal player rows;
  - enemy heights proportional to `combat_width`, so a medium enemy matches a
    player row;
  - total enemy height no more than the player column;
  - only living units are packed;
  - everything fits a 672 px-wide center at the 1120×630 minimum window.
- **Scale from the center rect, not fixed constants.** Row height comes from the
  available height (5 rows plus gaps). One enemy height unit is half a row, with
  gap arithmetic chosen so heights 2 and 4 line up with player row edges. Column
  widths are fractions of the center width, with minimums.
- **Dice tween axis turns horizontal.**
  - `dieRestY` becomes an x-axis equivalent. At out = 0 the die is centered in
    the panel (locked). At out = 1 it sits fully in the D column to the right of
    the panel.
  - This replaces spec B Q3's "straddle the edge". Q3 chose straddling only
    because there was no room, and the D column now gives room.
  - A medium unit's 2 dice sit side by side in the D column.
  - The player commander's dice go out **downward** into the empty space below
    the commander panel, because unit 1 sits directly to its right.
  - Durations and easing are unchanged.
- **Lunge turns horizontal:** player units lunge right, enemy units lunge left
  (`bumpedY` becomes an x-axis equivalent).
- **Arrows** stay straight lines between panel centers. Friendly heal and shield
  arrows now run vertically within one column and cross other panels. Offset
  them to the column's outer edge if that reads badly when played.
- **Dead units:** hidden as soon as they die (see Layout). Survivors snap to
  their new positions. A Slice & Dice-style re-space tween is a polish
  follow-up, not part of E3.
- **Commander panels** show the name and dice, with no HP line (no HP after E1).
- **Verify by running the app** at 1120×630 and 1920×1080 and taking
  screenshots, in addition to the geometry tests.

## Left to the builder

- Where the died-last-fight flag and the recorded face upgrades live (on the
  roster unit or in a Model map), as long as the Model stays serializable.
- How role and level are expressed in KDL (attributes, tags, or new nodes) and
  how pools are indexed in `template.Content`.
- The alternation counter's name and location.
- Exact pixel geometry, panel sizes, and tween directions for the vertical layout.
- Whether `BoardWidth` and related names are renamed.

## Phases

The order below is the order of work. Each phase gets its own plan, branch and
session.

**Across phases:** Slice & Dice behavior is checked with the snd-oracle, never by
reading its code. Every Update guard added or changed gets a `guard_test.go` row
and a clean `scripts/guard-mutants` run. Templates are KDL 1.0.

### E1: Party and combat rules

- **Purpose:** The new rules on the existing horizontal board. Commanders become
  dice-only and untargetable on both sides; a fight ends when one side's regular
  units are all dead. The roster is `player_command` plus the 5 level-1 role
  templates. After a win, every unit returns: full HP, or floor(max/2) min 1 if
  it died that fight, for the next fight only. A loss is game over. Drag
  reordering is removed (Msgs, `DragState`, `reorderRoster`, insertion-index
  code, inter-combat drag UI). Repair and recruit events and kinds are deleted;
  the reward screens draw face upgrades only for now, inside the unchanged
  tiered structure. DESIGN.md is updated.
- **Limits:** No level-ups or alternation (E2). No layout change (E3). Units
  keep their 2-dice medium shape on the horizontal board.
- **Decided:** Q1, Q2, Q3, Q5; Q6's removals; the note's 5 units / no permadeath
  / medium only / no reordering. Spec A D12 and F-167 are reversed.
- **Proposed:** mutual wipe is a player win; commander templates drop HP and
  shields; role face mixes at level 1; DESIGN.md updates; face-upgrade screen of
  3 options.
- **Depends on:** none
- **Waits on:** none
- **Issues:** none

### E2: Level-ups and reward screens

- **Purpose:** Role and level metadata on templates, per-(role, level) pools,
  and the 10 level-2 and level-3 templates. A level-up reward that replaces a
  unit with a pool candidate (keeping its ID, died-last-fight flag, and recorded
  face upgrades, re-applied per Q9). Lowest-level-first eligibility. Reward
  screens alternate level-up (2 options) and face upgrade (3 options) across the
  run, starting with level-up, with fallback per Q8. Face upgrades are recorded
  on the unit.
- **Limits:** No items. No skip option. No layout change (E3).
- **Decided:** Q6 (level-ups added; face upgrades kept until items), Q7, Q8, Q9.
- **Proposed:** level-2/3 face and HP progression; died flag survives level-up;
  one-option screen when one unit is eligible.
- **Depends on:** E1
- **Waits on:** none
- **Issues:** none

### E3: Vertical layout

- **Purpose:** Redraw combat as the vertical layout above: player column of 5
  equal rows with a dice column to their right, enemy column laid out by height
  budget, commanders beside the top row, spec B's lock tween turned to move dice
  between panel and D column, dead units leaving and the column closing up.
  Arrows, floating text, hit regions, and unit bounds follow the new geometry.
  Spec D's number keys count top to bottom; the `` ` `` key no longer targets the
  enemy commander. The inter-combat screen shows the roster in the same column
  style (no drag).
- **Limits:** No reinforcements; no rule changes.
- **Decided:** Q4; the note's layout sketch.
- **Proposed:** the dice placement and dead-unit closing described under Layout;
  everything under "UI engine notes (for E3) → Proposed", notably the single
  pure `CombatLayout` geometry function and the horizontal dice tween and lunge.
- **Depends on:** E1 (dice-only commanders, fixed 5-unit roster). Independent of
  E2.
- **Waits on:** none
- **Issues:** none

**Carried:** none
