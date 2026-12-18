package templgen

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// TestPositionsInsideRewrittenNodes runs the implicit pass by hand and maps
// positions of the Go generated from the rewritten tree back to the
// template: inside a rewritten node they stay exact.
func TestPositionsInsideRewrittenNodes(t *testing.T) {
	path, _ := filepath.Abs("testdata/golden/implicit/implicit.templ")
	f, ferr := generate(path, filepath.Base(path))
	if ferr != nil {
		t.Fatal(ferr)
	}
	loader := gosrc.NewLoader()
	overlay := gosrc.Overlay{Files: map[string][]byte{f.goName: f.src}, Skip: IsOutput}
	pkg, err := loader.Load(filepath.Dir(path), overlay)
	if err != nil {
		t.Fatal(err)
	}
	if changed, errs, _ := f.implicit(pkg, nil, nil); !changed || len(errs) > 0 {
		t.Fatalf("implicit: changed %v, errors %v", changed, errs)
	}
	if err := f.regenerate(); err != nil {
		t.Fatal(err)
	}
	overlay.Files[f.goName] = f.src
	if pkg, err = loader.Load(filepath.Dir(path), overlay); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(src), "\n")
	// Each case names an identifier inside a marker the pass wrote, and the
	// template line it comes from.
	for _, c := range []struct {
		marker, ident string
		line          int
	}{
		{"Text", "price", 17},
		{"Attr", "open", 18},
		{"Attr", "open", 21},
	} {
		var found []ast.Node
		ast.Inspect(fileOf(t, pkg, f.goName), func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			// The pass writes Text and Attr through its alias.
			if id, _, _ := callee(nil, nil, call.Fun); id == nil || id.Name != c.marker {
				return true
			}
			ast.Inspect(call, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id.Name == c.ident {
					found = append(found, id)
				}
				return true
			})
			return false
		})
		want := c.line
		col := strings.Index(lines[want-1], c.ident+".") + 1
		ok := false
		for _, id := range found {
			got := f.errorAt(pkg.Fset.Position(id.Pos()), "x")
			ok = ok || got.Line == want && got.Column == col
		}
		if !ok {
			t.Errorf("%s(%s): no position %d:%d among %d uses", c.marker, c.ident, want, col, len(found))
		}
	}
}

func fileOf(t *testing.T, pkg *gosrc.Package, name string) *ast.File {
	t.Helper()
	for _, af := range pkg.Files {
		if filepath.Base(pkg.Fset.File(af.Pos()).Name()) == name {
			return af
		}
	}
	t.Fatalf("no %s in the package", name)
	return nil
}

// TestRewrittenErrors maps errors in the rewritten Go back to the template:
// exactly in text the rewrite kept, to the call in a rewritten call, and as
// a defect of the generator in text that only the generator wrote.
func TestRewrittenErrors(t *testing.T) {
	path, _ := filepath.Abs("testdata/golden/dot/panel.templ")
	f, ferr := generate(path, filepath.Base(path))
	if ferr != nil {
		t.Fatal(ferr)
	}
	loader := gosrc.NewLoader()
	overlay := gosrc.Overlay{Files: map[string][]byte{f.goName: f.src}, Skip: IsOutput}
	pkg, err := loader.Load(filepath.Dir(path), overlay)
	if err != nil {
		t.Fatal(err)
	}
	out, errs, _ := f.rewrite(pkg, "example.com/p", "0000000a", nil)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	// Each change keeps the length, so the edits still describe the file.
	for _, c := range []struct{ from, to, want string }{
		{"State(ctx, start)", "State(ctx, stazt)", "panel.templ:8:25: undefined: stazt"},
		{"count.Get() + 1, count)", "count.Gex() + 1, count)", "panel.templ:10:6: count.Gex undefined"},
		{"ctx = templ.ClearChildren(ctx)", "ctx = templ.ClearChildren(cty)", "panel.templ: undefined: cty (at panel_templ.go:"},
	} {
		changed := strings.Replace(string(out), c.from, c.to, 1)
		if changed == string(out) {
			t.Fatalf("no %q in the rewritten Go", c.from)
		}
		overlay.Files[f.goName] = []byte(changed)
		_, err := loader.Load(filepath.Dir(path), overlay)
		if err == nil {
			t.Fatalf("%s: no error", c.to)
		}
		got := remapAt(err, []*file{f}, (*file).rewrittenErrorAt).Error()
		got = strings.TrimPrefix(got, filepath.Dir(path)+"/")
		if !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: got %q, want it to start with %q", c.to, got, c.want)
		}
		if strings.Contains(c.want, "(at ") && !strings.Contains(got, "defect of templstack generate") {
			t.Errorf("%s: %q does not call it a defect", c.to, got)
		}
	}
}

// TestHandlersTypeCheckUnrewritten type-checks the Go that templ itself
// generates for a template with handlers of package on, before any
// rewrite: what templ's language server sees in an editor, which shows no
// error for it.
func TestHandlersTypeCheckUnrewritten(t *testing.T) {
	for _, name := range []string{"testdata/golden/onrenamed/renamed.templ", "testdata/golden/onlyon/button.templ"} {
		path, _ := filepath.Abs(name)
		f, ferr := generate(path, filepath.Base(path))
		if ferr != nil {
			t.Fatal(ferr)
		}
		overlay := gosrc.Overlay{Files: map[string][]byte{f.goName: f.src}, Skip: IsOutput}
		if _, err := gosrc.NewLoader().Load(filepath.Dir(path), overlay); err != nil {
			t.Errorf("%s: templ's own Go does not type-check:\n%v", name, err)
		}
	}
}

// rewrite rewrites the file alone, a package of one template: the three
// phases and assemble.
func (f *file) rewrite(pkg *gosrc.Package, pkgPath, key string, where func(token.Pos) string) (src []byte, errs, warns ErrorList) {
	return rewriteAll([]*file{f}, pkg, pkgPath, func(*file) string { return key }, where)[0].assemble()
}
