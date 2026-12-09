# Wulfaz

Fantasy dice autobattler roguelike in Go using TEA (The Elm Architecture).

## Project Structure

```
Layer 5 (top):    sim
Layer 4:          tea
Layer 3:          model   resolve
Layer 2:          effect  template
Layer 1:          event
Layer 0 (bottom): entity
Foundation:       core
```

A package may only import from strictly lower layers or `core`.
Permitted same-layer edge: `resolve → model`.
`app` and `ui` sit above all layers and are unconstrained.
New `internal/` packages must be assigned a layer here before use.
Templates in `data/templates/` as KDL 1.0 *NOT* 2.0.

## Reference Docs

UI widgets, layouts, and visual components use Ebitenui. The Go module cache source, at the versions pinned in `go.mod`, is the source of truth for both. Do not rely on training data.

Before writing or modifying UI code, glob the module source for the relevant widget/layout/API and read it. `$MOD` is `$(go env GOMODCACHE)`.

- Widget/layout source: `$MOD/github.com/ebitenui/ebitenui@v0.7.3/widget/`; check `<Widget>Options` for opts
- Working examples: `$MOD/github.com/ebitenui/ebitenui@v0.7.3/_examples/widget_demos/`
- Ebitengine source (incl. `audio/`) + examples: `$MOD/github.com/hajimehoshi/ebiten/v2@v2.10.6/`

When `go.mod` bumps a version, use the new version's path.

If no ref exists, ask before proceeding.

## Code Navigation

This repo has a codebase-memory MCP index. Query it first, before grepping or reading files:

- Find symbols with `search_graph`, callers and callees with `trace_path`, source with `get_code_snippet`, and file structure with `get_file_outline`.
- Grep or read files only when the index doesn't have what you need: literals, comments, non-code files, or a gap that `check_index_coverage` reports.
- After large edits, re-index (`index_repository`) if a query returns stale results.
- Failure mode: a skill or plan says "read the file", "grep for X" or "read the brief's code", and you reach for `sed`, `grep` or Read on Go code. This rule wins over that wording. Get symbols, structs and handlers from the index. A skill that says "read" means "look at"; it does not choose the tool.

---

## TEA Principles

### P1: State is Data
Serialize it, compare it, copy it. `fmt.Printf("%+v", state)` shows everything.

### P2: Time is Events
Same initial state + same Msg sequence = same result. Always.

### P3: Effects are Described
Update returns Cmd descriptions. Runtime executes them.

### P4: No Mutation
If anyone else can change what you hold, you have a bug. Clone slices and maps before modifying.

### P5: Explicit Over Implicit
Trace any action to its effects by reading linearly.

---

## Core Types

```go
type Model struct { Version int; /* all state */ }  // Value type, serializable
type Msg interface { msgKind() Kind }                // Sealed, past-tense
type Cmd func() Msg                                  // Effect thunk
type Sub struct { ID string; Run func(context.Context) <-chan Msg }

func Init(flags Flags) (Model, Cmd)
func (m Model) Update(msg Msg) (Model, Cmd)          // PURE
func (m Model) View() UI                             // PURE
func (m Model) Subscriptions() []Sub
```

---

## Rules

### Model
- Struct with `Version` first field
- Value type (never pointer)
- Only: primitives, strings, slices, maps, structs
- Never: functions, channels, mutexes, pointers
- Optional fields: `HasX bool` pattern, not pointers

### Msg
- Past-tense: `DiceRolled`, `CombatStarted` — not `RollDice`
- Sealed: unexported `msgKind() Kind` method (the Kind says who may send it)
- Carry results: `DiceRolled{Values: []int}` not `{Count: int}`
- Serializable: no `error` type, use `Code int, Message string`
- Defined in `model` package; `tea` consumes Msgs but must not define them (would force upward imports)

### Update
- Pure: same input → same output
- Value receiver, exhaustive type switch
- Copy slices/maps before modification
- Never: IO, logging, random, global state

### Cmd
- Thunk `func() Msg`, executed only by runtime
- No ordering when batched

### Rejection tests
- A test that Update ignores a Msg is a row in `internal/tea/guard_test.go`: an `accepted` fixture plus one break. `assertGuard` checks that the fixture is accepted first, so the test can't pass because an earlier guard fired.
- Build combat fixtures from `commandModel()` (and `lockedModel`, `selectedModel`). Don't hand-build a Model for a rejection test.

---

## Task Pattern

Sequential effects use intermediate Msgs:

```go
case LoadRequested:
    return m, ReadFile(path)
case FileRead:
    return m, Parse(msg.Data)
case Parsed:
    m.State = msg.Result
    return m, nil
```

Not chained in Cmd — breaks testability, visibility, replay.

---

## Verify Before Completing

- [ ] Model: no pointers, has Version, value receivers
- [ ] Msgs: past-tense, serializable, carry results
- [ ] Update: pure, exhaustive switch, copies collections
- [ ] Sequential effects: Task Pattern
- [ ] `json.Marshal(model)` works
- [ ] Imports: every `internal/` import targets a lower layer or permitted same-layer edge (see Project Structure)
- [ ] Ebitengine/Ebitenui calls verified against module cache source (see Reference Docs)
