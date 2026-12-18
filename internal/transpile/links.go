package transpile

import (
	"go/ast"
	"go/types"

	"github.com/yspoof/templstack/internal/routes"
)

// Typed links: the functions of the links file the route generator writes
// are translated as any function of another package. A link of a string,
// an int, a rest or an optional string parameter translates; one whose
// parameter has a type of the application writes it with MarshalText and
// checks it with UnmarshalText, generic or not, which run on the server
// only.

// typedLink rejects the call c of fn, declared in d, when fn is such a
// link, with what to write instead, and reports whether it rejected.
func (t *translator) typedLink(c *ast.CallExpr, fn *types.Func, d funcDecl) bool {
	if t.fileName(d.file) != routes.LinksFileName || !ast.IsGenerated(d.file) {
		return false
	}
	for v := range fn.Signature().Params().Variables() {
		typ := v.Type()
		if p, ok := typ.(*types.Pointer); ok {
			typ = p.Elem() // an optional parameter
		}
		switch types.Unalias(typ).(type) {
		case *types.Named, *types.TypeParam:
			t.fail(c.Pos(), "calling "+t.goName(fn)+", whose parameter "+v.Name()+" has a type of the application,"+notSupported+
				": the link writes it with MarshalText and checks it with UnmarshalText, which run on the server only; "+
				"to link to the page from the browser, give its parameter the type string or int")
			return true
		}
	}
	return false
}
