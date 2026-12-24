package render

import (
	"slices"
	"strings"
	"testing"
)

// nestInF is a snippet inside the form f, closed.
func nestInF(markup string) string { return formTag("f") + markup + `</form>` }

// doubtfulNesting are snippets, each complete and with one thing alone that
// puts the page in doubt: without the rule for it none does.
func doubtfulNesting() map[string]string {
	out := map[string]string{
		// openElements.start.
		"a form in a formatting element":         `<b>` + nestInF(``) + `</b>`,
		"more open elements than it holds":       `<b>` + strings.Repeat(`<span>`, maxOpen) + strings.Repeat(`</span>`, maxOpen) + `</b>`,
		"a self-closing div in a form":           nestInF(`<div/>`),
		"a self-closing div in a format":         `<b><div/></b>`,
		"a self-closing g in a select":           `<b><select><svg><g/></svg></select></b>`,
		"a slash in a value in an svg":           `<svg><g a=b/></svg>`,
		"a slash in a value in a math":           `<math><mrow a=b/></math>`,
		"a list item left open in a format":      `<b><ul><li>x<li>y</li></ul></b>`,
		"an svg closed late":                     `<svg><g></svg></g>`,
		"a math closed late":                     `<math><mrow></math></mrow>`,
		"a void element of html in an svg, open": `<svg><image></svg>`,
		// openElements.end.
		"a last list item left open in a format":    `<b><ul><li>x</ul></b>`,
		"an end tag out of order in a form":         nestInF(`<div><span></div></span>`),
		"an end tag out of order in a format":       `<b><i></b></i>`,
		"an end tag without its start tag":          nestInF(`</div>`),
		"a cell left open in a form":                nestInF(`<table><tr><td>x</tr></table>`),
		"a row left open in a form":                 nestInF(`<table><tr><td>x</td></table>`),
		"a cell left open before another in a form": nestInF(`<table><tr><td>x<td>y</td></tr></table>`),
		// The elements that leave a marker (markers, cells).
		"a cell in a template":         `<template><td></td></template>`,
		"a heading cell in a template": `<template><th></th></template>`,
		"a caption in a template":      `<template><caption></caption></template>`,
	}
	// The lists as the HTML standard has them, not the scan's own.
	for _, name := range strings.Fields("a b big code em font i nobr s small strike strong tt u") {
		out["a second "+name] = `<` + name + `><` + name + `></` + name + `></` + name + `>`
		out["an end tag of no "+name] = `</` + name + `>`
	}
	for _, name := range strings.Fields(`b big blockquote body br center code dd div dl dt em embed h1 h2 h3 h4 h5 h6 head hr i img li listing menu meta nobr ol p
		pre ruby s small span strong strike sub sup table tt u ul var font`) {
		out["an svg closed by "+name] = `<svg><` + name + `/></svg>`
		out["a math closed by "+name] = `<math><` + name + `/></math>`
	}
	for _, name := range []string{"object", "applet", "marquee"} {
		element := `<` + name + `></` + name + `>`
		out["an element "+name], out["an element "+name+" in a template"] = element, `<template>`+element+`</template>`
	}
	return out
}

// Each rule of openElements, alone, makes a password input of g count for f.
func TestPasswordNestingInDoubt(t *testing.T) {
	inG := formTag("g") + `<input type="password" name="Pin"></form>`
	for what, markup := range doubtfulNesting() {
		rc, o, page := scanned(t, markup+inG)
		rc.WithholdPasswords(page)
		if _, travels := o.shownTexts()["Pin"]; travels {
			t.Errorf("%s: Pin travels", what)
		}
		if len(rc.outcomeMember()) == 0 {
			t.Errorf("%s: no outcome", what)
		}
	}
}

// A marker that an object leaves in the parser's list of formatting elements
// keeps b in the list after its end tag, so that text in f opens it again; it
// stays open after f, and the password input of g stands in it. The markup is
// closed in order.
func TestPasswordInputsAfterMarkers(t *testing.T) {
	cell := func(markup string) string { return `<table><tr><td>` + markup + `</td></tr></table>` }
	inG := `<table>` + formTag("g") + `<tr><td><input type="password" name="Pin"></td></tr></form></table>`
	for what, before := range map[string]string{
		"an object a row closes":       formTag("f") + cell(`<b><table><object><tr></tr></object></table></b>`) + `x</form>`,
		"an object left in a template": formTag("f") + cell(`<b><template><object></template></b>`) + `x</form>`,
		"a cell left in a template":    formTag("f") + cell(`<b><template><td></template></b>`) + `x</form>`,
		"a format left in a template":  `<template><b><object></template>` + formTag("f") + `x</form>`,
	} {
		rc, o, page := scanned(t, before+inG)
		rc.WithholdPasswords(page)
		if _, travels := o.shownTexts()["Pin"]; travels {
			t.Errorf("%s: Pin travels", what)
		}
	}
}

// openElements reads markup closed in order, an svg's by a "/" too, with no
// doubt, and leaves nothing open.
func TestOpenElements(t *testing.T) {
	read := func(markup string) (ok bool, open []string) {
		var o openElements
		for seg := range segments(markup) {
			if seg.kind == tagSegment && !o.start(seg) || seg.kind == endTagSegment && !o.end(seg.name) {
				return false, o.names
			}
		}
		return true, o.names
	}
	for _, markup := range []string{
		``, `<div><span></div></p>`, `<b>x<br>y<hr/><img></b>`, `<b><i><u></u></i><i></i></b>`, `<form><div><p>x<p>y</div><ul><li>x<li>y</ul></form>`,
		`<form><dl><dt>x<dd>y<dt>z<dd>w</dl><select><option>x<option>y<optgroup><option>z</optgroup></select></form>`,
		`<svg/>`, `<b><svg/><math/></b>`, `<svg><g/><g><path d="" /></g></svg>`, `<math><mspace/><mi>x</mi></math>`,
		`<svg><image href="#a"></image><image/></svg>`, `<svg><source></source></svg>`, `<form><table><tr><td>x</td></tr></table></form>`,
	} {
		if ok, open := read(markup); !ok || len(open) != 0 {
			t.Errorf("%s: %v, open %q", markup, ok, open)
		}
	}
	for _, name := range strings.Fields("area base basefont bgsound br col embed frame hr image img input keygen link meta param source track wbr") {
		if ok, open := read(`<b><` + name + `></b>`); !ok || len(open) != 0 {
			t.Errorf("a void %s: %v, open %q", name, ok, open)
		}
	}
	for markup, want := range map[string]string{
		`<b><div/>`: "b div", `<form><p>x<table>`: "form p table", `<svg><g/><g>`: "svg g", `<svg><select><g/>`: "svg select g", `<b><br/>`: "b", `<form><ul><li>x<li>`: "form ul li",
	} {
		if ok, open := read(markup); !ok || !slices.Equal(open, strings.Fields(want)) {
			t.Errorf("%s: %v, open %q, want %s", markup, ok, open, want)
		}
	}
}
