# P3b: One Pause Menu for Escape Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers-extended-cc:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Escape behaves one way on every screen: it first closes what is open, else opens one shared pause menu (settings rows, then the run rows that apply), and no single key exits or destroys anything.

**Architecture:** The menu (open, cursor, a pending confirm) moves into the Model as `model.Menu`, replacing `CombatPaused` and `Combat.PauseMenuCursor`. One guard at the top of `Update` refuses every Input Msg but the menu's own while the menu or a confirm is up; `tea.MenuRows(m)` is the one place the rows are built. The renderer draws one overlay for the menu and its confirms on every screen; the app routes Escape per screen and drives the menu with keys and P2's click tracker.

**Tech Stack:** Go 1.26, Ebitengine v2.10.6, TEA (`internal/model`, `internal/tea`, `internal/app`, `ui/renderer`, `internal/sim`).

**Spec:** `docs/superpowers/specs/P.md` — this plan builds phase **P3b** only (its Phases entry, below). P1, P2 and P3a have plans of their own.

> **Across phases:** the project's CLAUDE.md rules (TEA: Model is plain
> data with no pointers, Msgs past-tense and serializable, Update pure,
> sequential effects through intermediate Msgs, `json.Marshal(model)`
> works; the layer rules; UI calls checked against the module cache
> source). No Model, Msg or Update changes. Spec F's right-click unlock
> and selection behaviour, spec M's D4 to D6 and the blocking end-turn
> confirm stay as they are.

P3b's Limits make the one exception: pause-menu state moves into the Model, with its own past-tense Msgs and Update cases.

## Global Constraints

- TEA rules (CLAUDE.md): `model.Menu` is plain data (no pointers); new Msgs are past-tense, `KindInput`, defined in `internal/model`; Update stays pure and its switch exhaustive; `json.Marshal(model)` works.
- Layer rules: `model` (L3) holds the types and Msgs; `tea` (L4) holds `MenuRows`, guards and Update; `ui/renderer` and `internal/app` sit above.
- The end-turn confirm keeps blocking everything but Y, N and Escape. No new settings, no sound, no on-screen menu button.
- Exits sorted by loss: lossless rows (Save and quit to title, Save and exit game) never confirm; destructive ones (Abandon expedition, New Campaign over a save) always confirm and the confirm states the loss.
- Every confirm: Y confirms, N or Escape backs out; Yes is ignored for 400 ms after the confirm appears (`confirmGuard`).
- Menu rows and the confirm's Yes/No act on click release through P2's click tracker (`a.clicks.clicked`).
- Ebitengine calls are checked against `$(go env GOMODCACHE)/github.com/hajimehoshi/ebiten/v2@v2.10.6/`.
- Between P3b.1 and P3b.4 only `internal/app` and `ui/renderer` tests may be red; each task's Verify names the packages it must leave green. P3b.4 ends with `go test ./...` and `golangci-lint run ./...` green.

**User decisions (already made):**
- Escape during the end-turn confirm cancels the confirm (P1 item 2).
- The menu opens from every screen: combat, between fights, the hub, the title, results and victory.
- Escape order: close open panels, else cancel the end-turn confirm, else drop a selection, else open the menu. In the menu, Escape backs out of a confirm, else closes the menu.
- One menu, built in one place: today's settings rows, then the run rows that apply to the screen.
- Abandon expedition asks for confirmation first.
- A Quit to title row leaves the run saved, with no confirm; Continue on the title resumes it. In the hub it replaces Escape leaving the campaign.
- Exits are sorted by loss (above).
- Every confirm takes the end-turn confirm's form; the title's New Campaign confirm moves to it, replacing click-twice, with a 400 ms guard.
- Save and exit game is on every screen. Save and quit to title is on every screen of a campaign in progress (hub, between fights, combat, results), not on the title or victory.
- No single key exits or destroys anything.
- In the menu, Enter activates the action rows; Left/Right cycle only the settings rows. Rows and the confirm's Y/N are clickable on release.

## Design

### Model

`internal/model/menu.go` (new):

```go
// Menu is the pause menu (spec P, P3b): open on any screen, its cursor on
// one of tea.MenuRows, and a destructive exit waiting for Y or N.
type Menu struct {
	Open    bool
	Cursor  int         // an index into tea.MenuRows(m)
	Confirm MenuConfirm // ConfirmNone unless a confirm is up
}

type MenuConfirm int

const (
	ConfirmNone        MenuConfirm = iota
	ConfirmAbandon                 // Abandon expedition, from the open menu
	ConfirmNewCampaign             // New Campaign over a save file, on the title (menu closed)
)

type MenuRow int

const (
	MenuRowUnknown MenuRow = iota
	MenuRowResolution
	MenuRowFullscreen
	MenuRowVSync
	MenuRowTargetButton
	MenuRowQuitToTitle // Save and quit to title
	MenuRowAbandon     // Abandon expedition (confirms)
	MenuRowExit        // Save and exit game; "Exit game" with no campaign
)

func (r MenuRow) IsSetting() bool // Resolution..TargetButton
```

`tea.Model` gains `Menu model.Menu` (after `ItemDrag`). `CombatPaused` and `CombatModel.PauseMenuCursor` go; `settings.go` loses the `PauseRow*` block and `PauseMenuItemCount`. `fresh()` already zeroes `Menu`.

**Msgs** (all `KindInput`, in `menu.go`): `MenuOpened{}` (replaces `PlayerPaused`), `MenuClosed{}` (replaces `PlayerResumed`), `MenuNavigated{Delta int}` (replaces `PauseMenuNavigated`), `AbandonRequested{}`, `ConfirmCanceled{}`, `NewCampaignRequested{}`. `SettingValueCycled`, `CampaignLeft` and `ExpeditionAbandoned` stay, with new guards.

**Rows** — `tea.MenuRows(m Model) []model.MenuRow`, the one place rows are built: the four settings rows, then `MenuRowQuitToTitle` in Hub, InterCombat, Combat and ExpeditionEnded; `MenuRowAbandon` when `m.canAbandon()`; `MenuRowExit` always.

**Guards** (`Update`):
- `blockedByMenu(m, msg)` runs first, beside `blockedByEndTurnPrompt`: an Input Msg is refused while `m.Menu.Confirm != ConfirmNone` unless it is `ConfirmCanceled`, or `ExpeditionAbandoned` under `ConfirmAbandon`; while `m.Menu.Open` (no confirm) unless it is `MenuClosed`, `MenuNavigated`, `SettingValueCycled`, `CampaignLeft` or `AbandonRequested`. Result, setup and cheat Msgs pass.
- `MenuOpened`: menu closed, no confirm; Phase is any but Combat with `Combat.Phase != CombatActive`; refused while `EndTurnConfirmPending` or `ItemDrag.Active` (Escape clears those first). Sets `Menu{Open: true}`.
- `MenuClosed`: open, no confirm → `Menu{}`.
- `MenuNavigated`: open → `Cursor = (Cursor + Delta) mod len(MenuRows(m))`, normalised to `[0, n)`.
- `SettingValueCycled`: open, and `MenuRows(m)[cursor]` (cursor clamped) is a setting; cycles it as today.
- `CampaignLeft`: open, and `MenuRowQuitToTitle` is in `MenuRows(m)` → `m.fresh()`. The file keeps the state after the last action (P3a learned).
- `AbandonRequested`: open, and `MenuRowAbandon` is in `MenuRows(m)` → `Confirm = ConfirmAbandon`.
- `ExpeditionAbandoned`: `Confirm == ConfirmAbandon` and `canAbandon()` → `endExpedition`, with `Menu = model.Menu{}`.
- `ConfirmCanceled`: a confirm is up → `Confirm = ConfirmNone` (the menu stays as it was).
- `NewCampaignRequested`: `PhaseMenu`, menu closed, no confirm → `Confirm = ConfirmNewCampaign`. The app sends it only when a save file exists; Y on that confirm is the app's `startCampaign` (`CampaignStarted` is setup, and `fresh()` clears the confirm).
- `blockedByEndTurnPrompt`'s allow list shrinks to `EndTurnConfirmed` and `EndTurnCanceled`.

**Actions** (`candidates`): a confirm lists `ConfirmCanceled` (and `ExpeditionAbandoned` under `ConfirmAbandon`) and nothing else; an open menu lists `MenuClosed`, `MenuNavigated ±1`, `SettingValueCycled ±1`, `CampaignLeft`, `AbandonRequested` and nothing else; otherwise each phase lists its play actions plus `meta(MenuOpened{})`; `PhaseMenu` lists `MenuOpened` and `NewCampaignRequested`. The hub no longer lists `CampaignLeft`, nor InterCombat `ExpeditionAbandoned`. All menu Msgs are `CategoryMeta`.

**Save** (`save.go`): `saveEnums` drops `CombatPaused` and `PauseRow*`/`PauseMenuItemCount`, and adds every `MenuRow*` and `Confirm*`. `resume` sets `saved.Menu = model.Menu{Open: saved.Phase == model.PhaseCombat}`, so a fight resumes with the menu open (P3a's Decided line) and no screen resumes inside a confirm. `undo.go` drops its `PauseMenuCursor` copy (`Menu` is top-level, so undo keeps it).

**Exit game** is app-side: the app sets `a.exit` (the window closes); there is no Msg, since the save already holds the state after the last action (P3a learned).

### View and input

- `ui/renderer`: `RenderEbiten` draws the phase as today, then, if `m.Menu.Open || m.Menu.Confirm != ConfirmNone`, draws `renderMenu` over the whole screen and returns its regions **instead of** the phase's, so nothing under the overlay takes a click. `menuLines(m tea.Model) []overlayLine` is the pure layout: title `=== MENU ===`, one row per `MenuRows(m)` with `> ` on the cursor's row, settings rows as today's `%-14s< %s >`, footer `ESC to close`, and the target-button help under its row. A confirm replaces the rows with its question, its loss line and `Y = Yes    N / ESC = No`, plus `Yes` and `No` lines. `overlayLine` gains `Type string` and `Index int`; a line with a Type becomes a `HitRegion` (`"menurow"` with the row's index, `"confirm"` with 0 = Yes, 1 = No), `menuHitW` wide, centred, one row (20 px) tall at the line's y. `TitleView.Confirm` goes; the New Campaign card's label is always "New Campaign".
- Row labels: Resolution, Fullscreen, VSync, Target button, "Save and quit to title", "Abandon expedition", "Save and exit game" ("Exit game" on the title and victory screens).
- Confirm text: Abandon — "Abandon the expedition?" / "Its items, level-ups and progress are lost."; New Campaign — "Start a new campaign?" / "Your saved campaign is lost."
- `internal/app`: `pollInput` handles Escape first, then, while the menu or a confirm is up, runs only `pollMenuInput` (no screen input reaches the board, the hub or the title). Escape per screen: confirm → `ConfirmCanceled`; open menu → `MenuClosed`; active combat → panels, else `EndTurnCanceled` when pending, else deselect, else `MenuOpened`; hub and between fights → `ItemDragCancelled` when dragging, else `MenuOpened`; title, results, victory → `MenuOpened`. `escapeAction` and `titleCancel` go.
- `pollMenuInput`: Up/Down → `MenuNavigated`; Left/Right → `SettingValueCycled`; Enter on an action row activates it (`CampaignLeft`, `AbandonRequested`, or `a.exit = true`); Y → the confirm's yes (`ExpeditionAbandoned` / `a.startCampaign()`), ignored within `confirmGuard` of the confirm appearing; N → `ConfirmCanceled`. A left click on a `menurow` moves the cursor there (`MenuNavigated` by the difference) and then acts as Right for a settings row or Enter for an action row; a click on `confirm` 0/1 acts as Y/N. All reads go through `a.in()` and `a.clicks`.
- The title: New Campaign (SPACE/Enter without a save, N, card 1) sends `NewCampaignRequested` when `a.title.hasFile`, else starts at once; `titleState` loses `confirm` and `armedAt`. The confirm guard's clock is `a.confirmAt`, set when the app first sees a confirm appear (`syncConfirm`, each frame before input).
- `clickScope` gains `Menu bool` and `Confirm model.MenuConfirm`, so a press made before the menu or a confirm opened (or closed) never clicks after.
- Sidebar keys: menu open → `ESC=Close  UP/DN  L/R  ENTER`; confirm up → `Y=Yes  N/ESC=No`; otherwise every screen says `ESC=Menu` where it said Title, Quit, Abandon or Pause (combat keeps `ESC=Close/Pause` → `ESC=Close/Menu`).

### Interim defaults of open partner items

- P1: "Escape and a click in the same frame drop the click, because pollInput's Escape branch returns before combat input" — interim default: the click is dropped, as built. P3b keeps Escape first in `pollInput`, so this stays.
- P1: number keys inert in execution and round end; an empty-slot number key ends preview — untouched by P3b.

### Departures from the Proposed line

- Proposed "Exit game, with a confirm, on the title, results and victory screens" → Exit never confirms: the Decided line sorts exits by loss and Save and exit game is lossless (on the title and victory there is nothing to lose).
- Proposed rows "Quit to title … Exit game" → labels follow the Decided names ("Save and quit to title", "Save and exit game"), with "Exit game" where no campaign is in progress.
- Proposed "a pending confirm" on the menu → `Menu.Confirm` also carries the title's New Campaign confirm (menu closed), so every confirm has one form, one renderer and one key path.
- Proposed menu state "in place of `Combat.PauseMenuCursor`" → also removes `CombatPaused`; the menu guard at the top of `Update` replaces each handler's paused check.

## Review Focus

1. A save written with the menu open, the cursor moved, or a confirm up (every menu action saves) → Continue opens a fight with the menu open at row 0 and no confirm, and any other screen with no menu. (P3b.1: `TestResume_MenuNormalised`.)
2. The rows change under the cursor (the boss reward screen drops Abandon; a cheat ends a fight with the menu open) → the cursor wraps within the new rows and nothing indexes out of range. (P3b.1: `TestMenuNavigated_RowsShrank`; P3b.3: `TestMenuLines_CursorPastRows`.)
3. A double-click on the New Campaign card whose second click lands on the confirm's Yes → the save survives; Yes acts only after 400 ms. (P3b.4: `TestTitle_NewCampaignConfirmGuard`.)
4. A click on a menu row over a hub card, a unit or a title card → only the row acts. (P3b.3: `TestRenderMenu_RegionsReplacePhase`; P3b.4: `TestMenuClick_DoesNotReachScreen`.)
5. A press on the board, Escape opening the menu, a release over a menu row → no click. (P3b.4: `TestClickScope_MenuOpenedBetween`.)

---

### Task P3b.1: Menu state and Msgs in the Model

**Goal:** `model.Menu`, its six Msgs and `tea.MenuRows` replace `CombatPaused`/`PauseMenuCursor`, with the guards, Actions, save and undo changes of the Design, and the app and renderer edited only as far as they must compile.

**Files:**
- Create: `internal/model/menu.go`, `internal/tea/menu.go`, `internal/tea/menu_test.go`
- Modify: `internal/model/combat.go`, `internal/model/msg.go`, `internal/model/settings.go`, `internal/tea/model.go`, `internal/tea/actions.go`, `internal/tea/campaign.go`, `internal/tea/save.go`, `internal/tea/undo.go`, `internal/tea/guard_test.go`, `internal/tea/model_test.go`, `internal/tea/save_test.go`, `internal/tea/actions_test.go`, `internal/tea/endturn_modal_test.go`, `internal/app/app.go`, `ui/renderer/ebiten.go`, `ui/renderer/ebiten_test.go` (compile only)

**Acceptance Criteria:**
- [ ] `PlayerPaused`, `PlayerResumed`, `PauseMenuNavigated`, `CombatPaused`, `PauseMenuCursor`, `PauseRow*`, `PauseMenuItemCount` no longer exist (`grep -rn` over `*.go` finds none).
- [ ] Each Update case and guard listed in the Design has an accepting test and a `guardCases` row per refusal (menu closed, confirm up, wrong phase, drag active, end-turn pending, row absent).
- [ ] `blockedByMenu` refuses a play Msg (e.g. `DieLockToggled`) with the menu open and with a confirm up; the old `.../paused` guard rows pass with `paused` redefined as `m.Menu.Open = true`.
- [ ] `tea.Actions` lists exactly the Design's sets for a confirm, an open menu, each phase, and the title.
- [ ] `resume` normalises `Menu` (Review Focus 1); `saveEnums` lists the new enums.
- [ ] `go build ./...` passes.

**Verify:** `go build ./... && go test ./internal/model/... ./internal/tea/...` → ok

**Steps:**

- [ ] **Step 1: Write the failing tests** in `internal/tea/menu_test.go` (plus `guardCases` rows in `guard_test.go`, fixtures from `commandModel`, `hubModel`, `interReward`):
  - `TestMenuRows` — table: hub → `[Resolution, Fullscreen, VSync, TargetButton, QuitToTitle, Exit]`; between fights (abandonable) and active combat → `[…settings, QuitToTitle, Abandon, Exit]`; boss reward screen → no Abandon; results → `[…settings, QuitToTitle, Exit]`; title and victory → `[…settings, Exit]`.
  - `TestMenuOpened_EveryScreen` — `MenuOpened` sets `Menu{Open: true}` on title, hub, between fights, combat (CombatActive), results, victory.
  - `TestMenuNavigated_Wraps` and `TestMenuNavigated_RowsShrank` — cursor 5 with 6 rows, Delta +1 → 0; cursor 7 (rows shrank to 6), Delta +1 → 2.
  - `TestSettingValueCycled_OnlySettingsRows` — cursor on Resolution cycles `ResolutionIndex`; cursor on QuitToTitle refuses (`Accepts` false).
  - `TestCampaignLeft_FromMenu` — hub, between fights, combat and results, menu open → the Model equals `m.fresh()`.
  - `TestAbandon_NeedsConfirm` — `AbandonRequested` → `Confirm == ConfirmAbandon`, menu still open; then `ExpeditionAbandoned` → `PhaseExpeditionEnded`, `Outcome == OutcomeAbandoned`, `Menu == model.Menu{}`.
  - `TestConfirmCanceled` — under `ConfirmAbandon` → `Confirm == ConfirmNone`, `Open` still true; under `ConfirmNewCampaign` on the title → `Menu == model.Menu{}`.
  - `TestNewCampaignRequested` — title → `Confirm == ConfirmNewCampaign`; then `CampaignStarted` → hub with `Menu == model.Menu{}`.
  - `TestActions_Menu` — keys of `Actions` for: a confirm (Abandon) = `{ConfirmCanceled, ExpeditionAbandoned}`; an open menu in combat = `{MenuClosed, MenuNavigated -1, MenuNavigated +1, SettingValueCycled -1, SettingValueCycled +1, CampaignLeft, AbandonRequested}` (SettingValueCycled only when the cursor is on a setting); the title = `{MenuOpened, NewCampaignRequested}`; the hub contains `MenuOpened` and not `CampaignLeft`.
  - `TestResume_MenuNormalised` (in `save_test.go`) — a fight saved with `Menu{Open: true, Cursor: 4, Confirm: ConfirmAbandon}` resumes with `Menu{Open: true}`; a hub save with `Menu{Open: true, Cursor: 2}` resumes with `Menu{}`. Replace `TestResume_FightOpensPaused` with it.
  - Guard rows: `MenuOpened/menu open`, `/confirm up`, `/end-turn pending`, `/item drag`, `/combat resolved`; `MenuClosed/menu closed`, `/confirm up`; `MenuNavigated/menu closed`; `SettingValueCycled/menu closed`, `/action row`; `CampaignLeft/menu closed`, `/on victory`, `/confirm up`; `AbandonRequested/menu closed`, `/boss reward`; `ExpeditionAbandoned/no confirm` (menu open, cursor on Abandon); `ConfirmCanceled/no confirm`; `NewCampaignRequested/not on title`, `/confirm up`; `DieLockToggled/confirm up`.

- [ ] **Step 2: Run to verify they fail**

Run: `go test ./internal/tea -run 'Menu|Abandon|Confirm|NewCampaign|Resume|Guard'`
Expected: FAIL (build errors: undefined `model.Menu`, `MenuRows`, …).

- [ ] **Step 3: Implement** the Model section of the Design: `internal/model/menu.go` (types, `IsSetting`, six Msgs with `msgKind() Kind { return KindInput }`); remove the old Msgs, `CombatPaused`, `PauseMenuCursor` and the `PauseRow*` block; `internal/tea/menu.go` with `func MenuRows(m Model) []model.MenuRow`, `func blockedByMenu(m Model, msg model.Msg) bool` and the menu handlers; wire the cases into `Update`'s switch and the `candidates` changes into `actions.go` (`KeyOf` keys `MenuNavigated.Delta`; `Label` prints `%+d` for `MenuNavigated`); `ExpeditionAbandoned`'s guard in `model.go`; `save.go` and `undo.go` as the Design says. Update the old pause tests in `model_test.go`/`actions_test.go`/`endturn_modal_test.go` to the new Msgs (`pausedModel` becomes combat with `Menu{Open: true}`).

- [ ] **Step 4: Keep the build compiling** with the smallest edits, which P3b.3 and P3b.4 replace: in `internal/app/app.go`, the combat Escape sends `MenuOpened`/`MenuClosed` and `pollPauseMenuInput` runs when `a.shown().Menu.Open` (its Quit-row branch goes); `combatKeysText` reads `Menu.Open`; in `ui/renderer/ebiten.go`, the overlay draws when `m.Menu.Open` in combat with today's settings rows (pass `m.Menu.Cursor`); `ebiten_test.go`'s quit row case goes. `go build ./...` must pass; `internal/app` and `ui/renderer` tests may be red until P3b.3/P3b.4.

- [ ] **Step 5: Run to verify they pass**

Run: `go build ./... && go test ./internal/model/... ./internal/tea/...`
Expected: PASS. Also run `bash scripts/guard-mutants` if it exists, and `json.Marshal` of a Model with `Menu` set (covered by the save round trip).

- [ ] **Step 6: Commit**

```bash
git add internal/model internal/tea internal/app/app.go ui/renderer/ebiten.go ui/renderer/ebiten_test.go
git commit -m "feat(P3b.1): the pause menu is Model state on every screen"
```

---

### Task P3b.2: The sim follows the menu

**Goal:** The sim's bots, Msg count and backstops know the menu: no bot leaves the campaign through Quit to title, the greedy bot closes a menu it opened, and abandoning goes through the confirm.

**Files:**
- Modify: `internal/sim/policy.go`, `internal/sim/policy_test.go`, `internal/sim/run_test.go`, `internal/sim/msgtypes_test.go`, `internal/sim/backstop_test.go`

**Acceptance Criteria:**
- [ ] `msgTypeCount` is 57 (54 − 3 renamed/removed + 6 new), its comment naming P3b's change.
- [ ] `greedy.Choose` never returns a `CampaignLeft` action, also on a random step; `greedy.decide` answers a confirm with `ConfirmCanceled` and an open menu with `MenuClosed`.
- [ ] The run test's abandoner reaches `ExpeditionAbandoned` through `MenuOpened` → `AbandonRequested` → `ExpeditionAbandoned`, and the test still sees 2 abandons.
- [ ] `ScoreIgnores` names `Menu` in place of `Combat.PauseMenuCursor`; the Msg and field backstops pass (a new allowlist entry only with its reason).
- [ ] `go test ./internal/sim` passes and `go run ./cmd/sim -runs 50` reports no violations.

**Verify:** `go test ./internal/sim && go run ./cmd/sim -runs 50` → ok, no violations

**Steps:**

- [ ] **Step 1: Write the failing tests** in `policy_test.go`:
  - `TestGreedy_NeverTakesCampaignLeft` — a combat Model with `Menu{Open: true}`, `NewGreedy(1.0)` (always random), 200 seeds: no choice is `CampaignLeft`.
  - `TestGreedy_ClosesMenu` — `NewGreedy(0)`: with `Menu{Open: true}` it picks `MenuClosed`; with `Confirm: ConfirmAbandon` it picks `ConfirmCanceled`.
  Update `run_test.go`'s abandoner: take `ExpeditionAbandoned` if listed, else `AbandonRequested` if listed, else `MenuOpened` only when `acts[i].Next()` lists `AbandonRequested` (else the first action).
- [ ] **Step 2: Run to verify they fail** — `go test ./internal/sim -run 'Greedy|Abandon|MsgKinds'` → FAIL.
- [ ] **Step 3: Implement** in `policy.go`: the random branch draws from the actions that are not `CampaignLeft`; `decide` starts with the confirm/menu answers; `ScoreIgnores["Menu"]`. Set `msgTypeCount`. Run the backstops and allowlist only what the smoke cannot reach, each with its reason (e.g. `NewCampaignRequested`: "the sim starts campaigns by setup on the title; tea and app tests cover it").
- [ ] **Step 4: Run to verify they pass** — `go test ./internal/sim && go run ./cmd/sim -runs 50` → PASS, no violations.
- [ ] **Step 5: Commit**

```bash
git add internal/sim
git commit -m "feat(P3b.2): the sim's bots and backstops follow the pause menu"
```

---

### Task P3b.3: One menu overlay on every screen

**Goal:** The renderer draws the menu and its confirms over any screen from `tea.MenuRows`, with clickable rows and Yes/No, and the title loses its own confirm.

**Files:**
- Modify: `ui/renderer/ebiten.go`, `ui/renderer/ebiten_test.go`, `ui/renderer/endscreen.go`, `ui/renderer/endscreen_test.go` (if it pins `TitleView.Confirm`)
- Create: `ui/renderer/menu.go`, `ui/renderer/menu_test.go` (the overlay moves out of `ebiten.go`)

**Acceptance Criteria:**
- [ ] `menuLines` gives the Design's lines for: combat with the cursor on Target button (help line shown), the hub, the title ("Exit game"), the Abandon confirm and the New Campaign confirm.
- [ ] `RenderEbiten` returns only the overlay's regions while the menu or a confirm is up; one `"menurow"` region per row (Index = row index) and two `"confirm"` regions (0 Yes, 1 No) under a confirm.
- [ ] A cursor past the rows marks no row and does not panic.
- [ ] `TitleView` has no `Confirm`; `TitleCards` always labels card 1 "New Campaign".

**Verify:** `go test ./ui/...` → ok

**Steps:**

- [ ] **Step 1: Write the failing tests** in `menu_test.go` (replacing `TestPauseMenuLines`):
  - `TestMenuLines` — table over the screens above; e.g. the hub at cursor 0 → `=== MENU ===` at y 0, `> Resolution    < 1280 x 720 >` at 30, … `  Save and quit to title` (Type `menurow`, Index 4) at 110, `  Save and exit game` (Index 5) at 130, `ESC to close` at 170; the Abandon confirm → `Abandon the expedition?`, `Its items, level-ups and progress are lost.`, `Y = Yes    N / ESC = No`, `Yes` (Type `confirm`, Index 0), `No` (Index 1).
  - `TestMenuLines_CursorPastRows` — cursor 9 on the hub: no line starts with `> `.
  - `TestRenderMenu_RegionsReplacePhase` — `RenderEbiten` on an `ebiten.NewImage` for the hub with `Menu{Open: true}` returns regions all of Type `menurow`, 6 of them, and none of Type `card`, `slot` or `bag`; with the menu closed it returns the hub's regions.
- [ ] **Step 2: Run to verify they fail** — `go test ./ui/renderer -run 'Menu|Title'` → FAIL.
- [ ] **Step 3: Implement** `func menuLines(m tea.Model) []overlayLine` and `func renderMenu(screen *ebiten.Image, m tea.Model) []HitRegion` in `menu.go` (overlay as today's `renderPausedOverlay`: full-screen `pausedOverlayAlpha`, lines from `h/2 - 80`; regions `menuHitW = 360` wide centred on `w/2`, 20 px tall from the line's y — check `DrawText`'s y against `ui/renderer/font.go` so the rect covers the glyphs); call it from `RenderEbiten` after the phase switch; drop the combat-only overlay from `renderCombat`; drop `TitleView.Confirm`.
- [ ] **Step 4: Run to verify they pass** — `go test ./ui/...` → PASS.
- [ ] **Step 5: Commit**

```bash
git add ui/renderer
git commit -m "feat(P3b.3): one menu overlay, with clickable rows and confirms, on every screen"
```

---

### Task P3b.4: Escape and the menu's input on every screen

**Goal:** The app routes Escape per screen, drives the open menu and every confirm with keys and release clicks, moves the title's New Campaign confirm to Y/N with its 400 ms guard, and updates the sidebar keys.

**Files:**
- Modify: `internal/app/app.go`, `internal/app/title.go`, `internal/app/party.go`, `internal/app/click.go`, `internal/app/title_test.go`, `internal/app/input_test.go`, `internal/app/click_test.go`, `internal/app/party_test.go`, `internal/app/sidebar_test.go`, `internal/app/panels_test.go`, `internal/app/intent_test.go`
- Create: `internal/app/menu.go`, `internal/app/menu_test.go`

**Acceptance Criteria:**
- [ ] Escape: combat closes panels, else cancels the end-turn confirm, else deselects, else opens the menu; hub/between fights cancel a drag, else open the menu; title, results and victory open the menu; in the menu it backs out of a confirm, else closes the menu. No screen's Escape exits, leaves the campaign or abandons.
- [ ] In the menu: Up/Down move, Left/Right cycle settings, Enter activates Quit to title (title screen, save file untouched), Abandon (opens its confirm) and Exit (`a.exit`); Y/N and Yes/No clicks answer a confirm; Yes within 400 ms of the confirm appearing does nothing.
- [ ] No screen input (cards, units, number keys, drags) acts while the menu or a confirm is up.
- [ ] Title: New Campaign over a save opens the Y/N confirm; Y after 400 ms starts a campaign; N or Escape keeps the save; with no save it starts at once.
- [ ] `clickScope` includes the menu state (Review Focus 5); sidebar keys match the Design.
- [ ] `go test ./...` and `golangci-lint run ./...` pass.

**Verify:** `go test ./... && golangci-lint run ./...` → ok, 0 issues

**Steps:**

- [ ] **Step 1: Write the failing tests** in `menu_test.go` (drive input with `fakeInput`, clicks with `clickAt`, fixtures from `inputApp`/`partyApp`/the title tests' app):
  - `TestEscape_PerScreen` — table: combat with a panel open → panel closing, menu closed; combat with `EndTurnConfirmPending` → pending false, menu closed; combat with a selection → deselected; plain combat, hub, between fights, title, results, victory → `Menu.Open`; hub dragging → drag cancelled, menu closed; menu open → closed; Abandon confirm → `ConfirmNone`, menu open. `a.exit` stays false in every row.
  - `TestMenu_Keys` — hub menu: Down ×4 then Enter → `PhaseMenu` and the save file's bytes unchanged; combat menu: cursor to Abandon, Enter → `ConfirmAbandon`, Y at +500 ms → `PhaseExpeditionEnded`; cursor to Exit, Enter → `a.exit`; Left/Right on Resolution cycles it.
  - `TestMenu_ConfirmGuard` — Abandon confirm, Y at +100 ms → still `ConfirmAbandon`; Y at +450 ms → abandoned.
  - `TestMenuClick_DoesNotReachScreen` — hub with the menu open, a release click on the "Save and quit to title" row whose rect overlaps a zone card → `PhaseMenu`, no `ZoneSelected` dispatched (observer).
  - `TestMenuClick_SettingsRow` — click on the Fullscreen row moves the cursor there and toggles Fullscreen.
  - `TestClickScope_MenuOpenedBetween` — press on a hero, Escape opens the menu, release over a menu row → no click fires.
  - `TestTitle_NewCampaignConfirmGuard` — over a save file: card 1 click → `ConfirmNewCampaign`; a click on Yes at +100 ms → save untouched; Y at +450 ms → new campaign in the hub. N → `ConfirmNone`, title unchanged. No save file: card 1 → hub at once.
  - Update the existing tests that pinned Escape exiting/leaving/abandoning, the paused combat, the click-twice title confirm and the old keys text to the new behaviour.
- [ ] **Step 2: Run to verify they fail** — `go test ./internal/app` → FAIL.
- [ ] **Step 3: Implement** `func (a *App) escape()`, `func (a *App) pollMenuInput(now int64)`, `func (a *App) activateMenuRow(row model.MenuRow)`, `func (a *App) confirmYes(now int64)` and `func (a *App) syncConfirm(now int64)` (sets `a.confirmAt` when `shown().Menu.Confirm` changes from what it last saw) in `internal/app/menu.go`; wire them into `pollInput` and `Update`; move `confirmGuard` here; title New Campaign through `NewCampaignRequested`; drop `escapeAction`, `titleCancel`, `titleState.confirm/armedAt`, `pollPauseMenuInput`; `clickScope` fields; the sidebar keys of the Design (`menuKeysText`, `combatKeysText`, `interCombatKeysText`, `screenSidebar`, `titleSidebar`). All key and mouse reads through `a.in()` and `a.clicks`.
- [ ] **Step 4: Run to verify they pass** — `go test ./... && golangci-lint run ./...` → PASS, 0 issues.
- [ ] **Step 5: Commit**

```bash
git add internal/app
git commit -m "feat(P3b.4): Escape opens one pause menu on every screen"
```
