package templgen

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The packages of testdata/gapsfour: page and plain call components of
// kit, another package of the module; plain calls nogen, whose package
// does not generate. testdata/gapsfourmod holds an application's module,
// app, and another module, widgets, that it calls.
const gapsFourDir = "testdata/gapsfour"

// gapsFourPkg is the import path of the packages of testdata/gapsfour.
const gapsFourPkg = "github.com/yspoof/templstack/internal/templgen/testdata/gapsfour/"

// gapsFour generates kit, then page, collecting stops, and returns the
// generator, page's generated source and its warnings.
func gapsFour(t *testing.T) (*Generator, string, []string) {
	t.Helper()
	g := NewRun()
	g.CollectStops()
	files, warnings := generateIn(t, g, gapsFourDir+"/kit", gapsFourDir+"/page")
	return g, string(files["page_templ.go"]), warnings
}

// ui.NotFound given a call of a component of another package of the
// module builds, in a page's view and in a block alike: the component's
// form is copied into the page's table, which registers kit's Missing as
// used, and both render it from there with their own argument.
func TestNotFoundForeignComponent(t *testing.T) {
	g, src, warnings := gapsFour(t)
	if v := g.Verdicts()[gapsFourPkg+"page.NotFoundKit"]; v.Stop != "" {
		t.Errorf("page stops: %q", v.Stop)
	}
	if slices.ContainsFunc(warnings, func(w string) bool { return strings.Contains(w, "kit.Missing") }) {
		t.Errorf("a warning names kit.Missing: %q", warnings)
	}
	view := g.views[gapsFourPkg+"page.NotFoundKit"].source
	if !strings.Contains(view, `o += b.component("f0ee6fe9.1", ("page"));`) {
		t.Errorf("view does not render kit.Missing:\n%s", view)
	}
	for _, want := range []string{
		`BlockOpen(ctx, templ_7745c5c3_Buffer, "f0ee6fe9.2", n)`,
		`o += b.component(\"f0ee6fe9.1\", (\"rows\"));`,
		`[() => (b, v_what) => {\nlet o = \"\";\no += \"<p class=\\\"missing\\\">No \";`,
		`"github.com/yspoof/templstack/internal/templgen/testdata/gapsfour/kit.Missing": "`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("page_templ.go has no %s", want)
		}
	}
}

// A page that calls a component marked //templstack:server with more than
// three parameters stops with a hint that names no shard to declare,
// since a shard takes three arguments at most: of another package and of
// its own alike. With three, the hint declares a shard of three in the
// component's own package.
func TestServerMarkedTooManyParameters(t *testing.T) {
	g, _, _ := gapsFour(t)
	const mark = ", which is marked //templstack:server, so the browser cannot render it; place it as an island: "
	for page, want := range map[string]string{
		"CallsWide":      "calls kit.Wide" + mark + "a shard of Wide with at most three arguments (ui.NewShard0 to ui.NewShard3), or mark the page //templstack:server (at page.templ:29:3)",
		"CallsLocalWide": "calls localWide" + mark + "a shard of localWide with at most three arguments (ui.NewShard0 to ui.NewShard3), or mark the page //templstack:server (at page.templ:45:3)",
		"CallsThree":     "calls kit.Three" + mark + `declare it as a shard in package kit: var ThreeShard = ui.NewShard3("kit.three", Three), and place it with @kit.ThreeShard.Component(a, b, c), or mark the page //templstack:server (at page.templ:37:3)`,
	} {
		if got := g.Verdicts()[gapsFourPkg+"page."+page].Stop; got != want {
			t.Errorf("%s: %q\nwant %q", page, got, want)
		}
		if got := g.Stops(gapsFourPkg + "page." + page); len(got) != 1 || got[0].Class != "serverComponent" {
			t.Errorf("%s: stops %+v", page, got)
		}
	}
}

// ui.Redirect and ui.Moved in a template stop a block and a page's view
// as ui.Fail does: decide in the resource; -explain=all classes them fail.
func TestRedirectAndMovedInTemplate(t *testing.T) {
	g, _, warnings := gapsFour(t)
	decide := func(fn string) string {
		return "calls ui." + fn + ": decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server"
	}
	for _, want := range []string{
		"page.templ:58:5: reads state but is rendered once on the server; the browser cannot render it again because its body " + decide("Redirect") + " (at page.templ:59:4)",
		"page.templ:61:5: reads state but is rendered once on the server; the browser cannot render it again because its body " + decide("Moved") + " (at page.templ:62:4)",
	} {
		if !slices.ContainsFunc(warnings, func(w string) bool { return strings.HasPrefix(w, want) }) {
			t.Errorf("no warning\n%s\nin\n%q", want, warnings)
		}
	}
	for page, fn := range map[string]string{"RedirectPage": "Redirect", "MovedPage": "Moved"} {
		stops := g.Stops(gapsFourPkg + "page." + page)
		if len(stops) != 1 || stops[0].Text != decide(fn) || stops[0].Class != "fail" {
			t.Errorf("%s: stops %+v", page, stops)
		}
		if got := g.Verdicts()[gapsFourPkg+"page."+page].Stop; !strings.HasPrefix(got, decide(fn)+" (at page.templ:") {
			t.Errorf("%s: verdict %q", page, got)
		}
	}
}

// ConfirmLeave with a message the browser cannot compute, in a page's view
// outside any block, leaves the page without a view: -explain=all names
// the stop, classed marker, at the message's call.
func TestConfirmLeaveMessageInPageView(t *testing.T) {
	g, _, _ := gapsFour(t)
	const want = "uses ConfirmLeave with a message the browser cannot compute (calling fmt.Sprint is not supported in a reactive expression): write the message from constants and parameters, or compute it in the resource"
	if _, ok := g.views[gapsFourPkg+"page.LeavePage"]; ok {
		t.Error("the page has a view")
	}
	if got := g.Verdicts()[gapsFourPkg+"page.LeavePage"].Stop; got != want+" (at page.templ:85:10)" {
		t.Errorf("verdict %q", got)
	}
	stops := g.Stops(gapsFourPkg + "page.LeavePage")
	if len(stops) != 1 || stops[0].Text != want || stops[0].Class != "marker" || stops[0].Line != 85 {
		t.Errorf("stops %+v", stops)
	}
}

// A csr=false page that calls a component of a package of the module that
// does not generate is an error naming that package's first error; one
// that calls a component of another package placing a shard whose options
// cannot be read is an error naming the shard and its place.
func TestNoRuntimeUnresolvedAndForeignShard(t *testing.T) {
	g := NewRun()
	generateIn(t, g, gapsFourDir+"/kit")
	_, _, err := g.Package(gapsFourDir + "/plain")
	broken, _ := filepath.Abs(gapsFourDir + "/nogen/nogen.templ")
	want := []string{
		"plain.templ:15:3: csr=false page: calls nogen.Broken, whose package does not generate: " + broken + ":11:58: the duration of on.Debounce has to be a constant, such as 300*time.Millisecond",
		"plain.templ:23:3: csr=false page: calls kit.Shelf, which places the shard spread, whose options cannot be read (at internal/templgen/testdata/gapsfour/kit/kit.templ:27:4): declare it as var spread = ui.NewShardN(NAME, fn, options…) so a page without the runtime can be checked",
	}
	got := listErrors(t, err)
	if !slices.Equal(got, want) {
		t.Errorf("errors\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A csr=false page of an application that calls a component of another
// module is an error at the call; a block that calls it stops with
// stopForeign. The go command resolves the other module from the
// application's root, the working directory.
func TestNoRuntimeOtherModule(t *testing.T) {
	app, _ := filepath.Abs("testdata/gapsfourmod/app")
	t.Chdir(app)
	_, warnings, err := NewRun().Package(filepath.Join(app, "page"))
	got := listErrors(t, err)
	if want := []string{"page.templ:14:3: csr=false page: calls widgets.Badge, which is not a template of this module: a csr=false page cannot use it"}; !slices.Equal(got, want) {
		t.Errorf("errors %q, want %q", got, want)
	}
	const block = "page.templ:20:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls widgets.Badge, a component of another module (at page.templ:21:4)"
	if !slices.ContainsFunc(warnings, func(w Error) bool { return strings.Contains(w.Error(), block) }) {
		t.Errorf("no warning\n%s\nin\n%v", block, warnings)
	}
}

// ui.Styles and ui.Script stop a block (heads.templ): ui.Styles as part of
// the head, classed uiHead, ui.Script as a component of package ui the
// browser cannot render, classed uiComponent, in a page's view too, at its
// level and in a block. ui.Styles in a page is a generation error instead
// (testdata/errors/pagedocument), so it never stops a page's view.
func TestUIStylesAndScriptStops(t *testing.T) {
	g, _, warnings := gapsFour(t)
	const styles = "calls ui.Styles, which belongs to the head of a layout or of the framework's document"
	const script = "calls ui.Script, a component of package ui the browser cannot render"
	for _, want := range []string{
		"heads.templ:12:5: reads state but is rendered once on the server; the browser cannot render it again because its body " + styles + " (at heads.templ:13:4)",
		"heads.templ:15:5: reads state but is rendered once on the server; the browser cannot render it again because its body " + script + " (at heads.templ:16:4)",
		"heads.templ:32:5: reads state but is rendered once on the server; the browser cannot render it again because its body " + script + " (at heads.templ:33:4)",
	} {
		if !slices.ContainsFunc(warnings, func(w string) bool { return strings.HasPrefix(w, want) }) {
			t.Errorf("no warning\n%s\nin\n%q", want, warnings)
		}
	}
	for page, at := range map[string]string{"ScriptPage": "heads.templ:24:3", "ScriptBlockPage": "heads.templ:33:4"} {
		if got := g.Verdicts()[gapsFourPkg+"page."+page].Stop; got != script+" (at "+at+")" {
			t.Errorf("%s: verdict %q", page, got)
		}
		if stops := g.Stops(gapsFourPkg + "page." + page); len(stops) != 1 || stops[0].Class != "uiComponent" || stops[0].Text != script {
			t.Errorf("%s: stops %+v", page, stops)
		}
	}
	var styled []string
	for _, s := range g.Stops(gapsFourPkg + "page.HeadBlocks") {
		styled = append(styled, s.Class+" "+s.Text)
	}
	if want := []string{"uiHead " + styles, "uiComponent " + script}; !slices.Equal(styled, want) {
		t.Errorf("HeadBlocks' stops %q, want %q", styled, want)
	}
	for _, c := range g.ComponentVerdicts() {
		if c.Component == gapsFourPkg+"page.HeadBlocks" && !strings.HasPrefix(c.Stop, styles+" (at ") {
			t.Errorf("-explain's component: %+v", c)
		}
	}
}
