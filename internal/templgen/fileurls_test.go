package templgen

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

const fileURLsDir = "testdata/fileurls"

// TestFileURLs generates testdata/fileurls: Home's view and Toggle's block
// name files of assets' set and of the package's own by constant names, as
// $.file(ID), and Home copies kit.Card's form, which names a third: kit's
// file registers Card's file (in an init of its own, the file having no
// table), pages' file registers the four it writes. Dynamic and Picked name
// a file by a value that is not constant and stop with the rewrite;
// Given's set is no package variable: the translator's refusal; Served
// stops for its ctx read and registers nothing. Rows keyed by a file's
// address register it too: Keyed's block and KeyedPage's view (pages'
// file), and kit.KeyedCard's key, which KeyedCards and KeyedPage copy
// (kit's file: the key is an attribute its form writes). kit's generated file is
// kept on disk, the rest in testdata/fileurls/fileurls.golden, and the
// generated Go type-checks. The directory is no route tree (no app.templ):
// its pages share a file.
func TestFileURLs(t *testing.T) {
	g := NewRun()
	kit, _ := generateIn(t, g, fileURLsDir+"/kit")
	golden(t, fileURLsDir+"/kit/kit_templ.go", string(kit["kit_templ.go"]))
	root, warnings := generateIn(t, g, fileURLsDir)
	var b strings.Builder
	b.WriteString("== warnings\n" + strings.Join(warnings, "\n") + "\n")
	b.WriteString("== verdicts\n")
	verdicts := g.Verdicts()
	for _, key := range slices.Sorted(maps.Keys(verdicts)) {
		v := verdicts[key]
		b.WriteString(strings.TrimPrefix(key, "github.com/yspoof/templstack/internal/templgen/") + ": stop=" + v.Stop + " navigation=" + v.Navigation + "\n")
	}
	b.WriteString("== views\n")
	for _, key := range slices.Sorted(maps.Keys(g.views)) {
		b.WriteString("// " + key + "\n" + g.views[key].source + ";\n")
	}
	b.WriteString("== pages_templ.go\n")
	for _, line := range strings.Split(string(root["pages_templ.go"]), "\n") {
		if strings.Contains(line, "RegisterFile(") || strings.Contains(line, "RegisterScript(") || strings.Contains(line, "templstackui \"") {
			b.WriteString(strings.TrimSpace(line) + "\n")
		}
	}
	golden(t, fileURLsDir+"/fileurls.golden", b.String())
	abs, _ := filepath.Abs(fileURLsDir)
	if _, err := gosrc.NewLoader().Load(abs, gosrc.Overlay{Files: root, Skip: IsOutput}); err != nil {
		t.Errorf("generated files do not type-check:\n%v", err)
	}
}
