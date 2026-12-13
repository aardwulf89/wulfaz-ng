# P3a: The Save Is the Model Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers-extended-cc:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the hub-only `CampaignSave` with one save that is the whole `tea.Model`, written after every accepted player action and resumed exactly where it was made.

**Architecture:** `tea/save.go` gains a codec: `EncodeSave` writes `{shape, model}` with `Content`, `Settings`, `SavePath` and `SaveNotice` left out, and `DecodeSave` reads it back, refusing another build's shape or a missing id. The Runtime runs the Model's save Cmd once an action's whole Cmd chain has settled (`Do`, `Send`). `CampaignResumed` carries the file's bytes, and Update installs the decoded Model.

**Tech Stack:** Go 1.26, `encoding/json`, `crypto/sha256`, `reflect`.

**Spec:** `docs/superpowers/specs/P.md` (Phases → P3a; Across phases)

## Global Constraints

- Across phases (spec P, word for word): the project's CLAUDE.md rules (TEA: Model is plain data with no pointers, Msgs past-tense and serializable, Update pure, sequential effects through intermediate Msgs, `json.Marshal(model)` works; the layer rules; UI calls checked against the module cache source). No Model, Msg or Update changes. Spec F's right-click unlock and selection behaviour, spec M's D4 to D6 and the blocking end-turn confirm stay as they are.
- P3a's Decided lines override the "no Model, Msg or Update changes" line for the save: `CampaignResumed`'s payload changes, and `CampaignSave`, `SavedUnit` and `SaveFormat` go.
- Layers: `model` must not import `tea`. Every new save type lives in `tea`.
- The save file path is unchanged (`WULFAZ_SAVE`, else `<config dir>/wulfaz/campaign.json`), and so is the write: temp file, fsync, rename.
- A Model with an empty `SavePath` (the sim, most tests) never saves.

**User decisions (already made):**
- The save is the whole Model, one file `{format, model}`, without `Content` (re-attached from `data/templates`), `Settings`, `SavePath` and `SaveNotice`. `CampaignSave`, `SavedUnit` and rebuilding heroes from templates on resume go away.
- The game saves after every accepted player action. A window close or crash loses nothing; no close handler.
- Continue resumes exactly where the save was made: hub, between fights, results, or mid-fight with dice, locks, rerolls and undo intact. A fight resumes with the pause menu open.
- A resumed run keeps its units and items as saved. A save is refused only when an id it references is missing.
- No migration and no compatibility code: a save the build can't read is ignored with the title's notice, left on disk, and overwritten by the next save.
- Winning still deletes the save. Settings stay in `settings.kdl`, outside the save.

## Design

**Open partner items.** None of the open partner items (P1's items 1, 2, 4 and 5: number keys outside preview, an empty-slot key in preview, Escape plus a click in one frame, the roll-animation and stun locks) bears on P3a. P3a follows no interim default.

**The save file.** `{"shape": "<16 hex>", "model": <tea.Model>}`, compact JSON. The `format` of the Decided line is `shape`: a hash of the `tea.Model` type's structure (field names and types, recursively, minus the four left-out top-level fields). It changes whenever the Model's shape changes, so a save from another build is refused with no format number to bump by hand. (Ruling.)

**When the save is written.** `Runtime.Do` and `Runtime.Send` end with `r.run(r.model.autosave())`, after the action's whole Cmd chain has run. A save taken inside Update would record a state whose pending Cmd is lost, so the save cannot be one of Update's returns. `autosave` stays a pure Model method that describes the Cmd; the Runtime only executes it. (Ruling.) `autosave` returns nil when `SavePath` is empty or the phase is `PhaseMenu` or `PhaseCampaignWon`: the win's `DeleteSave` must not be undone, and the title has no campaign. The four autosave returns inside Update (`CampaignStarted`, `startExpedition`, the hub `ItemDropped`, `endExpedition`) go. `Cheat` does not save.

**Resume.** `model.CampaignResumed` cannot hold a `tea.Model` (`model` is below `tea`), so it carries `Data []byte`. Update decodes it with `DecodeSave`, which is pure. The title still calls `DecodeSave` to decide whether Continue is offered. The resumed Model keeps the running Model's `Version` and `Settings`, takes the Msg's `SavePath` and `Content`, and clears `SaveNotice`. A fight saved in `CombatActive` resumes in `CombatPaused` with the cursor at 0: today's pause menu stands in until P3b's shared menu replaces it. (Ruling.)

**What DecodeSave checks.** Corrupt JSON ("corrupt save"), another shape ("save from another build"), then the ids that later code looks up in `Content`:
- zones: `Campaign.Cleared` keys, `Campaign.ZoneID` when `HasSnapshot`, and `Expedition.ZoneID` when set;
- unit templates (`Content.Units`): every unit of `PlayerRoster`, `Campaign.Snapshot.Roster`, `Combat.PlayerUnits`, `Combat.EnemyUnits` and `NextFight.EnemyUnits`;
- items: `Bag`, every non-empty `Equipped` slot, the same in `Campaign.Snapshot`, and each `RewardOptions[i].ItemID` that is set;
- encounters: `CurrentEncounterID` and, when `HasNextFight`, `NextFight.EncounterID`.

**Numbers in params.** Trigger and condition `Params` are `map[string]any`. An int comes back from JSON as a float64, and `core.GetParamInt` already reads both. Equality checks on a resumed Model therefore compare encoded bytes, never `reflect.DeepEqual`.

**Sound on resume.** The app's impact tracker counts scheduled actions whose impact time has passed. After a mid-fight resume, every action of the round has passed, so a fresh tracker would play them all in one frame. `resumeCampaign` primes the tracker to the resumed fight's `Combat.NextActionSeq`. (Ruling.)

**The sim.** `checkSerialize` round-trips every step's Model through `EncodeSave` and `DecodeSave`, instead of plain `json.Marshal` of a stripped Model. Every state the sim reaches is then proven resumable. (Ruling.)

## Review Focus

1. A fight saved mid-round, resumed and played on with the same actions ends byte-identical to the original. A player expects Continue to be the same game, not a re-roll. (P3a.2 `TestResume_MidFightPlaysOnLikeTheOriginal`.)
2. Winning through a real action deletes the save, and nothing after the win writes it back. The runtime's save hook runs after the win's chain. (P3a.2 `TestWin_DeletesSaveThroughDo`.)
3. A save from a build with a different Model shape: Continue is hidden, the notice says why, and the file is untouched until the next save. (P3a.1 `TestDecodeSave` "another build"; P3a.3 `TestLoadTitle`.)
4. Undo after resuming mid-fight takes back the action made before the save. A player who quit after a misclick expects Backspace to still work. (P3a.2 `TestResume_UndoSurvives`.)
5. Continue mid-fight plays no burst of old impact sounds. (P3a.3 `TestResumeCampaign_PrimesImpacts`.)

---

### Task P3a.1: Save codec and exact resume

**Goal:** `tea` encodes and decodes the whole Model as the save, and `CampaignResumed` installs it, replacing `CampaignSave` everywhere.

**Files:**
- Modify: `internal/tea/save.go` (codec, `SaveCampaign`, `resume`; remove `CampaignSave()`, `ValidateSave`)
- Modify: `internal/model/save.go` (remove `SaveFormat`, `CampaignSave`, `SavedUnit`; `CampaignResumed` carries `Data`)
- Modify: `internal/app/title.go` (`titleState.save` becomes the file's bytes)
- Test: `internal/tea/save_test.go`, `internal/tea/guard_test.go`, `internal/app/title_test.go`

**Acceptance Criteria:**
- [ ] `EncodeSave` then `DecodeSave` of a mid-fight Model re-encodes to identical bytes, with `Content` set to the given content and `Settings`, `SavePath`, `SaveNotice` zero.
- [ ] `DecodeSave` returns a one-line error for corrupt JSON, another shape, and each missing-id kind (zone, unit template, item, encounter).
- [ ] `CampaignResumed` on the title installs the decoded Model in its saved phase; in another phase, or with bad data, the Model is unchanged.
- [ ] A Model saved in `CombatActive` resumes in `CombatPaused` with `PauseMenuCursor` 0.
- [ ] `grep -rn "CampaignSave\b\|SavedUnit\|SaveFormat" --include=*.go .` prints nothing.

**Verify:** `go test ./internal/tea ./internal/app` → `ok` for both

**Steps:**

- [ ] **Step 1: Write the failing tests** in `internal/tea/save_test.go`, replacing `validSave`, `mustJSON`, `TestDecodeSave`, `readSave`, `readSaveIn`, `resumeFrom`, `TestResume_RoundTrip`, `TestQuitMidExpedition_ResumesAsAbandoned` and `TestQuitOnResults_KeepsTheClear`:

```go
// midFightModel is testContent's combat fixture with a selection and an
// undo log, the richest state a save holds.
func midFightModel(t *testing.T) Model // combatModel(1) after one DieLockToggled and a DieSelected through Update; SavePath "/x", Settings{VSync: true}, SaveNotice "n"

func TestEncodeSave_LeavesOutTheRunningFields(t *testing.T) {
	data, err := midFightModel(t).EncodeSave()
	// unmarshal into map[string]json.RawMessage: keys exactly "shape" and "model";
	// the "model" object has no non-zero "Content", "Settings", "SavePath" or "SaveNotice"
}

func TestDecodeSave_RoundTrip(t *testing.T) {
	m := midFightModel(t)
	data, _ := m.EncodeSave()
	got, err := DecodeSave(data, testContent())
	// err == nil; reflect.DeepEqual(got.Content, testContent());
	// got.SavePath == "" && got.Settings == model.Settings{} && got.SaveNotice == ""
	again, _ := got.EncodeSave()
	// bytes.Equal(again, data)
}

func TestDecodeSave(t *testing.T) {
	// table of {name, edit func(*Model) or raw []byte, wantErr substring}:
	// "valid" (no error); "empty file" → "corrupt"; "truncated" → "corrupt";
	// "another build" (shape field rewritten to "0000000000000000") → "another build";
	// "unknown zone" (Cleared["zz"]) → `unknown zone "zz"`;
	// "unknown template" (PlayerRoster[1].TemplateID = "dragon") → "unknown unit template";
	// "unknown enemy template" (Combat.EnemyUnits[0].TemplateID = "dragon") → "unknown unit template";
	// "unknown item in bag" → "unknown item"; "unknown item in slot" → "unknown item";
	// "unknown reward item" (RewardOptions = [{Kind: KindItem, ItemID: "x_item"}]) → "unknown item";
	// "unknown encounter" (CurrentEncounterID = "nowhere") → `unknown encounter "nowhere"`.
	// Each error is one line.
}

func TestSaveShape(t *testing.T) {
	type a struct{ X int; Y []string }
	type b struct{ X int; Y []int }
	// shapeOf(reflect.TypeFor[a]()) == shapeOf(reflect.TypeFor[a]()); != shapeOf(reflect.TypeFor[b]());
	// len(SaveShape()) == 16
}

func TestResume_Exact(t *testing.T) {
	// for each of hubModel(), interModel(model.ChoiceReward), and midFightModel(t) with Combat.Phase CombatPaused:
	// data := EncodeSave; titleModel().Update(CampaignResumed{Data: data, Content: testContent(), SavePath: "/p"})
	// re-encodes to data's bytes; SavePath "/p"; Settings equal to titleModel().Settings
}

func TestResume_FightOpensPaused(t *testing.T) {
	// midFightModel (CombatActive, PauseMenuCursor 2) resumed: Combat.Phase == CombatPaused, PauseMenuCursor == 0
}
```

`TestAutosave_Points` and `TestResume_ReplaysLikeTheOriginal` stay until P3a.2 replaces them. Their `check` compares the file's bytes with `r.model.EncodeSave()`, and `resumeFrom` returns the Model in its saved phase, with no hub assertion. `TestSaveErrorReason` and `TestSaveCampaign_*` keep their cases, passing a Model (`hubModel()`) where they passed a `CampaignSave`. In `guard_test.go`, `acCampaignResumed` carries `Data` from `hubModel().EncodeSave()`, and the "invalid save" row breaks it with `Data: []byte("{")`.

- [ ] **Step 2: Run the tests to verify they fail**

Run: `go test ./internal/tea -run 'Save|Resume' 2>&1 | head`
Expected: FAIL to compile (`EncodeSave`, `shapeOf`, `SaveShape` undefined)

- [ ] **Step 3: Implement in `internal/tea/save.go`**
  - `func SaveShape() string`: the first 16 hex digits of the sha256 of `shapeOf(reflect.TypeFor[Model]())`, skipping the top-level fields `Content`, `Settings`, `SavePath` and `SaveNotice`. Compute it once with `sync.OnceValue`.
  - `func shapeOf(t reflect.Type) string`: a deterministic text of the type, made of kind, type name, struct field names in order with their types, map key and elem, slice and array elem (with array length), and `any` for interfaces. A seen set stops recursion.
  - `func (m Model) EncodeSave() ([]byte, error)`: compact `json.Marshal` of `saveFile{Shape: SaveShape(), Model: s}`, where `s` is `m` with the four fields zeroed. `type saveFile struct { Shape string `json:"shape"`; Model Model `json:"model"` }`.
  - `func DecodeSave(data []byte, c template.Content) (Model, error)`: unmarshal; on error `fmt.Errorf("corrupt save: %w", err)`. A shape mismatch gives `errors.New("save from another build")`. Then `checkRefs(m, c)` per the Design's list, with errors worded `unknown zone %q`, `unknown unit template %q`, `unknown item %q`, `unknown encounter %q`. On success it returns the Model with `Content = c`.
  - `SaveCampaign(path string, m Model) model.Cmd`: encode inside the Cmd. An encode error gives `CampaignSaved{Code: 1, Message: SaveErrorReason(err)}`. `writeSave(path string, data []byte) error` keeps its temp-file, fsync and rename steps.
  - `resume(msg)`: on `PhaseMenu`, `DecodeSave(msg.Data, msg.Content)`. On error, return m unchanged. Otherwise take the decoded Model with the running `Version` and `Settings`, `SavePath = msg.SavePath`, and `SaveNotice = ""`. Pause a `PhaseCombat` + `CombatActive` fight with cursor 0.
  - Delete `CampaignSave()` and `ValidateSave`. `SaveErrorReason` keeps "corrupt save" for JSON errors.

- [ ] **Step 4: Switch the callers.** `model.CampaignResumed{Data []byte; Content template.Content; SavePath string}`, with the doc comment saying it resumes the saved Model in its saved phase. `titleState.save` becomes `data []byte`: `loadTitle` keeps the read bytes once `tea.DecodeSave` accepts them, and `resumeCampaign` sends `Data: a.title.data`. In `title_test.go`, `writeUsableSave` writes `m.EncodeSave()` (with `Campaign.Expeditions` set) and returns the Model. `TestLoadTitle` checks `bytes.Equal(got.data, file)`. Its bad-file table becomes "corrupt", "wrong types" (`{"model": 3}`) and "another build" (`{"shape": "x", "model": {}}`). `TestChooseTitle_ContinueResumes` compares `Seed` and `Expeditions` from the returned Model.

- [ ] **Step 5: Run the tests to verify they pass**

Run: `go test ./internal/tea ./internal/app ./internal/sim`
Expected: `ok` for all three. `go build ./...` succeeds.

- [ ] **Step 6: Commit**

```bash
git add internal/tea/save.go internal/tea/save_test.go internal/tea/guard_test.go internal/model/save.go internal/app/title.go internal/app/title_test.go
git commit -m "feat(P3a.1): save the whole Model and resume it exactly"
```

### Task P3a.2: Save after every action

**Goal:** The Runtime writes the save once each action's Cmd chain settles, and Update no longer returns autosaves.

**Files:**
- Modify: `internal/tea/runtime.go` (`Do`, `Send`)
- Modify: `internal/tea/save.go` (`autosave`, delete `withSave` if unused)
- Modify: `internal/tea/model.go` (`CampaignStarted`), `internal/tea/campaign.go` (`startExpedition`, `endExpedition`), `internal/tea/items.go` (hub `ItemDropped`)
- Test: `internal/tea/save_test.go`

**Acceptance Criteria:**
- [ ] After `Send(CampaignStarted)` and after every `DoKey` that is accepted, the file at `SavePath` decodes to the runtime's Model (bytes equal to `r.Model().EncodeSave()`).
- [ ] No `Update` case returns a save Cmd: `grep -n "autosave()" internal/tea/*.go | grep -v _test` lists only the definition and `runtime.go`.
- [ ] A win reached through `DoKey` leaves no file at `SavePath`.
- [ ] A fight saved mid-round, resumed and played on with the same keys ends byte-equal to the original, and undo after resume takes back the pre-save action.
- [ ] `Cheat` and a Model with an empty `SavePath` write nothing.

**Verify:** `go test ./internal/tea -run 'Autosave|Resume|Win' -v 2>&1 | grep -E '^(--- |ok|FAIL)'` → every line `--- PASS` or `ok`

**Steps:**

- [ ] **Step 1: Write the failing tests** in `internal/tea/save_test.go`. They replace `TestAutosave_Points`, `TestAutosave_NoPathNoCmd`, `TestResume_ReplaysLikeTheOriginal` and `TestWin_DeletesSave`. They drive the runtime through `DoKey` (fixed `now`) instead of `dispatch`.

```go
// playFirst takes the first listed CategoryPlay action n times; it fails the test if none is listed.
func playFirst(t *testing.T, r *Runtime, n int, now int64) []ActionKey

func TestAutosave_AfterEveryAction(t *testing.T) {
	r, path, c := savedRuntime(t) // savedRuntime now uses r.Send(CampaignStarted)
	// after Send: file decodes; bytes equal r.Model().EncodeSave()
	// DoKey ZoneSelected "marches", then each key of playFirst(t, r, 30, now):
	// after each, os.ReadFile(path) == r.Model().EncodeSave()
}

func TestAutosave_UpdateReturnsNoSave(t *testing.T) {
	// with SavePath "/never": CampaignStarted, ZoneSelected, a hub ItemDropped and ExpeditionAbandoned
	// through Update return Cmds that write no file at "/never" (run each Cmd; os.Stat → not exist)
}

func TestAutosave_NoPathAndCheatsWriteNothing(t *testing.T) {
	// a runtime on hubModel() (SavePath "") taking a DoKey; a savedRuntime taking a Cheat (ItemGranted):
	// file mtime/bytes unchanged after the cheat; no file created for the empty path
}

func TestResume_MidFightPlaysOnLikeTheOriginal(t *testing.T) {
	r, path, c := savedRuntime(t)
	// DoKey ZoneSelected "marches"; playFirst(t, r, 12, now) — into the fight
	m, _ := titleModel().Update(model.CampaignResumed{Data: fileBytes(path), Content: c, SavePath: path})
	resumed := NewRuntime(m)
	resumed.DoKey(KeyFor[model.PlayerResumed](ActionKey{}), now) // it opened paused
	// for 40 steps: k := first play key of r; r.DoKey(k); resumed.DoKey(k) must be true;
	// then r.Model().EncodeSave() bytes == resumed.Model().EncodeSave() bytes
}

func TestResume_UndoSurvives(t *testing.T) {
	// play to DicePhasePlayerCommand with all dice locked, select and activate one die (DiceActivated),
	// resume from the file, PlayerResumed, then DoKey UndoRequested → true, and
	// Combat.ActivatedDice equals the pre-activation Model's
}

func TestWin_DeletesSaveThroughDo(t *testing.T) {
	// final-zone boss fight (as the old TestWin_DeletesSave's fixture) on a runtime with a SavePath holding "{}":
	// win it through actions (or a Cheat that leaves one enemy at 1 HP, then play keys until PhaseCampaignWon);
	// os.Stat(path) → not exist
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `go test ./internal/tea -run 'Autosave|Resume_MidFight|Resume_Undo|WinThroughDo|DeletesSaveThroughDo'`
Expected: FAIL (`TestAutosave_AfterEveryAction`: the file is not rewritten after play actions)

- [ ] **Step 3: Implement.** `Do` and `Send` end with `r.run(r.model.autosave())` (in `Send`, only on the setup branch). `autosave` returns nil for an empty `SavePath`, `PhaseMenu` or `PhaseCampaignWon`, else `SaveCampaign(m.SavePath, m)`. Remove the returns of `m.autosave()` from `CampaignStarted`, `startExpedition` (it returns the draw alone), `endExpedition` (it returns nil) and the hub `ItemDropped`, and drop their "saves here" comments. Delete `withSave` if nothing uses it. Fix the doc comments that name save points (`endExpedition`, `CampaignSave`'s spec N note, `SavePath` in `model/run.go`).

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./internal/tea ./internal/app ./internal/sim`
Expected: `ok` for all three

- [ ] **Step 5: Commit**

```bash
git add internal/tea/runtime.go internal/tea/save.go internal/tea/model.go internal/tea/campaign.go internal/tea/items.go internal/tea/save_test.go internal/model/run.go
git commit -m "feat(P3a.2): save after every accepted action"
```

### Task P3a.3: Continue in the app

**Goal:** The title offers Continue for any saved state, resuming plays no stale impact sounds, and an app restarted mid-fight lands in the same paused fight.

**Files:**
- Modify: `internal/app/title.go` (`resumeCampaign`)
- Test: `internal/app/title_test.go`

**Acceptance Criteria:**
- [ ] After `resumeCampaign` from a mid-fight save, `a.impacts.Due(fightID(m), m.Combat.Schedule, <after every impact>)` returns 0.
- [ ] A second `titleApp` on the same save path, after the first played into a fight, Continues into `PhaseCombat` with `CombatPaused`, and its Model re-encodes to the first app's bytes.
- [ ] `TestLoadTitle`: a save with another shape hides Continue, says "Saved campaign can't be loaded: save from another build", and leaves the file's bytes unchanged.

**Verify:** `go test ./internal/app -run 'Title|Resume|Campaign' -v 2>&1 | grep -E '^(--- FAIL|ok|FAIL)'` → `ok`

**Steps:**

- [ ] **Step 1: Write the failing tests** in `internal/app/title_test.go`:

```go
func TestResumeCampaign_PrimesImpacts(t *testing.T) {
	// a titleApp starts a campaign, then takes do() keys (zone, fight card, PreviewDone, locks, …)
	// until Combat.Schedule is non-empty; a second titleApp on the same savePath syncs the title and chooses titleContinue;
	// far := the schedule's last Impact() + 1; b.impacts.Due(fightID(m), m.Combat.Schedule, far) == 0
}

func TestCampaignSmoke_CloseMidFightAndContinue(t *testing.T) {
	// first app into a fight as above; second app Continues:
	// Phase == PhaseCombat, Combat.Phase == CombatPaused, and its Model's EncodeSave equals the first's
	// (after pausing the first app's model the same way: compare with Combat.Phase set to CombatPaused, cursor 0)
}
```

Extend `TestLoadTitle` with the "another build" file, checking that `fileBytes` is unchanged after `loadTitle`.

- [ ] **Step 2: Run the tests to verify they fail**

Run: `go test ./internal/app -run 'PrimesImpacts|CloseMidFight'`
Expected: FAIL (`Due` returns the round's impact count)

- [ ] **Step 3: Implement.** In `resumeCampaign`, after the Send succeeds, set `a.impacts = impactTracker{fight: fightID(m), lastSeq: m.Combat.NextActionSeq}`, where `m` is `a.rt.Model()`.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./internal/app`
Expected: `ok`

- [ ] **Step 5: Commit**

```bash
git add internal/app/title.go internal/app/title_test.go
git commit -m "feat(P3a.3): Continue resumes mid-fight without stale impacts"
```

### Task P3a.4: The sim proves every state resumable

**Goal:** The sim's serialize check round-trips each step's Model through the real save codec.

**Files:**
- Modify: `internal/sim/invariants.go` (`checkSerialize`)
- Create: `internal/sim/invariants_test.go`

**Acceptance Criteria:**
- [ ] `checkSerialize(m)` reports a `serialize` violation when `EncodeSave`, `DecodeSave(…, m.Content)` or the re-encode fails, or when the re-encode's bytes differ.
- [ ] `go run ./cmd/sim -runs 200` reports no `serialize` violation.

**Verify:** `go test ./internal/sim && go run ./cmd/sim -runs 200 2>&1 | grep -c serialize` → `ok` then `0`

**Steps:**

- [ ] **Step 1: Write the failing test**

```go
func TestCheckSerialize_UsesTheSaveCodec(t *testing.T) {
	// a valid Model of the sim's content passes (no violations);
	// the same Model with PlayerRoster[0].TemplateID = "nope" yields one Violation{Rule: "serialize"}
	// whose Detail contains `unknown unit template "nope"` (plain JSON would pass it)
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/sim -run TestCheckSerialize_UsesTheSaveCodec`
Expected: FAIL (no violation for the unknown template)

- [ ] **Step 3: Implement `checkSerialize(m tea.Model) []Violation`.** Keep the `unserializable` walk, and replace `roundTrip(stripContent(m))` with encode, decode against `m.Content`, and re-encode, comparing bytes. `roundTrip` stays: `checkContent` uses it. `stripContent` stays for `checkUnchanged`.

- [ ] **Step 4: Run the tests and the sim**

Run: `go test ./internal/sim && go run ./cmd/sim -runs 200 2>&1 | grep -c serialize`
Expected: `ok`, then `0`

- [ ] **Step 5: Commit**

```bash
git add internal/sim/invariants.go internal/sim/invariants_test.go
git commit -m "test(P3a.4): sim round-trips every state through the save"
```
