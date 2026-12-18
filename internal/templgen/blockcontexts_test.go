package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// contextStops are constructs whose value templ writes in a context the
// browser's builder has no twin for, or by a rule it does not follow: each
// is the body of a block, with the phrase of the stop it must give, in
// every spelling templ takes for it (names in any case, the same attribute
// through a spread).
var contextStops = []struct {
	params, body, stop string
}{
	// Event handlers: templ writes a script's call, unescaped.
	{"s string", `<p onclick={ templ.JSFuncCall("f", s) }>x</p>`, "writes an attribute in the event context"},
	{"s string", `<p ONCLICK={ templ.JSFuncCall("f", s) }>x</p>`, "writes an attribute in the event context"},
	{"s string", `<p onClick={ templ.JSFuncCall("f", s) }>x</p>`, "writes an attribute in the event context"},
	{"s string", `<p hx-on:click={ templ.JSFuncCall("f", s) }>x</p>`, "writes an attribute in the event context"},
	{"s string", `<p data-hx-on-click={ templ.JSFuncCall("f", s) }>x</p>`, "writes an attribute in the event context"},
	{"s string", `<p on={ templ.JSFuncCall("f", s) }>x</p>`, "writes an attribute in the event context"},
	// Styles: templ sanitizes each declaration.
	{"s string", `<p style={ s }>x</p>`, "writes style={ ... }"},
	{"s string", `<p STYLE={ s }>x</p>`, "writes style={ ... }"},
	{"s string", `<p Style={ templ.SafeCSS(s) }>x</p>`, "writes style={ ... }"},
	// srcdoc is escaped twice, srcset sanitized by candidate.
	{"s string", `<iframe srcdoc={ s }></iframe>`, "writes an attribute in the srcdoc context"},
	{"s string", `<p SRCDOC={ s }></p>`, "writes an attribute in the srcdoc context"},
	{"s string", `<p data-srcdoc={ s }></p>`, "writes an attribute in the srcdoc context"},
	{"s string", `<img srcset={ s }/>`, "writes an attribute in the srcset context"},
	{"s string", `<img SrcSet={ s }/>`, "writes an attribute in the srcset context"},
	{"s string", `<link imagesrcset={ s }/>`, "writes an attribute in the srcset context"},
	{"s string", `<img data-srcset={ s }/>`, "writes an attribute in the srcset context"},
	{"s string", `<img x:srcset={ s }/>`, "writes an attribute in the srcset context"},
	// SVG animation values, which may set an href.
	{"s string", `<svg><set attributeName="href" to={ s }></set></svg>`, "writes an attribute in the animation context"},
	{"s string", `<svg><animate attributeName="href" VALUES={ s }></animate></svg>`, "writes an attribute in the animation context"},
	{"s string", `<svg><animate attributeName="href" from={ s } by={ s }></animate></svg>`, "writes an attribute in the animation context"},
	// Names templ computes or sanitizes at render.
	{"s string", `<p CLASS={ s }>x</p>`, "writes CLASS={ ... }"},
	{"s string", `<p { "data-" + s }={ s }>x</p>`, "computes an attribute name"},
	{"s string", `<p { s }?={ s == "" }>x</p>`, "computes an attribute name"},
	// Spreads: names and contexts from data.
	{"attrs templ.Attributes", `<p { attrs... }>x</p>`, "attributes from outside the block or the view"},
	{"s string", `<p { templ.Attributes{s: s}... }>x</p>`, "spreads templ.Attributes with the key s"},
	{"s string", `<p { templ.Attributes{"a b": s}... }>x</p>`, "spreads templ.Attributes with the key"},
	{"s string", `<p { templ.Attributes{"a=b": s}... }>x</p>`, "spreads templ.Attributes with the key"},
	{"s string", `<p { templ.Attributes{"a>": s}... }>x</p>`, "spreads templ.Attributes with the key"},
	{"s string", `<p { templ.Attributes{"": s}... }>x</p>`, "spreads templ.Attributes with the key"},
	{"s string", `<p { templ.Attributes{"onclick": s}... }>x</p>`, `the key "onclick", an attribute in the event context`},
	{"s string", `<p { templ.Attributes{"ONCLICK": s}... }>x</p>`, `the key "ONCLICK", an attribute in the event context`},
	{"s string", `<p { templ.Attributes{"hx-on:click": s}... }>x</p>`, `an attribute in the event context`},
	{"s string", `<p { templ.Attributes{"style": s}... }>x</p>`, `the key "style", an attribute in the style context`},
	{"s string", `<p { templ.Attributes{"STYLE": templ.SafeCSS(s)}... }>x</p>`, `the key "STYLE", an attribute in the style context`},
	{"s string", `<p { templ.Attributes{"srcdoc": s}... }>x</p>`, `an attribute in the srcdoc context`},
	{"s string", `<p { templ.Attributes{"SrcSet": s}... }>x</p>`, `an attribute in the srcset context`},
	{"s string", `<p { templ.Attributes{"to": s}... }>x</p>`, `an attribute in the animation context`},
	{"s string", `<p { templ.Attributes{"VALUES": s}... }>x</p>`, `an attribute in the animation context`},
	{"s string", `<p { templ.Attributes{"title": Label(s)}... }>x</p>`, `the key "title" of type`},
	{"s string", `<p { templ.Attributes{"title": &s}... }>x</p>`, `the key "title" of type`},
	{"s string", `<p { templ.Attributes{"title": []string{s}}... }>x</p>`, `the key "title" of type`},
	{"s string", `<p { templ.Attributes{"title": templ.JSFuncCall("f", s)}... }>x</p>`, `the key "title" of type`},
	{"s string", `<p { templ.Attributes{"title": func() bool { return s == "" }}... }>x</p>`, `the key "title" of type`},
	{"s string", `<p { templ.Attributes{"title": 'a'}... }>x</p>`, `the key "title" of type`},
	{"s string", `<p { templ.Attributes{"href": templ.KV(Label(s), true)}... }>x</p>`, `the key "href" of type`},
	{"s string", "{{ u := templ.SafeURL(s) }}\n\t\t<p { templ.Attributes{\"href\": &u}... }>x</p>", "its body "},
	{"s string", `<p { templ.OrderedAttributes{{Key: "title", Value: s}}... }>x</p>`, "spreads templ.Attributes"},
	// Classes templ writes by other rules.
	{"s string", `<p class={ Label(s) }>x</p>`, "writes class item"},
	{"s string", `<p class={ map[string]bool{s: true} }>x</p>`, "writes class item"},
	{"s string", `<p class={ templ.SafeClass(s) }>x</p>`, "writes class item"},
	{"s string", `<p class={ templ.KV(Label(s), true) }>x</p>`, "writes class item"},
	{"s []string", `<p class={ templ.Classes(templ.Classes(s)...) }>x</p>`, "writes class item"},
	// Script and style elements, in any case of their names.
	{"s string", `<script>var x = {{ s }};</script>`, "writes a <script> element"},
	{"s string", `<sCRIPT>x</sCRIPT>`, "writes a <script> element"},
	{"s string", `<style>p { color: red }</style>`, "writes a <style> element"},
	{"s string", `<sTYLE>x</sTYLE>`, "writes a <style> element"},
	{"s string", `<svg><script>var x = 1;</script></svg>`, "writes a <script> element"},
	{"s string", `@templ.JSONScript("id", s)`, "a component of another module"},
	{"s string", `@templ.JSFuncCall("f", s)`, "a component of another module"},
	{"s string", `@templ.Raw(s, nil)`, "writes templ.Raw with errors"},
	{"s string", `<textarea>@inner(s)</textarea>`, "calls a component inside <textarea>"},
	{"s string", `<title>@inner(s)</title>`, "calls a component inside <title>"},
	// Values fmt writes through a method of their type.
	{"s string", `<p>{ Level(len(s)) }</p>`, "which templ writes with"},
	{"s string", `<p title={ Level(len(s)) }>x</p>`, "which templ writes with"},
	{"s string", `<p>{ Masked(s) }</p>`, "has no text the browser writes as fmt does"},
	{"s string", `<p title={ Masked(s) }>x</p>`, "has no text the browser writes as fmt does"},
	{"s string", `<a href={ Masked(s) }>x</a>`, "has no text the browser writes as fmt does"},
	{"s string", `<p>{ Hex(len(s)) }</p>`, "has no text the browser writes as fmt does"},
	{"s string", `<p data-on={ Shown(s == "") }>x</p>`, "has no text the browser writes as fmt does"},
	{"ss []string", "<ul>\n\t\t\tfor _, s := range ss {\n\t\t\t\t<li id={ Masked(s) }>x</li>\n\t\t\t}\n\t\t</ul>", "has no text the browser writes as fmt does"},
	// Types whose text the browser does not write as fmt does.
	{"s string", `<p>{ uint(len(s)) }</p>`, "has no text the browser writes as fmt does"},
	{"s string", `<p>{ int64(len(s)) }</p>`, "has no text the browser writes as fmt does"},
	{"s string", `<p>{ float32(len(s)) }</p>`, "has an expression the browser cannot run"},
	{"s string", `<p title={ 'a' + rune(len(s)) }>x</p>`, "has no text the browser writes as fmt does"},
	{"s string", `<p>{ complex(float64(len(s)), 1) }</p>`, "has an expression the browser cannot run"},
}

// contextStopsSource is the template file of contextStops: one template a
// stop, T0, T1, ..., each a block around the construct.
func contextStopsSource() (string, []int) {
	var b strings.Builder
	b.WriteString(`package p

import (
	"fmt"

	"github.com/a-h/templ"
	. "github.com/yspoof/templstack/rx"
)

type Label string

type Level int

func (l Level) String() string { return "level" }

// Masked, Hex and Shown are written by fmt through Format.
type Masked string

func (Masked) Format(f fmt.State, _ rune) { fmt.Fprint(f, "***") }

type Hex int

func (h Hex) Format(f fmt.State, _ rune) { fmt.Fprintf(f, "0x%x", int(h)) }

type Shown bool

func (Shown) Format(f fmt.State, _ rune) { fmt.Fprint(f, "?") }

templ inner(s string) {
	<b>{ s }</b>
}
`)
	lines := make([]int, len(contextStops))
	for i, c := range contextStops {
		fmt.Fprintf(&b, "\ntempl T%d(%s) {\n\t{{ shown := State(ctx, true) }}\n", i, c.params)
		lines[i] = strings.Count(b.String(), "\n") + 1
		fmt.Fprintf(&b, "\tif shown.Get() {\n\t\t%s\n\t}\n}\n", c.body)
	}
	return b.String(), lines
}

// Every construct of contextStops stops its block, by its own phrase: the
// server renders it once, and the browser has no function for it.
func TestBlockContextStops(t *testing.T) {
	src, lines := contextStopsSource()
	_, files, warnings := generateSource(t, "stops.templ", src)
	for i, c := range contextStops {
		at := fmt.Sprintf("stops.templ:%d:", lines[i])
		found := ""
		for _, w := range warnings {
			if text := w.Error(); strings.Contains(text, at) && strings.Contains(text, "the browser cannot render it again because its body ") {
				found = text
			}
		}
		switch {
		case found == "":
			t.Errorf("T%d: %s builds; want the stop %q", i, c.body, c.stop)
		case !strings.Contains(found, c.stop):
			t.Errorf("T%d: %s stops with\n%s\nwant %q", i, c.body, found, c.stop)
		}
	}
	if out := string(files["stops_templ.go"]); strings.Contains(out, "BlockOpen") {
		t.Errorf("a block of a stopped construct is built:\n%s", out[strings.Index(out, "RegisterScript"):])
	}
}
