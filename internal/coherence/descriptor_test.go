package coherence

import (
	"go/ast"
	"go/types"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/cases"
	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/transpile"
)

// TestDescriptorsAgree checks that the server's render.Descriptor and the
// translator's JS.Types describe every parameter type of the cases alike:
// the payload writer and the expression table must name the same type.
func TestDescriptorsAgree(t *testing.T) {
	pkg, err := gosrc.Load("cases")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := discover(pkg.Fset, pkg.Files)
	if err != nil {
		t.Fatal(err)
	}
	compiled := cases.All()
	checked := map[string]bool{}
	for _, e := range entries {
		fn := reflect.TypeOf(compiled[e.Key])
		for i, id := range params(e.Lit) {
			if id == nil || fn.In(i) == eventType {
				continue
			}
			use := firstUse(pkg.Info, e.Lit.Body, pkg.Info.Defs[id])
			if use == nil {
				continue
			}
			// The parameter, read alone, is a capture of the expression.
			js, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, use)
			if err != nil {
				t.Errorf("%s: %s: %v", e.Key, id.Name, err)
				continue
			}
			typ, prefix := fn.In(i), ""
			if _, ok := signalMakers[typ]; ok {
				typ, prefix = typ.Method(0).Type.Out(0), "s"
			}
			if _, ok := derivedMakers[typ]; ok {
				typ, prefix = typ.Method(0).Type.Out(0), "s"
			}
			d, err := render.Descriptor(typ)
			if err != nil || prefix+d != js.Types[0] {
				t.Errorf("%s: %s %s: server %q, %v; translator %q", e.Key, id.Name, fn.In(i), prefix+d, err, js.Types[0])
			}
			checked[js.Types[0]] = true
		}
	}
	for _, want := range []string{"[{Name:t,Age:i,Tags:[t],Home:{City:t}}]", "{Größe:i,Ölstand:f}", "f", "[t]"} {
		if !checked[want] {
			t.Errorf("no case has a parameter of type %s", want)
		}
	}
}

// firstUse returns the first identifier in body that refers to obj.
func firstUse(info *types.Info, body ast.Node, obj types.Object) (found *ast.Ident) {
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && found == nil && info.Uses[id] == obj {
			found = id
		}
		return found == nil
	})
	return found
}
