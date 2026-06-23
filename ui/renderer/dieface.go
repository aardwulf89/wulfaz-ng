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
