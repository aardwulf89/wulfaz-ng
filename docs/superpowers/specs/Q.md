# Q: Keywords

Port the Slice & Dice keyword system to Wulfaz as an **observable port**. The same starting state plus the same actions gives the same player-observable end state as Slice & Dice 3.3.14. Inside, the architecture is ours: built for TEA, purity and testability, not a copy of Slice & Dice's.

- **Reference:** [Q-reference.md](Q-reference.md) is the clean-room spec of Slice & Dice's observable keyword behaviour. The snd-oracle wrote it over five reconciliation rounds; every quirk and contradiction was settled by a re-read of the game. "Ref §N" below points into it.
- **Deferred:** [Q-deferred.md](Q-deferred.md) lists every keyword Q does not ship, and the host system each one waits for.
- **Decision ids:** D1–D18 are the partner's decisions from the grilling session (it numbered them Q1–Q18; they are renamed here to avoid clashing with the phase ids Q1–Q4).

## Why

Wulfaz's dice have four face types and no keywords, so every side plays the same and the combat puzzle is shallow. Keywords are what make Slice & Dice's dice interesting, and their behaviour is already designed and battle-tested. Porting what a player can observe gets that design without inheriting Slice & Dice's internals. Choosing our own architecture keeps the code pure, testable and replayable.

## Goals

- Every keyword that appears on a base Slice & Dice hero or monster die side (Ref §3) behaves exactly as Ref describes, quirks included. The exceptions are ranged, boned and shifter, whose host systems are missing (D15, D19, D20); keywords that only other sources grant are already outside this set. Both are listed in Q-deferred.md.
- One resolution engine for player dice, enemy dice and spells, with no duplicated effect math.
- Keywords authored in data on die faces. Their behaviour is a closed set in Go.
- The player can read and preview keywords: computed pips on faces, keyword tooltips, and previews that update after every action.
- Parity proved by golden scenario tests built from Ref's worked examples.

## Non-goals

- Item-, spell-, curse-, passive-, trait- and tactic-granted keywords (D1). They are cataloged in Q-deferred.md.
- New host systems: a back row, traits (dodge, redirect, immunities, undying), potions, tactics (D15).
- Keyword content design and balance beyond a small per-phase content pass (D16). Those are a separate effort.
- Elaborate resolution animation. Event-log playback stays minimal (D17).

## Anti-goals

These would make Q a failure even if it technically worked:

- **A keyword that ships as a no-op or half-ported.** Ship it at full parity or list it in Q-deferred.md (D9, D15).
- **A behaviour that silently "fixes" a Slice & Dice quirk** (D2, D10).
- **Two code paths resolving the same effect** (D7, D18).
- **UI state that can disagree with model state** about what an action did (approach fork 1).
- **Reading Slice & Dice code.** Reference facts come only from the snd-oracle.

## Constraints

- **Project rules:** TEA (CLAUDE.md). Model is a value type with no pointers; Update is pure; Msgs are past-tense, serializable and carry results; collections are cloned before change; `json.Marshal(model)` works.
- **Layers:** core, entity (0), event (1), effect and template (2), model and resolve (3, `resolve → model` permitted), tea (4), sim (5). New code takes a layer from this list.
- **Content templates are KDL 1.0.**
- **Ebitengine and Ebitenui APIs** are verified against the module cache source at the pinned versions.
- **Determinism:** the same seed and Msgs give the same result. Undo (`tea.Model.UndoBase` and `UndoLog`, J1.13b) replays Msgs, so results must be fully carried in Msgs.
- **Today:** one die per unit is enforced by `ValidateContent` (spec G), but the types still carry `Dice []Die`. Effect math is duplicated in `ApplyCompatibleDiceEffects` and `ApplyEnemyUnitEffects` (`internal/tea/cmd.go`). Dead units stay in the unit slices until `handleRoundEnded`. Slice order is line order (index 0 is top). Enemy targets are committed at round start by `ComputeAITargets`. Mana is capped at the player's end of turn (`internal/tea/model.go:1048`).

## Decisions (the partner's)

**Scope and parity**
- **D1 Scope:** keywords on hero and monster die sides. Item-, spell- and curse-granted keywords are cataloged, not built.
  *Amended 2026-12-14: widened to every keyword whose host systems exist, whatever grants it in Slice & Dice. The granting sources themselves (items, spells, curses, traits) are still not built here. See [Q-contract.md](Q-contract.md).*
- **D2 Quirks** are ported faithfully by default. D10 then decided them all: every quirk in Ref §17 ships as Slice & Dice behaves.
- **D3 Parity bar:** the same start state plus the same actions gives the same observable end state. Internals are free. Ordering visible to the player *during* resolution is locked only where it matters.
- **D4 Parity proof:** each of Ref's worked examples whose keywords a phase ships becomes a golden scenario test. The sim is a sanity check, not the proof.
- **D5 Documents:** the Slice & Dice reference (Q-reference.md) is kept separate from our design (this file), which cites it.

**Engine**
- **D6 One die per unit:** collapse the leftover multi-die plumbing (`Dice []Die`, the per-unit `RolledDice` slices, the fire-all-compatible loop). One action is one die and one side.
- **D7 One pure resolution engine** in `resolve` serves player dice, enemy dice and spells. A Cmd calls it, and the result Msg carries its results.
- **D8 Data and behaviour split:** faces declare keywords in KDL. Behaviour is a closed set in Go, and an unknown keyword is a load-time error.
- **D12 Engine shape:**
  - A declarative metadata table, one row per keyword: priority class, fit rules, the phases it takes part in.
  - Pure exhaustive switches, one per phase of Ref's pip pipeline (Ref §4.1) and action order (Ref §8.1).
- **D13 Event log:** the engine returns an ordered event log; the UI plays it back and tests assert on it.
- **D14 Seeded random keywords:** randomness is derived from a hash of the run seed, turn, unit and side position, never from a roll-time RNG.

**Phasing, enemies and cleanup**
- **D9 Phases:** each phase ships every keyword it contains at full parity.
- **D11 Enemy targeting:**
  - Enemy damage targeting adopts Ref §13.3 exactly: four passes, the eliminate/heavy projection, uniform random choice within a pass.
  - Wulfaz's own enemy shield and heal faces keep "lowest-hp ally".
- **D15 Missing host systems:**
  - Keywords whose host system doesn't exist are deferred, never shipped as no-ops. Their damage-order steps are reserved as empty pass-throughs.
  - The deferred list is a docs artifact: Q-deferred.md.
- **D18 Cleanup:** delete the dormant cascade (`effect.Handle`, `TriggersCollected`/`EffectsResolved`, `resolve.ResolveEffects`/`CollectFollowUpTriggers`), `core.Modifier` and its family, and the unwired `core.Trigger`/`core.Ability` fields, once core keywords work.

**Content, UI and facts**
- **D16 Content:** each phase ships a small content pass (a few keyword sides on existing units) and records its sim baseline delta.
- **D17 UI scope:** computed pips on faces; keyword names and tooltips with text from data, shown in the hover sidebar rather than on the face (D23); incoming and intent previews recomputed after every action; minimal playback of the event log.
- **Fact (settled in grilling):** slice order is line order. Dead units keep their slot until round end, which is exactly the line an enemy cleave uses (Ref §13.2).

**Approach and cut (brainstorm)**
- **Approach (a) + (x):** the event log is the result, and side changes are stored as layers. See Approaches below.
- **The cut:** four phases. Retiring the old pipeline (D18) is the last task of Q2, and flee rides with Q3.

**Builder-check rulings**
- **D19 Shifter is deferred.** Its pool is the entire keyword list (Ref §20), so a pool limited to the keywords we have would be a silent deviation.
- **D20 Boned is deferred** until traits exist. Bones' on-death splash is a trait (Ref §20). Summons into a full enemy column are moot until then.
- **D21 Stasis versus items:** the item fold (`template.EffectiveUnit`) skips item effects on a face carrying stasis. Items never change mid-fight and come first in Ref §4.1's order, so baking them at fight start with this guard is observably identical to layering them.
- **D23 Keywords appear only off the face.** The combat die boxes are too small for a keyword marker, so a box shows its computed pips and nothing else. The hover sidebar's dice net (`internal/app/stats.go`) lists each face's keywords with their descriptions. An on-face cue (a tint, or larger boxes) is deferred, and would be settled by a throwaway prototype.
- **D22 When the oracle can't settle a fact** that a shipped keyword needs, the builder rules a best guess, logs it as a ruling in the phase plan, and marks it in Ref §21 as "unknown, ruled X". The phase isn't blocked and the keyword isn't deferred.
- **D14 has no consumer in Q.** No random keyword ships after D19. The rule stands for when lucky, critical, fumble, fluctuate or shifter arrive. Cantrip targets and monster target picks are ordinary seeded rolls passed into `Resolve`.

## Approaches

**Fork 1: how results reach the model. Picked: (a).**
- **(a)** The result Msg carries only the ordered event log. A pure fold in `resolve` applies events to the combat state, and Update, the sim and the tests all reuse it. The UI and the state read one source, so they can't disagree.
- **(b)** The Msg carries the events plus a post-action snapshot of the touched units, and Update copies the snapshot. Update is simpler, but two outputs can drift, so it needs an agreement test.
- Picked (a) for a single source of truth. It also suits undo, which replays Msgs.

**Fork 2: how side changes are stored. Picked: (x).**
- **(x) Layered.** Base faces never change. Each unit has an ordered list of side modifiers, each with a scope and expiry. Effective faces are recomputed through the pip pipeline on every read.
- **(y) Baked.** Modifiers write into the combat copy of the die. Turn-scoped effects then need exact inverses to expire, and stasis's "skip modifiers after me" and enduring, dogma and resilient can't be expressed. Spec G already rejected this pattern for items.
- Picked (x) because it is Ref §4.1's model and has no inverses.

**The phase cut.** The alternatives were 6 phases (a separate cleanup phase and a separate flee/summons/random phase) or folding the foundation into core keywords. The partner picked four phases:
- The foundation stays alone so it can be proven behaviour-identical.
- Cleanup and flee/summons/random are too light to stand alone.

## Design (proposed, the partner did not decide these)

These are my calls. A phase may depart from one with a logged ruling.

### Types and layers
- **Keywords (layer 0):**
  - `entity.Keyword`, a closed enum whose zero value is the invalid sentinel. `entity.DieFace` gains `Keywords []Keyword`.
  - The metadata table (priority class, fit rules, phases) also lives in `entity`, because template validation (layer 2) and resolve (layer 3) both read it.
- **Keyword text** (display name, tooltip) lives in a new KDL template, `data/templates/keywords.kdl`. Load validates it against the Go set in both directions: every Go keyword has text, and no text names an unknown keyword.
- **Authoring form:** `face "damage" 2 keywords="cleave engage"`.
  - Data ids are snake_case (`self_heal`, `single_use`, `mana_gain`), because several Slice & Dice names have spaces.
  - Display names come from keywords.kdl.
  - Fit rules (Ref §15) are checked at load. A keyword that doesn't fit its face is a load error in authored content. Silent drop applies only to runtime grants (Ref §15).
- **Events** are defined in `model`, because Msgs carry them. Each is a flat serializable struct: a `Kind` enum plus fields, with no interfaces.
- **Combat state lives in `model.CombatModel`,** in maps keyed by unit id, not in new `entity.Unit` fields. `applyModifications` and `entity.CopyUnit` rebuild `Unit` field by field and silently drop new fields (G effort learned note). The new maps:
  - side modifier layers (Q2 fight-scoped; Q4 adds turn-scoped);
  - die-use counts and history (Q3);
  - statuses (Q4).

### Engine (`resolve`)
- `Resolve(combat, action, rolls) []model.Event` is pure. Its input is the action (source unit, face, chosen target, or a spell or cantrip) plus pre-drawn random values (`rolls`) for anything random, such as monster target picks. It follows Ref §8.1:
  1. pip pipeline;
  2. self effects;
  3. per-target hits through the damage order, with reserved pass-throughs;
  4. post-hit effects;
  5. after-use effects;
  6. the death and re-check loop (up to 50 checks), which emits death and re-ready events.
- `Apply(combat, events) model.CombatModel` is the pure fold (approach a).
- `EffectiveFaces(combat, unitID)` and the computed-pips preview are pure functions that the UI calls (D17). They use the same pipeline stages as `Resolve`, so the preview and the result can't differ.
- `tea` keeps orchestration: the existing Cmd/Msg chain calls `Resolve` from a Cmd and folds with `Apply` in Update, then logs, checks for combat end, and chains enemies.

### Saves
Any change to saved state bumps the explicit save format version (commit d5ce6b2), and the existing mechanism treats old saves as unusable. My call: old saves are disposable at this stage.

## Phases

The order below is the order of work. Each phase gets its own plan, branch and session.

**Across phases:**
- **Parity**
  - The parity bar is D3. Every quirk in Ref §17 is ported faithfully (D10); quirks whose keywords are out of scope take effect when those keywords arrive (Q-deferred.md).
  - A phase ships each of its keywords at full parity or not at all (D9, D15). A golden scenario test covers every Ref worked example whose keywords the phase ships (D4).
- **Engine**
  - One engine, one fold (D7, approach a).
  - Side changes are layered (approach x).
  - Keyword behaviour is a closed set; unknown names are load errors (D8).
  - Random keywords are hash-seeded (D14).
- **Every phase records**
  - A small content pass and a recorded sim baseline delta (`-save-baseline` before, `-baseline` after; D16).
  - A save-version bump when saved state changes.
  - Updates to Q-deferred.md whenever a keyword ships or is found to need a missing host.
- **Facts**
  - Slice & Dice facts come only from the snd-oracle agent, and Slice & Dice code is never read.
  - The oracle's sign-in expires between 2026-12-17 and 2026-12-20; the partner renews it with `claude auth login`.

### Q1: Foundation

- **Purpose:** Rebuild the combat resolution path so keywords have one place to live, with no observable behaviour change.
  - Collapse to one die per unit (D6):
    - `entity.Unit.Dice []Die` becomes a single die;
    - `CombatModel.RolledDice` becomes one rolled die per unit;
    - `handleDiceActivated` fires that one die.
  - Templates, the item fold (`Dice[0]`), the renderer, sim, bot actions and saves follow.
  - Introduce `resolve.Resolve`, `resolve.Apply` and the event log (D7, D13, approach a).
  - Route player dice, enemy dice and the Burst spell (`CastBurst`) through them.
  - Replace `UnitDiceEffectsApplied` and its `DiceEffectResult` with one result Msg carrying the events.
  - Delete the duplicated math in `ApplyCompatibleDiceEffects` and `ApplyEnemyUnitEffects`.
  - Adapt the UI to read the new Msg, keeping today's animations.
- **Limits:**
  - no keywords, no targeting change, no new UI;
  - the dormant `effect`/`resolve` cascade is untouched (Q2 deletes it);
  - enemy targeting stays `ComputeAITargets` (Q2 replaces it).
- **Decided:**
  - D6, D7, D13, approach (a).
  - The phase stands alone so it can be proven behaviour-identical: existing tests pass, with changes only to types and Msg names, never to expected values, and the sim baseline report is identical before and after.
- **Proposed:**
  - the engine signatures and Event shape above;
  - the save-version bump;
  - `Resolve` given the whole `CombatModel` so later phases need no signature change.
- **Depends on:** none
- **Waits on:** none
- **Issues:** none

### Q2: Core keywords

- **Purpose:** Keywords land end to end.
- **Keyword data and pipeline**
  - `entity.Keyword`, the metadata table (D12), `keywords.kdl` with display names and tooltips, KDL authoring with load-time validation (D8), and the side-modifier layers (approach x) with fight scope.
  - The full pip pipeline (Ref §4) and action order (Ref §8.1), with the damage order and its reserved pass-throughs (Ref §12, D15).
  - Death after the whole action, re-checked up to 50 times.
  - The frozen/live split (Ref §11), including the all-targets rule (quirk Q2).
- **Keywords:** damage, shield, heal, cleave, descend, heavy, eliminate, engage, cruel, pristine, deathwish, steel, bloodlust, defy, charged, era, pain, self heal, self shield, mana gain, death, growth, decay, groooooowth, single use, rampage, rescue, guilt, repel, sticky, stasis, mandatory (32).
- **Enemies**
  - Enemy damage targeting per Ref §13.3, replacing `ComputeAITargets`'s target choice (D11). Wulfaz enemy shield and heal faces keep lowest-hp ally.
  - Enemy actions resolve in line order, each on the state left by the previous one, with deaths after each action (Ref §13.2). Change anything today that differs.
  - **Dead or unable sources:** a queued action whose source is dead, fled or unable to act is inert, with no use and no after-use effects (Ref §20).
  - **Dead targets:** a queued action whose committed *target* has died still resolves against that slot.
    - The dead hero takes nothing.
    - Cleave neighbours come from the start-of-turn line, dead neighbours included, which absorb nothing and block the reach.
    - The source's self effects happen, and the die counts as used (Ref §20).
    - Today `pruneDeadTargets` drops such actions. That changes here.
- **Stasis and items:** the item fold skips item effects on faces carrying stasis (D21).
- **UI (D17):**
  - computed pips on faces, with no keyword marker on the face (D23);
  - hover tooltips from `keywords.kdl`;
  - previews that recompute after every action;
  - minimal playback of the event log (hits and deaths in order).
- **Docs:** keep Q-deferred.md accurate.
- **Last task:** delete the dormant pipeline and the unused types (D18).
- **Limits:**
  - no dice-use history (pair-family, cantrip, double use: Q3);
  - no statuses or turn-scoped side changes (Q4);
  - net poison in projections is 0 until Q4;
  - ranged and other-source keywords stay deferred.
- **Decided:**
  - D8, D10, D11, D12, D15, D17, D18, D21, D22, D23.
  - The 32-keyword membership and the deletion as Q2's last task (the cut).
  - Deletion runs only after the engine works.
  - End round: the hand check of Q2's UI pieces → yes, Phase Q5, with Q3 (hand check of Q3's UI pieces), Q3 (multi-use die's uses left), Q4 (hand check of Q4's UI pieces), Q4 (status marker on the unit panel).
- **Proposed:**
  - snake_case data ids and the `keywords.kdl` text file;
  - load-time fit errors for authored content;
  - the metadata table in `entity`;
  - golden tests in `internal/resolve` for E1, E4, E7, E10, E11, E12, E14 and E17–E21 (E17's random picks with fixed rolls).
- **Depends on:** Q1
- **Waits on:** none
- **Issues:** none

### Q3: History and flee

- **Purpose**
  - **History:** the per-turn dice-use history (Ref §1.3).
    - It records every die use (hero, monster, cantrip, each multi-use use) with its pips at use, keywords and target.
    - Inert monster actions aren't recorded (Ref §20).
    - It is cleared only at turn start.
  - **Keywords:**
    - pair, trio, chain, inspired, focus, echo, copycat;
    - cantrip: fires on landing face-up during rolls and rerolls, with random legal targets from seeded rolls;
    - double use, quad use;
    - fierce: flee means removed, not killed (Ref §14). A fled monster's queued action is inert (Ref §20).
- **Limits:**
  - no statuses (Q4);
  - boned and shifter are deferred (D19, D20);
  - first, sixth, flurry, patient and the sequence keywords not on base sides stay deferred, although the history makes them cheap later.
- **Decided:**
  - Membership per the cut, minus boned and shifter (D19, D20).
  - Flee is not a kill (quirk Q6).
  - D22.
  - End round: the hand check of Q3's UI pieces → yes, Phase Q5, with Q3 (multi-use die's uses left), Q4 (hand check of Q4's UI pieces), Q4 (status marker on the unit panel).
  - End round: show a multi-use die's uses left → yes, Phase Q5, with the same items; the marker doesn't need to fit inside the die box (D23).
- **Proposed:**
  - history stored on `CombatModel`;
  - a die-use counter per unit for double and quad use;
  - golden tests for E2, E3, E15, and the fled-monster example in Ref §20.
- **Depends on:** Q2
- **Waits on:** none
- **Issues:** none

### Q4: Statuses and side overrides

- **Purpose:**
  - **Status stacks:**
    - poison and regen, permanent and netted at end-of-round upkeep, monsters then heroes, ignoring shields (Ref §12);
    - timed buffs: vulnerable, weaken, boost, smith, including the monster-to-hero first-tick skip and vulnerable's exception (quirk Q3);
    - perma boost;
    - petrify, with the fill order 1, 3, 5, 4, 6, 2, kept as an ordered list with empty surplus entries;
    - vitality, as empty max hp;
    - cleanse and self cleanse, with per-turn budgets; against petrify, the newest entries go first and surplus empties first (Ref §20).
  - **Turn-scoped side layers:** exert, duplicate, and inflict pain, inflict exert, inflict single use, inflict death.
    - An inflict is a one-turn debuff that adds its keyword to every side of the target. It doesn't apply the effect at once.
    - Same-kind inflicts don't stack, and one point of cleanse removes one.
    - **Expiry:** layers and debuffs expire at end-of-round upkeep ticks. A layer or debuff that a monster die places on a hero skips its first tick, so it's live through the hero's next turn (Ref §12, §20). Vulnerable is the exception (quirk Q3).
    - Self-exert also skips its first tick (Ref §20).
  - **Also:** plague; poison in the eliminate, heavy and deathwish projections.
  - **Order of round-end work:** poison and regen netting can kill at upkeep, so `handleRoundEnded` orders it as monster actions, then upkeep, then dead-unit removal.
- **Limits:** keywords that grant or read statuses but sit on no base side stay deferred (self poison, self vulnerable, wither, the other inflicts).
- **Decided:**
  - D10's quirks for these keywords.
  - Membership per the cut.
  - End round: the hand check of Q4's UI pieces → yes, Phase Q5, with Q3 (hand check of Q3's UI pieces), Q3 (multi-use die's uses left), Q4 (status marker on the unit panel).
  - End round: a status marker on the unit panel → yes, outside the die boxes so D23 holds, Phase Q5, with the same items.
- **Proposed:**
  - statuses stored on `CombatModel` keyed by unit id;
  - each turn-scoped layer and debuff records whether its first tick is skipped;
  - golden tests for E9 and the Ref §12 timing cases.
- **Depends on:** Q2
- **Waits on:** none
- **Issues:** none

### Q5: Board legibility

From the end round: Q2 (hand check of Q2's UI pieces), Q3 (hand check of Q3's UI pieces), Q3 (a multi-use die's uses left), Q4 (hand check of Q4's UI pieces), Q4 (a status marker on the unit panel).

- **Purpose:**
  - **Uses left:** show on the board how many uses a multi-use die has left. Today a double-use die looks unused after its first use: the panel keys only on `RolledDie.Fired`.
  - **Status marker:** show each unit's statuses on its combat panel, so that a poisoned hero's coming upkeep death is visible on the board. Today statuses show only in the hover sidebar and as floating texts.
  - **Hand check:** a hand check of `go run ./cmd/wulfaz`, run by the partner, of Q2's, Q3's and Q4's UI pieces and of the two markers. Q2's pieces: computed pips, keyword hover text, the incoming badge, staggered hits and death texts, in a fight with the Q2.10 content. Q3's pieces: cantrip playback; the fled unit's panel, its "flees" text and its exit at the action's end; the new keyword texts; copycat's copied keywords. Q4's pieces: status floating texts, the status log lines, the sidebar "Statuses:" line, the upkeep beat, exert's auto-locked blank die, petrified and duplicated faces in the dice net, and the sidebar and intents showing a new status before its action's impact plays. Fix what it finds.
- **Limits:** no game rules change. D23 holds: no marker inside a die box.
- **Decided:**
  - Show a multi-use die's uses left: yes (end round, raised by Q3).
  - A status marker on the unit panel, outside the die boxes: yes (end round, raised by Q4).
  - The hand check of Q2's, Q3's and Q4's UI pieces: yes, in this phase (end round).
  - Make the combat die boxes bigger, so that a keyword marker fits inside the box; place the boxes so that they overlap nothing (partner, at Q5's start). This lifts D23 and the Limits' "no marker inside a die box": a face's keywords show as a marker on the face. The hover sidebar keeps the full keyword texts.
  - Show a multi-use die's uses left: no, dropped (partner, at Q5's start, overriding the end round's yes): Slice & Dice shows no uses-left count: a multi-use die stays undimmed until its uses are spent, then dims, as ours does already (snd-oracle, at Q5's start).
- **Depends on:** none
- **Waits on:** none
- **Issues:** none

**Carried:** none
