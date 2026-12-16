package templgen

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// The implicit pass asks for the functions of other packages only for an
// expression that reads state: a text that reads no state, or only a
// shard's signal argument, is rendered by the server as before, and no
// package is read again for it.
func TestSourcesOnlyWhereStateIsRead(t *testing.T) {
	for dir, want := range map[string]bool{
		"testdata/golden/crossshard": false,
		"testdata/golden/crosspkg":   true,
	} {
		path, _ := filepath.Abs(filepath.Join(dir, "page.templ"))
		f, ferr := generate(path, filepath.Base(path))
		if ferr != nil {
			t.Fatal(ferr)
		}
		loader := gosrc.NewLoader()
		pkg, err := loader.Load(filepath.Dir(path), gosrc.Overlay{Files: map[string][]byte{f.goName: f.src}, Skip: IsOutput})
		if err != nil {
			t.Fatal(err)
		}
		asked := false
		f.sources = func(p *types.Package) (*types.Info, []*ast.File, error) {
			asked = true
			return loader.Source(p)
		}
		if _, errs, _ := f.implicit(pkg, shardComponents(pkg), nil); len(errs) > 0 {
			t.Fatalf("%s: %v", dir, errs)
		}
		if asked != want {
			t.Errorf("%s: sources asked %v, want %v", dir, asked, want)
		}
	}
}
