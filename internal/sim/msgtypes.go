// Package sim plays seeded runs headless (spec J): a bot picks from
// tea.Actions, invariants are checked every step, and many runs aggregate
// into a report. Layer 5, above tea.
package sim

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"wulfaz/internal/model"
)

// MsgKinds parses the Go source in modelDir (the model package) and maps
// every Msg type name to the kind its msgKind method returns. Tests use it
// to enumerate Msgs without a hand-kept list.
func MsgKinds(modelDir string) (map[string]model.Kind, error) {
	byName := map[string]model.Kind{
		"KindInput": model.KindInput, "KindTimed": model.KindTimed,
		"KindResult": model.KindResult, "KindSetup": model.KindSetup,
		"KindCheat": model.KindCheat, "KindView": model.KindView,
	}
	fset := token.NewFileSet()
	paths, err := filepath.Glob(filepath.Join(modelDir, "*.go"))
	if err != nil {
		return nil, err
	}
	out := map[string]model.Kind{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, err
		}
		{
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Name.Name != "msgKind" || fn.Recv == nil {
					continue
				}
				recv, ok := fn.Recv.List[0].Type.(*ast.Ident)
				if !ok {
					return nil, fmt.Errorf("%s: msgKind receiver is not a plain type", fset.Position(fn.Pos()))
				}
				kind, err := returnedKind(fn, byName)
				if err != nil {
					return nil, fmt.Errorf("%s: %s: %w", fset.Position(fn.Pos()), recv.Name, err)
				}
				out[recv.Name] = kind
			}
		}
	}
	return out, nil
}

// returnedKind reads the Kind constant of a body that is exactly `return KindX`.
func returnedKind(fn *ast.FuncDecl, byName map[string]model.Kind) (model.Kind, error) {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return 0, fmt.Errorf("msgKind body must be a single return")
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return 0, fmt.Errorf("msgKind body must be a single return")
	}
	id, ok := ret.Results[0].(*ast.Ident)
	if !ok {
		return 0, fmt.Errorf("msgKind must return a Kind constant")
	}
	k, ok := byName[id.Name]
	if !ok {
		return 0, fmt.Errorf("unknown Kind %s", id.Name)
	}
	return k, nil
}
