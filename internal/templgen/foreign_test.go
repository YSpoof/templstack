package templgen

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The packages kit and page of testdata/foreign: the blocks and the page's
// view of page call components of kit, another package of the module.

const foreignDir = "testdata/foreign"

// generateIn generates the packages of dirs in order in g, each provided to
// the next as templstack generate does, and returns the files and the
// warnings of the last, with base names.
func generateIn(t *testing.T, g *Generator, dirs ...string) (map[string][]byte, []string) {
	t.Helper()
	var files map[string][]byte
	var warnings ErrorList
	for _, dir := range dirs {
		var err error
		if files, warnings, err = g.Package(dir); err != nil {
			t.Fatal(err)
		}
		abs, _ := filepath.Abs(dir)
		if err := g.Provide(abs, files); err != nil {
			t.Fatal(err)
		}
	}
	return files, baseNames(warnings)
}

// baseNames returns the errors or warnings of list, each "FILE:L:C: MSG"
// with the file's base name.
func baseNames(list ErrorList) []string {
	var out []string
	for _, e := range list {
		e.File = filepath.Base(e.File)
		out = append(out, e.Error())
	}
	return out
}

// TestForeignComponents generates kit, then page: blocks calling kit's Row,
// Badge and PersonCard build, with Row's form copied into page's table and
// kit's table registered as used, with its fingerprint; Greet (reads ctx),
// GoBadge (written in Go) and PersonName (Email shown nowhere) stop the
// blocks that call them. page/page_templ.go.golden and
// page/warnings.golden.
func TestForeignComponents(t *testing.T) {
	files, warnings := generateIn(t, NewRun(), foreignDir+"/kit", foreignDir+"/page")
	src := string(files["page_templ.go"])
	golden(t, foreignDir+"/page/page_templ.go.golden", src)
	golden(t, foreignDir+"/page/warnings.golden", strings.Join(warnings, "\n")+"\n")
	kit, err := os.ReadFile(foreignDir + "/kit/kit_templ.go")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`RegisterScript\("([0-9a-f]{8})", ("(?:[^"\\]|\\.)*")\)`).FindSubmatch(kit)
	if m == nil {
		t.Fatal("kit_templ.go registers no table")
	}
	table, _ := strconv.Unquote(string(m[2]))
	uses := `"` + string(m[1]) + `": "` + Fingerprint(table) + `"`
	if !strings.Contains(src, uses) {
		t.Errorf("page_templ.go does not register kit's table with its fingerprint, %s", uses)
	}
}

// TestForeignPartial generates page alone, as templstack generate
// ./page does: kit, generated in memory, is what kit_templ.go on disk
// holds, so page is generated as in a run over both.
func TestForeignPartial(t *testing.T) {
	files, warnings := generateIn(t, NewRun(), foreignDir+"/page")
	want, _ := os.ReadFile(foreignDir + "/page/page_templ.go.golden")
	if string(files["page_templ.go"]) != string(want) {
		t.Error("page generated alone differs from page generated after kit")
	}
	wantWarnings, _ := os.ReadFile(foreignDir + "/page/warnings.golden")
	if strings.Join(warnings, "\n")+"\n" != string(wantWarnings) {
		t.Errorf("warnings of page generated alone:\n%s", strings.Join(warnings, "\n"))
	}
}

// TestForeignKitOnDisk compares kit/kit_templ.go, which TestForeignPartial
// type-checks page against, with what the generator writes.
// UPDATE_GOLDEN=1 writes it.
func TestForeignKitOnDisk(t *testing.T) {
	files, _ := generateIn(t, NewRun(), foreignDir+"/kit")
	golden(t, foreignDir+"/kit/kit_templ.go", string(files["kit_templ.go"]))
	golden(t, foreignDir+"/kit/"+FormsFile, string(files[FormsFile]))
}

// TestForeignStale generates the page of testdata/foreignstale alone: its
// kit_templ.go on disk was generated before kit.templ changed, so a block
// built from kit.templ as it is now would render other markup than the
// program's Go: the run refuses, naming the file.
func TestForeignStale(t *testing.T) {
	_, _, err := NewRun().Package("testdata/foreignstale/page")
	if err == nil || !strings.Contains(err.Error(), "kit_templ.go is not what its template generates now: generate both packages in one run") {
		t.Errorf("got %v, want the refusal of the stale kit_templ.go", err)
	}
}

// TestForeignStaleHelper generates a page whose block calls a Go helper of
// the stale kit of testdata/foreignstale, and renders none of its components:
// the helper is translated, or refused, as one of any package, and the
// package's stale templates are no error of the page.
func TestForeignStaleHelper(t *testing.T) {
	_, files, warnings := generateSource(t, "page.templ", `package page

import (
	. "github.com/yspoof/templstack/rx"

	"github.com/yspoof/templstack/internal/templgen/testdata/foreignstale/kit"
)

templ Page(p string) {
	{{ n := State(ctx, 1) }}
	if n.Get() > 0 {
		{{ t := kit.Title(p) }}
		<b>{ t }</b>
	}
}
`)
	if len(warnings) > 0 || !strings.Contains(string(files["page_templ.go"]), "BlockOpen(") {
		t.Errorf("want a block and no warning, got %v", warnings)
	}
}

// TestForeignGuarded generates the route tree testdata/foreignguard, whose
// directory admin is behind middleware that guards code: admin/page's block
// renders admin/kit.Counter in the browser; public's block that calls it
// stays rendered on the server, with a warning that names the middleware,
// and so does its block that calls kit.Plain, which refers to no table but
// is code of admin/kit all the same: its markup would be public. No public
// page fails where it rendered before: the stopped blocks are generated as
// before the change, and nothing registers a table or a form of admin.
func TestForeignGuarded(t *testing.T) {
	const dir = "testdata/foreignguard"
	g := NewRun()
	panel, warnings := generateIn(t, g, dir+"/admin/kit", dir+"/admin/page")
	if len(warnings) > 0 || !strings.Contains(string(panel["page_templ.go"]), "RegisterUses(") {
		t.Errorf("admin/page: warnings %q; RegisterUses missing: %v", warnings, !strings.Contains(string(panel["page_templ.go"]), "RegisterUses("))
	}
	public, warnings := generateIn(t, g, dir+"/public")
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/foreignguard/"
	want := []string{
		"public.templ:14:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls kit.Counter, " +
			"whose expressions are behind the middleware of " + pkg + "admin, which does not run for every page of this package (at public.templ:15:4)",
		"public.templ:23:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls kit.Plain of the package " +
			pkg + "admin/kit, whose code is behind the middleware of " + pkg + "admin, which does not run for every page of this package: its markup would be public",
	}
	if len(warnings) != 2 || !strings.HasPrefix(warnings[0], want[0]) || !strings.HasPrefix(warnings[1], want[1]) {
		t.Errorf("public: warnings\n%s\nwant two starting\n%s", strings.Join(warnings, "\n"), strings.Join(want, "\n"))
	}
	src := string(public["public_templ.go"])
	if strings.Contains(src, "RegisterUses(") || strings.Contains(src, "BlockOpen(") {
		t.Errorf("public: want no block and no RegisterUses:\n%s", src)
	}
	verdicts := g.Verdicts()
	if v := verdicts[pkg+"admin/page.Board"]; v.Stop != "" {
		t.Errorf("admin/page.Board: %s, want a view", v.Stop)
	}
	if v := verdicts[pkg+"public.Show"]; !strings.Contains(v.Stop, "calls kit.Counter, whose expressions are behind the middleware of "+pkg+"admin, which is not the code group of the page's view") {
		t.Errorf("public.Show: %q, want the view stopped by admin's middleware", v.Stop)
	}
}
