# Type-coded Gameplay Dice Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers-extended-cc:subagent-driven-development (recommended) or superpowers-extended-cc:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make board dice show a type letter + value colored by type (`D3` red, `H2` green, `S1` blue) matching the right panel, instead of a plain white number.

**Architecture:** Extract the canonical type→label and type→color mapping into a new shared file in `ui/renderer` (single source of truth). The board renderer uses it to draw a colored label inside each die box; the right panel is refactored to consume the same helpers so the two cannot drift.

**Tech Stack:** Go, Ebitengine v2 (`text/v2`, `vector`), pixel font via existing `DrawTextColor`.

**User decisions (already made):**
- Approach A: single source of truth in `ui/renderer`, panel refactored to use it (not local duplication).
- Type color goes on the **letter+number text only**; box outline keeps encoding state (locked/selected/fired).
- Blank faces keep the existing **red X graphic** on the board (unchanged).

---

### Task 1: Shared die cosmetics (label + color)

**Goal:** Add a single source of truth for die type → display label and die type → color in `ui/renderer`, with unit tests.

**Files:**
- Create: `ui/renderer/dieface.go`
- Test: `ui/renderer/dieface_test.go`

**Acceptance Criteria:**
- [ ] `DieFaceLabel` returns `"D3"`, `"H2"`, `"S1"`, `"x"` (blank), `"?"` (unknown).
- [ ] `DieTypeColor` returns damage `#FF5050`, heal `#50FF8C`, shield `#508CFF`, blank/unknown gray `#646464`.
- [ ] Tests pass; `go build ./...` and `go vet ./...` clean.

**Verify:** `go test ./ui/renderer/ -run 'TestDieFaceLabel|TestDieTypeColor' -v` → PASS

**Steps:**

- [ ] **Step 1: Write the failing tests**

Create `ui/renderer/dieface_test.go`:

```go
package renderer

import (
	"image/color"
	"testing"

	"wulfaz/internal/entity"
)

func TestDieFaceLabel(t *testing.T) {
	tests := []struct {
		name string
		face entity.DieFace
		want string
	}{
		{"damage", entity.DieFace{Type: entity.DieDamage, Value: 3}, "D3"},
		{"heal", entity.DieFace{Type: entity.DieHeal, Value: 2}, "H2"},
		{"shield", entity.DieFace{Type: entity.DieShield, Value: 1}, "S1"},
		{"blank", entity.DieFace{Type: entity.DieBlank, Value: 0}, "x"},
		{"unknown", entity.DieFace{Type: entity.DieType("weird"), Value: 5}, "?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DieFaceLabel(tt.face); got != tt.want {
				t.Errorf("DieFaceLabel(%+v) = %q, want %q", tt.face, got, tt.want)
			}
		})
	}
}

func TestDieTypeColor(t *testing.T) {
	tests := []struct {
		name string
		typ  entity.DieType
		want color.Color
	}{
		{"damage", entity.DieDamage, color.RGBA{255, 80, 80, 255}},
		{"heal", entity.DieHeal, color.RGBA{80, 255, 140, 255}},
		{"shield", entity.DieShield, color.RGBA{80, 140, 255, 255}},
		{"blank", entity.DieBlank, color.RGBA{100, 100, 100, 255}},
		{"unknown", entity.DieType("weird"), color.RGBA{100, 100, 100, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DieTypeColor(tt.typ); got != tt.want {
				t.Errorf("DieTypeColor(%v) = %v, want %v", tt.typ, got, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./ui/renderer/ -run 'TestDieFaceLabel|TestDieTypeColor' -v`
Expected: FAIL / build error — `undefined: DieFaceLabel`, `undefined: DieTypeColor`.

- [ ] **Step 3: Write the implementation**

Create `ui/renderer/dieface.go`:

```go
package renderer

import (
	"fmt"
	"image/color"

	"wulfaz/internal/entity"
)

// Canonical die type colors — single source of truth, shared by the board
// renderer and the right panel (dicenet). Matches the panel's original values.
var (
	colorDieDamage    = color.RGBA{255, 80, 80, 255}   // #FF5050 red
	colorDieHeal      = color.RGBA{80, 255, 140, 255}  // #50FF8C green
	colorDieShield    = color.RGBA{80, 140, 255, 255}  // #508CFF blue
	colorDieBlankType = color.RGBA{100, 100, 100, 255} // #646464 gray
)

// DieFaceLabel returns the display label for a die face:
// "D3" (damage), "H2" (heal), "S1" (shield), "x" (blank), "?" (unknown).
func DieFaceLabel(face entity.DieFace) string {
	switch face.Type {
	case entity.DieDamage:
		return fmt.Sprintf("D%d", face.Value)
	case entity.DieHeal:
		return fmt.Sprintf("H%d", face.Value)
	case entity.DieShield:
		return fmt.Sprintf("S%d", face.Value)
	case entity.DieBlank:
		return "x"
	default:
		return "?"
	}
}

// DieTypeColor returns the canonical color for a die type.
// Blank and unknown types return gray.
func DieTypeColor(t entity.DieType) color.Color {
	switch t {
	case entity.DieDamage:
		return colorDieDamage
	case entity.DieHeal:
		return colorDieHeal
	case entity.DieShield:
		return colorDieShield
	default: // DieBlank and any unknown type
		return colorDieBlankType
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./ui/renderer/ -run 'TestDieFaceLabel|TestDieTypeColor' -v`
Expected: PASS (all subtests).

- [ ] **Step 5: Build + vet**

Run: `go build ./... && go vet ./...`
Expected: no output, exit 0.

- [ ] **Step 6: Commit**

```bash
git add ui/renderer/dieface.go ui/renderer/dieface_test.go
git commit -m "Add shared die label/color cosmetics in ui/renderer"
```

---

### Task 2: Board dice render colored type label

**Goal:** Replace the plain white number on board dice with the type-colored label from Task 1; blanks keep the red X; outline state logic untouched.

**Files:**
- Modify: `ui/renderer/ebiten.go` (`drawDieBox` content branch ~line 191-196; replace `drawPips` ~line 201-208)

**Acceptance Criteria:**
- [ ] Non-blank board dice draw `DieFaceLabel(face)` centered, colored via `DieTypeColor(face.Type)`.
- [ ] Blank faces still draw the red X (`drawRedX`).
- [ ] `getDieState`/outline drawing unchanged; `drawPips` removed with no dangling references.
- [ ] `go build ./...` and `go vet ./...` clean.

**Verify:** `go build ./... && go vet ./...` → exit 0 (no unused-import or undefined-symbol errors)

**Steps:**

- [ ] **Step 1: Replace the content branch in `drawDieBox`**

Find (in `ui/renderer/ebiten.go`, inside `drawDieBox`):

```go
	// Content: pips, X for blank, or number
	if face.Type == entity.DieBlank {
		drawRedX(screen, x, y)
	} else {
		drawPips(screen, x, y, face.Value)
	}
```

Replace with:

```go
	// Content: red X for blank, colored type label otherwise
	if face.Type == entity.DieBlank {
		drawRedX(screen, x, y)
	} else {
		drawDieLabel(screen, x, y, face)
	}
```

- [ ] **Step 2: Replace `drawPips` with `drawDieLabel`**

Find:

```go
// drawPips draws the die value as a centered number.
func drawPips(screen *ebiten.Image, x, y float32, count int) {
	s := fmt.Sprintf("%d", count)
	textW := MeasureTextWidth(s)
	cx := int(x) + DieBoxSize/2 - textW/2
	cy := int(y) + DieBoxSize/2 - FontSize/2
	DrawText(screen, s, cx, cy)
}
```

Replace with:

```go
// drawDieLabel draws the die's type label (e.g. "D3") centered in the box,
// colored by type to match the right panel.
func drawDieLabel(screen *ebiten.Image, x, y float32, face entity.DieFace) {
	s := DieFaceLabel(face)
	textW := MeasureTextWidth(s)
	cx := int(x) + DieBoxSize/2 - textW/2
	cy := int(y) + DieBoxSize/2 - FontSize/2
	DrawTextColor(screen, s, cx, cy, DieTypeColor(face.Type))
}
```

Note: `fmt` stays imported in `ebiten.go` (used elsewhere in the file). `DrawText` is still used elsewhere in the file, so its definition stays.

- [ ] **Step 3: Build + vet**

Run: `go build ./... && go vet ./...`
Expected: no output, exit 0. (Confirms no dangling `drawPips` reference and `entity`/`DrawTextColor` resolve.)

- [ ] **Step 4: Commit**

```bash
git add ui/renderer/ebiten.go
git commit -m "Render type-coded label on board dice"
```

---

### Task 3: Refactor right panel to use shared cosmetics

**Goal:** Point the right panel (dicenet) at the shared `DieFaceLabel`/`DieTypeColor` and delete its duplicate private label/color code, so panel and board share one definition.

**Files:**
- Modify: `ui/layout/dicenet.go` (imports; `RenderDiceNet` body ~line 80-81; remove `colorDiceNetDmg/Heal/Shld/Blank` vars ~line 30-33; remove `formatDieFaceLabel` ~line 149-164 and `getDieFaceColor` ~line 166-180)

**Acceptance Criteria:**
- [ ] `RenderDiceNet` uses `renderer.DieFaceLabel` and `renderer.DieTypeColor`.
- [ ] Duplicate private color vars and the two private functions are deleted.
- [ ] Panel-only colors (`colorDiceNetBg`, `colorDiceNetCell`, `colorDiceNetGrid`) remain.
- [ ] Unused `fmt` import removed from `dicenet.go`.
- [ ] `go build ./...` and `go vet ./...` clean; panel renders identically to before.

**Verify:** `go build ./... && go vet ./...` → exit 0

**Steps:**

- [ ] **Step 1: Update imports in `ui/layout/dicenet.go`**

Find:

```go
import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"wulfaz/internal/entity"
)
```

Replace with (drop `fmt`, add `wulfaz/ui/renderer`):

```go
import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"wulfaz/internal/entity"
	"wulfaz/ui/renderer"
)
```

- [ ] **Step 2: Use shared helpers in `RenderDiceNet`**

Find:

```go
		label := formatDieFaceLabel(faces[i])
		c := getDieFaceColor(faces[i].Type)
```

Replace with:

```go
		label := renderer.DieFaceLabel(faces[i])
		c := renderer.DieTypeColor(faces[i].Type)
```

- [ ] **Step 3: Delete the duplicate color vars**

Find and delete these four lines from the `var (...)` block (keep `colorDiceNetBg`, `colorDiceNetCell`, `colorDiceNetGrid`):

```go
	colorDiceNetDmg   = color.RGBA{255, 80, 80, 255}   // #FF5050 red damage
	colorDiceNetHeal  = color.RGBA{80, 255, 140, 255}  // #50FF8C green heal
	colorDiceNetShld  = color.RGBA{80, 140, 255, 255}  // #508CFF blue shield
	colorDiceNetBlank = color.RGBA{100, 100, 100, 255} // #646464 gray blank
```

- [ ] **Step 4: Delete the two now-unused private functions**

Delete `formatDieFaceLabel` (the whole `// formatDieFaceLabel ...` doc comment + function) and `getDieFaceColor` (its doc comment + function) from `ui/layout/dicenet.go`.

- [ ] **Step 5: Build + vet**

Run: `go build ./... && go vet ./...`
Expected: no output, exit 0. (Confirms no unused `fmt`/`color` issues, no dangling references, no import cycle.)

- [ ] **Step 6: Commit**

```bash
git add ui/layout/dicenet.go
git commit -m "Refactor dice panel to use shared die cosmetics"
```

---

## Final Verification (after all tasks)

- [ ] `go test ./... 2>&1 | tail -20` → no failures.
- [ ] `go build ./... && go vet ./...` → exit 0.
- [ ] Visual check via `/run` skill: board dice show colored letter+number (`D3`/`H2`/`S1`) matching the panel; blanks show red X; die outline still reflects locked/selected/fired state.
