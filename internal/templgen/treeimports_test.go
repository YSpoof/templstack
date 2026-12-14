package templgen_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

// The generated handler lists in TreeSpec.Imports the packages of no tree
// that the root imports and that register expression tables, from the
// type checker's graph, and no other.
func TestTreeImportsFromTheTypeChecker(t *testing.T) {
	files, _, err := templgen.NewRun().RootPackage("testdata/treeimports/app")
	if err != nil {
		t.Fatal(err)
	}
	src := string(files[routes.FileName])
	const want = "\tImports: []string{\"github.com/yspoof/templstack/internal/templgen/testdata/treeimports/lib\"},\n"
	if !strings.Contains(src, want) {
		t.Errorf("no line %q in\n%s", want, src)
	}
}
