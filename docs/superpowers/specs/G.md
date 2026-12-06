# G: Items

## Intent

Replace the between-fight die-face upgrade with Slice & Dice-style items
(3.3.14, per the snd-oracle). Items sit in a shared bag. Each regular unit has
2 slots. Equipped items rewrite the unit's die faces and max HP. The player
moves items by dragging them between the unit tiles and the bag, in a party view
that replaces the between-fight roster display. All between-fight choices become
clickable cards.

To match the reference's "one hero, one die, named sides", every unit now has
exactly one die.

This spec is about the plumbing and the UI flow. The first item set is small and
plain. It fulfils spec E's stated growth path: "a later spec makes items work and
replaces face upgrades with them" (E.md non-goals, Q6).

## Goals

- Every unit (player roles at all levels, enemies, commanders) has one 6-face die.
- An item reward screen replaces the face-upgrade screen in the existing reward
  alternation.
- Items persist in a bag and in 2 slots per regular unit. Effective dice and max
  HP are derived from the base template plus equipped items. Combat uses the
  effective unit.
- Between fights, the center shows a party view: unit tiles with the effective
  die net, 2 slots and HP, and a scrollable bag. Items are moved by mouse drag.
- Level-up, item and fight choices are clickable cards (keys 1/2/3 still work).
- The legacy item code and the events system are deleted.

## Non-goals

- Item tiers, rarity, a special third card, avoid-owned rules, item-driven slot
  counts, keywords, triggered items (start of combat, on death), curses,
  forced-equip, equip restrictions, spells.
- Enemy items.
- Discard, selling, gold, shops.
- Keyboard equipping (Q14). A later spec can reuse the `ItemDrag*` Msgs.
- Collapsing `Dice []Die` to a single die in the types (Q3). That is a later
  cleanup spec.
- Parts, mounts (apart from their item contents) and the trigger pipeline
  (`event`, `effect`, `resolve`). They stay as they are, except for their
  item-only pieces (`consume_ammo` and the `ItemID` owner), which are deleted with
  the legacy items.
- A run length, item starting loadouts, or blocking the fight choice on
  unequipped items.

## Anti-goals

- No second "item" concept anywhere in the code (Q7).
- No item effect is ever written into `PlayerRoster` dice or attributes (Q1).
  The roster holds template values only.
- No Ebitenui widget tree on the board (Q9).

## Constraints

- TEA rules from CLAUDE.md:
  - Msgs are defined in `model`.
  - `Update` is pure.
  - Collections are cloned before they are modified.
  - Every new guard gets a row in `internal/tea/guard_test.go`, built from a
    fixture.
  - `scripts/guard-mutants` reports 0 survived.
- Layers: `core` → `entity` → `event` → `effect`/`template` → `model`/`resolve`
  → `tea`. `app` and `ui` are unconstrained. The item fold needs
  `template.ItemTemplate` and `entity.Unit`, so it can live in `template`
  (layer 2) or higher.
- KDL 1.0, not 2.0.
- Ebitengine and Ebitenui calls must be verified against the module cache at the
  versions pinned in `go.mod` (Ebitenui v0.7.3, Ebitengine v2.10.6). Mouse-wheel
  input is new to the app (Q13).
- Minimum window is 1120×630, and the sidebars take 20% each, so the center is at
  least 672×630.

## Current state (facts the design builds on)

**Run flow**
- After a win, `handleCombatEnded` sets `PhaseInterCombat` and `ChoiceReward`,
  with `PicksRemaining = PicksForTier(tier)` (easy 1, medium 2, hard 3).
- `nextChoiceDraw` alternates the screen type with `RewardScreens%2` (a level-up
  is due on even). `DrawRewardOptions` tries the due type and falls back to the
  other. An empty draw skips the screen and still uses a pick (spec A D10).
- After the picks, `DrawFightOptions` offers one encounter per tier.
- `ChoiceSelected{Index}` applies the option. All of this lives in
  `internal/tea/run.go` and `internal/tea/model.go`, and every RNG draw happens
  inside a Cmd seeded by `drawSeed`.

**Face upgrades (to delete)**
- Code:
  - `EffectUpgradeDie`, `EventTemplate`, `parseEvent`, `validEffectKind` and
    `Content.Events` (`internal/template/content.go`).
  - `LoadEventsFromDir` (`internal/template/loader.go`), called at
    `internal/app/app.go:52`.
  - `EventOption`, `FaceUpgrade` and `EventOptionsDrawn` (`internal/model/run.go`).
  - `Model.FaceUpgrades`, `applyEventOption`, `applyRewardOption`'s face path,
    `reapplyFaceUpgrades`, `resolveEventOption`, `eventEligible`,
    `upgradeableDice`, `weakestFace` and `drawFaceOptions` (`internal/tea/run.go`).
- Data: `data/templates/events/upgrade.kdl`.
- Tests: `run_test.go`, `run_flow_test.go` (`TestRunLoop_RealContent` expects a
  face-upgrade second screen), `guard_test.go`'s `acChoice` fixture,
  `content_test.go`, `content_data_test.go` and `hint_test.go`.

**Level-ups**
- `levelUpUnit` copies the template, keeps the unit ID and `Position`, applies
  `nextFightVitals`, then calls `reapplyFaceUpgrades`. The last step goes.
  `KindLevelUp` options carry an instantiated `LevelUpTemplate`.

**Roster and combat**
- `tea.Model.PlayerRoster` is the persistent roster.
- `newCombat` (`run.go`) gives combat `DeepCopyUnits` of the roster.
- `rosterAfterWin` rebuilds from the pre-fight roster, with full HP or half for
  units that died.
- `DiedLastFight map[string]bool` sits on `tea.Model`.

**Dice**
- `entity.Die{Faces []DieFace}`, where `DieFace{Type, Value}` has the types
  damage, shield, heal and blank, and no keywords.
- The number of dice is set by the KDL `dice {}` block alone.
- Player role units (5 roles × levels 1–3) and `medium_mech` have 2 dice. All
  other templates have 1.
- Activation is per unit (`DiceActivated{SourceUnitID, TargetUnitID}`), and
  `ApplyCompatibleDiceEffects` fires every compatible unfired die of the unit.

**Legacy items (to delete)**
- `entity.Item` (`internal/entity/item.go`) and `Mount.Contents`
  (`internal/entity/mount.go`).
- The item copy in `entity/copy.go`.
- `effect/handler.go` around line 183, a mount-contents edit.
- `template/equip.go` in full.
- The `Registry` items map with `RegisterItem`/`GetItem`.
- `parseItem` (`parse.go:771`), `InstantiateItem`, and `LoadItemsFromDir` (called
  at `app.go:46`).
- `data/templates/items/{autocannon,lrm_rack,medium_laser}.kdl`.
- The item-shaped parts of the trigger pipeline:
  - the `consume_ammo` effect (`effect/handler.go:28`, `handleConsumeAmmo`),
    whose only job is to lower an item's `ammo`;
  - the item loop in `event/dispatch.go:46-62`;
  - the `ItemID` owner field in `event/context.go:13`, `model/msg.go:155`,
    `resolve/resolve.go:128,141`, and the `OwnerPath` tiebreak
    (`event/dispatch.go:81`).
- Tests: `equip_test.go`, `loader_test.go:610+`, `instantiate_test.go`,
  `dispatch_test.go`, `handler_test.go`, `copy_test.go`, and
  `run_test.go:356-361` (asserts that starting-roster mounts are empty).
- None of it reaches `Content` or the Model at runtime.

**UI**
- `ui/layout/layout.go` uses Ebitenui only for the frame: the sidebars and a
  passthrough center.
- The board is raw `vector` drawing (`ui/renderer/ebiten.go`).
- `RenderEbiten` returns `[]HitRegion{Rect, Type "die"|"unit", UnitID, DieIndex}`,
  and `internal/app` hit-tests them into Msgs.
- Between fights:
  - `renderInterCombat` (`ebiten.go:418`) draws roster panels with no dice.
  - `syncUIState` (`app.go:171`) writes `[i] Label` choice lines into the left
    sidebar.
  - `pollInterCombatInput` (`app.go:366`) maps keys 1/2/3 to `ChoiceSelected`.
  - There is no mouse input.
- `layout.RenderDiceNet(faces, font)` draws a 240×180 cross with face 0 at the
  top, 1 left, 2 middle, 3 right, 4 rightmost and 5 bottom. This is the same net
  as the reference.
- `internal/app/stats.go` hover fills the right sidebar (name, HP, shields, the
  dice net of die 0) and works between fights.
- The removed E1 unit drag kept its in-flight state in the Model (`DragState`,
  `UnitDrag*` Msgs; commit f11c042).

**Slice & Dice reference (oracle)**
- Rewards alternate after each win: level-up, then item.
- An item choice is 3 cards, pick one, no skip.
- The bag is shared and uncapped, and new items go to the end. The order the
  player arranges is kept.
- Each hero has 2 slots by default.
- Faces are recomputed from the base die plus items in slot order.
- A replace sets the side's base, and later +N adds on top. A later replace on
  the same side wins.
- Blank sides ignore ±N.
- Max-HP items change only the maximum. HP is recomputed every fight.
- A drop onto a filled slot swaps the two items. The displaced item goes to the
  dragged item's origin: another hero's slot, or the bag.
- Any other drop puts the item in the bag, at the drop cell or at the end.
- There is no discard.

## Decisions (the user's, locked in brainstorming)

**One die per unit** (the user's direction in round 1). Every unit has exactly
one 6-face die. The 5 player roles at levels 1–3 and `medium_mech` merge their
two dice into one. Commanders, `small_mech` and `large_mech` already have one.
- Rejected: one item slot per die (2 dice × 1 slot); unit slots where a
  positional item hits every die; unit slots where the item picks a die when it
  is equipped.
- Changes: spec E's role table (two dice per role) and "medium = 2 dice". The
  dropped Q2 was about which of two dice an item hits.

**Q1. Derived faces.** `PlayerRoster` keeps each unit's template die and
attributes untouched, and the Model holds the equipment record. A pure fold
applies the equipped items in slot order and yields the effective unit. Combat
start and the party view both use it.
- A level-up swaps only the template. Items stay keyed to the unit ID and apply
  to the new die.
- `FaceUpgrades` and `reapplyFaceUpgrades` are deleted.
- Rejected: writing item effects into the roster dice. Every move would need an
  exact inverse, which breaks when two items touch one face, and level-ups would
  need replay logic.
- Reverses: spec E Q9.

**Q3. Types stay general.** `Dice []Die` and `RolledDice map[string][]RolledDie`
stay. The content validator requires exactly one die per unit. The fold reads
and writes `Dice[0]`.
- Rejected: collapsing to a single die in the types now. It roughly doubles the
  diff with work that isn't about items, and it is a later spec.

**Q4. Reward cadence and draw.**
- The item screen takes the face-upgrade screen's turn: level-up and item screens
  alternate across the run, and the first screen of the run is a level-up.
- 1/2/3 screens per tier stay. The fallback when the due type has nothing
  eligible stays, as does the D10 skip.
- An item screen offers 3 distinct item templates drawn at random from all items,
  and the player picks 1. There is no skip.
- Duplicates of items the party already owns are allowed. There are no tiers.
- Once all units are level 3, every screen is an item screen.
- Rejected: Slice & Dice tiers and the special third card (a tier curve with no
  content to fill it); avoid-owned (a small pool runs dry); a new cadence (would
  reopen spec E Q5 and Q8).
- Changes: spec E Q8's "face-upgrade screen" becomes "item screen".

**Q5. Slots.** Each of the 5 regular units has exactly 2 item slots. The number
is fixed. The commander has no slots.
- Rejected: commander slots (HP items do nothing there); 1 slot per unit (halves
  the build space).

**Q6. Always-on party view.** For the whole `PhaseInterCombat` (both the reward
and the fight choice), the center shows the party view: 5 unit tiles (effective
die net, 2 slots, HP) and the bag. It replaces `renderInterCombat`'s roster
panels. There is no open/close, and drag-and-drop works throughout the phase.
- Rejected: a separate party screen toggled open and closed, as in Slice & Dice.
  It adds a mode, an input and a discoverability problem.

**Q7. Legacy items deleted.** Everything listed under "Legacy items" above is
deleted. The new item templates take over `data/templates/items/` and the name
`item`. Parts, mounts (without their contents) and the trigger pipeline stay.
- Rejected: naming the new system `gear` (two item concepts); reworking
  `entity.Item` (a rewrite under the old name).
- Changes: DESIGN.md's `ITEM [NOT IN MVP]` hierarchy and its "Item Template
  (Post-MVP)" example; FEATURES.md F-D02 (Items/Mounts, deferred).

**Q8. Choice cards.** Level-up, item and fight choices are drawn as clickable
cards in a strip above the party view. Keys 1/2/3 still select. The sidebar
choice lines go away.
- Rejected: cards for items only (two choice styles alternating); no cards.

**Q9. Drag in the Model.** The party view is drawn by hand on the board, and the
renderer emits hit regions for slots, bag cells and cards.
- The in-flight drag is `tea.Model` state, driven by guarded `ItemDrag*` Msgs:
  started, moved, dropped and cancelled.
- The app layer only hit-tests and sends Msgs.
- Rejected: app-local drag with one `ItemMoved` Msg on release (preview and
  highlight logic would sit outside the pure path); Ebitenui `DragAndDrop` (a
  widget tree unlike the rest of the board, with drag state outside TEA).

**Q10. Item grammar.** An item has an ID, a name, a description, and one or more
effects. Three effect kinds:

| kind | params | meaning |
|---|---|---|
| `set_side` | selector, `type`, `value` | each selected face becomes `{type, value}` |
| `add_pips` | selector, `amount` (may be negative) | each selected non-blank face gains `amount` |
| `max_hp` | `amount` | effective `max_health` += amount |

- A selector is exactly one of two things:
  - `side=`: `top|left|middle|right|rightmost|bottom|all`, which are face indices
    0–5 or all six;
  - `match=`: `blank|damage|shield|heal`.
- The fold runs the slot 0 item's effects in order, then the slot 1 item's.
  `match=` is evaluated against the die as it stands at that point.
- Blank faces ignore `add_pips`.
- A later `set_side` overwrites an earlier one. An `add_pips` after a `set_side`
  adds to it.
- Rejected: per-item Go behavior (items stop being content); the DESIGN.md
  SET/ADD/MULT/MIN/MAX stack-group modifiers (they contradict the slot-order fold
  and nothing needs them).
- Changes: DESIGN.md "Modifier Resolution" no longer describes items.

Example (KDL 1.0):

```kdl
item id="big_shield" name="Big Shield" {
    description "Left side becomes Shield 4"
    effect kind="set_side" side="left" type="shield" value=4
}
item id="wooden_armour" name="Wooden Armour" {
    description "+2 max HP, all sides -1"
    effect kind="max_hp" amount=2
    effect kind="add_pips" side="all" amount=-1
}
```

**Q11. No discard; the bag is uncapped.** Items never leave the party. (The user
answered "no" to a discard zone. The design reads that as Slice & Dice's
option.)
- Rejected: a discard zone; a hard bag cap with a forced-discard flow.

**Q12. Drop resolution follows Slice & Dice.**
- **Onto a unit tile (anywhere on it):** the drop point picks a slot. The upper
  half of the tile, or slot 0's box, gives slot 0. The lower half, or slot 1's
  box, gives slot 1. This is the reference's "the drop point inside the hero
  panel picks the slot" rule, scaled down to 2 slots. The app resolves the tile
  to a slot before it sends `ItemDropped`, so the Model only ever sees `"slot"`,
  `"bag"` or `"none"`. The commander tile is not a target. *(Designer's call,
  from the reference rule; the builder check raised it.)*
- **Onto a slot:**
  - If it is empty, the item goes there.
  - If it is filled, the two items swap. The displaced item goes to the dragged
    item's origin: that unit's slot, or the dragged item's bag index.
  - Dropping onto the slot the item came from is a no-op.
- **Onto a bag cell:** the item is inserted at that bag index, clamped to the
  bag's length. When it came from the bag, this reorders the bag.
- **Anywhere else:** the item goes to the end of the bag. Dragging a slot item
  onto empty space therefore unequips it.
- Rejected: an empty-space drop cancels the drag and returns the item.

**Q13. Bag view.** The bag is a fixed-size grid. When it overflows, it scrolls by
whole rows with the mouse wheel. The scroll offset is app-local view state, not
in the Model, and a visible hint (for example ▲/▼ and a count) shows when more
rows exist.
- Rejected: a grid that keeps growing (unbounded layout); the offset in the Model
  with a `BagScrolled` Msg (game state for something with no game effect).

**Q14. Equipping is mouse-only** in this spec. Keys 1/2/3 select cards.
- Rejected: a keyboard focus model for equipping now.

## Proposed (designer's calls; the user may adjust while reading)

**Item state** (on `tea.Model`, value types, JSON-serializable):
- `Bag []string`: item template IDs, in display order. New rewards are added at
  the end.
- `Equipped map[string][2]string`: unit ID → slot item template IDs, with "" for
  an empty slot. Entries exist for the 5 regular units from `RunStarted`, and the
  commander has none. It is keyed by unit ID, so a level-up keeps it.
- Duplicates are plain repeated IDs. Items have no per-instance state, so they
  need no instance IDs.

**The fold.**
- Signature: `template.EffectiveUnit(u entity.Unit, slots [2]string, items map[string]ItemTemplate) entity.Unit`.
- It is pure, with no side effects. It returns a copy and never aliases the
  input's dice or attributes.
- It applies effects to `Dice[0]` and to `max_health`. `health` is left alone,
  because combat sets it from the effective max.
- **Value floor:** after each effect, face values are clamped at 0. A 0-value
  non-blank face stays its type and does nothing in combat. (Slice & Dice lets
  values go negative. We clamp, because nothing reads a negative.)
- **Max HP floor:** effective `max_health` is clamped at 1.
- Living in `template` lets `tea` and `ui` share it. The builder may place it in
  `model` instead.

**Content (`template.Content`).**
- `Items map[string]ItemTemplate` (or a sorted slice, the builder's call).
- `ItemTemplate{ID, Name, Description string; Effects []ItemEffect}`.
- `ItemEffect{Kind, Side, Match, Type string; Value, Amount int}`. The builder
  may use a typed selector instead.
- `LoadItemsFromDir` is rewritten for the new format.
- `Registry.Snapshot()` includes items.
- `ValidateContent` checks each item:
  - a known kind;
  - exactly one selector on side kinds;
  - a known side or match name;
  - a known face type;
  - `value >= 0` for `set_side`;
  - `amount != 0`.
- `ValidateContent` also requires at least 1 item, and exactly one die of exactly
  6 faces per unit template.

**Reward options.**
- `EventOption` becomes `RewardOption{Kind, Label, ItemID, TargetUnitID, LevelUpTemplate}`.
  Kind is `"item"` or `"level_up"`.
- `EventOptionsDrawn` becomes `RewardOptionsDrawn`.
- `drawItemOptions` draws `min(3, len(items))` distinct item IDs uniformly,
  sorted by ID first, so the draw is deterministic for a given seed.
- The item type is eligible whenever at least one item exists.
- Picking an item card appends its ID to `Bag`.

**Events system removal.**
- Delete:
  - `EventTemplate`, `parseEvent`, `validEffectKind`, `EffectUpgradeDie` and
    `Content.Events`;
  - `LoadEventsFromDir` and its call;
  - `data/templates/events/`;
  - `FaceUpgrade`, `Model.FaceUpgrades` and `reapplyFaceUpgrades`;
  - the rest of the face path listed under "Current state".
- `levelUpUnit` drops the reapply step.

**Legacy trigger-pipeline reach** *(designer's call, raised by the builder
check)*.
- Deleting `Mount.Contents` also deletes `consume_ammo`, the item loop in
  `event.Dispatch`, and the `ItemID` owner field everywhere it appears. Q7
  removes the "item-shaped hole" in mounts and its handler, and the anti-goal
  allows no second item concept.
- The trigger sort tiebreak (`OwnerPath`) drops its item segment.
- The rest of `event`, `effect` and `resolve` (the `deal_damage` and
  `deal_splash_damage` effects, unit and part triggers) is unchanged.

**Combat integration.**
- `newCombat` builds each player unit from
  `EffectiveUnit(rosterUnit, Equipped[id], Content.Items)`.
- It then applies the spec E Q2 HP rule against the **effective** max: full HP,
  or floor(max/2) with a minimum of 1 if the unit died last fight.
- `rosterAfterWin` keeps writing base template values. The effective unit is
  never written back.
- The commander and enemies are not folded.

**Drag Msgs and state** (in `model`):
- `ItemDragStarted{From ItemLoc}`, `ItemDragMoved{X, Y int}` (the pointer, for
  drawing), `ItemDropped{To ItemLoc}` and `ItemDragCancelled{}`.
- `ItemLoc{Kind string; UnitID string; Slot int; BagIndex int}`. Kind is `"slot"`,
  `"bag"` or `"none"`; `"none"` means empty space and resolves to the end of the
  bag.
- `tea.Model.ItemDrag{Active bool; From ItemLoc; X, Y int}`.
- The item stays at its origin in `Bag`/`Equipped` until the drop, and the
  renderer draws the origin as lifted. A cancel only clears `ItemDrag`.
- Guards:
  - All four Msgs require `PhaseInterCombat`.
  - Started requires no active drag and an origin that holds an item.
  - Moved, Dropped and Cancelled require an active drag.
  - Dropped requires a valid `To` (a slot of a regular unit, 0 or 1; any bag
    index is clamped).
  - Each guard gets a `guard_test.go` row built from a new inter-combat fixture.
- A `ChoiceSelected` during an active drag is rejected, so a drag never spans a
  screen change.
- The drop rules (Q12) are one pure function:
  `moveItem(bag, equipped, from, to) (bag, equipped)`. It clones its inputs and
  is tested as a table.
- ESC during a drag sends `ItemDragCancelled`. ESC with no drag keeps today's
  meaning.

**Party view layout** (center area; pure layout function returning rects, like
`CombatLayout`):
- **Card strip** across the top: up to 3 cards.
  - Item card: name and description.
  - Level-up card: the unit's name, its current effective die net, and the
    candidate's die net with that unit's items applied.
  - Fight card: tier, picks granted, and the enemy names.
- **Commander tile** (read-only): the die net, no slots.
- **5 unit tiles** in roster order: name, effective HP / max, the effective die
  net (small cells, drawn by the renderer; the existing 240×180
  `RenderDiceNet` image is for the sidebar), and 2 slot boxes in the net's free
  corner cells (slot 0 top-left, slot 1 bottom-left, as in the reference).
- **Bag grid** at the bottom: 6 columns × N rows that fit, scrolling by rows
  (Q13).
- **Hit region types:** `"card"` (index), `"slot"` (unit ID, slot), `"bag"` (cell
  → bag index through the scroll offset), `"unit"` (tile, for hover stats).
- **During a drag:**
  - the dragged item's name follows the pointer;
  - free slots are highlighted, and the slot the drop would resolve to (Q12 tile
    rule) is marked;
  - the tile under the pointer previews its effective die with the item in that
    resolved slot. A filled slot previews the swap;
  - the right sidebar shows the dragged item's description.
- **Hover:** an item (slot, bag or card) shows its name and description in the
  right sidebar. A unit tile keeps today's stats hover, with the effective die.
- The left sidebar keeps the round and keys text, with the choice lines removed.

**One-die content** (G1; numbers are starting values, tuned by play).
- The face order is the KDL order: index 0 top, 1 left, 2 middle, 3 right,
  4 rightmost, 5 bottom. "D" means damage, "S" shield, "H" heal and "-" blank.
- Single-type roles keep their die 1 unchanged.
- Mixed roles take the three highest faces of their main die, the two highest of
  their secondary die, then a blank at level 1 or the main type's level-floor
  face at levels 2 and 3. That keeps spec E's "one blank becomes main type" rule.

| Template | Face 0–5 |
|---|---|
| brawler / _2 / _3 | D1 D2 D2 D3 - - / D2 D3 D3 D4 D1 - / D3 D4 D4 D5 D2 - |
| gunner / _2 / _3 | D2 D3 D4 - - - / D3 D4 D5 D1 - - / D4 D5 D6 D2 - - |
| guardian / _2 / _3 | S2 S2 S3 D2 D2 - / S3 S3 S4 D3 D3 S1 / S4 S4 S5 D4 D4 S2 |
| medic / _2 / _3 | H2 H2 H3 D2 D2 - / H3 H3 H4 D3 D3 H1 / H4 H4 H5 D4 D4 H2 |
| vanguard / _2 / _3 | D2 D2 D3 S2 S2 - / D3 D3 D4 S3 S3 D1 / D4 D4 D5 S4 S4 D2 |
| medium_mech | D1 D2 D2 D3 - - |

Player dice output roughly halves while enemies change only for `medium_mech`.
Expect to retune encounters or unit HP after playtesting. That retuning is not
part of this spec.

**First item set** (`data/templates/items/`; reference names, starting numbers):

| ID | Name | Effects |
|---|---|---|
| leather_vest | Leather Vest | `max_hp` +1 |
| big_shield | Big Shield | `set_side` left → shield 4 |
| big_heart | Big Heart | `set_side` middle → heal 7 |
| castor_root | Castor Root | `set_side` match blank → heal 1 |
| citrine_ring | Citrine Ring | `add_pips` rightmost +1 |
| wooden_armour | Wooden Armour | `max_hp` +2; `add_pips` all −1 |

**Starting state.** The run starts with an empty bag and empty slots (spec E Q3:
no equipment). Picking a fight is never blocked by items left in the bag.

**Docs.**
- DESIGN.md:
  - the ITEM hierarchy and template example are replaced by the Q10 grammar;
  - "Modifier Resolution" is scoped as not applying to items;
  - the between-fight reward text is updated;
  - any "two dice" or "3 command dice" text is corrected.
- FEATURES.md:
  - F-D02 becomes a live feature entry;
  - the stale F-215 (repair), F-216 (drag reorder) and F-245 (6 events) entries
    are fixed.
- WAVES.md line 49.

## Left to the builder

- Exact pixel layout, cell sizes, colors and card text formatting inside the
  center, within the regions and order above.
- Whether `Content.Items` is a map or a sorted slice, and the exact Go names for
  the effect, selector and location types.
- Placing the fold in `template` or `model`.
- How the drag ghost and the "lifted" origin are drawn.
- Wheel-scroll speed (one row per notch is suggested).
- Splitting each phase into tasks.
- Updating or removing tests that pinned the deleted behavior, keeping the
  intent where it still applies (for example, the level-up keeps the unit ID).

## Phases

The order below is the order of work. Each phase gets its own plan, branch and
session.

**Across phases:**
- The TEA rules and the guard discipline in CLAUDE.md apply to every phase:
  - every new or changed guard has a `guard_test.go` row;
  - `scripts/guard-mutants` reports 0 survived.
- KDL 1.0.
- Ebitengine and Ebitenui calls are checked against the module cache.
- Layer rules: the fold may live in `template` or `model`.
- The roster never holds item effects (Q1).
- Keys 1/2/3 keep working for choices in every phase.

### G1: One die per unit

- **Purpose:** Merge each player role (levels 1–3) and `medium_mech` to one
  6-face die, and add the content validator rule that every unit template has
  exactly one die of exactly 6 faces. This makes "left side" well-defined for
  items, and the balance shift can be played on its own.
- **Limits:**
  - No item work.
  - No type changes (`Dice []Die` stays, Q3).
  - No encounter retuning.
  - The face-upgrade reward keeps working until G2. With one die, its target
    picking reduces to die 0.
  - Combat code paths that assume several dice stay as they are.
- **Decided:**
  - one die per unit, all units (round 1);
  - Q3: the types stay general, and the validator requires one die.
- **Proposed:** the one-die content table and its merge rule.
- **Depends on:** none
- **Waits on:** none
- **Issues:** none

### G2: Item core

- **Purpose:** Make items work end to end without new board UI.
  - Delete the legacy items and the events system.
  - Add the item grammar, loader, validator and `Content.Items`, plus the first
    item set.
  - Add `Bag`/`Equipped` on the Model and the pure fold, which combat uses at
    fight start.
  - Item reward screens take the face-upgrade turn.
  - Add the `ItemDrag*` Msgs with drop resolution and guards.
  - Item cards are still shown as sidebar text lines (`[i] Name — Description`),
    as reward options are today.
- **Limits:**
  - No party view, cards or mouse drag. The `ItemDrag*` Msgs are exercised by
    tests only, and the player cannot equip in a running game until G3.
  - No wheel input.
  - The level-up flow keeps working, minus the face-upgrade reapply.
- **Decided:**
  - Q1: derived faces; `FaceUpgrades` deleted.
  - Q4: the cadence and draw.
  - Q5: 2 slots, none for the commander.
  - Q7: the legacy items deleted.
  - Q9: drag state in the Model through `ItemDrag*` Msgs.
  - Q10: the grammar and the fold order.
  - Q11: no discard.
  - Q12: the drop rules.
- **Proposed:**
  - item state shape;
  - fold signature and the value and max-HP floors;
  - `RewardOption`;
  - events-system removal;
  - the legacy trigger-pipeline reach;
  - combat integration;
  - drag Msgs, state and guards;
  - the first item set;
  - starting state;
  - the doc updates for items, rewards and events.
- **Depends on:** G1
- **Waits on:** none
- **Issues:** none

### G3: Party view and choice cards

- **Purpose:** Replace the between-fight center with the party view.
  - Unit tiles with the effective die net, 2 slots and HP.
  - A read-only commander tile.
  - A bag grid that scrolls with the wheel.
  - The card strip for level-up, item and fight choices.
  - Mouse drag that sends G2's `ItemDrag*` Msgs.
  - Hover details and the drag preview.
  - Removing the sidebar choice lines.
- **Limits:**
  - No new item kinds.
  - No keyboard equipping (Q14).
  - No discard.
  - No Model changes beyond what G2 defined, unless the builder finds a missing
    piece; that becomes a logged ruling.
- **Decided:**
  - Q6: the always-on party view throughout `PhaseInterCombat`.
  - Q8: cards for all three choice types, keys kept.
  - Q9: hand-drawn with hit regions.
  - Q12: drops follow Slice & Dice, so a drop on empty space unequips.
  - Q13: a fixed grid, wheel-scrolled, offset app-local.
  - Q14: mouse-only equipping.
- **Proposed:**
  - the party view layout and hit region types;
  - card contents;
  - drag visuals and preview;
  - hover;
  - ESC cancels a drag;
  - the doc updates for the UI.
- **Depends on:** G2
- **Waits on:** none
- **Issues:** none

**Carried:** none
