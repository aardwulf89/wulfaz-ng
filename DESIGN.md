# Mech Autobattler Roguelike — Design Document

**Status:** Major redesign — dice-based combat, cooldowns removed

---

## Core Identity

- **Genre Hybrid:** Traditional roguelike + Autobattler + Deckbuilder elements
- **Turn-based:** Yes (dice-based, simultaneous resolution per position)
- **Permadeath:** No (units return after a won fight; the run ends when all 5 die in one fight)
- **Complex systems:** Yes (BTA-level depth)
- **Primary Hook:** Deep build customization IS the game
- **Run Length:** 45-60 minutes target
- **Random Starts:** Yes (not full class selection)
- **Power Fantasy:** Broken builds rewarded, not balanced into blandness

### Inspirations

| Game | What to Take |
|------|--------------|
| The Bazaar | Build customization as core fun, spatial item relationships, simultaneous resolution |
| Slice & Dice | Quick runs, dice mechanics, lock/reroll decisions, random starts |
| DCSS | Decisions matter, low randomness |
| Path of Achra | Broken builds possible and rewarded |

### Anti-Inspirations

| Game | What to Avoid |
|------|---------------|
| Battle Brothers | Over-balanced, no power fantasy |
| Dwarf Fortress | Complexity at expense of UI/playability |
| BTA Battletech | Sloggy, grindy, repetitive campaigns (keep the customization) |

---

## Setting

**Hybrid Sci-Fi/Fantasy** (WH40k-style faction diversity)

- Tech faction: BTA-adjacent mechs, vehicles, battle armor
- Other factions: Magic, bio-organic, exotic (expansion content)
- Different design spaces for different factions

---

## Combat System

### Core Concept

All combat is dice-based. Every unit (including command units) rolls dice each round. Every unit rolls exactly one 6-face die. The player's command unit has lock/reroll mechanics for tactical decisions.

### Structure

- **Style:** Dice-based autobattler with simultaneous resolution
- **Positioning:** Vertical columns: 5 player rows facing an enemy column of height 10
- **Control:** Hands-off during execution — strategic decisions happen in dice phase

### Size = Spaces

Every unit has one 6-face die whatever its size (spec G).

| Size | Spaces |
|------|--------|
| Small | 1 |
| Medium | 2 |
| Large | 3 |

### Round Flow

```
┌─────────────────────────────────────────────────────────────┐
│ 1. PREVIEW PHASE                                            │
│    All dice roll (visually shown for enemy command unit)    │
│    Display: all unit dice (both sides) + enemy command dice │
│    Show targeting lines for enemy command unit only         │
│    Player command unit dice NOT shown (interactive)         │
│    Player unit targeting lines NOT shown                    │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 2. PLAYER COMMAND PHASE (no time limit, fully turn-based)   │
│    Player command unit rolls its dice                       │
│    Lock/unlock individual dice                              │
│    Spend rerolls (rerolls all unlocked dice)                │
│    Out of rerolls → auto-lock all remaining                 │
│    Activate: click die → click target → effect fires        │
│    Effects fire immediately (Shield/Heal before execution)  │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 3. ENEMY COMMAND PHASE                                      │
│    Enemy command unit activates declared dice               │
│    Skips if target already dead                             │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 4. EXECUTION PHASE                                          │
│    Units fire left → right by board position                │
│    Visual delay between positions for clarity               │
│    Both sides at same position fire simultaneously          │
│    All dice at a position resolve together:                 │
│      - Targeting locked in before damage                    │
│      - All damage applies at once                           │
│    Each unit fires once (their dice result)                 │
│    Dead units removed instantly                             │
│    Player watches                                           │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 5. ROUND END                                                │
│    Shields expire on all units                              │
│    "Round N" toast displayed, player clicks to continue     │
└─────────────────────────────────────────────────────────────┘
                            ↓
                      (repeat from 1)
```

### Targeting

**Positional targeting:** Units hit enemies overlapping the same board spaces. A Medium at position 0 occupies spaces 0-1, so it can hit enemies at spaces 0 or 1.

**Target selection:** Among overlapping enemies, target lowest HP first. Ties go left-to-right.

**One die, one attack:** a unit's die resolves as one attack against its targets.

**Overflow (MTG-style):** Damage kills lowest HP unit first, excess carries to next unit overlapping the same spaces. Overflow does NOT hit command unit — if no other unit overlaps, excess is wasted.

**Gaps:** If no enemy unit overlaps your spaces, the damage is wasted (command units cannot be targeted).

**Units only target units:** Command units are never targetable, by enemy dice or by friendly heal/shield (spec E Q1).

**Command unit targeting:** Command unit dice can target any unit (never a command unit) regardless of position.

### Win Condition

**Destroy every enemy unit.** The fight is won when all enemy (non-command) units are dead, and lost when all 5 player units are dead. A loss ends the run.

Commanders have no HP and cannot be targeted (spec E Q1).

**Combat ends immediately** when one side's last unit dies.

**Player wins ties:** If both sides' last units die in the same step, the player wins.

**No victory/defeat screen for MVP** — returns directly to run loop.

**HP resets each fight:** Every unit starts each fight at full HP. A unit that died in the previous fight starts at half its max HP (rounded down, minimum 1), for that one fight (spec E Q2). Units are never lost.

### Edge Cases

**Pure command vs command:** Cannot happen: combat ends when either side has no units left; commanders alone never fight.

**0-dice units:** Valid state — unit does nothing during execution. Nothing breaks.

---

## Positioning

```
C 1 D . E C
. 2 D . E .
. 3 D . E .
. 4 D . E .
. 5 D . E .
```

C = commander (player on the left, enemy on the right), 1–5 = player units,
D = player dice, . = gap, E = enemy units.

### Positioning Rules

- 5 equal player rows, top to bottom in roster order
- Enemy column height budget 10: each enemy's height is its size (small 1,
  medium 2, large 3), packed top to bottom; a medium enemy lines up with one
  player row
- Commanders sit beside the top row, not in the columns
- Unlocked player dice sit in the D column beside their unit; locked dice sit
  inside the unit's panel
- Fixed order; no repositioning
- Dead units leave the column and the survivors close up
- Number keys 1–5 count living units from the top

---

## Unit System

### Unit Types

- **Mechs:** Primary customizable units (all sizes)
- **Vehicles:** Support units (small/medium)
- **Battle Armor:** Infantry squads (small)
- **Command Unit:** Player/enemy flagship, has lock/reroll (large for MVP)
- **Other:** Faction-specific (golems, bio-beasts, etc.)

### Command Unit

The command unit is a unit with special properties:

- **Dice-only:** No HP and never a target (spec E Q1); it contributes dice only
- **Lock/Reroll:** Only the player's command unit has this mechanic
- **Dice Types:** Fixed Damage/Shield/Heal for MVP
- **Targeting:** Its dice can target any unit, never a command unit
- **Off-board:** Not part of the 10 spaces

---

## Damage Model

### Simple HP

Units have a single HP pool. Damage reduces HP. At 0 HP, the unit is destroyed and removed from play.

No hit locations, armor/structure layers, critical hits, or complex death states. Death is immediate removal.

### Shields

- Granted by Shield dice
- Absorb damage before HP (overflow hits HP)
- Stack additively (no limit)
- Expire at end of round (after execution phase)

### Between Rounds

- Shields expire
- No healing or regeneration (MVP)
- Dead units stay dead

---

## Dice System

### Unit Dice (MVP)

- All units roll damage dice
- No reroll — roll once, that's your result
- Face distribution (MVP): `[2, 2, 3, 4, 0, 0]` (lower values + blanks)
- Defined in unit template, data-driven

### Command Unit Dice (MVP)

- 1 die mixing Damage, Shield and Heal faces
- Face distribution: `[5, 5, 8, 12, 0, 0]` (same for all types)
- Lock/reroll mechanics (player only)
- Rerolls: 2 per round (global pool)

### Dice Effects

**Universal targeting rules (data-driven):**
- Damage dice can ONLY target enemies
- Shield/Heal dice can ONLY target self or allies
- Same rules apply to enemy AI

**Damage:**
- Target: any living enemy unit, never a command unit (spec E Q1)
- Effect: deal damage to target

**Shield:**
- Target: any living friendly unit (any position), never a command unit (spec E Q1)
- Effect: grant shields that absorb damage
- Can shield preemptively (full HP units)
- No stack limit within a round
- Shields expire at end of round

**Heal:**
- Target: any living friendly unit (any position), never a command unit (spec E Q1)
- Effect: restore HP, capped at max HP

### Lock/Reroll (Player Command Unit Only)

1. Roll all dice
2. Toggle lock on individual dice (locked dice keep their face)
3. Spend reroll → all unlocked dice reroll
4. Repeat until satisfied or out of rerolls
5. Out of rerolls → remaining unlocked dice auto-lock
6. Activate dice one by one (choose order, targets)
7. Effects fire immediately

---

## Pilots / Crew [NOT IN MVP]

Pilots and crew are unified as items that modify units. They are out of scope for MVP.

### Full Vision

- Assignable to units (battlefield) or command unit
- Provide stat modifiers, traits, abilities
- Draftable resource (recruit at shops/events)
- Traits affect dice, targeting, behavior

---

## Run Structure (Bazaar-style)

### Flow

```
Start (random loadout + fixed options)
    ↓
Multi-choice event/shop phase (pick 2 of 3)
    ↓
Multi-choice: select next battle (pick difficulty from 3)
    ↓
Combat (dice-based)
    ↓
Salvage/results
    ↓
Repeat until: ~10 fights → final boss → win, OR death
```

Full vision includes detours and optional cash-outs.

### Between-Fight Verbs

- **Draft:** New components/units from events
- **Shop:** Buy with credits
- **Upgrade:** Pay to level up gear
- **Salvage:** From defeated enemies
- **Refit:** Rearrange loadouts freely
- **Repair:** Button + credits
- **Sell:** Inventory management

### MVP Flow

```
Fight → 1/2/3 reward screens (easy/medium/hard win) → pick next fight → ... (loops indefinitely until the party is wiped)
```

Reward screens: pick 1 option per screen. Across the whole run the screens alternate, starting with a level-up: a level-up screen (2 options, each a different unit and the template it would become) then an item screen (3 item cards, pick 1 into the bag). If the due type has nothing eligible, the screen uses the other type. A level-up replaces a unit with a template from its role's next-level pool (levels 1–3), lowest level first; the unit keeps its ID, its died-last-fight penalty and its items. Then pick fight difficulty from 3 options (spec E).

**Party view (spec G).** For the whole between-fight phase the board shows the party view:
- **Choice cards** across the top, one per option, in fixed columns: an item card shows the item's name and description; a level-up card shows the unit, its new template, and both dice (current and candidate) with the unit's items applied; a fight card shows the tier, the picks it grants and the enemies. Click a card or press 1/2/3 to pick it.
- **Unit tiles:** the command unit (read-only: name and die) and the 5 regular units. Each regular tile shows the unit's name, the HP it will start the next fight with, its effective die as a net (the template die with its items folded in), and its 2 item slots in the net's free left corners (slot 0 top, slot 1 bottom).
- **The bag:** a 6-column grid of item names below the tiles. When it holds more rows than fit, the mouse wheel over it scrolls by whole rows, and a hint counts the hidden rows above and below.

Items move by mouse drag only. Pick up an item from a slot or a bag cell and release it:
- on a slot: an empty slot takes it; a filled slot swaps, and the displaced item goes back where the dragged one came from; its own slot is a no-op;
- on a regular unit's tile outside the slot boxes: the upper half means slot 0, the lower half slot 1;
- on a bag cell: it is inserted there (reordering the bag);
- anywhere else (empty space, a card, the command unit): it goes to the end of the bag, so dragging a slot item away unequips it.

While dragging, the item's name follows the pointer, empty slots are outlined, the slot the drop would land in is highlighted, and that unit's tile previews its die and HP with the item there. ESC cancels a drag; with no drag, ESC quits. Hovering an item (in a slot, the bag or a card) shows its name and description in the right sidebar; hovering a tile shows the unit's effective stats.

---

## Tech Stack

- **Architecture:** TEA (The Elm Architecture) in Go
- **Reference:** See `CLAUDE.md` for TEA principles and rules
- **Platform:** Desktop GUI (Ebitengine)
- **Data Format:** KDL 1.0 for templates (via github.com/sblinch/kdl-go)
- **Rendering:** Ebitengine 2D (github.com/hajimehoshi/ebiten/v2)

### Architectural Constraint: Seeded RNG

**All randomness must be external to Update — passed in via Msgs.**

```go
type RoundStarted struct {
    UnitDice    map[string][]int  // Pre-rolled dice per unit
    EnemyCmdDice []int            // Enemy command unit dice
}

func (m Model) Update(msg Msg) (Model, Cmd) {
    // Use pre-rolled values from Msg
    // Deterministic: same Msg = same result
}
```

This enables: full replay, turn-level undo, time-travel debugging, deterministic tests.

---

## MVP Scope

### Content

| Area | MVP Scope |
|------|-----------|
| Factions | 1 (tech), stub second |
| Chassis | 3 (Small, Medium, Large mech) |
| Fights | 2 (alternating in infinite loop) |
| Shop/Event Phases | 1/2/3 reward screens per easy/medium/hard win, pick 1 per screen; alternating level-up (2 options) and item screen (3 item cards, pick 1 into the bag), level-up first |
| Pilots/Crew | Out of scope |
| Items/Mounts | Items implemented (spec G; equipping UI: G3); mounts out of scope |
| Unit Pools | Symmetric (player/enemy share same pool) |
| Win Condition | None (loop until death or quit) |

### Combat MVP

| Element | MVP Value |
|---------|-----------|
| Player command unit | Large (1 die: Damage/Shield/Heal faces) |
| Enemy command unit | Mirror (same as player) |
| Unit dice | All damage, distribution `[2, 2, 3, 4, 0, 0]` |
| Command dice distribution | `[5, 5, 8, 12, 0, 0]` (all types) |
| Rerolls per round | 2 |
| Unit targeting | Positional (overlapping spaces) |
| Overflow | MTG-style (lowest HP first, same spaces only) |
| Gaps | Wasted (command units are untargetable) |
| Damage persistence | None: full HP each fight; half (floor, min 1) after dying |
| Destroyed units | Return after a won fight (no permadeath) |
| Simultaneous resolution | Yes (per position) |
| Starting loadout | Placeholder (units start at full HP) |
| Starting positions | Placeholder |
| Enemy scaling | Placeholder (static for MVP) |

### Explicit Cuts (Not in MVP)

- Multiple factions
- Meta-progression
- Sound
- Persistent returning enemies
- Cash-out system
- Complex win conditions
- Pilots/crew (entire system)
- Mounts (entire system; items are implemented, spec G)
- Active abilities (separate from dice)
- Retreat mechanic
- Speed controls (pause only)
- Varied dice types per unit (all damage for MVP)

---

## Universal Composition System

**Everything is Tags, Attributes, and Dice. No special types. No hardcoding.**

### Structural Hierarchy (MVP)

```
UNIT
├── ID, TemplateID
├── Tags: []Tag
├── Attributes: map[string]Attribute
│   ├── spaces (1/2/3 for S/M/L)
│   ├── health
│   ├── max_health
│   └── shields
├── Dice: []Die
│   ├── Type (damage/shield/heal)
│   └── Faces: []int
└── Position: int (board position)
```

### Full Hierarchy (Post-MVP)

```
UNIT
├── ID, TemplateID
├── Tags: []Tag
├── Attributes: map[string]Attribute
├── Parts: map[string]Part  [NOT IN MVP]
├── Dice: []Die
└── Position: int

PART [NOT IN MVP]
├── ID, TemplateID
├── Tags: []Tag
├── Attributes: map[string]Attribute
├── Mounts: []Mount
└── Connections: map[string][]string

MOUNT [NOT IN MVP]
├── ID
├── Tags: []Tag
├── Accepts: MountCriteria
└── Capacity: int
```

### Items (spec G)

- The party holds a **bag** of item template IDs (uncapped, display order; new items go at the end).
- Each regular unit has **2 slots**; the command unit has none. Slots are keyed by unit ID, so items survive a level-up.
- An item has an ID, a name, a description and one or more effects:

| kind | params | meaning |
|---|---|---|
| `set_side` | selector, `type`, `value` | each selected face becomes `{type, value}` |
| `add_pips` | selector, `amount` (may be negative) | each selected non-blank face gains `amount` |
| `max_hp` | `amount` | effective `max_health` += amount |

- A selector is exactly one of `side=` (`top|left|middle|right|rightmost|bottom|all`: face indices 0–5, or all six) or `match=` (`blank|damage|shield|heal`).
- **The fold:** at the start of each fight, a unit fights as its template die and max HP with slot 0's effects applied in order, then slot 1's. `match=` reads the die as it stands at that point. Blank faces ignore `add_pips`; a later `set_side` overwrites an earlier one, and an `add_pips` after a `set_side` adds to it. Face values floor at 0 after each effect, and max HP floors at 1. The roster never holds item effects.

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

### Modifier Resolution

Not used by items: items apply by the slot-order fold above (spec G Q10).

```
1. Collect all active modifiers for attribute
2. Group by StackGroup, keep highest value from each group
3. Apply in order: SET → ADD → MULT → MIN → MAX
```

---

## System Invariants & Edge Cases

| Invariant | MVP | Full |
|-----------|-----|------|
| Null handling | Skip + log | Full propagation with fallbacks |
| Tie-breaker | Player wins | Entity ID (lexicographic) |
| Model layers | Combat only | Meta/Run/Combat split |
| Error handling | Log + skip | + corruption tracking |
| Simultaneous death | Both die | Same |
| Overflow damage | MTG-style | Same |

---

## Deferred

### Architecture (Post-MVP)

| Feature | MVP Behavior | Post-MVP |
|---------|--------------|----------|
| Dice types per unit | All damage | Varied types, data-driven |
| Lock/reroll | Command unit only | Potentially other sources |
| Items/Mounts | Items implemented (spec G; equipping UI: G3); mounts not implemented | Full customization system |
| Pilots/Crew | Not implemented | Modifier items for units |
| Condition logic | Leaf-only | AND/OR/NOT boolean trees |
| ValueRef | Static int | Expressions, references |

### Content (Deferred to Implementation)

1. Specific chassis templates
2. Dice balance numbers
3. Faction subsystem designs (expansion)
4. Event/encounter variety and writing
5. Pilot/crew trait list and effects

### UI (Post-MVP)

- Custom fonts and sprites (currently using debug text)
- Health bars and damage numbers
- Dice rolling animations
- Menu and shop screens

### Template Loading (Post-MVP)

- Absolute template paths (currently relative, requires running from repo root)
- Graceful template errors (currently `log.Fatalf` on missing templates)

---

## KDL Template Examples

### Unit Template

```kdl
unit id="medium_mech" {
    tags "mech" "medium"
    attributes {
        attribute name="spaces" base=2
        attribute name="health" base=50 min=0
        attribute name="max_health" base=50
    }
    dice {
        die type="damage" faces="2,2,3,4,0,0"
        die type="damage" faces="2,2,3,4,0,0"
    }
}
```

### Command Unit Template

Command units are dice-only: no `health`, `max_health` or `shields` (spec E Q1).

```kdl
unit id="player_command" {
    tags "command" "large"
    attributes {
        attribute name="spaces" base=3
    }
    dice {
        die type="damage" faces="5,5,8,12,0,0"
        die type="shield" faces="5,5,8,12,0,0"
        die type="heal" faces="5,5,8,12,0,0"
    }
    lock_reroll rerolls=2
}
```

---

## UI / Display

### Always Visible

- Command unit dice (command units have no HP)
- All unit HP bars
- Current round number

### Preview Phase Display

- All unit dice (both sides) — results shown
- Enemy command unit dice — results and targeting lines shown
- Player command unit — NOT shown (interactive)
- Player unit targeting — NOT shown

### Activation Flow

Click die → click target → effect fires (no confirmation step)

### Deferred

- Undo button for dice activation

---

## Enemy AI

### MVP Behavior

- Rolls once (no lock/reroll simulation)
- Basic heuristics for targeting (lowest HP enemy for damage, lowest HP ally for heal/shield)
- Enemy command effects cannot undo player command damage (player resolves first)

### Display

- Player sees enemy's final dice results and targeting lines
- Enemy command unit rolling happens before preview phase (visual only)
- Lines/arrows show planned targets

### Future

- Per-commander personalities (aggressive, defensive, greedy)
- Smarter targeting priorities
- Predictable patterns players can learn

---

## Key Properties

- **Data-driven:** All dice types, face distributions defined in templates
- **Extensible:** New dice types, face effects can be added
- **Information asymmetry:** Player sees enemy's plan before acting
- **Preemptive counterplay:** Shield a unit before enemy damage hits, kill target before enemy heal lands
- **Risk/reward:** Reroll economy creates gambling moments
- **Layered agency:** Passive satisfaction (watching execution) + active decisions (command dice)
- **Position matters:** Board position determines which enemy you hit
- **Size matters:** Larger units = more dice = more damage potential
