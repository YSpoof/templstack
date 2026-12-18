package differ

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Rule "one file per tree and page": the tree's part of a region file's
// name is escaped as a page's pattern is, and is a directory of its own,
// so the tree a/b with the page /c and the tree a with the page /b/c, and
// the trees a/b and a_b, never share a file.
func TestDifferRegionFilesPerTree(t *testing.T) {
	dir, err := filepath.Abs(filepath.Join("testdata", "regions-"+t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	before := &snap{Raw: "<p>r</p>", Markup: text("<p>r</p>"), Title: "T", Path: "/"}
	page := func(p string) []row { return []row{{page: p, a: outcome{before: before}, b: outcome{before: before}}} }
	dump(t, dir, "a/b", page("/c"))
	dump(t, dir, "a", page("/b/c"))
	dump(t, dir, "a_b", page("/c"))
	var got []string
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, path)
			got = append(got, filepath.ToSlash(rel))
		}
		return nil
	})
	want := []string{"a/_b_c.browser.txt", "a/_b_c.server.txt", "a%5Fb/_c.browser.txt", "a%5Fb/_c.server.txt", "a_b/_c.browser.txt", "a_b/_c.server.txt"}
	if !slices.Equal(got, want) {
		t.Errorf("files %q\nwant %q", got, want)
	}
}
