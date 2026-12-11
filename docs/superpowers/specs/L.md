# L: Remove Commanders

## Intent

Commanders are being removed from the game. Both sides lose their commander,
and fights end the way they do in Slice & Dice. All code, content and tests
that exist only for commanders go too.

## Rules after L

- The player's party is the 5 regular units. Each encounter is its board units.
  No side has a commander.
- A fight ends as in Slice & Dice (oracle, v3.3.14):
  - win when no enemy unit is alive
  - loss when no player unit is alive
  - a mutual wipe is a win
  - the end is checked after each action, so killing the last enemy ends the
    fight at once, with no enemy turn after it

  Today's `checkCombatEnd` already behaves like this once the commander filter
  is gone.
- Out of scope, because Wulfaz has no equivalent: Slice & Dice's monster
  fleeing, surrender and reinforcements.

## Goals

- Remove all commander content:
  - the `warlord`, `warchief` and `dark_priest` unit templates
  - the `command` node in every encounter
  - `player_cmd` in the starting roster
- Remove all commander-only code:
  - the `command` tag and `entity.Unit.IsCommand`
  - the targeting and AI exceptions: `CanTargetUnit`, `AnyAliveUnits`, and the
    enemy-commander lowest-HP pick
  - the commander skips in item slots, level-up, roster rebuild and
    `NextFightUnit`
  - `StartingRoster`'s commander
  - the `` ` `` key and `commandSlot`
  - the commander columns and panels in the combat and party layouts
  - the commander line on the end screen
  - the sim's `hpSum` skip
  - the content validator's command checks
  - `EncounterTemplate.Command`
- Remove dead code found along the way:
  - `FindPlayerCommandUnit`, which has no callers
  - `VictorDraw` and the "draw" branch in `applyCombatEnd`, which can't be
    reached
- Remove or rewrite every test that exists only for commanders. Tests that only
  used a commander as a fixture get a regular unit instead.

## Non-goals

- Rebalancing. The player loses 1 die of 6 and enemies lose their strongest,
  focused die. The sim baseline and difficulty numbers move. A separate change
  rebalances.
- The dice-use "command phase" (`DicePhasePlayerCommand`, `PlayerCommandDone`,
  `commandModel()`). It is unrelated to commanders and keeps its names.
- Old specs and plans (A–K, plan docs). They are history and stay as written.

## Anti-goals

- Leaving dormant commander code that no content uses.
- Accepting an encounter file that still has a `command` node without an
  error.

## Approaches

- **A, chosen: content first, then dead code.**
  1. Take commanders out of play: content, roster, and parser. The game plays
     the new way and tests pass.
  2. Delete the commander-only code paths and their tests in follow-up
     commits.

  Commits that change gameplay stay separate from pure deletions, and every
  step builds and passes its tests.
- **B: one change.** Faster to write, but one large diff mixes gameplay changes
  with deletions, which makes it harder to review and to revert.
- **C: remove the content and keep the code.** Rejected: it leaves the dead code
  the user asked to remove.

## Decided

- Approach A (user).
- No rebalance (user).
- **Layout** (my call): the commander columns go and the board re-centers in
  the freed width. Row sizes don't change. The party screen loses its commander
  panel the same way.
- **`` ` `` key** (my call): unbound. Number keys 1–5 don't change.
- **Encounter parsing** (my call): a `command` child is a parse error naming
  spec L, following the precedent of `tier` ("tier is replaced by zone
  (spec H)").

## Left to the builder

- How to split phase 2 into commits.
- Exact geometry of the re-centered layout, within the decision above. Inspect
  screenshots at 1120×630 and 1920×1080.
- Whether `combat_width` or the `large` tag become unused (other large enemies
  still use them, so probably not).
- Update CLAUDE.md or other living docs that describe commanders, if any do.
