# A: Wave 9 — Run Structure (Repair, Encounters, Events)

## Intent

Turn the stubbed between-fight loop into a real roguelike loop. Today the
player picks meaningless "Reward A/B/C" strings, picks a "Fight:
Easy/Medium/Hard" label that changes nothing, fights the same hardcoded enemies
every time, and the game quits after fight 2. After Wave 9, choices change the
roster, difficulty changes the enemies and the reward, and the run continues
until the player's command unit dies.

Features: F-215 (Repair), F-243 (MVP Fight Encounter Templates), F-245 (MVP
Event Templates). F-216 (Free Repositioning) is already complete (commits
f11c042, 168bbee); FEATURES.md still lists it "Not Started" — fix that.

## Goals

- Run loop: win fight → N event pick screens → fight choice → combat → repeat
  until player command unit dies.
- Event picks change `PlayerRoster` via three effect kinds: `repair`,
  `recruit`, `upgrade_die`.
- Encounters are data-driven, tiered, and visibly distinct when offered.
- Harder fights pay more event picks.

## Non-goals

- Credits, shop, salvage, sell (come with Shop, F-D series).
- Difficulty scaling by fight number.
- Converting blank die faces (future effect kind).
- Starting roster as a template — stays hardcoded in `app.buildInitialRoster`.
- Enemy items/equipment in encounters.
- New unit templates (F-244, Wave 10).
- Graphical event/fight cards — sidebar text stays.

## Anti-goals

- No randomness, template lookup, or IO inside `Update`. All random picks and
  template instantiation happen in Cmds; results arrive in Msgs (DESIGN.md
  "Seeded RNG", CLAUDE.md P2).
- No pointer/registry in `Model`.

## Constraints

- KDL 1.0, parsed with the existing kdl-go helpers in `internal/template/parse.go`.
- Layering (CLAUDE.md): template types/parsers live in `internal/template`
  (layer 2); Msgs and serializable offered-choice data live in `internal/model`
  (layer 3); Cmds that capture `*template.Registry` live in `internal/tea`
  (layer 4, may import `template`). `json.Marshal(model)` must keep working.
- Determinism: same `Seed` + Msg sequence = same run. Derive per-pick seeds
  from `Seed`, `FightNumber`, and pick index (pattern: `StartNextRound`).
- Board: 10 spaces, units occupy `combat_width`. Layout is roster order packed
  left to right (D11); `Unit.Position` is not read anywhere and stays unused.

## Decisions

Each records the decision, rejected options, and reason.

**D1 — No credits; repair is an event option.**
Rejected: credits economy + repair button (DESIGN.md:327). Reason: credits are
a hidden fourth feature; they belong with Shop.

**D2 — Encounters and events are KDL templates** in
`data/templates/encounters/` and `data/templates/events/`, loaded into
`template.Registry`. Event effects are a closed set of named kinds; the parser
rejects unknown kinds. Rejected: Go-coded tables. Reason: matches existing
unit/item convention; content tunable without recompiling.

**D3 — Effect set: `repair`, `recruit`, `upgrade_die`.** Random targets are
resolved in a Cmd and carried in the Msg. Rejected: repair + recruit only.
Reason: three distinct axes (HP, width, dice power).

**D4 — Tiered encounters; picks scale with tier.** Each encounter template
carries a tier (`easy`/`medium`/`hard`). The fight choice offers one randomly
drawn encounter per tier. Winning grants 1/2/3 event pick screens for
easy/medium/hard. Rejected: tiers with no reward difference. Reason: otherwise
Hard is never worth choosing.

**D5 — One event template = one option.** Each pick screen draws up to 3
distinct options from the templates eligible against the current roster.
Rejected: narrative events with 3 authored options. Reason: less authoring,
simpler eligibility.

**D6 — Loop until command death.** Remove the fight-2 quit
(`internal/app/app.go:330`). No scaling. Rejected: scaling now. Reason:
balance work for after playtest.

**D7 — `repair amount=N`** heals N HP to every living roster unit, command
included, capped at `max_health`. Eligible iff some living roster unit is
below `max_health`. Rejected: percent-of-max; excluding command. Reason:
repair is the only way to restore the run's life total.

**D8 — `upgrade_die amount=N`** adds N to the value of the lowest-value
non-blank face of one random die on one random eligible roster unit (command
included). Blank faces never change. Eligible unit: has ≥1 non-blank face.
Rejected: blank→typed conversion (deferred). Reason: keeps each die's type mix;
avoids erasing dice variance.

**D9 — Fight-choice label:** `Tier — Name (composition) → N picks`, e.g.
`Hard — Heavy Lance (large, medium, medium) → 3 picks`. Composition lists board
unit template display names (command omitted). Rejected: tier only. Reason:
encounter variety must be visible before committing.

**D10 — Content:** 6 encounter templates (2 per tier) and 6 event templates
(2 per effect kind, differing in amount or recruited unit). A pick screen with
fewer than 3 eligible options shows what exists; with 0 eligible it is skipped
(remaining pick count still decrements). Rejected: larger pools now. Reason:
no balance data yet.

**D11 — Board is packed roster order.** Board units occupy spaces left to
right in `PlayerRoster` order with no gaps, as the renderer, drag-reposition,
and hit regions already do. `Unit.Position` is not read and is not relied on.
Rejected: honoring real positions with gaps (DESIGN.md "dead units leave
gaps"). Reason: would require reworking drag, renderer, and hit regions — a
separate positional feature better placed in Wave 10. (Builder check
finding.)

**D12 — A mutual command kill is a win, period.** `checkCombatEnd` keeps
returning `VictorPlayer` on a tie (DESIGN.md "player wins ties"). In roster
sync after a win, if the player command unit is dead it is restored to 1 HP
and kept; all other dead units are removed as today. Rejected: tie ends the
run. Reason: the tie rule stands; the run continues. (Builder check finding.)
The 1 HP value is my reading of "a tie is a win, period"; adjust if wrong.

## Behavior

### Run flow

1. `CombatEnded` with player victory: sync roster (existing), set phase
   `PhaseInterCombat`, set remaining picks from the fought encounter's tier
   (D4), and request the first event draw.
2. Event draw (Cmd): from eligible event templates, pick up to 3 distinct;
   pre-resolve each option's random target and payload (recruit's
   instantiated unit, upgrade_die's unit/die/face index). Emit a Msg carrying
   the fully resolved options as serializable data. Update stores them as the
   current choices.
3. Player selects an option (keys 1/2/3): Update applies its pre-resolved
   effect to `PlayerRoster` purely, decrements remaining picks, and requests
   the next event draw — or, at 0 remaining, the fight draw.
4. Fight draw (Cmd): one random encounter per tier; instantiate enemy units;
   emit a Msg carrying the three offered encounters (labels + enemy units).
5. Player selects a fight: start combat from the roster plus the chosen
   encounter's pre-instantiated enemy units. Remember its tier for step 1.
6. Enemy victory → `PhaseGameOver` (existing). No other ending. A mutual
   command kill is a player victory (D12).

Repositioning (drag) stays available throughout `PhaseInterCombat`.

The first fight of the run: keep the current behavior of starting
immediately, but source its enemies from an encounter template (builder's
choice which; an `easy` one is the natural pick).

### Effects

- **repair:** D7. Dead units are not in the roster (permadeath; command
  revived per D12), so "living" means every roster unit.
- **recruit `unit="<template_id>"`:** appends a fresh instance of the unit
  template to the end of the roster (D11). Eligible iff the sum of board
  units' `combat_width` plus the new unit's ≤ 10. Instance IDs are deterministic (e.g. derived from fight
  number and pick index) and unique within the roster.
- **upgrade_die:** D8. Ties for lowest face: lowest face index.

### Template schemas (shape; exact node names are the builder's call)

```kdl
encounter id="scout_pair" name="Scout Pair" tier="easy" {
    command template="enemy_command"
    unit template="small_mech"   // board order = listed order (D11)
    unit template="small_mech"
}

event id="field_repairs" name="Field Repairs" {
    description "Repair 3 HP to all units"
    effect kind="repair" amount=3
}
event id="recruit_scout" name="Recruit Scout" {
    description "Add a small mech"
    effect kind="recruit" unit="small_mech"
}
```

Load-time validation: unknown tier/kind is an error; referenced unit templates
must exist; encounter board units' total `combat_width` ≤ 10.
Loading failures are fatal at startup, as for units/items today.

## Open decisions

- **Late-run tension / scaling** (D6). Settle by playtest after Wave 9.
- **Real board positions with gaps** (D11). Settle in the positional/size
  work (F-113, Wave 10).

## Left to the builder

- Exact Msg/type names (past-tense, sealed, serializable), how offered choices
  are represented in `Model` (replacing `Choices []string` /
  `RewardChoicesLeft`), and seed-offset scheme.
- Registry additions (`RegisterEncounter`, `GetEncounter`, listing by tier,
  listing events) and loader functions mirroring `LoadUnitsFromDir`.
- The 6 encounters' and 6 events' specific compositions and amounts
  (available units: `small_mech`, `medium_mech`, `large_mech`,
  `enemy_command`). Aim for easy < medium < hard by total enemy HP/dice.
- Unit display names for D9 labels (template id or a new optional `name`).
- Sidebar text formatting in `app.syncUIState`.
- Updating FEATURES.md and WAVES.md status (F-215, F-216, F-243, F-245).
- Tests: template parse/validation, each effect's apply and eligibility,
  determinism of draws, flow transitions (pick counts per tier, skipped empty
  screens, no fight-2 quit).
