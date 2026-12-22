package reactive

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// A package that sees a type like Store[T] in a struct compiles every
// method it has, called or not, for each T: an app of many packages around
// one struct of state compiles them in each. So such a type has only its
// public methods. What they do, where it needs no T, is a plain type's,
// as storeCore; what runs a node is a type of its own that only the
// constructor names, as memoRun.
func TestGenericTypesHaveOnlyPublicMethods(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	generic := 0
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, e.Name(), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil {
				continue
			}
			on := fn.Recv.List[0].Type
			if p, ok := on.(*ast.StarExpr); ok {
				on = p.X
			}
			var name string
			switch x := on.(type) {
			case *ast.IndexExpr:
				name = x.X.(*ast.Ident).Name
			case *ast.IndexListExpr:
				name = x.X.(*ast.Ident).Name
			default:
				continue
			}
			if !ast.IsExported(name) {
				continue
			}
			generic++
			if !fn.Name.IsExported() {
				t.Errorf("%s: %s.%s is compiled by every package that sees a %s, for each type it holds: make it a function of the untyped part, or a method of a type only the constructor names", fset.Position(fn.Pos()), name, fn.Name.Name, name)
			}
		}
	}
	if generic == 0 {
		t.Fatal("found no methods of generic types")
	}
}
