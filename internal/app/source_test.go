package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/sim"
)

// appMsgAllowlist names the game Msgs the app may build itself, as
// "<file>: <Msg>", each with its reason.
var appMsgAllowlist = map[string]string{
	"shot.go: FightWon": "env-gated dev screenshot hook (WULFAZ_SHOT) wins fights to reach item screens",
}

// Backstop 1 (spec J): the app selects player input from tea.Actions and
// never builds an Input, Result, Timed or Cheat Msg or calls Update itself,
// so it can't send anything the bot can't do.
func TestAppBuildsNoGameMsgs(t *testing.T) {
	kinds, err := sim.MsgKinds("../model")
	if err != nil {
		t.Fatal(err)
	}
	forbidden := map[model.Kind]bool{model.KindInput: true, model.KindResult: true, model.KindTimed: true, model.KindCheat: true}
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				sel, ok := n.Type.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "model" {
					return true
				}
				name := sel.Sel.Name
				if k, isMsg := kinds[name]; isMsg && forbidden[k] {
					if _, ok := appMsgAllowlist[path+": "+name]; !ok {
						t.Errorf("%s: app builds model.%s (%v); select it from tea.Actions instead", fset.Position(n.Pos()), name, k)
					}
				}
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Update" && len(n.Args) == 1 {
					t.Errorf("%s: app calls Update; dispatch through tea.Runtime", fset.Position(n.Pos()))
				}
			}
			return true
		})
	}
}
