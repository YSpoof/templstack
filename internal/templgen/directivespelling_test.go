package templgen_test

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
)

// liveLayout is a package whose template Layout declares live state and
// reads it where the browser does not follow it: a warning, unless mark,
// written above Layout, makes it a page (livestate.go inRegion).
func liveLayout(mark string) string {
	return `package page

import . "github.com/yspoof/templstack/rx"

templ Value(v float64) {
	<p>{ v }</p>
}

` + mark + `
templ Layout() {
	{{ pos := LiveState(ctx, 1.5) }}
	@Value(pos.Get())
	<p>{ pos.Get() }</p>
}
`
}

// TestPageDirectiveSpelling: the generator reads //templstack:page as the
// route tree does (internal/routes parseDirective): the word ends at a space
// or a tab. A page's read of live state is not warned of; a template that is
// no page is. White space after the slashes or around the colon is refused
// (markspelling.go).
func TestPageDirectiveSpelling(t *testing.T) {
	for name, c := range map[string]struct {
		mark    string
		page    bool
		refused string
	}{
		"bare":                 {"//templstack:page", true, ""},
		"a tab and a word":     {"//templstack:page\troot", true, ""},
		"a space and a word":   {"//templstack:page root", true, ""},
		"a longer word":        {"//templstack:pagex", false, ""},
		"a space after colon":  {"//templstack: page", false, "white space after the colon"},
		"a tab after colon":    {"//templstack:\tpage root", false, "white space after the colon"},
		"a space before colon": {"//templstack :page", false, "reads as a page mark"},
		"a space after //":     {"// templstack:page", false, "reads as a page mark"},
		"no mark":              {"", false, ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings, err := generateTemplate(t, liveLayout(c.mark))
			if refused(t, err, c.refused) {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if page := len(warnings) == 0; page != c.page {
				t.Errorf("a page: %v, want %v; warnings %q", page, c.page, warnings)
			}
			for _, w := range warnings {
				if !strings.Contains(w, "LiveState pos is rendered here") {
					t.Errorf("another warning: %s", w)
				}
			}
		})
	}
}

// refused checks err against want, a part of its message or "" for no
// refusal, and reports whether the source was to be refused.
func refused(t *testing.T, err error, want string) bool {
	t.Helper()
	if want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
		t.Errorf("error %v, want one that holds %q", err, want)
	}
	return want != ""
}

// TestServerDirectiveSpelling: //templstack:server keeps the page's view
// out of the generated code, which is public; //templstack: server, which
// the route tree refuses and gofmt makes a comment, is refused.
func TestServerDirectiveSpelling(t *testing.T) {
	const page = `package page

%s
templ Page(id string) {
	<p>secret markup { id }</p>
}
`
	for name, c := range map[string]struct {
		marks   string
		view    bool
		refused string
	}{
		"no mark":                                {"//templstack:page", true, ""},
		"the mark":                               {"//templstack:page\n//templstack:server it holds the plan", false, ""},
		"a space after colon":                    {"//templstack:page\n//templstack: server it holds the plan", false, "white space after the colon"},
		"a tab after the word":                   {"//templstack:page\n//templstack:server\tit holds the plan", false, ""},
		"a longer word":                          {"//templstack:page\n//templstack:serverx", true, ""},
		"above the package":                      {"//templstack:page", false, ""},
		"above the package, a space after colon": {"//templstack:page", false, "white space after the colon"},
	} {
		t.Run(name, func(t *testing.T) {
			src := strings.Replace(page, "%s", c.marks, 1)
			switch name {
			case "above the package":
				src = "//templstack:server it holds the plan\n\n" + src
			case "above the package, a space after colon":
				src = "//templstack: server it holds the plan\n\n" + src
			}
			generated, _, err := generateTemplate(t, src)
			if refused(t, err, c.refused) {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if view := strings.Contains(generated, "RegisterView("); view != c.view {
				t.Errorf("a view: %v, want %v", view, c.view)
			}
		})
	}
}

// TestDirectivesAsTheRouteTreeReadsThem: for each spelling, the generator
// tells a directive where the route tree does: routes.AsksForLinks reads
// //templstack:links above the package clause with the tree's own reader,
// and //templstack:server above the package clause keeps the pages of the
// package on the server here. A spelling with white space that neither
// takes for the directive is refused, not passed over.
func TestDirectivesAsTheRouteTreeReadsThem(t *testing.T) {
	const colon, near = "white space after the colon", "reads as a server mark"
	for spelling, refusal := range map[string]string{
		"//templstack:%s": "", "//templstack: %s": colon, "//templstack:\t%s": colon, "//templstack:  %s  ": colon, "//templstack:%sx": "",
		"// templstack:%s": near, "//templstack :%s": near, "//templstack:\u00a0%s": "", "//templstack:%s\u00a0": "", "//Templstack:%s": "",
		"//templstack:%s:": "", "//templstack:": "", "//templstack:x %s": "",
	} {
		links := strings.ReplaceAll(spelling, "%s", "links") + "\n\npackage page\n"
		f, err := parser.ParseFile(token.NewFileSet(), "page.go", links, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		tree := routes.AsksForLinks(f)
		src := strings.ReplaceAll(spelling, "%s", "server") + "\n\npackage page\n\n//templstack:page\ntempl Page() {\n\t<p>x</p>\n}\n"
		generated, _, err := generateTemplate(t, src)
		if refused(t, err, refusal) {
			if tree {
				t.Errorf("%q: refused, and a directive to the route tree", spelling)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if here := !strings.Contains(generated, "RegisterView("); here != tree {
			t.Errorf("%q: a directive to the generator: %v, to the route tree: %v", spelling, here, tree)
		}
	}
}
