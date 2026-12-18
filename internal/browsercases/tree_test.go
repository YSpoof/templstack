package browsercases

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/yspoof/templstack/internal/templgen"
)

// update rewrites the generated files of the tree.
var update = flag.Bool("update", os.Getenv("UPDATE_GOLDEN") == "1", "rewrite the generated files")

// TestTreeIsCurrent keeps the generated files of the tree, a root package
// alone, equal to what templstack generate writes for it, with a view for
// each page; UPDATE_GOLDEN=1 rewrites them.
func TestTreeIsCurrent(t *testing.T) {
	files, _, err := templgen.NewRun().RootPackage(".")
	if err != nil {
		t.Fatal(err)
	}
	for name, src := range files {
		if *update {
			if err := os.WriteFile(name, src, 0o666); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := os.ReadFile(filepath.Clean(name)); err != nil || string(got) != string(src) {
			t.Errorf("%s is not what templgen writes (%v); run the test with UPDATE_GOLDEN=1", name, err)
		}
	}
}
