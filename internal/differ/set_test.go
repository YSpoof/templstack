package differ

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// hasViews matches a generated route tree that names a view.
var hasViews = regexp.MustCompile(`Views: map\[string\]string\{\n\t+"`)

// differTest matches a test the gate's differential step selects.
var differTest = regexp.MustCompile(`(?m)^func Test\w*Differ`)

// The release gate finds the differential tests by their name
// (scripts/gate.sh differPackages), so a tree whose test was deleted would
// only be missing from the set. Every route tree with a view under
// examples, and the two applications of the harness, holds a test that
// calls differ.Run; its list of pages is checked against the tree's views
// when it runs (scoutTree).
func TestDifferSetHoldsEveryTree(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	trees := 0
	for _, top := range []string{"examples", "internal/integration", "internal/browsercases"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.Name() != "routes_templstack.go" {
				return err
			}
			source, err := os.ReadFile(path)
			if err != nil || !hasViews.Match(source) {
				return err
			}
			trees++
			tests, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*_e2e_test.go"))
			for _, name := range tests {
				// The gate runs these tests by name (-run Differ): one
				// named otherwise would never run differentially.
				if text, _ := os.ReadFile(name); strings.Contains(string(text), "differ.Run(") && differTest.Match(text) {
					return nil
				}
			}
			dir, _ := filepath.Rel(root, filepath.Dir(path))
			t.Errorf("%s has views and no test named Test…Differ… that calls differ.Run: add its differ_e2e_test.go (examples/rules has the shortest)", dir)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if trees < 70 {
		t.Errorf("%d route trees with views found, want the examples' (70 and more): the generated file changed its form", trees)
	}
}
