package renderer

import (
	"fmt"
	"image"
	"image/color"
	"slices"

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

// Keyword marker colors, one per stage group (spec Q, Q5: Slice & Dice
// gives each keyword its own icon; with no icon art, the group's color
// stands in and the hover sidebar names the keyword).
var (
	markerTargeting = color.RGBA{255, 140, 40, 255}  // orange: who a face hits
	markerPips      = color.RGBA{255, 215, 60, 255}  // gold: pips, rewrite, copy
	markerHit       = color.RGBA{255, 90, 200, 255}  // magenta: on the hit
	markerSelf      = color.RGBA{80, 200, 255, 255}  // sky: on the user
	markerOther     = color.RGBA{225, 225, 225, 255} // light gray: dice, sides, after use, death
)

const (
	maxKeywordMarkers = 4 // corners of a face (Slice & Dice draws no more)
	markerSize        = 7
	markerInset       = 3 // clear of the 2px frame
)

// KeywordMarkers is the marker color of each distinct keyword on face, in
// authored order, at most maxKeywordMarkers. A blank face has none: its red
// X runs corner to corner.
func KeywordMarkers(face entity.DieFace) []color.RGBA {
	if face.Type == entity.DieBlank {
		return nil
	}
	var seen []entity.Keyword
	var out []color.RGBA
	for _, k := range face.Keywords {
		if len(out) == maxKeywordMarkers {
			break
		}
		if slices.Contains(seen, k) {
			continue
		}
		seen = append(seen, k)
		out = append(out, keywordMarkerColor(k))
	}
	return out
}

// keywordMarkerColor is k's stage group color; the first matching group in
// the order targeting, pips (with rewrite and copy), hit, self wins.
func keywordMarkerColor(k entity.Keyword) color.RGBA {
	st := k.Info().Stages
	switch {
	case st&entity.StageTargeting != 0:
		return markerTargeting
	case st&(entity.StagePips|entity.StageRewrite|entity.StageCopy) != 0:
		return markerPips
	case st&entity.StageHit != 0:
		return markerHit
	case st&entity.StageSelf != 0:
		return markerSelf
	}
	return markerOther
}

// KeywordMarkerRects places n markers (clamped to 0..4) in box's corners,
// in Slice & Dice's order: bottom-left, top-left, top-right, bottom-right.
// Each sits markerInset inside the box, clear of the frame and of the
// centered pips label.
func KeywordMarkerRects(box image.Rectangle, n int) []image.Rectangle {
	n = min(max(n, 0), maxKeywordMarkers)
	lo, hiX, hiY := markerInset, box.Dx()-markerInset-markerSize, box.Dy()-markerInset-markerSize
	corners := [maxKeywordMarkers]image.Point{{lo, hiY}, {lo, lo}, {hiX, lo}, {hiX, hiY}}
	out := make([]image.Rectangle, n)
	for i := range n {
		p := box.Min.Add(corners[i])
		out[i] = image.Rectangle{Min: p, Max: p.Add(image.Pt(markerSize, markerSize))}
	}
	return out
}
