package differ

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The regions of each page are written to TREE/PAGE.MODE.txt, the tree's
// and the page's slashes made underscores, their underscores escaped,
// its braces and dots kept: each pattern has a file of its own, those that
// differ only in their braces or in a slash for an underscore included.
func TestDifferRegionFileNames(t *testing.T) {
	dir, err := filepath.Abs(filepath.Join("testdata", "regions-"+t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	before := &snap{Raw: "<p>r</p>", Markup: text("<p>r</p>"), Title: "T", Path: "/"}
	var rows []row
	for _, page := range []string{"/{$}", "/posts/{id}", "/posts/id", "/files/{path...}", "/a.b", "/a_b", "/a/b", "/"} {
		rows = append(rows, row{page: page, a: outcome{before: before}, b: outcome{before: before}})
	}
	dump(t, dir, "shop/admin", rows)
	entries, err := os.ReadDir(filepath.Join(dir, "shop_admin"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	want := []string{
		"_.browser.txt", "_.server.txt",
		"_a%5Fb.browser.txt", "_a%5Fb.server.txt",
		"_a.b.browser.txt", "_a.b.server.txt",
		"_a_b.browser.txt", "_a_b.server.txt",
		"_files_{path...}.browser.txt", "_files_{path...}.server.txt",
		"_posts_id.browser.txt", "_posts_id.server.txt",
		"_posts_{id}.browser.txt", "_posts_{id}.server.txt",
		"_{$}.browser.txt", "_{$}.server.txt",
	}
	if !slices.Equal(got, want) {
		t.Errorf("files %q\nwant %q", got, want)
	}
}
