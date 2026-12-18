package templgen

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// optionalFixture generates testdata/pageoptional once for a test: its
// files, the generator and the text of every RegisterScript of the file.
func optionalFixture(t *testing.T) (g *Generator, script string) {
	t.Helper()
	g = NewRun()
	files, warnings := generateIn(t, g, "testdata/pageoptional")
	if len(warnings) != 0 {
		t.Errorf("warnings: %v", warnings)
	}
	for _, m := range registerCall.FindAllStringSubmatch(string(files["optional_templ.go"]), -1) {
		if m[1] != "Script" {
			continue
		}
		text, err := strconv.Unquote(m[3])
		if err != nil {
			t.Fatal(err)
		}
		script += text
	}
	if script == "" {
		t.Fatal("no RegisterScript in optional_templ.go")
	}
	return g, script
}

// mustContain fails for each of want that text lacks.
func mustContain(t *testing.T, what, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s lacks %q:\n%s", what, w, text)
		}
	}
}

// TestOptionalStringCaptures generates testdata/pageoptional, whose pages
// take a *string: a handler that captures it is written with the type ?t
// and the helper deref (the payload of its marker is null or the string,
// render/payload.go; browser/test/wire.optionalHandler.test.mjs decodes
// it), a function value that captures it is the page's capture c0 applied
// to the function (a nil check and deref in its body), and a keyed row's
// component takes null for a nil *string argument, in the row and in the
// function that gives its key. Every page has a view.
func TestOptionalStringCaptures(t *testing.T) {
	g, script := optionalFixture(t)
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/pageoptional."
	for _, name := range []string{"Greet", "Links", "Rows"} {
		if v, ok := g.Verdicts()[pkg+name]; !ok || v.Stop != "" {
			t.Errorf("%s: %+v, want a view", name, v)
		}
	}
	greet, links := g.views[pkg+"Greet"].source, g.views[pkg+"Links"].source
	// A handler's capture.
	mustContain(t, "script", script,
		`[(shown, lang) => () => { shown.set($.deref(lang)); }, ["st", "?t"]]`,
		`(c0, c1) => (b) =>`, // Rows' block takes the shown state and names
	)
	mustContain(t, "Greet", greet, `["?t"]]`, `b.on("e", "click", `, `[v_shown, c0])`)
	// A function value that captures it.
	mustContain(t, "Links", links,
		`b.component(k0, (3n), ((lang) => (p) => { if ((lang === null)) { return ("/page/" + $.itoa(p)); } return ((("/" + $.deref(lang)) + "/page/") + $.itoa(p)); })(c0))`,
		`["?t"]]`)
	// A keyed row: nil is null, in the key's function and in the row.
	mustContain(t, "script", script,
		`[() => (b, v_name, v_lang) => (((name) => name)(v_name)), []]`,
		`if (((lang) => (lang !== null))(v_lang)) {`,
		`b.row(o.length, b.component("`,
		`", ((name) => name)(v_name), null));`,
		`o += b.component("`)
	if strings.Count(script, `((name) => name)(v_name), null)`) != 2 {
		t.Errorf("the row and its key take null once each:\n%s", script)
	}
}

// TestOptionalStringFixtureTypeChecks: the files the generator writes for
// testdata/pageoptional type-check.
func TestOptionalStringFixtureTypeChecks(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/pageoptional")
	abs, err := filepath.Abs("testdata/pageoptional")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gosrc.NewLoader().Load(abs, gosrc.Overlay{Files: files, Skip: IsOutput}); err != nil {
		t.Errorf("generated files do not type-check:\n%v", err)
	}
}
