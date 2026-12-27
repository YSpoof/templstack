package transpile_test

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

// crossPackage is testdata/cross with the option that resolves the other
// packages of testdata, as the generator resolves the packages of a page's
// module: every other package is refused.
var crossPackage = sync.OnceValues(func() (crossLoaded, error) {
	loader := gosrc.NewLoader()
	pkg, err := loader.Load("testdata/cross", gosrc.Overlay{})
	sources := transpile.Sources(func(p *types.Package) (*types.Info, []*ast.File, error) {
		if !strings.HasPrefix(p.Path(), "github.com/yspoof/templstack/internal/transpile/testdata/") {
			return nil, nil, nil
		}
		return loader.Source(p)
	})
	return crossLoaded{pkg, sources}, err
})

type crossLoaded struct {
	pkg     *gosrc.Package
	sources transpile.Option
}

const (
	twiceJS  = "const masks$Twice = (n) => { return $.mul(n, 2n); };"
	digitsJS = "const masks$Digits = (s$2) => { let out = \"\"; " +
		"for (let range$ = $.split(s$2, \"\"), for$ = 0n; for$ < range$.length; for$++) { let c = range$[for$]; " +
		"{ if (masks$digit(c)) { out = (out + c); } } } return out; };"
	tagJS   = "const masks$Tag = (it) => { if ((it.Kind === 1n)) { return ((\"#\" + it.Name) + \"!\"); } return (\"#\" + it.Name); };"
	digitJS = "const masks$digit = (c$1) => { return $.contains(\"0123456789\", c$1); };"
)

// TestCrossSources pins the output of calls of functions of another package
// of the module: each is defined once per expression under the name of its
// package, `$` and its name, callers first, as a function of the
// expression's own package is. Capture names come after the names of the
// bodies, which are translated first.
func TestCrossSources(t *testing.T) {
	loaded := loadCross(t)
	for key, want := range map[string]string{
		"crossPure": "(n$1) => { " + twiceJS + " return masks$Twice(n$1); }",
		"crossChain": "(n$2) => { const masks$Quad = (n) => { return masks$Twice(masks$Twice(n)); }; " +
			"const masks$Twice = (n$1) => { return $.mul(n$1, 2n); }; return masks$Quad(n$2); }",
		"crossThird": "(s$3) => { const masks$Label = (s) => { return text$Wrap(masks$Digits(s)); }; " +
			"const text$Wrap = (s$1) => { return ((\"[\" + s$1) + \"]\"); }; " + digitsJS + " " + digitJS + " return masks$Label(s$3); }",
		// Twice, reached directly and through Quad, is defined once.
		"crossTwice": "(n$1) => { " + twiceJS + " const masks$Quad = (n$2) => { return masks$Twice(masks$Twice(n$2)); }; " +
			"return $.add(masks$Twice(n$1), masks$Quad(n$1)); }",
		// The local Digits and masks.Digits are two functions.
		"crossLocal": "(s$2) => { const Digits = (s) => { return s; }; " + strings.ReplaceAll(digitsJS, "s$2", "s$1") +
			" " + digitJS + " return Digits(masks$Digits(s$2)); }",
		"crossMask": "",
		// A struct of the helper package, its iota constant and its string
		// constant: the constants are folded to literals.
		"crossStruct":         "(s) => { " + tagJS + " return masks$Tag(({Name: s, Kind: 1n})); }",
		"crossCapturedStruct": "(item) => { " + tagJS + " return masks$Tag(item); }",
		"crossConstant":       "(n) => $.mul(n, 20n)",
		"crossEnum":           "() => 2n",
		"crossHandler":        "",
	} {
		js, err := transpile.Expr(loaded.pkg.Fset, loaded.pkg.Info, loaded.pkg.Files, findCase(t, loaded.pkg, key), loaded.sources)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if want != "" && js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
}

// TestCrossRejected expects each `// want` of testdata/cross. Without the
// option, every call of another package is refused as before.
func TestCrossRejected(t *testing.T) {
	loaded := loadCross(t)
	pkg := loaded.pkg
	checked := wants(t, pkg, wantComment, func(lit ast.Expr, want string) {
		js, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, lit, loaded.sources)
		checkRejected(t, pkg, lit, want, js, err)
		if !strings.Contains(want, "package variable") {
			return
		}
		// The place of the read in masks.go: return table.
		at := pkg.Fset.Position(errorList(err)[0].At)
		if filepath.Base(at.Filename) != "masks.go" || at.Column != 27 {
			t.Errorf("At %s, want the read of table in masks.go", at)
		}
	})
	if checked == 0 {
		t.Fatal("no want comments found in testdata/cross")
	}
	call := findCase(t, pkg, "crossPure")
	_, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, call)
	if want := "calling masks.Twice is not supported in a reactive expression"; err == nil || err.Error() != want {
		t.Errorf("without Sources: %v, want %q", err, want)
	}
}

func loadCross(t *testing.T) crossLoaded {
	t.Helper()
	loaded, err := crossPackage()
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}
