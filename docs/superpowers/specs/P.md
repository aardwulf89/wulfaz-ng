# P: Hero click input and panel lifecycle

## Intent

Clicking a hero used to lock or unlock its die. Since spec M added light
panels, clicking a hero at the start of a round opens its die panel
instead, and the lock seems broken. In Slice & Dice, a tap on a hero
does one thing that depends on context: it locks while rolling, uses or
targets with a die, and opens info only where nothing else applies.

The user compared our input flow and panel lifecycle with Slice & Dice
3.3.14 (desktop default: mouse, smartphone controls off) and settled
what to change over two rounds of questions. Where this doc says
"Decided", the user decided it. Where it says "Proposed" or "builder's
call", the author worked it out and the builder may depart from it,
logging the ruling.

### Root cause

Every round opens in `DicePhasePreview` (`handleRoundStarted`,
`internal/tea/model.go:649`). The light-panel router runs before the
preview branch (`pollCombatInput`, `internal/app/app.go:560`). For a hero
clicked outside player command, `unitClick` (`internal/app/panels.go:103`)
toggles its die panel and takes the click (spec M D2), so `PreviewDone`
is never sent. No key closes a panel, and `lightPanels.prune`
(`panels.go:256`) closes them only on a new fight, a new selection, a
hero becoming fully activated, a unit dying, or the fight resolving. So
a panel opened in preview, or in dice use before going back to rolling,
stays open into the lock phase, where the next hero click only closes it
(`panels.go:120-123`).

### How the reference closes panels

In Slice & Dice, a popup closes because of what the player did, not
because the phase changed: confirming the roll, ending the turn, the
reroll button, undo, using a die, a background tap, Escape, or victory.
A phase change that happens by itself closes nothing. Keys and buttons
close popups and then act; a tap on a unit while a popup is open in the
rolling phase only closes it. Number keys behave exactly like a tap on
that hero.

## Goals

- The first hero click of a round locks that hero, and so does every
  hero click in the lock phase that is not dismissing a panel.
- Panels close when the player does something that acts, as in Slice &
  Dice, plus at the start of each round.
- Escape closes what is open before it pauses.
- Z is a second undo key.
- Clicks act on release, over the same thing that was pressed, across the
  whole app.

## Non-goals

Kept as they are today:

- Right-click keeps spec F's meanings: deselect with a selection; unlock
  a hero in dice use with rerolls left (spec M D3). It gains opening the
  unit's die panel when it deselects (see Decided).
  *Amended 2026-12-13 (spec R): right-click no longer unlocks; with no
  selection it opens the unit's die panel.*
- With a die selected, clicking a friendly hero still switches the
  selection, aids, or deselects (spec M D4).
- An empty-board click still keeps a selection whose dice are not all
  fired (spec F).
- The end-turn confirm keeps blocking input as it does today. Only Y
  and N gain closing panels.
  *Amended 2026-12-13 (spec R): the confirm's keys are Enter (or numpad
  Enter) for yes and Backspace for no; Y and N do nothing. Z also acts
  under it: undo, else back to rolling, else close the confirm.*

Out of scope:

- Reason messages and error sounds for refused actions (needs an
  in-combat message display and a sound asset; a later spec).
- Target highlights and an explanation popup on selecting (spec M D5,
  D6), monster passives, lock refusals (auto-lock, stun), gating locks on
  the roll animation, table dice and double-click scatter, Q to I ability
  keys, an on-screen undo button, long-press.
- A non-blocking end-turn confirm (the reference's confirm is a light
  popup that unit taps, Backspace and Z close).
- Arrow pins of open panels being dropped when a Tab or button hold ends
  or a new round starts (spec M's intent display, not input).

## Anti-goals

- Any change to the Model, Msgs or Update. This is app-layer input
  routing and view state; every action already exists.
- A click that does two different things depending on how long the
  button was held.
- Calling a behaviour a quirk. Each rule here is either intended or a bug
  to fix.

## Constraints

- Project CLAUDE.md: TEA rules, layer rules, Ebitengine calls verified
  against the module cache (`hajimehoshi/ebiten/v2@v2.10.6`).
- Actions reach the runtime through `App.do` → `Runtime.DoKey`
  (`internal/tea/runtime.go:52`). It is synchronous, runs the whole Cmd
  chain, dispatches a key only if `Actions` lists it in the current
  Model, and returns whether it did. Two `a.do` calls in one frame run in
  order; the second is a no-op if the first moved the Model somewhere it
  is not listed.
- Each frame, `pollInput` runs before `syncIntent`, which runs
  `panels.prune` (`app.go:120-161`, `1038-1049`). Hit regions come from
  the previous frame's Draw.
- `inpututil.IsMouseButtonJustReleased` exists at v2.10.6
  (`inpututil/inpututil.go:225`).

## Approaches (for the release-based click)

- **A. One click tracker for the whole app (chosen).** On press, the app
  records the button and the identity of what is under the cursor; on
  release over the same identity, one click fires. Every click consumer
  reads it. One "same target" rule; panels that move between press and
  release still match by identity. Cost: all consumers and the fake-input
  tests change together.
- **B. Convert each call site separately.** Shippable piecemeal, but the
  same-target rule is written five times and can drift, against the
  user's reason for applying it app-wide.
- **C. Rebuild board regions as Ebitenui buttons** (which fire on
  release). The board is not drawn with Ebitenui; this is a renderer
  rewrite. Rejected as far too big.

The user picked A.

## Decided

### Hero clicks

- In preview, a hero left-click ends preview and toggles that hero's lock
  in the same click. A monster click in preview still opens its
  explanation. Right-click still gives a hero's die panel in preview.
  The reference's closest state (enemy rolling at round start) opens
  info on a hero tap, but it ends by itself; our preview waits for a
  click, so the click does both jobs. Reaffirmed with those facts.
- Number keys in preview do what a hero left-click does there (end
  preview and lock). The reference ignores number keys in enemy rolling;
  this follows the decision above instead, so a number key stays "a click
  on that hero".
- While rolling with a panel open, a hero click only closes the panel and
  does not lock (unchanged; the reference does the same).
- Number keys 1 to 5 behave exactly like a left-click on that hero with
  respect to panels: with a panel open where a click would only close it,
  the key only closes it.

### When panels close

- The original "close panels whenever the phase changes" is withdrawn.
- These inputs close all open panels on press, whether or not their
  action then happens (the reference's undo and confirm close popups even
  when they fail): Enter in player command (lock all, or request end
  turn), Y and N on the end-turn confirm (the reference's cancel closes
  every light popup too), and Backspace and Z once all dice are locked
  (the reference's undo works only in targeting and closes nothing while
  rolling). Right-click unlock closes panels when it unlocks.
  *Amended 2026-12-13 (spec R): Enter/numpad Enter and Backspace on the
  confirm replace Y and N, and Z under it closes panels too; Backspace
  outside a prompt does nothing and closes nothing; right-click no longer
  unlocks.*
- R (reroll) does not close panels; the reference's R key closes nothing
  while rolling.
- A phase change on its own closes nothing (preview to rolling, the
  auto-lock when rerolls run out, execution, round end), with one
  exception: **the start of a new round closes all open panels.** The
  new round has new dice, and a panel kept open would cost the round's
  first hero click.
- When a unit dies, only that unit's panels close. Other panels stay.
  (Already true today: see Unit death under Proposed.)
- Selecting a die or spell, and a hero becoming fully activated, still
  close panels (unchanged). Victory and leaving combat still close them.

### Clicks outside the board

- In combat, a left or right click outside the game area (the sidebar)
  does nothing on the board: it does not end preview, advance execution
  or round end, deselect, or lock. Today such a click ends preview without
  passing through the panels, which leaves a panel open into the lock
  phase. The board's panel routing and the hub already ignore clicks
  outside the game area.

### Escape

- In active combat, Escape closes open panels if any; otherwise it clears
  a selected die or spell; otherwise it pauses. Paused combat and other
  screens are unchanged.

### Right-click with a selection

- A right-click on a unit while a die or spell is selected deselects (as
  today) and also opens that unit's die panel, in one click. A
  right-click on empty board with a selection only deselects.

### Undo key

- Z is a second undo key with exactly Backspace's behaviour.
  *Amended 2026-12-13 (spec R): Z is the only undo key (undo, else back to
  rolling, else cancel the selection); Backspace only answers prompts.*

### Click on release

- Clicks act on release, only when released over the same thing that was
  pressed. Scope: the whole app (combat board and screen cards). It ships
  as its own phase, after the rest. Build approach A.
- The hub's item drag keeps press-to-pick-up, release-to-drop.

## Proposed

### Closing on acting inputs (P1)

- Enter, Y, N, and Backspace or Z (when all dice are locked) call
  `lightPanels.closeAll` (so the close animation plays) on the press,
  before sending their action, and regardless of whether `a.do` accepts
  it.
- Backspace while rolling does nothing today (`backspaceAction`) and
  still closes nothing.
- Right-click unlock (`rightClickAction` returning `DieUnlocked`) closes
  panels when it is accepted. A right-click on a hero whose panel was
  opened by the right-click-with-selection rule therefore unlocks it and
  closes the panel in one click, which matches "right-click on its own
  panel closes it" with no extra rule.
  *Amended 2026-12-13 (spec R): Backspace no longer undoes, Y and N are
  replaced by Enter and Backspace on the confirm, and `DieUnlocked` is
  gone: a right-click with no selection opens the die panel.*
- Keys act through an open panel; a hero click in the lock phase does
  not. This matches the reference (buttons and keys act, a tap on a unit
  dismisses) and must not be "fixed".

### Round start (P1)

`lightPanels` records the combat round it last saw, beside the fight.
When the round changes within a fight, `prune` closes all panels. The
first prune of a fight only records the round.

### Unit death (P1)

No code change. `lightPanels.open` closes every panel before opening
one, and a face explanation only stacks on the same unit's die panel, so
all open panels always belong to one unit, and `closeAll` skips panels
already closing. `prune`'s dead-unit branch (`panels.go:274-279`)
therefore already closes only the dead unit's panels, and removes them
at once (`panels.go:280-282`). P1 adds a regression test that pins this:
a unit's death leaves a panel that is still closing for another unit
untouched, and closes the dead unit's own panels.

### Clicks outside the board (P1)

`pollCombatInput` computes its left and right clicks only for points
inside the game area (`a.gameUI.IsMouseInGameArea`), the same test
`routePanelClick` uses (`app.go:684-686`). The preview, execution and
round-end branches (`app.go:579-600`) and `rightClickAction` then never
see a sidebar click. The target-button capture is unaffected (the button
is on the board).

### Escape (P1)

In `pollInput` (`app.go:387`), during `PhaseCombat` with `CombatActive`,
in this order:
1. if any light panel is open and not closing, close all panels;
2. else, if a die or spell is selected, send `DieDeselected` or
   `SpellDeselected`; if `a.do` accepted it, stop there;
3. else pause as today.

During the end-turn confirm, step 1 still applies: panels are already
interactive during the confirm (clicks open and close them), so Escape
closing them does not touch the confirm. Deselect Msgs are refused then,
so with no panel open Escape falls through to pause, as today.

### Z (P1)

In player command, `KeyZ` does exactly what `KeyBackspace` does
(`backspaceAction`, `internal/app/keys.go:114`), including closing panels
when it acts. The keys text lines that say `BKSP - …` (`app.go:709-713`)
say `BKSP/Z - …`. Z is bound nowhere else today.
*Amended 2026-12-13 (spec R): the order is now undo, back to rolling,
cancel (`undoKeyAction`), Z alone, and the lines say `Z - …`.*

### Hero click in preview (P1)

- `unitClick`: a left click on a living hero in `DicePhasePreview` no
  longer toggles its die panel. With a panel open it closes all panels
  and takes the click. With none open it does not take the click.
- `pollCombatInput`, preview branch: a left click sends `PreviewDone`.
  If the click was on a living hero (its `unit` or `die` region, the
  same test `lockToggleTarget` uses), it then sends that hero's lock
  toggle, as a lock-phase click would. If `PreviewDone` auto-advanced
  (all dice blank), the lock key is not listed and nothing happens.
- Unchanged: execution and round end (a hero click toggles its die
  panel, spec M D2); monster clicks in every phase; right-click in
  preview; an empty-board click in preview (closes panels if any are
  open, else sends `PreviewDone`).
- Spec M's R4 and D2 gain a one-line note that spec P replaces them for
  heroes in preview.

### Number keys (P1)

Slot keys (`slotKeys`, `app.go:617-626`) gain a panel step before
`slotAction`:
- in preview or the lock phase, with any panel open: close all panels
  and do nothing else;
- in preview with no panel open: send `PreviewDone`, then what the same
  key does in the lock phase (toggle that hero's lock; Shift as in the
  lock phase);
- in dice use: close any open panels, then act as today. A number key
  never opens a panel.

### Right-click with a selection (P1)

When `rightClickAction` would deselect (a die or spell is selected) and
the click is on a living unit, the app sends the deselect and then opens
that unit's die panel (`actOpenDie`). Because a deselect is not a prune
trigger, the panel survives the frame. On empty board it only deselects.
The rule applies only outside the end-turn confirm. During the confirm,
right-click routing stays exactly as today: where spec F's right-click
would act (a selection, or a hero with rerolls left), `panelClick` passes
the click on and the confirm branch drops it, so nothing happens.
*Amended 2026-12-13 (spec R): with no unlock, the only right-click that
acts is a deselect.*

### Sidebar hints (P1)

The keys and hint text match the new behaviour: Escape closes or
deselects before pausing, BKSP/Z both undo, and a hero click in preview
locks. Wording is the builder's call. (G4)
*Amended 2026-12-13 (spec R): Z alone undoes; the hints say `Z - …`.*

### The click tracker (P2)

- `inputSource` gains `IsMouseButtonJustReleased`; `ebitenInput` uses
  `inpututil.IsMouseButtonJustReleased`; the test fake follows.
- A tracker on `App`, updated once per frame before any input handling,
  for the left and right buttons:
  - on a just-pressed edge, record the identity of the first hit region
    under the cursor (the same first-match order the renderer builds),
    or "empty" if none, and whether the point was inside the game area;
  - on a just-released edge, if a press was recorded for that button and
    the identity under the cursor equals it, a click on that button fires
    this frame, at the release point. The record is then cleared either
    way.
- Identity is a region's `Type`, `UnitID`, `DieIndex`, `Index` and `Loc`,
  never its `Rect`, except that a unit's `unit` region and its `die`
  regions are one target (the reference treats a hero's whole panel, die
  area included, as one target). Two empty points match only if both are inside the
  game area, so a press on the empty board released over the sidebar is
  not a click.
- Consumers that move from the pressed edge to the click:
  - combat: `routePanelClick`, the left and right clicks in
    `pollCombatInput`, and the click that starts on the target button
    (still never reaches the board);
  - title, results and victory: `clickedCard`;
  - hub and between fights: the card branch of `pressAction` (zone and
    choice cards).
- Stay press-based: picking up an item (`pressAction`'s slot and bag
  branch) and dropping it (`releaseAction`), and holding the target
  button (`targetButtonHeld`).
- Keys are unchanged. The Ebitenui sidebar is unchanged.
- Existing tests that fake a click as one pressed frame gain a release
  frame through a shared helper.
- `clickedCard`, `pollPartyInput` and the Escape handling read
  `ebiten`/`inpututil` directly today. They move to `a.in()` or the
  tracker so the title, results and hub release tests can drive them.

## Left to the builder

- Names and placement of the tracker, its helper and the new
  `lightPanels` fields.
- Whether Escape reads through `App.in()` so tests can drive it.
- What resets the tracker when the screen or pause state changes between
  press and release (identity mismatch already covers most cases).
- A press and release inside one frame: handle the press before the
  release so the click still fires.
- How the acting-key close is factored (a helper around `a.do` or a
  check at each call site).

## Verification

- `go test ./...`, `golangci-lint run ./...`.
- P1 app tests:
  - a preview hero click leaves the Model in player command with that
    hero locked; a monster click in preview stays in preview;
  - a preview number key with no panel open locks; with a panel open it
    only closes the panel;
  - a panel open in dice use closes on Backspace and Z (even with
    nothing to undo), and when a right-click unlocks; Enter, Y and N
    close panels on press whatever their result; R and Backspace while
    rolling leave them;
    *Amended 2026-12-13 (spec R): Backspace in dice use outside a prompt
    leaves them; Enter and Backspace on the confirm replace Y and N; no
    right-click unlocks.*
  - a panel open at round end is gone when the next round starts;
  - a unit dying closes only its own panels (regression test; passes
    today);
  - Escape during the end-turn confirm closes an open panel without
    pausing, and pauses when none is open;
  - Escape with a panel open closes it and does not pause; with a
    selection and no panel it deselects; otherwise it pauses;
  - a right-click on a unit with a die selected deselects and opens that
    unit's die panel.
  - a sidebar click in preview leaves preview running; a sidebar
    right-click with a selection keeps the selection.
- P2 tests: press and release on the same unit clicks; press on one unit
  and release on another does nothing; press and release on empty board
  clicks; press on empty board and release over the sidebar does not; a
  held target button still holds; an item drag still picks up on press;
  title, results and hub cards choose on release.
- The user plays one round: click a hero during preview and see it lock.

## Phases

The order below is the order of work. Each phase gets its own plan,
branch and session.

**Across phases:** the project's CLAUDE.md rules (TEA: Model is plain
data with no pointers, Msgs past-tense and serializable, Update pure,
sequential effects through intermediate Msgs, `json.Marshal(model)`
works; the layer rules; UI calls checked against the module cache
source). No Model, Msg or Update changes. Spec F's right-click unlock
and selection behaviour, spec M's D4 to D6 and the blocking end-turn
confirm stay as they are.
*Amended 2026-12-13 (spec R): spec F's right-click unlock is gone.*

### P1: Lock fix and panel lifecycle

- **Purpose:** Make a hero click lock from the first click of a round,
  and make panels close the way the reference does: on the inputs that
  act, at the start of each round, and per unit on death. Escape closes
  or deselects before pausing, right-click with a selection also opens
  info, number keys respect panels, and Z undoes.
- **Limits:** Clicks still act on press (P2). No change to the end-turn
  confirm's blocking, spec F's empty-board rule, or spec M's D4 to D6.
- **Decided:** everything under Decided above except Click on release. End round: item 6 (clicks act on press) Drop: delivered by P2 (commits 02037c5..0d3b913, merged 7ee3f56). Item 7 (tasks-file status churn) Drop: dropped at the end round on request. Item 2 (Escape during the end-turn confirm pauses) → Escape cancels the confirm. Phase P3, with Escape in the hub leaving the campaign (one pause menu for Escape everywhere). End round 2: number keys 1-5 stay inert in execution and round end (Record); a number key for an empty slot keeps ending preview, like a click on empty board (Record); Escape and a click in the same frame keep dropping the click, Escape first (Record); locking during the roll animation and the stunned and auto-locked refusals stay unchanged, outside spec P (Record).
- **Proposed:** everything under Proposed above except The click
  tracker.
- **Depends on:** none
- **Waits on:** none
- **Issues:** none

### P2: Click on release

- **Purpose:** Every board and screen-card click acts on release over the
  same target it was pressed on, through one click tracker.
- **Limits:** Item drag and the target-button hold stay press-based. Keys
  and the Ebitenui sidebar are unchanged.
- **Decided:** Click on release under Decided above: approach A,
  whole-app scope, and the hub's item drag keeping press and release.
- **Proposed:** The click tracker under Proposed above.
- **Depends on:** P1
- **Waits on:** none
- **Issues:** none

### P3a: The save is the Model

**Split from:** P3 (its save-system part, from P3's Intent round).

- **Purpose:** One save system for the campaign, the expedition and the fight.
- **Limits:** the save is what P3b's menu rows rest on; the menu itself is P3b's.
- **Decided:**
  - The save is the whole Model, one file
    `{format, model}`, without `Content` (re-attached from
    `data/templates`), `Settings`, `SavePath` and `SaveNotice`.
    `CampaignSave`, `SavedUnit` and rebuilding heroes from templates on
    resume go away. One save system for the campaign, the expedition and
    the fight.
  - The game saves after every accepted player action (the existing
    atomic temp-file-and-rename write). A window close or crash loses
    nothing; no close handler.
  - Continue resumes exactly where the save was made: hub, between
    fights, results, or mid-fight with dice, locks, rerolls and undo
    intact. Every screen, a fight included, resumes with the pause menu
    closed (amended 2026-12-13; P3a had a fight resume under the open
    menu).
  - A resumed run keeps its units and items as saved. A save is refused
    only when an id it references is missing.
  - No migration and no compatibility code: a save the build can't read
    is ignored with the title's notice, left on disk, and overwritten by
    the next save.
  - Winning still deletes the save. Settings stay in `settings.kdl`,
    outside the save.
- **Depends on:** none
- **Waits on:** none
- **Issues:** none

### P3b: One pause menu for Escape

**Split from:** P3.

From the end round: P1 (Escape during the end-turn confirm pauses), and
a new request (Escape in the hub leaves the campaign; between fights it
abandons the expedition).

- **Purpose:** Escape behaves one way on every screen, as in the
  reference: it first closes what is open; when nothing was closed, it
  opens one shared pause menu; Escape in the menu closes it. The menu
  merges today's combat-only pause settings menu with the run controls,
  so Escape alone never leaves a campaign, abandons an expedition, or
  quits the game.
- **Limits:**
  - Pause-menu state may move into the Model, with its own past-tense
    Msgs and Update cases. This is the one exception to the across-phases
    rule against Model, Msg or Update changes, and it stays within TEA:
    whether the menu is open, its cursor and its confirms decide which
    actions are legal (`tea.Actions`), so they are Model state, like
    today's CombatPaused and the end-turn confirm. Panels and hover stay
    app view state.
  - The end-turn confirm keeps blocking everything but Y, N and Escape.
    *Amended 2026-12-13 (spec R): its keys are Enter/numpad Enter, Backspace,
    Z and Escape.*
  - No new settings, no sound, no on-screen menu button.
- **Decided:**
  - Escape during the end-turn confirm cancels the confirm (P1 item 2).
  - The menu opens from every screen: combat, between fights, the hub,
    the title, results and victory.
  - Escape order: close open panels, else cancel the end-turn confirm,
    else drop a selection (spec P, P1), else open the menu. In the menu,
    Escape backs out of a confirm, else closes the menu.
  - One menu, built in one place: today's settings rows, then the run
    rows that apply to the screen.
  - Abandon expedition asks for confirmation first.
  - A Quit to title row leaves the run saved, with no confirm; Continue
    on the title resumes it. In the hub it replaces Escape leaving the
    campaign.
  - Exits are sorted by loss. Lossless ("Save and quit to title", "Save
    and exit game") never confirm. Destructive (Abandon expedition, New
    Campaign over a save) always confirm, and the confirm states the
    loss.
  - Every confirm takes the end-turn confirm's form: Y confirms, N or
    Escape backs out. The title's New Campaign confirm moves to it,
    replacing click-twice with a 400 ms guard.
    *Amended 2026-12-13 (spec R): Enter or numpad Enter confirms (after
    the 400 ms guard), Backspace or Escape cancels; Y and N do nothing.*
  - Save and exit game is on every screen. Save and quit to title is on
    every screen of a campaign in progress (hub, between fights, combat,
    results), not on the title or victory.
  - No single key exits or destroys anything.
  - In the menu, Enter activates the action rows; Left/Right cycle only
    the settings rows. Rows and the confirm's Y/N are clickable on
    release, through P2's click tracker.
    *Amended 2026-12-13 (spec R): the confirm's Yes/No buttons stay
    clickable; its keys are Enter and Backspace.*
  - End round 2: an on-screen notice when saving is off (no config
    directory) is not built: Drop, on request. Saving off stays
    reported in the log only.
- **Proposed:** a phase-independent menu state on the Model (open,
  cursor, a pending confirm) in place of `Combat.PauseMenuCursor`; combat
  pause becomes the menu open in combat. Rows: the settings rows; Quit to
  title during a campaign; Abandon expedition during an expedition; Exit
  game, with a confirm, on the title, results and victory screens.
- **Depends on:** P3a
- **Waits on:** none
- **Issues:** none

**Carried:** none
