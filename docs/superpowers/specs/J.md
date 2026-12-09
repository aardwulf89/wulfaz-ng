# J: Headless run simulator, shared action list, cheats

## Intent

Check a change in seconds with numbers and invariants, without playing the
game. The main user is Claude during rapid development; the partner uses it
too. The bot is a dev companion first (find crashes, softlocks, broken TEA
rules, unreachable content, regressions) and a balance tool second
(before/after deltas, not absolute skill-level win rates).

`Update` is pure, Cmds are thunks, and randomness comes from seeds, so the
bot is cheap. Don't trim scope on the belief that it's expensive.

The bot must not drift as the game grows. New capabilities and features will
be designed often. Drift protection is by construction first, with backstop
tests that fail when the bot stops reaching something the game can do. No
hashing or fingerprinting.

## Goals

- One list of legal player actions, `tea.Actions(m)`, used by both the app
  and the bot. The app cannot send a player input that isn't on it.
- A headless simulator (`cmd/sim`, package `internal/sim`) that plays seeded
  runs with a simple bot, checks invariants every step, and prints a report.
- A report Claude can read and diff: win rate by fight number and by
  encounter; pick rate and win rate per item and per role line/level;
  content and action kinds never seen; delta against a saved baseline.
- Easy to pilot: deterministic output from seed + flags, `-trace`,
  `-replay`/`-until`/`-dump`, `-json`, non-zero exit on any invariant
  violation, scenario setup from flags.
- Cheats as Msgs handled by `Update`, used by simulator scenarios and by
  in-game debug keys and overlay behind an environment variable.
- A short smoke run inside `go test` so every test run exercises full runs.
- Backstop tests that fail when coverage of Msgs, Model fields or Content
  collections regresses.

## Non-goals

- A strong or search-based bot that approximates a skilled player. The
  `Policy` seam allows one later.
- Absolute balance targets or automatic tuning.
- Save/resume, run history, stats across real play sessions.
- Changing gameplay, content or numbers, except the reroll-seed fix below.

## Anti-goals

- The bot holding its own list of input types, phase rules or Msg
  constructors. Any game knowledge in the bot beyond the score is drift.
- Drift detection by hashing or fingerprinting state, Msg sets or source.
- The app building player-input Msgs itself after this lands.
- Cheats reachable by the bot's normal play, or in the game without the
  environment variable.
- Testing states a player can't reach (partner's rule). A cheat is only a
  shortcut to a state normal play can reach: no HP above max, no items a
  reward screen couldn't offer, no skipped rewards. This binds the simulator,
  the report and the cheats, not unit tests: `guard_test.go` fixtures stay
  hand-built on purpose, to prove `Update` rejects bad input.
- Two code paths for one game rule (one in `app`, one in `tea`).

## Constraints

- The TEA rules and checklist in CLAUDE.md. New Msgs are past tense, live in
  `model`, are serializable.
- Every Msg a guard rejects gets a `guard_test.go` row;
  `scripts/guard-mutants` reports 0 survived.
- Layers: `internal/sim` is a new package. Add it to CLAUDE.md's Project
  Structure as **Layer 5: sim** (above `tea`). `cmd/sim` is unconstrained like
  `app`/`ui`.
- Ebitengine/Ebitenui calls for the debug overlay are checked against the
  module cache source.
- Templates stay KDL 1.0. The simulator loads `data/templates/` the same way
  the app does (share the loader, don't copy it).

## Approaches

How the bot knows what it can do (partner picked A):

- **A. One shared action list.** `tea.Actions(m)` lists every legal input;
  the app selects from it, and so does the bot. A missing action is missing
  for the player too, so it is noticed at once. Cost: refactor of app input
  handling (about 39 dispatch sites in `app.go` and `shot.go`). **Picked.**
- B. The bot keeps its own action generator, plus a test comparing it to
  what the app sends. Cheaper now; catches drift only after the fact and only
  on tested paths.
- C. The bot feeds synthetic key and mouse events into a headless app. Covers
  everything but is slow, tied to pixel layout, and hard to pilot.

Plan shape (partner decided): one spec, one plan. Order: action list
refactor first (game behaves as before), then the simulator, then cheats.

## Design

### Msg kinds (construction)

Every Msg declares exactly one kind. Proposed shape: the sealed `Msg`
interface gains a method such as `msgKind() Kind`, so a Msg without a kind
doesn't compile. Kinds:

- **Input**: a player decision (die select/activate, lock, reroll, undo,
  end turn and confirm/cancel, choice pick, item drag start/drop/cancel,
  pause/resume/menu/settings, abandon, title return, preview done, execution
  advance, round end click).
- **Timed**: produced by the clock (`PresentationFinished`, and any future
  animation-done Msg).
- **Result**: returned by a Cmd (`RerollRequested` results, `CombatStarted`,
  `RewardOptionsDrawn`, `AITargetsComputed`, `EffectsResolved`, ...).
- **Setup**: from the environment (`RunStarted` with seed and content).
- **Cheat**: debug only (below).
- **View**: affects only presentation state (`ItemDragMoved`). A test checks
  that a View Msg changes nothing but its view fields.

The builder assigns each of today's 42 Msgs a kind. `BatchedMsgs` is a
runtime container; give it whichever kind keeps the rules simplest and note
why.

### `tea.Actions` (construction)

- `tea.Actions(m Model) []Action`. `Action` is opaque: unexported fields,
  only `tea` creates it. It carries the Input Msg, a category, and a
  human-readable label for traces (e.g. `activate player_1→enemy_2`).
- Categories, set by `tea` where the action is listed: **Play** (affects the
  run) and **Meta** (pause, settings, abandon, title return). The bot skips
  Meta except in chaos mode.
- The runtime accepts player input only as an `Action`
  (e.g. `Runtime.Do(Action)`). Input Msgs never go through a path that takes
  a raw Msg from `app`.
- Clock: `tea.Due(m, now) []Msg` returns Timed Msgs due at `now`;
  `tea.NextDeadline(m) (int64, bool)` returns the next one. The app's frame
  loop calls `Due`; the simulator advances a fake clock to `NextDeadline`.
  These replace `PresentationDone` and any app-side timing logic.
- Every player action that carries a timestamp gets it from the runtime's
  clock (real in the app, fake in the simulator), not from the caller.
- Item drags: `Actions` lists drag start (per bag item and slot item),
  drop (per valid target while a drag is active) and cancel.
  `ItemDragMoved` is View, sent by the app directly.
- Parameterised actions enumerate all legal parameters (every target, every
  slot). Action counts are small enough that this is cheap.

### App input refactor

- Each key and click handler maps to a predicate over `Actions(m)` and
  dispatches the match through the runtime, or does nothing. Logic now in
  `app` that decides game rules (e.g. computing `UsableDiceCount` for
  `EndTurnRequested`, building the reroll Cmd, `AllPlayerDiceLocked` checks)
  moves into `tea`.
- Reroll moves into `Update`: a reroll Input returns the reroll Cmd.
- **Settings save leaves `Update`** (Claude's call): today
  `SettingValueCycled` returns `tea.SaveSettings`, a Cmd that writes
  `settings.kdl`. The simulator can't tell that Cmd apart, so chaos mode and
  the smoke run would overwrite real files. `Update` stops returning it; the
  app's `reconcileSettings`, which already spots settings changes, writes the
  file. No Cmd does file IO after this.
- **Reroll seed fix:** the reroll seed today is `FightSeed + round*100`,
  constant within a round, so a second reroll with the same dice unlocked
  repeats the first. Seed it by rerolls used as well. (Claude's call, not
  objected to.)
- `shot.go` (screenshot hook) goes through `Actions` too; its direct
  `CombatEnded` shortcut becomes a cheat.
- The game must play exactly as before (except the reroll seed). Existing
  app and tea tests keep passing.

### Simulator (`internal/sim`, `cmd/sim`)

- Drives the real `tea` runtime headless: loads content with the shared
  loader, `RunStarted` with the seed and `tea.StartingRoster`, then loops:
  deliver Timed Msgs via `NextDeadline`/`Due`; if the run ended, stop; else
  pick an action from `Actions` and `Do` it.
- **Clock** (Claude's call): by default the bot advances the fake clock
  through every pending deadline before it acts, like a player who waits for
  animations. With the random move (and in chaos mode) it may instead act
  with deadlines still pending, so mid-animation inputs and the
  `CombatEndPending` freeze get exercised. Both choices come from the bot's
  seed, so runs stay deterministic.
- **Policy** interface; default bot:
  - For each Play action, run `Update` on the model (pure, cheap; execute
    returned Cmds to settle) and score the result. Score reads only model
    state: HP on each side, enemies alive, fight progress, run result, items
    held/equipped, level.
  - Seeded chance (default ~10%, flag) of a uniformly random Play action;
    chaos mode includes Meta.
  - Never move to a model state already visited in the current fight
    (compare by deep equality), so it can't loop on select/deselect or
    lock/undo.
  - Bot randomness comes from its own seed derived from the run seed; game
    randomness is untouched by the bot.
- **Invariants**, checked after every step, reading only `Model`:
  - `json.Marshal` then `Unmarshal` round-trips to an equal model.
  - `Update` called twice on the same model and Msg gives equal results.
  - The input model is unchanged after `Update` (deep copy before, compare).
  - HP within [0, max] for every unit.
  - At `TitleReturned`/fresh, nothing from the run remains (same rule as H).
  - Stuck: no Actions, no deadline, and run not ended. Also a step cap per
    run.
  - Same seed run twice gives an identical action log (checked in the
    `go test` smoke and with a flag in the CLI).
  - A violation prints seed, step, the action, and the replay command.
- **Report**, all rows keyed by IDs from `Content`, so new content appears
  without code changes:
  - "Win rate" is per fight unless it says run (Claude's call: the bot is
    weak, so run win rate alone would sit near 0% and show no deltas).
    "Held" means held or equipped when the fight starts.
  - runs, seeds, violations, wall time; run win rate; mean furthest fight
  - death distribution by fight number; win rate per encounter (seen, win%)
  - per item: offered, picked, pick rate, win rate when held
  - per role line and level: reached, win rate
  - never seen: encounters, items, levels; action kinds never taken
  - score warning: Model fields that changed during runs but that the score
    never reads
  - text output by default (compact, stable order), `-json` for machines
- **Baseline**: `-save-baseline PATH` writes the JSON report;
  `-baseline PATH` adds deltas with ▲/▼ marks past a threshold.
- **Piloting flags** (names are the builder's call): runs, start seed,
  policy/random rate/chaos, `-trace` (action log), `-replay SEED`,
  `-until STEP`, `-dump` (model at that step), `-json`, baseline flags,
  generic `-cheat name=args` (repeatable) for scenario setup, exit code 1 on
  any violation.
- **Smoke in `go test`**: a small number of seeded runs (fast, under a few
  seconds) with all invariants, plus the coverage backstops below.

### Cheats

- Cheat Msgs in `model`, kind Cheat, handled by `Update`:
  - `FightWon`: wins the current fight as if the last enemy died (same
    `CombatEnded` path, rewards drawn as usual). It also replaces the
    screenshot hook's direct `CombatEnded` shortcut.
  - `HealthSet{UnitID, HP}`: clamped to [0, max]; 0 only where a unit can
    die (not commanders).
  - `ItemGranted{ItemID}`: only items a reward screen can offer.
  Guards and guard-test rows as for any Msg.
- **Jump to fight N** (partner picked: win your way there): not a Msg of its
  own. It is `FightWon` repeated, with each reward screen picked as usual (by
  the policy in the simulator, by the player in the game), until fight N's
  card is up. The party has realistic strength and the encounters are the
  ones that seed really draws. Rejected: a bare jump (party stuck at fight-1
  strength) and granting skipped rewards by a fixed rule (a second set of
  reward rules that can drift).
- `tea.Cheats` is the one registry: name, argument parsing, and Msg
  construction. The simulator's `-cheat` flag and the in-game debug keys
  both read it. Cheats are never in `Actions`.
- In the game, enabled only when an environment variable is set (e.g.
  `WULFAZ_DEBUG=1`): debug keys plus a small overlay listing the cheats and
  their keys. Layout and widget are the builder's call, checked against the
  Ebitenui source.
- Arguments in the game (Claude's call, no text entry): `HealthSet` acts on
  the hovered unit with presets (1 HP, full HP); `ItemGranted` cycles
  through item IDs in the overlay and grants the shown one; `FightWon` by key
  (the jump is that key pressed repeatedly). The registry's argument parsing serves the `-cheat` flag only.

### Backstop tests (fail when coverage regresses)

Each has an allowlist; every entry gives a reason, as in
`scripts/guard-mutants`.

1. **No app-built inputs**: a source test (go/ast or go/types) fails if
   `internal/app` constructs any Msg of kind Input or Cheat outside the
   debug path.
2. **Msg coverage**: enumerate every Msg type in `model` with go/types (or
   the kind declarations); fail if the smoke runs never deliver one.
3. **Model field coverage**: walk `tea.Model` fields with reflection; fail
   if the smoke runs never change one.
4. **Content coverage**: walk `template.Content` collections with
   reflection; fail if the report has no section for one.
5. **Live actions**: every action `Actions` returns changes the model when
   done (the mirror of `guard_test`).
6. **View purity**: each View Msg changes only its view fields.

## What could go wrong, and what catches it

| Future change | Caught by |
|---|---|
| New key/click sends a Msg directly | Opaque `Action`; backstop 1 |
| New screen or phase | Shared `Actions` (player can't use it either); stuck invariant |
| New timed step | `tea.Due`/`NextDeadline` are the only source |
| New Msg never reached | Kind required to compile; backstop 2 |
| New state never changes | Backstop 3 |
| New content kind | Backstop 4; report keyed by `Content` |
| Listed action does nothing | Backstop 5 |
| Non-determinism in `Update` or a Cmd | Twice-equal invariant; identical action log per seed |
| New meta action skews stats | Category set in `tea` |
| Bot loops | Visited-state rule; step cap |
| New cheat | `tea.Cheats` registry shared by keys and flag |
| Cheat creates an unreachable state | Reachability rule; cheats clamp to reachable values |

Remaining weak spot, accepted: the score can ignore a new mechanic, so the
bot plays it worse. Coverage still holds (random moves, backstop 3), and the
report's score warning flags it.

## Left to the builder

- Exact names of types, methods and flags.
- How kinds are declared (method returning a constant, or marker methods),
  as long as a Msg without one doesn't compile.
- Score weights, default random rate, step cap, smoke run count, delta
  threshold.
- The reroll seed formula, as long as successive rerolls in a round differ
  and it stays deterministic.
- Debug key bindings and overlay layout.
