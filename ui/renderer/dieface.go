package renderer

import (
	"fmt"
	"image/color"

	"wulfaz/internal/entity"
)

// Canonical die type colors — single source of truth, shared by the board
// renderer and the right panel (dicenet).
var (
	colorDieDamage    = color.RGBA{255, 80, 80, 255}   // #FF5050 red
	colorDieHeal      = color.RGBA{80, 255, 140, 255}  // #50FF8C green
	colorDieShield    = color.RGBA{80, 140, 255, 255}  // #508CFF blue
	colorDieBlankType = color.RGBA{100, 100, 100, 255} // #646464 gray
	colorDieMana      = color.RGBA{176, 112, 255, 255} // #B070FF violet
)

// DieFaceLabel is the face's label at its own value (see PipsLabel).
func DieFaceLabel(face entity.DieFace) string {
	return PipsLabel(face, face.Value)
}

// PipsLabel is the display label for a face showing pips: its type letter
// and the pips, "D3" (damage), "H2" (heal), "S1" (shield), "M2" (mana); "x"
// for blank and "?" for an unknown type. In a fight pips is the computed
// value (resolve.FacePips), so keywords like steel show in the label.
func PipsLabel(face entity.DieFace, pips int) string {
	switch face.Type {
	case entity.DieDamage:
		return fmt.Sprintf("D%d", pips)
	case entity.DieHeal:
		return fmt.Sprintf("H%d", pips)
	case entity.DieShield:
		return fmt.Sprintf("S%d", pips)
	case entity.DieMana:
		return fmt.Sprintf("M%d", pips)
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
	case entity.DieMana:
		return colorDieMana
	case entity.DieBlank:
		return colorDieBlankType
	default: // any unknown type
		return colorDieBlankType
	}
}
