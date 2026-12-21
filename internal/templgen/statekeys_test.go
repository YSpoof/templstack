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
// and a component value (Valued), and a statement that gives ctx to a Go
// function (Helper's fromContext); one of plain markup says nothing. A
// structure without a header written in the template (Headless: a tagless
// switch whose first clause is default, a for without a condition) is one
// too.
func TestVaryingStructures(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	src := string(files["app_templ.go"])
	body := func(name string) string {
		_, text, _ := strings.Cut(src, "func "+name+"()")
		text, _, _ = strings.Cut(text, "\nfunc ")
		return text
	}
	for name, want := range map[string]int{"Places": 1, "Rows": 2, "Kinds": 1, "Valued": 1, "Seeds": 1, "Helper": 1, "Headless": 3} {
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
// data (Editor(title), Labeled(title + "!"), Framed(title), and
// Labeled(strconv.Itoa(start)): what a function returns is data) is
// wrapped in VaryIn and VaryOut; one given constants or a signal whole is
// not. Framed's children take the wrapping back
// while they render (VaryOut, then VaryIn deferred): their State, the
// caller's, keeps its SeedKeys form. A component no template writes (a Go
// function's, with or without children, a method's, another module's) is
// wrapped whatever its arguments, and its children do not take the
// wrapping back: what it renders, and how often, is not known. A Derived
// value is computed from data, not a signal given whole: Viewer(doc) is
// wrapped. A function of ui is wrapped when a component it is given
// varies. Only literals, constants, and composite literals and conversions
// of them are render-invariant: not a package-level variable, nor what a
// package-level function returns; a component's call that does not vary,
// and a handle given whole, are not data. In Carded, what may reach ctx
// without being given it renders: a call of a function value, a call given
// a closure that captured ctx or a channel it was sent on, a method of a
// value built with ctx, a
// template given whole a signal seeded with such a value; not a method of
// a value whose type cannot hold a context, nor a call given a function
// that holds no ctx, nor what a handler's function literal calls.
func TestVaryingCalls(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	src := string(files["calls_templ.go"])
	_, body, _ := strings.Cut(src, "func Calls()")
	body, _, _ = strings.Cut(body, "\nfunc ")
	count := func(re string) int { return len(regexp.MustCompile(re).FindAllString(body, -1)) }
	if in, out, back := count(`(?m)^\s*templstackref\.VaryIn\(ctx\)$`), count(`(?m)^\s*templstackref\.VaryOut\(ctx\)$`), count(`(?m)^\s*defer templstackref\.VaryIn\(ctx\)$`); in != 4 || out != 5 || back != 1 {
		t.Errorf("Calls: %d VaryIn, %d VaryOut, %d deferred VaryIn, want 4, 5 (one in the children), 1:\n%s", in, out, back, body)
	}
	for _, call := range []string{"Editor(title)", "Labeled(strconv.Itoa(start))", "Labeled(title+\"!\")", "Framed(title)"} {
		if !regexp.MustCompile(`templstackref\.VaryIn\(ctx\)\s+templ_7745c5c3_Err = ` + regexp.QuoteMeta(call)).MatchString(body) {
			t.Errorf("Calls: %s is not wrapped", call)
		}
	}
	if !strings.Contains(body, "inner := templstackref.SeedKeys(") {
		t.Errorf("Calls: the children's State is not keepable")
	}
	_, body, _ = strings.Cut(src, "func GoCalls()")
	body, _, _ = strings.Cut(body, "\nfunc ")
	for call, want := range map[string]bool{
		"goFeed()":                      true,
		"goRepeat()":                    true,
		"inFile()":                      true,
		"books.Item()":                  true,
		`templ.Join(Labeled("joined"))`: true,
		`Labeled("plain")`:              false,
		"Viewer(doc)":                   true,
		"Toggle(open)":                  false,
		"Follow(id)":                    false,
		`ui.Wrap(Framed("outer"), Editor(docTitle(id.Get())))`: true,
		`ui.Wrap(Framed("outer"), Labeled("inner"))`:           false,
		"Labeled(current)":           true,
		"Labeled(defaultLabel())":    true,
		"Labeled(string(plainName))": false,
		`Tagged(tag{Name: "a"})`:     false,
		"Tagged(tag{Name: current})": true,
		"plainBox":                   true,
		`Shown(Labeled("shown"))`:    false,
		"Shown(goFeed())":            true,
		"Renamer(rename)":            false,
	} {
		at := regexp.MustCompile(`(templstackref\.VaryIn\(ctx\)\s+)?templ_7745c5c3_Err = ` + regexp.QuoteMeta(call) + `\.Render`).FindStringSubmatch(body)
		switch {
		case at == nil:
			t.Errorf("GoCalls: no render of %s:\n%s", call, body)
		case (at[1] != "") != want:
			t.Errorf("GoCalls: %s wrapped %v, want %v", call, at[1] != "", want)
		}
	}
	if strings.Contains(body, "defer templstackref.VaryIn(ctx)") {
		t.Errorf("GoCalls: goRepeat's children take the wrapping back, though a Go component may render them more than once:\n%s", body)
	}
	_, body, _ = strings.Cut(src, "func Carded()")
	body, _, _ = strings.Cut(body, "\nfunc ")
	text := func(x string) string {
		return `templ_7745c5c3_Var\d+, templ_7745c5c3_Err = templ\.JoinStringErrs\(` + regexp.QuoteMeta(x) + `\)`
	}
	element := func(id string) string {
		return `\{\s+templ_7745c5c3_ElementWriter := templ_7745c5c3_Buffer\s+templ_7745c5c3_Buffer := templ\.GetBuffer\(\)\s+var templ_7745c5c3_ElementScripts \[\]templ\.ComponentScript\s+templ_7745c5c3_Err = templruntime\.WriteString\(templ_7745c5c3_Buffer, \d+, "<button id=\\"` + id + `\\""`
	}
	for re, want := range map[string]bool{
		text("card(title)"): true,
		`templ_7745c5c3_Err = templ\.Raw\(card\(title\)\)\.Render`: true,
		text("kit.render(title)"):                                  true,
		text(`byName["card"](title)`):                              true,
		text("apply(card, title)"):                                 true,
		text("held.String()"):                                      true,
		text("named()"):                                            true,
		text("loaded.String()"):                                    true,
		text("rec.Upper()"):                                        false,
		text("strconv.Itoa(func(n int) int { return 2 * n }(rec.Count))"): false,
		text("strings.ToUpper(title)"):                                    false,
		text("apply(strings.ToUpper, title)"):                             false,
		text("drain(ch, title)"):                                          true,
		element("literal"):                                                false,
		`templ_7745c5c3_Err = Holding\(sealed\)\.Render`:                  true,
		`templ_7745c5c3_Err = Holding\(plain\)\.Render`:                   false,
	} {
		at := regexp.MustCompile(`(templstackref\.VaryIn\(ctx\)\s+)?` + re).FindStringSubmatch(body)
		switch {
		case at == nil:
			t.Errorf("Carded: no %s:\n%s", re, body)
		case (at[1] != "") != want:
			t.Errorf("Carded: %s wrapped %v, want %v", re, at[1] != "", want)
		}
	}
}

// TestVaryingStaleCallee generates testdata/keepstale/page alone: the
// generated files of kit on disk are not what its template generates now
// (an older Box's, without its loop's wrapping), so the program renders a
// Box that does not say what it should: its call is wrapped, as a
// component written in Go is; fresh.Box, whose files are current, is not.
// With kit generated in the same run, before page as a run orders them by
// their imports, the run writes kit's files: its call is not wrapped.
func TestVaryingStaleCallee(t *testing.T) {
	wrapped := func(dirs ...string) map[string]bool {
		files, _ := generateIn(t, NewRun(), dirs...)
		got := map[string]bool{}
		for _, m := range regexp.MustCompile(`(templstackref\.VaryIn\(ctx\)\s+)?templ_7745c5c3_Err = (\w+)\.Box\(\)\.Render`).FindAllStringSubmatch(string(files["page_templ.go"]), -1) {
			got[m[2]] = m[1] != ""
		}
		return got
	}
	const dir = "testdata/keepstale/"
	if got, want := wrapped(dir+"page"), map[string]bool{"kit": true, "fresh": false}; !maps.Equal(got, want) {
		t.Errorf("page alone: wrapped %v, want %v", got, want)
	}
	if got, want := wrapped(dir+"kit", dir+"page"), map[string]bool{"kit": false, "fresh": false}; !maps.Equal(got, want) {
		t.Errorf("kit, then page: wrapped %v, want %v", got, want)
	}
}

// TestStateAfterReturn generates testdata/statekeys: a State declared
// after a return written in a statement of its template is unknown; one
// before it (after a Go function's own return, earlier in the file), and
// one after a function literal's own return, are not. A component rendered
// after such a return is wrapped (Early's late ones, Crumb's call of
// itself), and its children do not take the wrapping back; one before it
// is not, nor are the caller's after a return in a component's children
// (Boxed), which ends the children alone; a State in the statement of a
// one-line return, after it, is unknown (SameBlock). A template whose
// statements hold a goto (Looped), a defer (Deferred) or a go (Spawned) is
// conditional as a whole: its State is unknown, its component's call
// wrapped; from a defer's or a go's statement on, the render says so until
// the template returns, so the deferred renders run inside it. The
// children's render, which templ writes without a place in the template,
// is wrapped as a component's is: in a template that jumps (Repeated),
// after a return (Cut); not without an exit (Whole).
func TestStateAfterReturn(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	src := string(files["early_templ.go"])
	got := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\s*(\w+) := (templstackref\.SeedKeys\()?State\(`).FindAllStringSubmatch(src, -1) {
		got[m[1]] = m[2] != ""
	}
	if want := map[string]bool{"before": true, "afterLit": true, "after": false, "open": true, "looped": false, "kept": false, "spawned": false, "same": false, "inChildren": false, "outside": true}; !maps.Equal(got, want) {
		t.Errorf("keepable: %v, want %v", got, want)
	}
	body := func(name string) string {
		_, text, _ := strings.Cut(src, "func "+name+"()")
		text, _, _ = strings.Cut(text, "\nfunc ")
		return text
	}
	for _, c := range []struct {
		name, call string
		want       bool
	}{
		{"Early", `Labeled("early")`, false},
		{"Early", `Labeled("late")`, true},
		{"Early", `Framed("late")`, true},
		{"Crumb", "Crumb()", true},
		{"Looped", `Labeled("again")`, true},
		{"Deferred", `Labeled("after")`, true},
		{"Spawned", `Labeled("later")`, true},
		{"Boxed", `Labeled("inChildren")`, true},
		{"Boxed", `Labeled("outside")`, false},
	} {
		at := regexp.MustCompile(`(templstackref\.VaryIn\(ctx\)\s+)?templ_7745c5c3_Err = ` + regexp.QuoteMeta(c.call) + `\.Render`).FindStringSubmatch(body(c.name))
		switch {
		case at == nil:
			t.Errorf("%s: no render of %s:\n%s", c.name, c.call, body(c.name))
		case (at[1] != "") != c.want:
			t.Errorf("%s: %s wrapped %v, want %v", c.name, c.call, at[1] != "", c.want)
		}
	}
	if strings.Contains(body("Early"), "defer templstackref.VaryIn(ctx)") {
		t.Errorf("Early: the children of a call after the return take the wrapping back:\n%s", body("Early"))
	}
	for name, want := range map[string]bool{"Repeated": true, "Cut": true, "Whole": false} {
		at := regexp.MustCompile(`(templstackref\.VaryIn\(ctx\)\s+)?templ_7745c5c3_Err = templ_7745c5c3_Var\d+\.Render\(ctx, templ_7745c5c3_Buffer\)`).FindStringSubmatch(body(name))
		switch {
		case at == nil:
			t.Errorf("%s: no render of the children:\n%s", name, body(name))
		case (at[1] != "") != want:
			t.Errorf("%s: the children's render wrapped %v, want %v", name, at[1] != "", want)
		}
	}
	for name, stmt := range map[string]string{"Deferred": "for _, row := range deferredRows()", "Spawned": "go func()"} {
		if !regexp.MustCompile(`templstackref\.VaryIn\(ctx\)\s+defer templstackref\.VaryOut\(ctx\)\s+(templstackref\.VaryIn\(ctx\)\s+)?` + regexp.QuoteMeta(stmt)).MatchString(body(name)) {
			t.Errorf("%s: the render does not say so from %s until it returns:\n%s", name, stmt, body(name))
		}
	}
}

// TestVaryingStatements generates testdata/statekeys: a {{ }} statement
// that gives a component to a Go function (toHTML) or calls its Render is
// wrapped in VaryIn and VaryOut, as a call of a component no template
// writes is; one that only makes a component, or declares a State, is
// not, nor is a template's switch of plain markup.
func TestVaryingStatements(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	_, body, _ := strings.Cut(string(files["calls_templ.go"]), "func Rendered()")
	body, _, _ = strings.Cut(body, "\nfunc ")
	for stmt, want := range map[string]bool{
		`html := toHTML(ctx, Editor("a"))`:     true,
		`_ = Editor("b").Render(ctx, discard)`: true,
		`made := Editor("c")`:                  false,
		`kept := templstackref.SeedKeys(`:      false,
		`templ_7745c5c3_Err = made.Render(`:    true,
	} {
		at := regexp.MustCompile(`(templstackref\.VaryIn\(ctx\)\s+)?` + regexp.QuoteMeta(stmt)).FindStringSubmatch(body)
		switch {
		case at == nil:
			t.Errorf("Rendered: no %s:\n%s", stmt, body)
		case (at[1] != "") != want:
			t.Errorf("Rendered: %s wrapped %v, want %v", stmt, at[1] != "", want)
		}
	}
	if in, out := strings.Count(body, "templstackref.VaryIn(ctx)"), strings.Count(body, "templstackref.VaryOut(ctx)"); in != 3 || out != 3 {
		t.Errorf("Rendered: %d VaryIn, %d VaryOut, want 3 each:\n%s", in, out, body)
	}
}

// TestVaryingHelpers generates testdata/statekeys: in Helped, the
// statement, the text and templ.Raw that give ctx to noteOf are wrapped,
// Query's statement is not; in Gone,
// ui.NotFound of a component value is wrapped once on the server and once
// in the view.
func TestVaryingHelpers(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/statekeys")
	src := string(files["calls_templ.go"])
	body := func(name string) string {
		_, text, _ := strings.Cut(src, "func "+name+"()")
		text, _, _ = strings.Cut(text, "\nfunc ")
		return text
	}
	helped := body("Helped")
	for _, re := range []string{`note := noteOf\(ctx\)`, `templ_7745c5c3_Var\d+, templ_7745c5c3_Err = templ\.JoinStringErrs\(noteOf\(ctx\)\)`, `templ_7745c5c3_Err = templ\.Raw\(noteOf\(ctx\)\)`} {
		if !regexp.MustCompile(`templstackref\.VaryIn\(ctx\)\s+` + re).MatchString(helped) {
			t.Errorf("Helped: %s is not wrapped", re)
		}
	}
	if n := strings.Count(helped, "templstackref.VaryIn(ctx)"); n != 3 {
		t.Errorf("Helped: %d VaryIn, want 3:\n%s", n, helped)
	}
	if n := strings.Count(body("Gone"), "templstackref.VaryIn(ctx)"); n != 1 {
		t.Errorf("Gone: %d VaryIn on the server, want 1", n)
	}
	_, view, _ := strings.Cut(src, `statekeys.Gone", "`)
	view, _, _ = strings.Cut(view, "templstackui.Register")
	if in, out := strings.Count(view, "b.vary(1);"), strings.Count(view, "b.vary(-1);"); in != 1 || out != 1 {
		t.Errorf("Gone's view: %d b.vary(1), %d b.vary(-1), want 1 each:\n%s", in, out, view)
	}
}
