package templgen_test

import (
	"strings"
	"testing"
)

// TestLiveStateReads: a read of live state where the browser does not
// follow it is reported once per state and line, in a component that may be
// a layout's; reads the browser follows are not, and a page's are not.
func TestLiveStateReads(t *testing.T) {
	const head = `package page

import (
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/ui"
	. "github.com/yspoof/templstack/rx"
)

var menu = ui.NewShard1("templgenTest.livestate", Menu)

var _ on.Option

templ Menu(s Signal[float64]) {
	<p>menu</p>
}

templ Value(v float64) {
	<p>{ v }</p>
}

templ Follow(s Signal[float64]) {
	<p>{ s.Get() }</p>
}

`
	const layout = "templ Layout() {\n\t{{ pos := LiveState(ctx, 1.5) }}\n\t{{ note := LiveState(ctx, \"n\") }}\n\t"
	warn := func(at, name string) string {
		return "page.templ:" + at + ": LiveState " + name + " is rendered here where the browser does not follow it: in a layout, this value makes the layout be rendered again on every navigation; read it in a reactive text or attribute, or pass the signal instead of its value"
	}
	for name, c := range map[string]struct {
		body string
		want []string
	}{
		"component argument": {`@Value(pos.Get())`, []string{warn("28:9", "pos")}},
		"go statement":       {"{{ x := pos.Get() + 1 }}\n\t<p>{ x }</p>", []string{warn("28:10", "pos")}},
		"shard argument":     {`@menu.Component(pos)`, []string{warn("28:18", "pos")}},
		"static block":       {"//templstack:static\n\tif pos.Get() > 1 {\n\t\t<p>x</p>\n\t}", []string{warn("29:5", "pos")}},
		"bound textarea":     {`<textarea { Bind(note)... }>{ note.Get() }</textarea>`, []string{warn("28:32", "note")}},
		"twice on a line":    {`@Value(pos.Get() + pos.Get())`, []string{warn("28:9", "pos")}},
		"reactive text":      {`<p>{ pos.Get() }</p><p>{ note.Get() }</p>`, nil},
		"bind":               {`<input { Bind(pos)... }/>`, nil},
		"signal argument":    {`@Follow(pos)`, nil},
		"class":              {`<p { Class("a", "on", pos.Get() > 1)... }></p>`, nil},
		"attribute":          {`<meter value={ pos.Get() }></meter>`, nil},
		"handler":            {`<button { on.Click(func() { pos.Set(0) })... }></button>`, nil},
		"block":              {"if pos.Get() > 1 {\n\t\t<p>{ pos.Get() }</p>\n\t}", nil},
		"derived":            {"{{ twice := Derived(ctx, pos.Get() * 2) }}\n\t<p>{ twice.Get() }</p>", nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings, err := generateTemplate(t, head+layout+c.body+"\n\t<p>{ note.Get() }{ pos.Get() }</p>\n}\n")
			if err != nil {
				t.Fatal(err)
			}
			if got, want := strings.Join(warnings, "\n"), strings.Join(c.want, "\n"); got != want {
				t.Errorf("warnings:\n%s\nwant:\n%s", got, want)
			}
		})
	}
	t.Run("a page", func(t *testing.T) {
		_, warnings, err := generateTemplate(t, head+"//templstack:page\n"+layout+"@Value(pos.Get())\n\t<p>{ note.Get() }</p>\n}\n")
		if err != nil || len(warnings) > 0 {
			t.Errorf("%v %q", err, warnings)
		}
	})
}

// TestPageReadsLayoutState: a page reaches a layout's signal through the
// context, which the layout sets before its children: the page's reactive
// text captures the layout's signal, a marker of the page region over
// state of the layouts kept on screen (browser/region.js startRegion).
func TestPageReadsLayoutState(t *testing.T) {
	const src = `package page

import "context"
import . "github.com/yspoof/templstack/rx"

type posKey struct{}

func posOf(ctx context.Context) Signal[float64] {
	s, _ := ctx.Value(posKey{}).(Signal[float64])
	return s
}

templ Layout() {
	{{ pos := LiveState(ctx, 1.5) }}
	{{ ctx = context.WithValue(ctx, posKey{}, pos) }}
	<main>{ children... }</main>
}

//templstack:page
templ Page() {
	{{ pos := posOf(ctx) }}
	<p>{ pos.Get() }</p>
}
`
	generated, warnings, err := generateTemplate(t, src)
	if err != nil || len(warnings) > 0 {
		t.Fatalf("%v %q", err, warnings)
	}
	page := generated[strings.Index(generated, "func Page("):]
	if !strings.Contains(page, "templstackref.TextRef(") || !strings.Contains(page, "pos.Get(), pos)") {
		t.Errorf("the page's text is no reactive text over the layout's signal:\n%s", page)
	}
}

// TestLiveStateParameterReads: a component of the same file called with
// live state (the signal itself) takes live state: its reads of that
// parameter where the browser does not follow them are reported too, one
// level deep; called with plain State, nothing is.
func TestLiveStateParameterReads(t *testing.T) {
	const head = `package page

import . "github.com/yspoof/templstack/rx"

templ Bar(s Signal[float64]) {
	{{ x := s.Get() }}
	<p>{ x }</p>
	<p>{ s.Get() }</p>
}

`
	for name, c := range map[string]struct {
		decl string
		want []string
	}{
		"live state": {"LiveState", []string{"page.templ:6:10: LiveState s is rendered here where the browser does not follow it: in a layout, this value makes the layout be rendered again on every navigation; read it in a reactive text or attribute, or pass the signal instead of its value"}},
		"state":      {"State", nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings, err := generateTemplate(t, head+"templ Layout() {\n\t{{ pos := "+c.decl+"(ctx, 1.5) }}\n\t@Bar(pos)\n}\n")
			if err != nil {
				t.Fatal(err)
			}
			if got, want := strings.Join(warnings, "\n"), strings.Join(c.want, "\n"); got != want {
				t.Errorf("warnings:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}
