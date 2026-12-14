# R: Undo and right-click parity with Slice & Dice

## Intent

Undo and die input should work the way they do in Slice & Dice 3.3.14.
The user compared ours with the oracle's map of Slice & Dice's undo
system and die input, and chose to close four gaps. Same-session work
before this spec already made undo leave nothing selected (spec C,
amended) and a resumed fight open with the menu closed (spec P, amended).

Where this doc says "Decided", the user decided it. "Builder's call"
marks the author's proposals, which the builder may depart from, logging
the ruling.

## What Slice & Dice does (oracle, 3.3.14)

- One undo press undoes the last action and drops any selection. With
  nothing to undo it drops the selection and, with rerolls left, goes
  back to rolling in the same press; with none left it does nothing
  (an error sound, not in scope here).
- Undo works under the "end turn?" prompt. Every undo press closes the
  prompt itself, without answering it: after undoing an action, before
  going back to rolling, and even when there is nothing to undo and no
  reroll left (then it plays the error sound and stays in dice use).
- Right-click (or tap-and-hold) only shows info: it opens or closes the
  unit's info panel, dropping any selection first. It never locks,
  unlocks or uses a die.
- Once dice use begins, nothing unlocks a single die or returns to
  rolling except the undo fallback with nothing left to undo. That
  fallback unlocks every die except sticky ones, keeps their faces, and
  spends no reroll.

## Decided

1. **One press.** Backspace and Z undo when there is something to undo;
   the undo drops any selection. With nothing to undo and rerolls left,
   they go back to rolling (`UnlockAllDiceRequested`, which already
   drops any selection). With neither, they only drop the selection.
2. **Undo under the end-turn prompt.** Backspace and Z act under the
   prompt exactly as above, and the prompt always closes, even when the
   press does nothing else (nothing to undo, no reroll left).
3. **Back to rolling matches.** It needs no change of its own once item 4
   lands: with nothing to undo, no die has been used this turn.
4. **Right-click never unlocks.** The single-die unlock in dice use goes,
   and `model.DieUnlocked` is deleted. Right-click with nothing selected
   falls through to the existing die-panel toggle (`unitClick` →
   `toggleDie`, `internal/app/panels.go`), for heroes and monsters
   alike, as today. Right-click with a selection still drops it.

## Approaches

- **A (chosen): delete `DieUnlocked`.** Right-click loses its unlock
  branch; the Msg, its handler, its undo-log entry, its `candidates`
  action and its app case go. `SaveVersion` goes to 7: an older save's
  undo log may hold a `DieUnlocked` entry, and replaying an unknown entry
  type panics.
- B: keep `DieUnlocked` and refuse it in dice use. Rejected: dice use is
  the only phase it was ever accepted in, so it would be a dead Msg the
  sim still lists, and spec P rules out compatibility code.
- C: under the prompt, send `EndTurnCanceled` then `UndoRequested`.
  Rejected: two actions and two autosaves for one press, with an
  in-between state in the log.

## Design

- `internal/app/keys.go` `backspaceAction`: order becomes undo (depth >
  0), else `UnlockAllDiceRequested` (rerolls > 0), else the deselect.
  The all-dice-locked condition stays.
- `internal/tea/model.go` `blockedByEndTurnPrompt`: also passes
  `UndoRequested` and `UnlockAllDiceRequested`.
  `handleUnlockAllDiceRequested` clears `EndTurnConfirmPending`. Undo
  needs no change: `EndTurnRequested` is logged after the last undoable
  action, so the replay stops before it.
- `internal/app/app.go` prompt branch (Y/N today): Backspace and Z close
  the panels and run the same `backspaceAction`; when it has nothing to
  send, they send `EndTurnCanceled`, so one press is one action and the
  prompt still closes.
- `internal/app/app.go` `rightClickAction`: drop the unlock branch; it
  returns only the deselects. Drop the `DieUnlocked` case in
  `pollCombatInput`.
- `internal/model/msg.go`, `internal/tea/model.go`, `undo.go`,
  `actions.go`: delete `DieUnlocked` and every use. `save.go`:
  `SaveVersion` 7, with its history line.
- Specs F and P: replace right-click-to-unlock and the prompt's Y/N-only
  input with this behaviour. The sidebar hint for Backspace/Z keeps its
  wording unless it names the deselect-first order (builder's call).

## Builder's calls

- `handleUnlockAllDiceRequested`'s skip of activated and partly used
  dice stays: no longer reachable in play, but harmless and covered.

## Acceptance

- A selected die or spell plus an undoable action: one Backspace (or Z)
  press undoes it and nothing is selected.
- A selection, nothing to undo, rerolls left: one press returns to
  rolling with every non-sticky die unlocked and nothing selected.
- The end-turn prompt up after a die use: one press undoes the use and
  the prompt is gone; with no die used, one press returns to rolling and
  the prompt is gone; with no die used and no reroll left, one press
  closes the prompt and the turn goes on. Y and N still answer it.
- Right-click on a locked, unused hero die in dice use, nothing
  selected, opens or closes its die panel and unlocks nothing.
- `DieUnlocked` no longer exists (`grep -rn DieUnlocked` over `*.go`
  finds none); `SaveVersion` is 7.
- Guard rows in `internal/tea/guard_test.go` cover the prompt guard's
  new pass-through; `go test ./...` and `golangci-lint run ./...` pass.

## Non-goals

- An undo button, long-press, undo or error sounds, undo statistics,
  tutorial quests, chat bubbles (the oracle map's items 4–8).
- Any change to left-click, lock toggling in rolling, or monster input.
