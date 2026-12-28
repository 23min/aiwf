package policies

import (
	"go/ast"
	"go/parser"
	"go/token"
)

// delegationTrailers names the gitops constants for the trailers that record a
// human acting through an agent.
var delegationTrailers = map[string]bool{
	"TrailerPrincipal":    true,
	"TrailerOnBehalfOf":   true,
	"TrailerAuthorizedBy": true,
}

// PolicyNoDelegationTrailerWrites asserts that no non-test code builds a
// trailer whose key is one of delegationTrailers: a verb records its human
// actor and nothing else about who acted (ADR-0059). Code that reads them, for
// the commits older releases wrote, names the constants outside a Key field and
// does not match.
func PolicyNoDelegationTrailerWrites(root string) ([]Violation, error) {
	files, err := WalkGoFiles(root, true)
	if err != nil { //coverage:ignore defensive: WalkGoFiles errors only when the scan root is unreadable, which every other policy in this package would fail on first
		return nil, err
	}
	var out []Violation
	fset := token.NewFileSet()
	for _, f := range files {
		astFile, perr := parser.ParseFile(fset, f.AbsPath, f.Contents, parser.AllErrors)
		if perr != nil { //coverage:ignore defensive: the tree under scan compiles, so a parse failure needs a file edited mid-run
			continue
		}
		ast.Inspect(astFile, func(n ast.Node) bool {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			if field, isIdent := kv.Key.(*ast.Ident); !isIdent || field.Name != "Key" {
				return true
			}
			sel, ok := kv.Value.(*ast.SelectorExpr)
			if !ok || !delegationTrailers[sel.Sel.Name] {
				return true
			}
			out = append(out, Violation{
				Policy: "no-delegation-trailer-writes",
				File:   f.Path,
				Line:   fset.Position(kv.Pos()).Line,
				Detail: "builds a " + sel.Sel.Name + " trailer; a verb records only its human actor (ADR-0059)",
			})
			return true
		})
	}
	return out, nil
}
