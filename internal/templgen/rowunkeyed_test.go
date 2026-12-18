package templgen

import (
	"path/filepath"
	"strings"
	"testing"
)

// A loop that reads state and whose rows declare state of their own, on an
// element with no row key, stops its block with stopRowState: the warning
// names the loop, and the loop is rendered once on the server, its rows'
// own blocks apart (testdata/golden/rowunkeyed).
func TestRowStateWithoutKey(t *testing.T) {
	abs, err := filepath.Abs("testdata/golden/rowunkeyed")
	if err != nil {
		t.Fatal(err)
	}
	files, warnings, err := New().Package(abs)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range warnings {
		got = append(got, w.Error())
	}
	want := "rows.templ:13:6: reads state but is rendered once on the server; the browser cannot render it again because its body " + stopRowState + " (at rows.templ:13:6)"
	if all := strings.Join(got, "\n"); !strings.Contains(all, want) {
		t.Errorf("no warning %s in\n%s", want, all)
	}
	if src := string(files["rows_templ.go"]); strings.Contains(src, "b.row(") || strings.Contains(src, "b.list(") {
		t.Errorf("the loop renders in the browser:\n%s", src[strings.Index(src, "RegisterScript"):])
	}
}
