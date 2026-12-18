package differ

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/yspoof/templstack/internal/templgen"
)

// update rewrites the generated files of the drift tree.
var update = flag.Bool("update", os.Getenv("UPDATE_GOLDEN") == "1", "rewrite the generated files of testdata/drift")

// driftRoot is the tree of a page that differs between any two renders.
const driftRoot = "testdata/drift"

// TestDriftTreeIsCurrent keeps the generated files of driftRoot, a root
// package alone, equal to what templstack generate writes for it;
// UPDATE_GOLDEN=1 rewrites them.
func TestDriftTreeIsCurrent(t *testing.T) {
	files, _, err := templgen.NewRun().RootPackage(driftRoot)
	if err != nil {
		t.Fatal(err)
	}
	for name, src := range files {
		path := filepath.Join(driftRoot, name)
		if *update {
			if err := os.WriteFile(path, src, 0o666); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != string(src) {
			t.Errorf("%s is not what templgen writes (%v); run the test with UPDATE_GOLDEN=1", name, err)
		}
	}
}
