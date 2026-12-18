package templgen_test

import (
	"strings"
	"testing"
)

// ariaExprPage returns a template file whose Page has body, from line 18:
// the variables and functions the bodies read are declared, with a card
// that takes attributes and one that takes a struct that holds them.
func ariaExprPage(body string) string {
	return `package page

import "github.com/a-h/templ"

var a, b = true, false
var name = "x"

func f() bool   { return true }
func g() string { return "x" }

type Props struct{ Attrs templ.Attributes }

templ Card(attrs templ.Attributes) {
	<div { attrs... }></div>
}

templ Page() {
	` + body + `
}

templ Wrap(p Props) {
	<div { p.Attrs... }></div>
}
`
}

// TestAriaStateLiteralValues: the value of an aria-* key of a
// templ.Attributes literal is read by what is written: && and || and a
// parenthesised comparison and a negated call are bools by their operator
// and warn, whatever they contain; a string concatenation, a call (its type
// is unknown before the Go is checked) and a variable do not. The literal is
// read as the attributes passed to a component and nested inside another
// composite literal (a struct field, a slice, another attributes literal,
// an argument), but only as written: a map[string]any converted to
// templ.Attributes is not read.
func TestAriaStateLiteralValues(t *testing.T) {
	expr := func(x string) string {
		return `"aria-busy": ` + x + ` writes aria-busy with no value when it holds and no aria-busy when it does not, which assistive technology reads as false: write "aria-busy": strconv.FormatBool(` + x + `)`
	}
	for name, c := range map[string]struct {
		body string
		want []string
	}{
		"and":                 {`<p { templ.Attributes{"aria-busy": a && b}... }>x</p>`, []string{"page.templ:18:24: " + expr("a && b")}},
		"or":                  {`<p { templ.Attributes{"aria-busy": a || b}... }>x</p>`, []string{"page.templ:18:24: " + expr("a || b")}},
		"parenthesised":       {`<p { templ.Attributes{"aria-busy": (len(name) > 1)}... }>x</p>`, []string{"page.templ:18:24: " + expr("len(name) > 1")}},
		"negated call":        {`<p { templ.Attributes{"aria-busy": !f()}... }>x</p>`, []string{"page.templ:18:24: " + expr("!f()")}},
		"concatenation":       {`<p { templ.Attributes{"aria-busy": name + "x"}... }>x</p>`, nil},
		"call":                {`<p { templ.Attributes{"aria-busy": f()}... }>x</p>`, nil},
		"string call":         {`<p { templ.Attributes{"aria-busy": g()}... }>x</p>`, nil},
		"variable":            {`<p { templ.Attributes{"aria-busy": a}... }>x</p>`, nil},
		"card of and":         {`@Card(templ.Attributes{"aria-busy": a && b})`, []string{"page.templ:18:25: " + expr("a && b")}},
		"card of variable":    {`@Card(templ.Attributes{"aria-busy": a})`, nil},
		"struct field":        {`@Wrap(Props{Attrs: templ.Attributes{"aria-busy": a || b}})`, []string{"page.templ:18:38: " + expr("a || b")}},
		"struct field of a":   {`@Wrap(Props{Attrs: templ.Attributes{"aria-busy": a}})`, nil},
		"slice element":       {`<p { []templ.Attributes{{"id": "a"}, templ.Attributes{"aria-busy": !f()}}[1]... }>x</p>`, []string{"page.templ:18:56: " + expr("!f()")}},
		"nested attributes":   {`<p { templ.Attributes{"data-x": templ.Attributes{"aria-busy": a && b}}... }>x</p>`, []string{"page.templ:18:51: " + expr("a && b")}},
		"outer and inner key": {`<p { templ.Attributes{"aria-busy": a && b, "x": templ.Attributes{"aria-busy": !f()}}... }>x</p>`, []string{"page.templ:18:24: " + expr("a && b"), "page.templ:18:67: " + expr("!f()")}},
		"map of any":          {`@Card(templ.Attributes(map[string]any{"aria-busy": true}))`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings, err := generateTemplate(t, ariaExprPage(c.body))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(warnings, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("warnings:\n%s\nwant:\n%s", strings.Join(warnings, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}
