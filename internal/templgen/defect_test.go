package templgen

import (
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// When the checked package lacks a template's generated Go, which templ
// always writes, the passes report a defect of the generator instead of
// panicking.
func TestGeneratedGoNotChecked(t *testing.T) {
	f := &file{templPath: "/app/page.templ", goName: "page_templ.go"}
	pkg := &gosrc.Package{Fset: token.NewFileSet()}
	_, ierrs, _ := f.implicit(pkg, nil, nil)
	_, rerrs, _ := f.rewrite(pkg, "example.com/p", "key", nil)
	for _, errs := range []ErrorList{ierrs, rerrs} {
		if len(errs) != 1 || !strings.Contains(errs[0].Msg, "page_templ.go is not among the checked files") {
			t.Errorf("errors %v, want one defect of templstack generate", errs)
		}
	}
}

// A generated file without an import, which templ never writes, gets the
// generated code's imports after its package clause.
func TestOwnImportsWithoutImport(t *testing.T) {
	const src = "package page\n\nfunc F() {}\n"
	fset := token.NewFileSet()
	af, err := parser.ParseFile(fset, "page_templ.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	r := &rewriter{f: &file{src: []byte(src)}, ast: af, tf: fset.File(af.Pos())}
	out := apply([]byte(src), []edit{r.ownImports()})
	got, err := parser.ParseFile(token.NewFileSet(), "page_templ.go", out, 0)
	if err != nil {
		t.Fatalf("%v:\n%s", err, out)
	}
	if len(got.Imports) != 1 || got.Imports[0].Path.Value != strconv.Quote(refPath) {
		t.Errorf("imports not added:\n%s", out)
	}
}
