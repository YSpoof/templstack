package ui

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The identities and the set of these tests.
const (
	fileLogo   = "f11e000000000001"
	fileStyles = "f11e000000000002"
	fileOther  = "f11e000000000003"
)

var fileTestSet = Files("/filetest/", fstest.MapFS{
	"logo.png":   {Data: []byte("png")},
	"app.css":    {Data: []byte("p{}")},
	"a b/c.webp": {Data: []byte("webp")},
})

func init() {
	registerFile(fileLogo, fileTestSet, "logo.png", "app.templ:3:12")
	registerFile(fileStyles, fileTestSet, "app.css", "app.templ:4:20")
	registerFile(fileOther, fileTestSet, "a b/c.webp", "card.templ:7:9")
}

// Registration checks the file at start-up, naming the template's
// position: a file the set does not have, a name it does not serve, and an
// identity of another file panic; the same pair again does not.
func TestRegisterFile(t *testing.T) {
	setDev(t, false)
	for _, c := range []struct {
		id, name, want string
	}{
		{"f11e0000000000f1", "missing.png", `app.templ:9:2: ui.Files("/filetest/").URL("missing.png"): no such file in the set`},
		{"f11e0000000000f2", ".hidden", `app.templ:9:2: ui.Files("/filetest/").URL(".hidden"): a segment starts with a dot`},
		{fileLogo, "app.css", `ui/gen: RegisterFile: app.templ:9:2: the identity ` + fileLogo + ` of "app.css" names another file already`},
		{fileLogo, "logo.png", ""},
	} {
		register := func() { link.RegisterFile(c.id, fileTestSet, c.name, "app.templ:9:2") }
		if c.want == "" {
			register() // the same pair again: no panic
			continue
		}
		if got := mustPanic(t, c.name, register); !strings.HasPrefix(got, c.want) {
			t.Errorf("%s %q: panic %q, want %q", c.id, c.name, got, c.want)
		}
	}
	if got := mustPanic(t, "a set not created yet", func() { link.RegisterFile("f11e0000000000f4", (*FileSet)(nil), "logo.png", "app.templ:9:2") }); !strings.HasPrefix(got, `ui/gen: RegisterFile: app.templ:9:2: the set of "logo.png" is nil at package initialization`) {
		t.Errorf("a set not created yet: %q", got)
	}
	setDev(t, true)
	if got := mustPanic(t, "development mode", func() { registerFile("f11e0000000000f3", fileTestSet, "gone.png", "x.templ:1:1") }); !strings.HasPrefix(got, `x.templ:1:1: ui.Files("/filetest/").URL("gone.png"): no such file in the set`) {
		t.Errorf("development mode: %q", got)
	}
}

// A module of generated code carries the addresses of the files its code
// names, as URL gives them in production and in development, and of no
// other; code that names none is written as before; an identity no
// package registered panics.
func TestFilesInModules(t *testing.T) {
	for _, dev := range []bool{false, true} {
		setDev(t, dev)
		sources := map[string]string{"k1": `[[() => $.file("` + fileLogo + `"), []]]`, "k2": `[[() => $.file("` + fileOther + `") + $.file("` + fileLogo + `"), []]]`}
		got := string(exprsBody([]string{"k1", "k2"}, sources))
		want := `import * as $ from "./expr.js";` + "\n" + `export default ($.files({"` + fileLogo + `": "` + fileTestSet.URL("logo.png") + `", "` + fileOther + `": "` + fileTestSet.URL("a b/c.webp") +
			`"}), {"k1": ` + sources["k1"] + `, "k2": ` + sources["k2"] + "});\n"
		if got != want {
			t.Errorf("dev %v:\n got %s\nwant %s", dev, got, want)
		}
		if strings.Contains(got, "app.css") {
			t.Errorf("dev %v: a file no code names is listed: %s", dev, got)
		}
	}
	if !strings.Contains(fileTestSet.URL("a b/c.webp"), "/a%20b/c.webp") {
		t.Errorf("the address of a name with a space: %s", fileTestSet.URL("a b/c.webp"))
	}
	plain := map[string]string{"k": `[[() => "$.file(\"` + fileLogo + `\")", []]]`}
	if got := string(exprsBody([]string{"k"}, plain)); !strings.HasPrefix(got, "import * as $ from \"./expr.js\";\nexport default {\"k\": ") {
		t.Errorf("a string that holds the call's text: %s", got)
	}
	unknown := map[string]string{"k": `[[() => $.file("f11e0000000000ff"), []]]`}
	mustPanic(t, "an identity no package registered", func() { exprsBody([]string{"k"}, unknown) }, "f11e0000000000ff, which no package registered")
}

// A view's module names the files of its own code.
func TestFilesInViewModule(t *testing.T) {
	setDev(t, false)
	v := &view{key: "uiFileTest.Card", source: `[() => (b) => b.esc(b.url($.file("` + fileStyles + `"))), []]`, reads: "null"}
	v.handles = func() (viewHandleSet, error) { return viewHandleSet{payload: "[]"}, nil }
	got := string(v.text().body)
	if want := `export default ($.files({"` + fileStyles + `": "` + fileTestSet.URL("app.css") + `"}), ` + v.source + ");\n"; !strings.Contains(got, want) {
		t.Errorf("view module:\n%s\nwant %s", got, want)
	}
}

// The files a guarded package's code names are in its code module, which
// its chain serves, and not in exprs.js, which any visitor fetches.
func TestFilesOfGuardedCode(t *testing.T) {
	setDev(t, false)
	const root = "example.com/filecode"
	var s treeSet
	tree := s.addTree(link.TreeSpec{Name: root, Path: root})
	pkgs := []string{uiPkg + "/gen", root + "/admin", "runtime"}
	s.add(item{scriptKind, "f11ec0d1"}, pkgs, []string{root + "/admin"})
	s.add(item{scriptKind, "f11ec0d2"}, []string{uiPkg + "/gen", root, "runtime"}, []string{root})
	guardItem(item{scriptKind, "f11ec0d1"}, pkgs)
	registerChain(nil, root+"/admin", codeTestGuard)
	registry.Lock()
	if registry.sources == nil {
		registry.sources = map[string]string{}
	}
	registry.sources["f11ec0d1"] = `[[() => $.file("` + fileOther + `"), []]]`
	registry.sources["f11ec0d2"] = `[[() => $.file("` + fileLogo + `"), []]]`
	registry.Unlock()
	t.Cleanup(func() {
		registry.Lock()
		defer registry.Unlock()
		delete(registry.sources, "f11ec0d1")
		delete(registry.sources, "f11ec0d2")
		registry.exprs = nil
	})

	code := s.codeOf(tree)
	if body := string(code.exprs.body); strings.Contains(body, fileOther) || strings.Contains(body, "c.webp") || !strings.Contains(body, fileTestSet.URL("logo.png")) {
		t.Errorf("exprs.js: %s", body)
	}
	module := code.modules[codeName(root+"/admin")]
	if module == nil || !strings.Contains(string(module.file.body), fileTestSet.URL("a b/c.webp")) || strings.Contains(string(module.file.body), "logo.png") {
		t.Errorf("the guarded package's module: %v", module)
	}
}
