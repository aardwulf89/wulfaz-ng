package template

import (
	"strings"
	"testing"

	"wulfaz/internal/entity"

	kdl "github.com/sblinch/kdl-go"
)

func TestParseDieType(t *testing.T) {
	tests := []struct {
		input   string
		want    entity.DieType
		wantErr bool
	}{
		{"damage", entity.DieDamage, false},
		{"shield", entity.DieShield, false},
		{"heal", entity.DieHeal, false},
		{"blank", entity.DieBlank, false},
		{"mana", entity.DieMana, false},
		{"unknown", "", true},
	}
	for _, tt := range tests {
		got, err := parseDieType(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("parseDieType(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
		}
		if got != tt.want {
			t.Errorf("parseDieType(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

// parseUnitNode parses the first node of src with parseUnit.
func parseUnitNode(t *testing.T, src, filename string) (entity.Unit, error) {
	t.Helper()
	doc, err := kdl.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse KDL: %v", err)
	}
	return parseUnit(doc.Nodes[0], filename)
}

func TestParseUnit_Die(t *testing.T) {
	u, err := parseUnitNode(t, `unit id="x" {
        die {
            face "damage" 5
            face "damage" 8
            face "blank"
        }
    }`, "test.kdl")
	if err != nil {
		t.Fatalf("parseUnit: %v", err)
	}
	if len(u.Die.Faces) != 3 {
		t.Fatalf("expected 3 faces, got %d", len(u.Die.Faces))
	}
	if u.Die.Faces[0].Type != entity.DieDamage || u.Die.Faces[0].Value != 5 {
		t.Errorf("Die.Faces[0] = %+v, want damage/5", u.Die.Faces[0])
	}
	if u.Die.Faces[2].Type != entity.DieBlank {
		t.Errorf("Die.Faces[2].Type = %v, want blank", u.Die.Faces[2].Type)
	}
}

func TestParseUnit_NoDie(t *testing.T) {
	u, err := parseUnitNode(t, `unit id="x" {
        health 100
    }`, "test.kdl")
	if err != nil {
		t.Fatalf("parseUnit: %v", err)
	}
	if u.HasDie() {
		t.Errorf("expected no die for unit without die, got %+v", u.Die)
	}
}

func TestParseUnit_RejectsDiceBlock(t *testing.T) {
	_, err := parseUnitNode(t, `unit id="x" {
        dice {
            die {
                face "damage" 1
            }
        }
    }`, "old.kdl")
	if err == nil || !strings.Contains(err.Error(), "old.kdl") || !strings.Contains(err.Error(), "dice") {
		t.Fatalf("err = %v, want a parse error naming old.kdl and dice", err)
	}
}

func TestParseUnit_RejectsTwoDieNodes(t *testing.T) {
	_, err := parseUnitNode(t, `unit id="x" {
        die {
            face "damage" 3
        }
        die {
            face "shield" 2
        }
    }`, "two.kdl")
	if err == nil || !strings.Contains(err.Error(), "two.kdl") || !strings.Contains(err.Error(), "die") {
		t.Fatalf("err = %v, want a parse error naming two.kdl and die", err)
	}
}
