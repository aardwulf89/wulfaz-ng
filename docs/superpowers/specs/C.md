# C: Action Bump, Pacing, and Impact Sound

## Intent

Make combat readable as a sequence of actions. Today a player click applies its
effects in the same frame, and one execution click resolves every enemy at once:
HP, deaths, floating text, and the log all change in a single instant.

From now on, when a unit acts on another, its card **bumps** a few pixels toward
the enemy side and returns. The effects (HP change, floating text, log entry,
sound) land at the bump's peak. Actions play one after another with a short gap.
Clicks are never blocked: if the player acts faster than the animations, the
actions still resolve immediately in game logic, and their presentation queues.

## Goals

- Every action bumps its acting unit: player units move **up**, enemy units move
  **down**. The direction depends only on the side, including shield and heal on allies.
- Effects become visible at the bump's peak: the shown HP/shields, greyed-out
  death, floating text, combat log entry, and an impact sound.
- Actions are spaced by a gap. The enemy turn plays out unit by unit after the
  execution click.
- Player input is never throttled. Presentation queues behind it.
- The game moves on only after the queue has finished playing: the combat end
  screen and the round-end "Click to continue" wait for it.
- Sound plumbing is built and tested, but the asset is a stub (nil) until the
  user supplies it.

## Non-goals

- No volume or mute setting (Q8).
- No change to arrow drawing or floating-text anchoring during a bump (Q5).
- No reroll or roll animation, and no change to the spec B dice lock tween.
- No change to game rules or to how results are computed, except fixing the
  two undo bugs that already exist (see Undo, Q10).

## Anti-goals

- Game logic must never wait on animation. Click validation, damage math,
  shield absorption, and death checks stay instant and are always computed
  against the true state (Q1).
- No per-frame Msgs. Time reaches Update only as timestamps on Msgs that already
  exist, plus the one gate Msg (Q1).
- No hidden view state may decide when the game moves on (Q1).

## Constraints

- TEA rules in `CLAUDE.md`: the Model is a value type, serializable, with no
  pointers. Msgs are past tense and serializable. Update is pure. Collections are
  cloned before they are modified. Layer rules apply: new model types go in
  `internal/model`, and Update logic goes in `internal/tea`.
- Ebitengine calls are checked against the module source at
  `$(go env GOMODCACHE)/github.com/hajimehoshi/ebiten/v2@v2.9.8/` (Q11; `CLAUDE.md`
  Reference Docs). Audio: `audio/` (`NewContext`, `NewPlayerFromBytes`, `Play`,
  `SetVolume`; `wav`/`vorbis`/`mp3` decoders). This applies to renderer changes too.
- `app.dispatch` runs each Cmd inline in the same frame (`internal/app/app.go:624`),
  so a Cmd cannot "wait". All delay is expressed as data.

## Current state (facts the design builds on)

- Player activation: `DiceActivated` → `ApplyCompatibleDiceEffects` (Cmd) →
  `UnitDiceEffectsApplied`, all in one dispatch. The handler
  (`internal/tea/model.go:883`) updates HP, appends `FloatingText` with
  `StartedAt: msg.Timestamp`, appends to the log, prunes dead targets, checks
  combat end (`applyCombatEnd` → `CombatEnded`), and either chains the next enemy
  (`advanceEnemyExecution`) or auto-sends `PlayerCommandDone`.
- Execution: `ExecutionAdvanceClicked{Timestamp}` → `advanceEnemyExecution`
  chains `ApplyEnemyUnitEffects` for every enemy synchronously, then sets
  `DicePhaseRoundEnd`. One enemy's `UnitDiceEffectsApplied` can hold both damage
  results (on a player unit) and shield/heal results (on an ally).
- Round end: the hint reads "Click to continue..." (`app.go:205`), and
  `RoundEndClicked` → `ExecutionComplete` → `RoundEnded` removes dead units and
  starts the next round.
- Dead units stay on the board, greyed out with a red X (`ui/renderer/ebiten.go:562-586`),
  until `handleRoundEnded`.
- `FloatingText` is the precedent: `StartedAt` comes from a Msg timestamp, and
  `drawFloatingTexts` computes `elapsed = now - StartedAt` and **already skips
  `elapsed < 0`** (`ebiten.go:761-767`). A future `StartedAt` therefore hides
  the text until that moment, with no renderer change.
- Unit positions are recomputed on each call by walking the units and adding up
  widths in `drawUnitsOnBoard`, `getUnitCenter`, and `getUnitBounds`. Command
  units are drawn separately (`drawCommandUnit`, `ebiten.go:385`; player command
  dice at `ebiten.go:541`). `drawUnitDice` takes the spec B `out` value and
  returns hit regions from where the dice are drawn.
- Undo snapshots include `FloatingTexts` and `Log` (`model.go:358-372`, restored at `:1248`).
  Two existing bugs: `UndoSnapshot` holds `PlayerUnits` but never `EnemyUnits`
  (`internal/model/combat.go:41-51`), so an undone attack leaves the enemy
  damaged or dead. And undo goes back **two** actions at a time: `DiceActivated`
  pushes the state from before the action (`model.go:816`), and undo pops it and
  then restores the snapshot below (`:1237-1239`). The first undo after phase
  entry looks correct only because the stack's base snapshot equals the state
  before the first action.
- The stats panel (`internal/app/stats.go:32`) shows the hovered unit's HP and
  shields from the model.
- Fonts are embedded with `//go:embed` (`ui/renderer/font.go:13`).
- Pause: `PlayerPaused` sets `CombatPaused`. Rendering continues under the overlay.

## Design

### Three layers

| Layer | Where | What |
|---|---|---|
| Logic | Model, instant (unchanged) | HP, shields, deaths, fired dice, click validation, damage math |
| Schedule | Model, plain data | One entry per action: when it plays, and what it shows |
| Interpolation and output | View/app, pure from (model, now) | Bump offset, shown HP/shields/death, floating text, visible log, impact sound |

### Schedule (model)

A serializable schedule lives in `CombatModel`. Each entry records one action:

- a sequence number (increases monotonically within a fight)
- source unit ID (gives the side, and so the direction)
- `PlayAt` (Unix ns)
- per affected target: HP and shields **before** and **after** the action

`UnitDiceEffectsApplied` (already carries `Timestamp`) adds one entry, in the
same Update that applies the logic:

```
PlayAt = max(msg.Timestamp, previousEntryEnd + ActionGap)
previousEntryEnd = previous.PlayAt + BumpOutDuration + BumpBackDuration
Impact = PlayAt + BumpOutDuration      // derived, never its own constant (Q6)
```

The schedule's end (`last.PlayAt + BumpOut + BumpBack`, plus the gap if the
builder judges it right) is `PresentationEndsAt`, stored or derived.

Effects keyed to impact time:

- **Floating text:** created exactly as today, but with `StartedAt = Impact`.
  The existing `elapsed < 0` skip hides it until then.
- **Log entries:** carry their impact timestamp. `Combat.Log` remains the full
  record, and the UI shows only entries whose timestamp is ≤ now (Q4).

### Gate (model)

New Msg `PresentationFinished{Timestamp int64}`. The app sends it when
`now >= PresentationEndsAt` while a gate is waiting.

These actions are held until it arrives:

- **Combat end.** If `UnitDiceEffectsApplied` finds a victor while
  presentation is still pending, Update records that combat end is pending
  instead of calling `applyCombatEnd` right away. `PresentationFinished`
  completes it.
- **Logic freeze while combat end is pending (Q9).** Once a victor is
  decided, game logic stops. Every game input is ignored: die select and
  activate, lock toggles, reroll, undo, unlock-all, end turn and its
  confirmation, the execution click, and the round-end click. All chaining stops:
  the automatic `PlayerCommandDone` does not fire, and `advanceEnemyExecution`
  does not continue. Hover, the stats panel, pause, and the presentation
  itself keep working. This keeps today's rule that nothing happens after the
  killing blow.
- **Round-end continue.** While presentation is pending in `DicePhaseRoundEnd`,
  the "Click to continue..." hint is hidden and `RoundEndClicked` is ignored.

Not gated: entering `DicePhaseExecution` and the execution click. An execution
click during player animations just schedules enemy actions behind them through
the `max(...)` rule (Q2).

`PresentationFinished` is ignored (or not sent) while `CombatPaused`, so combat
cannot end under the pause overlay. Animations keep running on wall-clock time
during pause. *(Designer's call.)*

### Interpolation (view)

The renderer receives `now` once per frame (as `DiceTweener.Frame` does) and
derives everything from (model, now):

- **Bump offset** for a unit = the sum over its entries where
  `PlayAt <= now < PlayAt + BumpOut + BumpBack`: out phase
  `easeOutCubic` from 0 → `BumpDistance`, back phase `easeInOut` from
  `BumpDistance` → 0. The sign follows the side: player = −Y (up), enemy = +Y (down).
- **What moves (Q5):** the card, its dice, and the dice hit regions, for board
  units and command units. Arrows (`getUnitCenter`) and floating text
  (`getUnitBounds`) use rest positions.
- **Shown HP/shields:** for each unit, if any entry targeting it has
  `Impact > now`, show the HP-before value of the earliest such entry, otherwise
  model HP. Greyed-out death and the red X follow the shown HP. The **stats
  panel** uses the same shown values. *(Designer's call: otherwise hover
  reveals results early.)*
- **Visible log:** entries with timestamp ≤ now.

### Sound (app + `ui/audio`)

- New package `ui/audio` (`ui` is unconstrained). It holds a single
  `audio.Context` and plays the impact sound at a constant volume `ImpactVolume`
  (Q8). Each play uses a fresh player, so impacts can overlap. *(Designer's call.)*
- The asset is embedded (Q7). Until the asset arrives:
  ```go
  // TODO(asset): add `//go:embed sounds/impact.<ext>` above this line.
  var impactSound []byte
  ```
  A nil or empty `impactSound` means play nothing, with no error. The decoder
  is chosen by file extension when the asset lands (wav/ogg/mp3 are all
  available in v2.9.8).
- **Trigger (Q3):** each frame, the app plays one sound per schedule entry
  whose `Impact <= now` and whose sequence number is greater than the last one
  played. The app keeps only that last-played sequence number, which resets
  per fight. This view-side state is cosmetic and never feeds into logic. An
  entry removed by undo before its impact never plays.
- Every action plays the sound, including all-blank results. *(Designer's call.)*

### Undo

**Fix first (Q10), as the plan's first task, each with its own tests:**

1. Snapshots also capture `EnemyUnits`, and undo restores them. An undone
   attack restores enemy HP and shields, including a kill.
2. Undo restores exactly the state from before the **last** action: one undo
   reverses one action. Amended 2026-12-13: nothing is selected after an
   undo, neither the undone unit or spell nor one selected since (Slice &
   Dice clears the selection on undo).

**Then:** undo snapshots also capture the schedule (and the log timestamps),
as `FloatingTexts` are captured today. Undoing an action that has not played
yet removes it from the queue, and its sound never fires. Undoing an action that
has already played restores state instantly, with no reverse animation. The
sequence counter must keep increasing across undo (it is never restored to
a lower value), so the app's last-played sound sequence stays valid. Undo
is unreachable once combat end is pending (Q9), so an undone killing blow
cannot occur.

### Timing constants (Q6)

Named constants, tuned by playing:

| Constant | Start value |
|---|---|
| `BumpDistance` | 10 px |
| `BumpOutDuration` | 90 ms, ease-out cubic |
| `BumpBackDuration` | 120 ms, ease-in-out |
| `ActionGap` | 150 ms after each return |
| `ImpactVolume` | builder's pick, tuned by ear |

Impact is always `PlayAt + BumpOutDuration`.

## Decisions

| # | Decision | Rejected | Why |
|---|---|---|---|
| Q1 | Logic stays instant. The model holds the action schedule as data (the `FloatingText.StartedAt` pattern). The view interpolates from (model, now). One `PresentationFinished` Msg gates the phase changes the player sees. | **A** view-side presenter with delayed state; **B** model applies effects at impact; **C** model steps animation through per-frame tick Msgs | A: hidden view state would decide when the game moves on, and `fmt.Printf("%+v", state)` would no longer match the screen. B: results computed against stale state (shield math), or clicks accepted against units about to die. C: a Msg per frame clutters tests and replays and gains nothing over D. Test: animation that holds up game flow is model data; pure cosmetics may stay in the view. **Changes spec B's precedent** (view-side diffing) for anything that gates game flow; cosmetic tweens may still be view-side. |
| Q2 | Execution still starts with a click; enemy actions then play automatically, spaced by the gap. | Auto-start execution | The player keeps a beat to read the enemy preview arrows. |
| Q3 | The app fires the impact sound by watching impact times pass, remembering the last sequence number played. | `ActionImpacted` Msg + `PlaySound` Cmd | That brings back one Msg per impact and routes the stub through the Cmd layer. **Stated exception to P3:** output whose timing never feeds back into logic (drawing, sound) is computed view-side from (model, now). |
| Q4 | Log entries carry the impact timestamp. The UI shows only those that have passed. | Instant log | One execution click would reveal the whole enemy turn, deaths included, before any animation. |
| Q5 | Card, dice, and hit regions move with the bump. Arrows and floating text stay at rest. | Moving arrows too | Arrow wobble during busy turns, plus threading the offset into `getUnitCenter`. |
| Q6 | 10px, 90ms out (ease-out), 120ms back (ease-in-out), 150ms gap, all named constants. Impact is **derived** as `PlayAt + BumpOutDuration`. | Impact after the return | Impact at the peak reads as contact and is faster. Deriving it means retuning never needs a second edit. |
| Q7 | Asset embedded with `//go:embed`. Nil stub behind one marked line. Tested with a generated tone. | Load from `data/sounds/` at runtime | Matches the fonts and the single binary; a wrong path fails at build time. |
| Q8 | Volume is a single constant. | Settings option | Out of scope for one sound tuned by ear. |
| Q9 | Once a victor is decided, game logic freezes until the combat end lands: all game inputs are ignored, and all chaining stops. Hover and pause still work. | Stop chaining but still accept inputs | "Clicks are never blocked" was about pacing. With a winner decided there is nothing left to click toward, and the freeze keeps today's rule that nothing follows the killing blow. |
| Q10 | Fix the two existing undo bugs (enemy units not snapshotted; undo going back two actions) as the plan's first task. | Leave them | The schedule makes them visible: undone damage that shows up without a bump, and the wrong entries dropped. |
| Q11 | The Go module cache source at the versions pinned in `go.mod` is the reference for Ebitengine/Ebitenui, for renderer and audio alike. `CLAUDE.md` Reference Docs updated to say so. | Restoring `docs/ref/` | `docs/ref/` was never tracked and exists nowhere on disk; the module source is exactly the code being linked. |

## Designer's calls (made during brainstorming, user didn't object)

- One bump per `UnitDiceEffectsApplied`: one player click (even when several
  dice fire together), or one enemy unit's turn (damage and ally effects land at
  the same impact).
- All-blank actions still bump and play the sound.
- Each impact uses a fresh audio player, so overlapping sounds are allowed.
- The audio code lives in `ui/audio`.
- Shown HP drives greyed-out death and the stats panel.
- Pause doesn't freeze animations. `PresentationFinished` is held while paused.

## Open

1. Timing constants and `ImpactVolume`: settled by playing.
2. Asset format: settled when the file arrives.

## Left to the builder

- The exact field names and types of the schedule entry, and where the log
  timestamps live (parallel slice vs. struct entries; mind every `Log` reader,
  the undo snapshot, and the tests).
- Whether `PresentationEndsAt` is stored or derived, and whether the trailing
  gap counts toward it.
- Pruning played entries (for example on Msgs that already carry timestamps,
  and on `RoundStarted`/new fight).
- How the app detects "a gate is waiting" and sends `PresentationFinished`
  once per wait.
- How `now` reaches the renderer and the stats panel (one value per frame).
- Tests:
  - `PlayAt` slotting: an idle start, back-to-back actions, a click during a
    running queue, and the enemy chain.
  - Gate: combat end is held, then completed; round-end click ignored, then accepted.
  - Bump offset at t=0, peak, mid-return, and end.
  - Shown HP before and after impact, with multiple queued hits on one target.
  - Undo drops unplayed entries.
  - Undo fixes: an undone attack restores enemy HP/shields (including a kill),
    and N undos reverse exactly N actions.
  - Logic freeze: with combat end pending, each game input is a no-op and no
    chaining Cmd is returned.
  - The sound trigger fires once per entry, never for undone entries, and a nil
    asset is silent.
  - `json.Marshal(model)` still works.
