package entity

import "slices"

// DieType represents the type of effect a die produces.
type DieType string

const (
	DieDamage DieType = "damage"
	DieShield DieType = "shield"
	DieHeal   DieType = "heal"
	DieBlank  DieType = "blank"
	DieMana   DieType = "mana" // adds its value to the party mana pool (spec K)
)

// DieFace represents a single face on a die.
type DieFace struct {
	Type     DieType
	Value    int
	Keywords []Keyword // in authored order; nil when none
}

// Has reports whether f carries keyword k.
func (f DieFace) Has(k Keyword) bool { return slices.Contains(f.Keywords, k) }

// UseLimit is how many uses the face takes before its die is used: 4 with
// quad use, 2 with double use, else 1 (Ref §10).
func (f DieFace) UseLimit() int {
	switch {
	case f.Has(KeywordQuadUse):
		return 4
	case f.Has(KeywordDoubleUse):
		return 2
	}
	return 1
}

// Equal reports whether f and g have the same type, value and keywords in the
// same order. Nil and empty keyword lists are equal.
func (f DieFace) Equal(g DieFace) bool {
	return f.Type == g.Type && f.Value == g.Value && slices.Equal(f.Keywords, g.Keywords)
}

// CopyFaces returns a deep copy of faces. Nil stays nil.
func CopyFaces(faces []DieFace) []DieFace {
	if faces == nil {
		return nil
	}
	out := make([]DieFace, len(faces))
	for i, f := range faces {
		out[i] = DieFace{Type: f.Type, Value: f.Value, Keywords: slices.Clone(f.Keywords)}
	}
	return out
}

// Die represents a die template with multiple faces.
type Die struct {
	Faces []DieFace
}

// RolledDie represents a rolled die with current state.
type RolledDie struct {
	Faces     []DieFace // All faces on this die
	FaceIndex int       // Current face index
	Locked    bool      // Whether locked from rerolling
	Fired     bool      // Whether this die has been activated/spent
	Uses      int       // this turn's uses of a multi-use die (Ref §10)
}

// CurrentFace returns the die face at the current index.
func (rd RolledDie) CurrentFace() DieFace {
	if rd.FaceIndex < 0 || rd.FaceIndex >= len(rd.Faces) {
		return DieFace{Type: DieBlank, Value: 0}
	}
	return rd.Faces[rd.FaceIndex]
}

// Type returns the type of the current face.
func (rd RolledDie) Type() DieType { return rd.CurrentFace().Type }

// Value returns the value of the current face.
func (rd RolledDie) Value() int { return rd.CurrentFace().Value }

// Spent reports whether the die has nothing left to do this turn: it fired,
// or its face is blank. The zero value (no die) is spent.
func (rd RolledDie) Spent() bool { return rd.Fired || rd.Type() == DieBlank }
