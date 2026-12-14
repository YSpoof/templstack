package routes_test

import (
	"go/parser"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/styles"
)

// The generated styles_templstack.go of the root, with its header, may
// declare names starting with templstack, as the route handler does; a
// hand-written file of that name, or the header in another file, may not.
func TestGeneratedStylesFileSkipped(t *testing.T) {
	const body = "\npackage reserved\n\nvar templstackStylesheet string\n"
	for _, c := range []struct {
		name, src string
		refused   bool
	}{
		{styles.GoFile, styles.GoHeader + body, false},
		{styles.GoFile, "// Hand-written.\n" + body, true},
		{"other.go", styles.GoHeader + body, true},
	} {
		root := "testdata/errors/reserved"
		fset, dirs := loadTree(t, root)
		file, err := parser.ParseFile(fset, filepath.Join(root, c.name), c.src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for i := range dirs {
			if dirs[i].Rel == "" {
				dirs[i].Files = append(dirs[i].Files, routes.File{Name: c.name, Syntax: file})
			}
		}
		_, err = routes.Generate(routes.Config{Fset: fset}, dirs)
		if err == nil {
			t.Fatal("the tree's own errors are gone")
		}
		if got := strings.Contains(err.Error(), "declares templstackStylesheet"); got != c.refused {
			t.Errorf("%s with %q: refused %v, want %v\n%v", c.name, strings.SplitN(c.src, "\n", 2)[0], got, c.refused, err)
		}
	}
}
