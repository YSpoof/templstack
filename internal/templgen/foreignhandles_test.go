package templgen

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// TestForeignHandles generates the route tree testdata/foreignhandles: the
// components of package page read kit's exported procedure Rename and shard
// Feed as hidden handles of their forms; Home's view, of another package,
// and Local's, of page in a file that does not import kit, pass them by an
// import of kit of their own; public's page does not render admin/reader's
// Busy, whose form is code of admin, behind its middleware. The packages'
// generated files are kept on disk but the root's, and every package's
// generated Go type-checks.
func TestForeignHandles(t *testing.T) {
	const dir = "testdata/foreignhandles"
	g := NewRun()
	files := map[string]map[string][]byte{}
	var warnings []string
	for _, sub := range []string{"kit", "page", "admin/reader", "public", "."} {
		got, w := generateIn(t, g, filepath.Join(dir, sub))
		files[sub], warnings = got, append(warnings, w...)
		for name, content := range got {
			if sub != "." {
				golden(t, filepath.Join(dir, sub, name), string(content)) // on disk, for the packages that import it
			}
		}
	}
	var b strings.Builder
	b.WriteString("== warnings\n" + strings.Join(warnings, "\n") + "\n")
	b.WriteString("== verdicts\n")
	verdicts := g.Verdicts()
	for _, key := range slices.Sorted(maps.Keys(verdicts)) {
		v := verdicts[key]
		b.WriteString(strings.TrimPrefix(key, "github.com/yspoof/templstack/internal/templgen/") + ": stop=" + v.Stop + " navigation=" + v.Navigation + "\n")
	}
	for _, sub := range slices.Sorted(maps.Keys(files)) {
		for _, name := range slices.Sorted(maps.Keys(files[sub])) {
			b.WriteString("== " + sub + "/" + name + "\n")
			for _, line := range strings.Split(string(files[sub][name]), "\n") {
				if strings.Contains(line, "templstackh") || strings.Contains(line, "PageView(") || strings.Contains(line, "Handle") {
					b.WriteString(strings.TrimSpace(line) + "\n")
				}
			}
		}
	}
	golden(t, dir+"/foreignhandles.golden", b.String())
	for sub, got := range files {
		abs, _ := filepath.Abs(filepath.Join(dir, sub))
		if _, err := gosrc.NewLoader().Load(abs, gosrc.Overlay{Files: got, Skip: IsOutput}); err != nil {
			t.Errorf("%s: generated files do not type-check:\n%v", sub, err)
		}
	}
}
