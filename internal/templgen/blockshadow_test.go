package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// Rule: a <template> that has, or may have, shadowrootmode stops the block or
// the view that holds it, with the class shadowRoot: the browser attaches a
// declared shadow root only while it parses a document. Any other <template>
// renders alike on both sides and builds, as before. The tag in the constant HTML
// of templ.Raw, or in a constant part of it, stops as the element does.
func TestDeclaredShadowRootStops(t *testing.T) {
	const block = `package page

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/on"
	. "github.com/yspoof/templstack/rx"
)

const rooted = "<template shadowrootmode=open></template>"

var _ on.Option
var _ templ.Attributes

templ Page(on1 bool, mode string) {
	{{ n := State(ctx, 0) }}
	if n.Get() == 0 {
		@inner(templ.Attributes{"title": "t"}, on1, mode, n)
	}
}

templ inner(a templ.Attributes, on1 bool, mode string, n Signal[int]) {
	<div>%s</div>
}
`
	const view = `package page

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/on"
	. "github.com/yspoof/templstack/rx"
)

const rooted = "<template shadowrootmode=open></template>"

var _ on.Option
var _ templ.Attributes

//templstack:page
templ Page() {
	{{ n := State(ctx, 0) }}
	@inner(templ.Attributes{"title": "t"}, n.Get() == 0, "open", n)
}

templ inner(a templ.Attributes, on1 bool, mode string, n Signal[int]) {
	<div>%s</div>
}
`
	if class := classOf(stopShadowRoot); class != "shadowRoot" {
		t.Errorf("the class of the stop is %s, want shadowRoot", class)
	}
	for name, c := range map[string]struct {
		open  string // the template element's open tag, or a call of templ.Raw
		stops bool
	}{
		"constant":                    {`<template shadowrootmode="open">`, true},
		"without a value":             {`<template shadowrootmode>`, true},
		"in upper case":               {`<tEMPLATE ShadowRootMode="closed">`, true},
		"a bool attribute":            {`<template shadowrootmode?={ on1 }>`, true},
		"an expression":               {`<template shadowrootmode={ mode }>`, true},
		"a conditional":               {"<template\nif on1 {\nshadowrootmode=\"open\"\n}\n>", true},
		"an else":                     {"<template\nif on1 {\ntitle=\"t\"\n} else {\nshadowrootmode=\"open\"\n}\n>", true},
		"Attr":                        {`<template { Attr("shadowrootmode", mode)... }>`, true},
		"Attrs":                       {`<template { Attrs("title", mode, "shadowRootMode", mode)... }>`, true},
		"a literal":                   {`<template { templ.Attributes{"shadowrootmode": mode}... }>`, true},
		"a parameter":                 {`<template { a... }>`, true},
		"Join of a parameter":         {`<template { Join(on.Click(func() { n.Set(1) }), a)... }>`, true},
		"plain":                       {`<template>`, false},
		"other names":                 {`<template id="x" title={ mode } hidden?={ on1 }>`, false},
		"the legacy attribute":        {`<template shadowroot="open">`, false},
		"a literal, other names":      {`<template { templ.Attributes{"title": mode}... }>`, false},
		"Attr, another name":          {`<template { Attr("title", mode)... }>`, false},
		"a handler":                   {`<template { on.Click(func() { n.Set(1) })... }>`, false},
		"Raw":                         {"@templ.Raw(`<x-a><template shadowrootmode=open><p>x</p></template></x-a>`)", true},
		"Raw, in upper case":          {"@templ.Raw(`<TEMPLATE ID='a'ShadowRootMode='closed'>`)", true},
		"Raw, after a slash":          {"@templ.Raw(`<template/shadowrootmode>`)", true},
		"Raw, the second":             {"@templ.Raw(`<template></template><template title=\"a > b\" shadowrootmode=\"open\">`)", true},
		"Raw, unfinished":             {"@templ.Raw(`<template shadowrootmode`)", true},
		"Raw, a constant":             {"@templ.Raw(rooted)", true},
		"Raw, joined to a value":      {"@templ.Raw(`<template shadowrootmode=open>` + (mode + `</template>`))", true},
		"Raw, split around a value":   {"@templ.Raw(`<template id=` + mode + ` shadowrootmode=open>`)", true},
		"Raw, split in quotes":        {"@templ.Raw(`<template id=\"` + mode + `\" shadowrootmode=open>`)", true},
		"Raw, split after the name":   {"@templ.Raw(`<template` + mode + ` shadowrootmode=open>`)", true},
		"Raw, split and closed":       {"@templ.Raw(`<template id=` + mode + `><p shadowrootmode=open></p></template>`)", false},
		"Raw, a split name":           {"@templ.Raw(`<templ` + mode + `ate shadowrootmode=open>`)", false},
		"Raw, plain":                  {"@templ.Raw(`<template><p shadowrootmode=open>x</p></template>`)", false},
		"Raw, another element":        {"@templ.Raw(`<templates shadowrootmode=open></templates>`)", false},
		"Raw, in an attribute's text": {"@templ.Raw(`<template title=\"a shadowrootmode=open\"></template>`)", false},
		"Raw, a longer name":          {"@templ.Raw(`<template shadowrootmodes data-shadowrootmode=a></template>`)", false},
	} {
		end := "</template>"
		if strings.HasPrefix(c.open, "<tEMPLATE") {
			end = "</tEMPLATE>"
		}
		element := c.open + "<p>x</p>" + end
		if strings.HasPrefix(c.open, "@") {
			element = "\n" + c.open + "\n"
		}
		t.Run(name, func(t *testing.T) {
			_, files, warnings := generateSource(t, "page.templ", fmt.Sprintf(block, element))
			built := strings.Contains(string(files["page_templ.go"]), "BlockOpen(")
			switch {
			case !c.stops && (!built || len(warnings) > 0):
				t.Errorf("block: built %v, warnings %v, want it built", built, warnings)
			case c.stops && (built || len(warnings) != 1 || !strings.Contains(warnings[0].Msg, "its body "+stopShadowRoot+" (at page.templ:2")):
				t.Errorf("block: built %v, warnings %v, want the stop of a declared shadow root", built, warnings)
			}

			g := New()
			dir, _, _ := generateSource(t, "page.templ", fmt.Sprintf(view, element))
			if _, _, err := g.Package(dir); err != nil {
				t.Fatal(err)
			}
			for _, v := range g.Verdicts() {
				if stopped := strings.HasPrefix(v.Stop, stopShadowRoot); stopped != c.stops || (v.Stop != "") != c.stops {
					t.Errorf("view: stop %q, want one: %v", v.Stop, c.stops)
				}
			}
			if len(g.Verdicts()) != 1 {
				t.Errorf("verdicts: %v, want the page's", g.Verdicts())
			}
		})
	}
}
