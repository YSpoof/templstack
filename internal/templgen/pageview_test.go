package templgen

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// viewDirs are the packages of testdata/pageviews whose pages have views.
var viewDirs = []string{"testdata/pageviews", "testdata/pageviews/items/item"}

// The views of the pages of testdata/pageviews that have one, as the
// generator writes them, each followed by its reads (pagereads.go):
// testdata/pageviews/views.js.golden, a script that node --check reads.
// UPDATE_GOLDEN=1 writes it.
func TestPageViewSources(t *testing.T) {
	g := New()
	for _, dir := range viewDirs {
		if _, _, err := g.Package(dir); err != nil {
			t.Fatal(err)
		}
	}
	var b strings.Builder
	for _, key := range slices.Sorted(maps.Keys(g.views)) {
		b.WriteString("// " + key + "\n" + g.views[key].source + ";\n(" + g.views[key].reads + ");\n\n")
	}
	golden(t, "testdata/pageviews/views.js.golden", b.String())
}

// With the Go side of views on, the generated Go of a file differs from
// what it is without only by the development record of each page's view,
// the registration of its view in the file's init, and the import of
// ui/gen that the registration needs: testdata/pageviews/views.diff.golden
// lists every line added or removed.
func TestPageViewsChangeOnlyTheirLines(t *testing.T) {
	off := New()
	on := New()
	var b strings.Builder
	for _, dir := range viewDirs {
		registerViews = false
		want, _, err := off.Package(dir)
		registerViews = true
		if err != nil {
			t.Fatal(err)
		}
		got, _, err := on.Package(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range slices.Sorted(maps.Keys(want)) {
			if d := lineDiff(string(want[name]), string(got[name])); d != "" {
				b.WriteString("=== " + filepath.Join(filepath.Base(dir), name) + "\n" + d)
			}
		}
	}
	golden(t, "testdata/pageviews/views.diff.golden", b.String())
}

// golden compares got with the file at path; UPDATE_GOLDEN=1 writes it.
func golden(t *testing.T, path, got string) {
	t.Helper()
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, []byte(got), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs:\n%s", path, got)
	}
}

// lineDiff returns the lines of b not in a, each after "+ ", and of a not in
// b, after "- ", in order, by their longest common subsequence; "" when the
// texts are equal.
func lineDiff(a, b string) string {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	// lcs[i][j] is the length of the longest common subsequence of x[i:]
	// and y[j:].
	lcs := make([][]int, len(x)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(y)+1)
	}
	for i := len(x) - 1; i >= 0; i-- {
		for j := len(y) - 1; j >= 0; j-- {
			if x[i] == y[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out strings.Builder
	i, j := 0, 0
	for i < len(x) || j < len(y) {
		switch {
		case i < len(x) && j < len(y) && x[i] == y[j]:
			i, j = i+1, j+1
		case j < len(y) && (i == len(x) || lcs[i][j+1] >= lcs[i+1][j]):
			out.WriteString("+ " + y[j] + "\n")
			j++
		default:
			out.WriteString("- " + x[i] + "\n")
			i++
		}
	}
	return out.String()
}
