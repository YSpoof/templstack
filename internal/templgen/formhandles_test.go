package templgen

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

const formHandlesDir = "testdata/formhandles"

// TestFormHandles generates the route tree testdata/formhandles: the
// components saveButton and kit.Opener read procedures of their own
// packages, which their forms take after b and every caller passes; the
// root's view captures save by its name and kit's unexported listen
// through the registry kit's forms file fills; Feed's component reads a
// resource, so its view navigates through the server; Shadowed's block,
// whose parameter hides save, stops; public's page, outside admin's
// middleware, does not render admin/kit.Busy, which reads admin's
// procedure and refers to no table. kit's generated files are kept on
// disk, the rest in testdata/formhandles/formhandles.golden, and the
// root's generated Go type-checks.
func TestFormHandles(t *testing.T) {
	g := NewRun()
	kit, _ := generateIn(t, g, formHandlesDir+"/kit")
	golden(t, formHandlesDir+"/kit/kit_templ.go", string(kit["kit_templ.go"]))
	golden(t, formHandlesDir+"/kit/"+FormsFile, string(kit[FormsFile]))
	admin, _ := generateIn(t, g, formHandlesDir+"/admin/kit")
	golden(t, formHandlesDir+"/admin/kit/kit_templ.go", string(admin["kit_templ.go"]))
	golden(t, formHandlesDir+"/admin/kit/"+FormsFile, string(admin[FormsFile]))
	root, warnings := generateIn(t, g, formHandlesDir)
	_, public := generateIn(t, g, formHandlesDir+"/public")
	var b strings.Builder
	b.WriteString("== warnings\n" + strings.Join(append(warnings, public...), "\n") + "\n")
	b.WriteString("== verdicts\n")
	verdicts := g.Verdicts()
	for _, key := range slices.Sorted(maps.Keys(verdicts)) {
		v := verdicts[key]
		b.WriteString(strings.TrimPrefix(key, "github.com/yspoof/templstack/internal/templgen/") + ": stop=" + v.Stop + " navigation=" + v.Navigation + "\n")
	}
	b.WriteString("== views\n")
	for _, key := range slices.Sorted(maps.Keys(g.views)) {
		b.WriteString("// " + key + "\n" + g.views[key].source + ";\n(" + g.views[key].reads + ");\n")
	}
	b.WriteString("== app_templ.go\n")
	for _, line := range strings.Split(string(root["app_templ.go"]), "\n") {
		if strings.Contains(line, "BlockOpen(") || strings.Contains(line, "PageView(") || strings.Contains(line, "RegisterView(") {
			b.WriteString(strings.TrimSpace(line) + "\n")
		}
	}
	golden(t, formHandlesDir+"/formhandles.golden", b.String())
	abs, _ := filepath.Abs(formHandlesDir)
	if _, err := gosrc.NewLoader().Load(abs, gosrc.Overlay{Files: root, Skip: IsOutput}); err != nil {
		t.Errorf("generated files do not type-check:\n%v", err)
	}
}

// A form's fingerprint covers the handles its callers pass: another list of
// handles, or a handle of another type under the same name, is another
// fingerprint, so a caller generated against the old list is refused at
// start-up.
func TestFormPrintCoversHandles(t *testing.T) {
	g := New()
	f := &componentForm{source: "() => (b, v_save) => \"\"", handles: []formHandle{{pkg: "p", name: "save", typ: "p"}}}
	g.forms[formKey{"p.C", false}] = f
	prints := []string{g.formPrint("p.C")}
	f.handles[0].typ = "F"
	prints = append(prints, g.formPrint("p.C"))
	f.handles = append(f.handles, formHandle{pkg: "p", name: "rows", typ: "q"})
	prints = append(prints, g.formPrint("p.C"))
	if prints[0] == "" || len(slices.Compact(slices.Clone(prints))) != 3 {
		t.Errorf("fingerprints %q, want three different ones", prints)
	}
}
