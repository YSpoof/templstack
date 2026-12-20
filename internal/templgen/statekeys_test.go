package templgen

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestStateSeedKeys generates testdata/statekeys: each State is classified
// by its seed. A constant seed (literals, constants, calls of package-level
// functions on such values) and one that reads keys of URL state, directly
// or through a Derived value, are written as templstackref.SeedKeys(...)
// with those keys; any other seed (a helper given ctx, a local, a
// component's parameter, a State's Peek) is left as it is. A Peek of a key,
// directly or in a Derived, is a read of it. The page's view marks each
// State alike: $.seed with the keys, null for the unclassified; the States
// of the components of another file of the page included. Each classified
// State carries its site, "HASH:N", the same on both sides. A State declared
// in a block (inIf) is unknown: the render keys' trace, which judges its
// uses, walks the statements outside every block (and the render would
// list it unknown, made under an if).
func TestStateSeedKeys(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	want := map[string]string{"count": "", "shown": "", "draft": `"q"`, "both": `"page","q"`, "hint": "null", "local": "null", "open": "", "n": "null", "peeked": `"q"`, "ahead": `"page"`, "again": "null", "top": "", "inIf": "null", "flow": "null"}
	server, view, sites := map[string]string{}, map[string]string{}, map[string]string{}
	srcs := []string{string(files["app_templ.go"]), string(files["panel_templ.go"])}
	for _, src := range srcs {
		for _, m := range regexp.MustCompile(`(?m)^\s*(\w+) := templstackref\.SeedKeys\((?:Live)?State\(.*\), "([0-9a-f]{8}:\d+)"((?:, "\w+")*)\)$`).FindAllStringSubmatch(src, -1) {
			server[m[1]] = strings.ReplaceAll(strings.TrimPrefix(m[3], ", "), ", ", ",")
			sites[m[1]] = m[2]
		}
		for _, m := range regexp.MustCompile(`(?m)^\s*(\w+) :?= (?:Live)?State\(`).FindAllStringSubmatch(src, -1) {
			server[m[1]] = "null"
		}
	}
	for _, src := range srcs {
		for _, m := range regexp.MustCompile(`const v_(\w+) = \$\.seed\(b\.state\(.*?\), (null|\[[^\]]*\])(?:, \\"([0-9a-f]{8}:\d+)\\")?\);`).FindAllStringSubmatch(src, -1) {
			view[m[1]] = strings.Trim(strings.NewReplacer(`\"`, `"`, " ", "").Replace(m[2]), "[]")
			if m[3] != sites[m[1]] {
				t.Errorf("the view's site of %s: %q, the server's %q", m[1], m[3], sites[m[1]])
			}
		}
	}
	if !maps.Equal(server, want) {
		t.Errorf("on the server: %v, want %v", server, want)
	}
	if distinct := slices.Compact(slices.Sorted(maps.Values(sites))); len(distinct) != len(sites) {
		t.Errorf("two States share a site: %v", sites)
	}
	delete(want, "hint") // Helper has no view: fromContext is not translated
	delete(want, "ahead")
	delete(want, "flow")
	if !maps.Equal(view, want) {
		t.Errorf("in the views: %v, want %v", view, want)
	}
}

// TestVaryingStructures generates testdata/statekeys: each if (with its
// else), for, switch and type switch of a template that holds a State, a
// component call, the children or a component value says so to the render
// before and after it, on the server and in the view, and so do a
// component call given data (Rows' and Seeds' Counter; TestVaryingCalls)
// and a component value (Valued); one of plain markup says nothing.
func TestVaryingStructures(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	src := string(files["app_templ.go"])
	body := func(name string) string {
		_, text, _ := strings.Cut(src, "func "+name+"()")
		text, _, _ = strings.Cut(text, "\nfunc ")
		return text
	}
	for name, want := range map[string]int{"Places": 1, "Rows": 2, "Kinds": 1, "Valued": 1, "Seeds": 1, "Helper": 0} {
		if in, out := strings.Count(body(name), "templstackref.VaryIn(ctx)"), strings.Count(body(name), "templstackref.VaryOut(ctx)"); in != want || out != want {
			t.Errorf("%s: %d VaryIn, %d VaryOut, want %d each", name, in, out, want)
		}
	}
	if in, out := strings.Count(src, "b.vary(1);"), strings.Count(src, "b.vary(-1);"); in == 0 || in != out {
		t.Errorf("the view of Places: %d b.vary(1), %d b.vary(-1), want as many, at least one", in, out)
	}
}

// TestStateMadeByGo generates testdata/statekeys: a State made by a Go
// function, of the .templ file or of a .go file, or in a function literal
// of a statement, is not a template's own State call reached once: its call is left as it is (unknown in member k, the same for
// every call of the function); no view translates a Go function, so the
// page has none and its server's member k is the only list.
func TestStateMadeByGo(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	src := string(files["app_templ.go"])
	_, helper, _ := strings.Cut(src, "func newOpen(")
	helper, _, _ = strings.Cut(helper, "\n}")
	if strings.Contains(helper, "SeedKeys") {
		t.Errorf("newOpen's State is classified:\n%s", helper)
	}
	_, made, _ := strings.Cut(src, "func Made()")
	made, _, _ = strings.Cut(made, "\nfunc ")
	if strings.Contains(made, "SeedKeys") {
		t.Errorf("Made classifies a State:\n%s", made)
	}
}

// TestStateSiteByImportPath generates testdata/statekeys and
// testdata/statekeystwin, two packages of the same name, each with a page
// Seeds whose first State is count: the sites differ, as a site names the
// package by its import path.
func TestStateSiteByImportPath(t *testing.T) {
	site := func(dir string) string {
		files, _ := generateIn(t, NewRun(), dir)
		m := regexp.MustCompile(`count := templstackref\.SeedKeys\(State\(ctx, 0\), "([0-9a-f]{8}:\d+)"\)`).FindStringSubmatch(string(files["app_templ.go"]))
		if m == nil {
			t.Fatalf("%s: count is not classified", dir)
		}
		return m[1]
	}
	if a, b := site("testdata/statekeys"), site("testdata/statekeystwin"); a == b {
		t.Errorf("two packages of the same name share the site %s", a)
	}
}

// TestStateUsesFollowed generates testdata/statekeys: a State the server's
// render reads where the browser does not follow it is unknown, judged by
// the render keys' trace (renderkeys.go): its call is left as it is and its
// view's mark is null; one whose every use the browser follows keeps its
// SeedKeys form.
func TestStateUsesFollowed(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	src := string(files["uses_templ.go"])
	server, view := map[string]bool{}, map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\s*(\w+) := (templstackref\.SeedKeys\()?State\(`).FindAllStringSubmatch(src, -1) {
		server[m[1]] = m[2] != ""
	}
	for _, m := range regexp.MustCompile(`const v_(\w+) = \$\.seed\(b\.state\(.*?\), (null|\[)`).FindAllStringSubmatch(src, -1) {
		view[m[1]] = m[2] != "null"
	}
	want := map[string]bool{"bound": true, "shown": true, "passedShown": true, "filtered": false, "viaDerived": false, "passedRead": false, "inHelper": false}
	if !maps.Equal(server, want) {
		t.Errorf("on the server: %v, want %v", server, want)
	}
	if !maps.Equal(view, want) {
		t.Errorf("in the view: %v, want %v", view, want)
	}
}

// TestVaryingCalls generates testdata/statekeys: a component call given
// data (Editor(title), Labeled(title + "!"), Framed(title)) is wrapped in
// VaryIn and VaryOut; one given constants, a package-level function of
// them or a signal whole is not. Framed's children take the wrapping back
// while they render (VaryOut, then VaryIn deferred): their State, the
// caller's, keeps its SeedKeys form.
func TestVaryingCalls(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	src := string(files["calls_templ.go"])
	_, body, _ := strings.Cut(src, "func Calls()")
	body, _, _ = strings.Cut(body, "\nfunc ")
	count := func(re string) int { return len(regexp.MustCompile(re).FindAllString(body, -1)) }
	if in, out, back := count(`(?m)^\s*templstackref\.VaryIn\(ctx\)$`), count(`(?m)^\s*templstackref\.VaryOut\(ctx\)$`), count(`(?m)^\s*defer templstackref\.VaryIn\(ctx\)$`); in != 3 || out != 4 || back != 1 {
		t.Errorf("Calls: %d VaryIn, %d VaryOut, %d deferred VaryIn, want 3, 4 (one in the children), 1:\n%s", in, out, back, body)
	}
	for _, call := range []string{"Editor(title)", "Labeled(title+\"!\")", "Framed(title)"} {
		if !regexp.MustCompile(`templstackref\.VaryIn\(ctx\)\s+templ_7745c5c3_Err = ` + regexp.QuoteMeta(call)).MatchString(body) {
			t.Errorf("Calls: %s is not wrapped", call)
		}
	}
	if !strings.Contains(body, "inner := templstackref.SeedKeys(") {
		t.Errorf("Calls: the children's State is not keepable")
	}
}

// TestStateAfterReturn generates testdata/statekeys: a State declared
// after a return written in a statement of its template is unknown; one
// before it (after a Go function's own return, earlier in the file), and
// one after a function literal's own return, are not.
func TestStateAfterReturn(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	src := string(files["early_templ.go"])
	got := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\s*(\w+) := (templstackref\.SeedKeys\()?State\(`).FindAllStringSubmatch(src, -1) {
		got[m[1]] = m[2] != ""
	}
	if want := map[string]bool{"before": true, "afterLit": true, "after": false}; !maps.Equal(got, want) {
		t.Errorf("keepable: %v, want %v", got, want)
	}
}
