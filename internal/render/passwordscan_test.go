package render

import (
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// scanInput is the input of the form f of these tests.
type scanInput struct {
	Pin, Code, Note string
	Rows            []struct{ Pin, Name string }
}

// scanned returns a render that shows a failed submission of f, whose Texts
// are of every field, and its outcome; page has TOKEN for its token.
func scanned(t *testing.T, page string) (*Context, *FormOutcome, []byte) {
	t.Helper()
	withOutcomeSpec[scanInput](t)
	withFormsInBrowser(t, true, nil)
	in := scanInput{Pin: "p", Code: "c", Rows: []struct{ Pin, Name string }{{"rp", "rn"}}}
	o := &FormOutcome{Name: "f", Input: reflect.ValueOf(in), Texts: map[string][]string{"Pin": {"p"}, "Code": {"c"}, "Note": {""}, "Rows.0.Pin": {"rp"}, "Rows.0.Name": {"rn"}}}
	rc := tableRender(t)
	tokens := MarkerTokens
	MarkerTokens = true
	t.Cleanup(func() { MarkerTokens = tokens })
	r := httptest.NewRequest("POST", "/p", nil)
	rc.Request = r.WithContext(WithFormOutcome(r.Context(), o))
	return rc, o, []byte(strings.ReplaceAll(page, "TOKEN", rc.Token()))
}

// formTag returns the start tag of the form name as a page holds it.
func formTag(name string) string {
	return `<form method="post" data-ts-form="TOKEN [&#34;` + name + `&#34;]">`
}

// A password input withholds its field from the outcome of the form it
// stands in, as an HTML parser associates it; one the scan cannot place in
// another marked form counts for every form.
func TestPasswordInputsByForm(t *testing.T) {
	const pin = `<input type="password" name="Pin">`
	for what, c := range map[string]struct {
		page string
		want bool // Pin withheld from f
	}{
		"in the form":                      {formTag("f") + pin + `</form>`, true},
		"in an instance of it":             {`<form data-ts-form="TOKEN [&#34;f&#34;,0,&#34;k&#34;]">` + pin + `</form>`, true},
		"in another":                       {formTag("g") + pin + `</form>` + formTag("f") + `<input name="Pin"></form>`, false},
		"in another, in a noscript":        {formTag("g") + `<noscript>` + pin + `</noscript></form>`, false},
		"outside":                          {formTag("g") + `</form>` + pin, true},
		"in a form without a marker":       {`<form>` + pin + `</form>`, true},
		"in a form of a forged marker":     {`<form data-ts-form="X [&#34;g&#34;]">` + pin + `</form>`, true},
		"in a form of a broken marker":     {`<form data-ts-form="TOKEN g">` + pin + `</form>`, true},
		"of another form by its attribute": {formTag("g") + `<input type="password" name="Pin" form="x"></form>`, true},
		// A form's start tag inside a form is no form to the parser, and the
		// first end tag closes the outer one.
		"in a form nested in another": {formTag("f") + formTag("g") + pin + `</form></form>`, true},
		"after a nested form's end":   {formTag("g") + formTag("g") + `</form>` + pin + `</form>`, true},
		// A template's content is inert: whatever a script makes of it.
		"in a template": {formTag("g") + `<template>` + pin + `</template></form>`, true},
		// Raw svg is read as HTML is: the input counts for the form around it,
		// though the parser makes no control of an element of the svg.
		"in an svg in the form": {formTag("f") + `<svg>` + pin + `</svg></form>`, true},
		// A form written in raw svg is no form to the parser: the password
		// input of the form after it is that one's.
		"after a form written in an svg": {`<svg>` + formTag("g") + `</svg>` + formTag("f") + pin + `</form>`, true},
		// A form directly in a table holds the controls up to its end tag, in
		// the table and after it.
		"in a form in a table":                {`<table>` + formTag("f") + `<tr><td>` + pin + `</td></tr></form></table>`, true},
		"in another in a table":               {`<table>` + formTag("g") + `<tr><td>` + pin + `</td></tr></form></table>`, false},
		"after the table of a form in it":     {`<table>` + formTag("f") + `<tr><td></td></tr></table>` + pin + `</form>`, true},
		"after the table of another in it":    {`<table>` + formTag("g") + `<tr><td></td></tr></table>` + pin + `</form>`, true},
		"after the end tag of a form in it":   {`<table>` + formTag("g") + `<tr><td></td></tr></form></table>` + pin, true},
		"after an end tag in another element": {formTag("g") + `<div></form>` + pin + `</div>`, true},
		// Outside a form and a formatting element nothing depends on the order.
		"after elements closed out of order": {`<div><span></div></span></p></br><section><div></section></div>` + formTag("g") + pin + `</form>`, false},
		"in a form of such elements":         {formTag("g") + `<div><span></div></span>` + pin + `</form>`, true},
		// The first type counts, its character references read.
		"of two types, password first": {formTag("f") + `<input type="password" type="text" name="Pin"></form>`, true},
		"of two types, password last":  {formTag("f") + `<input type="text" type="password" name="Pin"></form>`, false},
		"of a type with a reference":   {formTag("f") + `<input type="pass&#119;ord" name="Pin"></form>`, true},
		// An "=" where a name starts is the name's first character: "=type" is
		// no type.
		"an attribute named =type":       {formTag("f") + `<input =type=text type=password name=Pin></form>`, true},
		"one named =type after a value":  {formTag("f") + `<input a="x"=type=text type=password name=Pin></form>`, true},
		"one named =type after a slash":  {formTag("f") + `<input /=type=text type=password name=Pin></form>`, true},
		"one named =type of another":     {formTag("g") + `<input =type=text type=password name=Pin form=x></form>`, true},
		"one named =type, no password":   {formTag("f") + `<input =type=password name=Pin></form>`, false},
		"two equals signs before a name": {formTag("f") + `<input ==type=text type=password name=Pin></form>`, true},
	} {
		rc, o, page := scanned(t, c.page)
		rc.WithholdPasswords(page)
		if _, travels := o.shownTexts()["Pin"]; travels == c.want {
			t.Errorf("%s: withheld %v, want %v", what, !travels, c.want)
		}
		if _, travels := o.shownTexts()["Code"]; !travels {
			t.Errorf("%s: Code is withheld", what)
		}
	}
}

// UnshownFields are the fields whose text travels though no control of the
// form names them, a row's once, without an index.
func TestUnshownFields(t *testing.T) {
	for what, c := range map[string]struct {
		page string
		want []string
	}{
		"none rendered":      {"", []string{"Code", "Pin", "Rows.Name", "Rows.Pin"}},
		"of another form":    {formTag("g") + `<input name="Pin"></form>`, []string{"Code", "Pin", "Rows.Name", "Rows.Pin"}},
		"controls of a kind": {formTag("f") + `<input name="Pin"><select name="Code"></select><textarea name="Rows.4.Name"></textarea><button name="Rows.0.Pin"></button></form>`, nil},
		"a password's":       {formTag("f") + `<input type="password" name="Pin"><input name=Code><p name="Rows.0.Pin"></p></form>`, []string{"Rows.Name", "Rows.Pin"}},
	} {
		rc, _, page := scanned(t, c.page)
		rc.WithholdPasswords(page)
		if form, got := rc.UnshownFields(page); form != "f" || !slices.Equal(got, c.want) {
			t.Errorf("%s: %s %v, want f %v", what, form, got, c.want)
		}
	}
	// Nothing travels: nothing to tell.
	rc, _, _ := scanned(t, "")
	withFormsInBrowser(t, false, nil)
	if form, got := rc.UnshownFields(nil); form != "" || got != nil {
		t.Errorf("without member o: %s %v", form, got)
	}
}

// Where a browser may place a password input in another form than the scan
// reads, or make one where it reads none, every password input of the page
// counts for every form: a password never travels for a form misread. In
// each page here the input stands, as written, in g or in none, and the
// submission shown is of f.
func TestPasswordInputsOfMisreadForms(t *testing.T) {
	const pin = `<input type="password" name="Pin">`
	f, g, end := formTag("f"), formTag("g"), `</form>`
	inG := g + pin + end
	cut, over := f+`<div></form><section>`+g+`</section>`, `</form></div>`
	for what, page := range map[string]string{
		// A form's tag in svg or math makes and ends no form.
		"a form left open in an svg":        `<svg>` + g + `</svg>` + pin,
		"before the real form":              `<svg>` + g + `</svg>` + g + pin + end,
		"a form in an svg":                  `<svg>` + g + end + `</svg>` + inG,
		"a form in a math":                  `<math>` + g + `</math>` + inG,
		"a form in an svg of an svg":        `<svg><svg></svg>` + g + end + `</svg>` + inG,
		"an end tag of the other kind":      `<math></svg>` + g + end + `</math>` + inG,
		"an end tag in an svg":              f + `<svg>` + end + `</svg>` + inG,
		"an svg closed in its own html":     `<svg><foreignObject><p></svg></p></foreignObject>` + inG,
		"an svg closed in its desc":         `<svg><desc><p></svg></p></desc>` + inG,
		"a template in an svg":              `<svg><template></svg>` + f + `</template>` + inG,
		"a cdata section in an svg":         `<svg><![CDATA[</svg>]]>` + inG,
		"an input in an svg's title":        `<svg><title>` + pin + `</title></svg>`,
		"an input in an svg's style":        `<svg><style><p>` + pin + `</style></svg>`,
		"an svg's title closed by the svg":  `<svg><title/></svg>` + pin,
		"a form left open":                  inG + g + pin,
		"a form in a form":                  g + g + pin + end,
		"a form of f in a form":             f + inG,
		"a form in a table left open":       `<table>` + f + `<tr><td></table>` + inG,
		"a form in a select":                `<select>` + g + `</select>` + inG,
		"an end tag in a select":            f + `<select>` + end + `</select>` + inG,
		"a template in a select":            `<select><template></select></template>` + inG,
		"an input in a select's style":      g + `<select><style>` + pin + `</style></select>` + end,
		"a form left open in a noscript":    `<noscript>` + f + `</noscript>` + inG,
		"an end tag in a noscript":          f + `<noscript>` + end + `</noscript>` + inG,
		"a comment left open in a noscript": f + `<noscript><!--</noscript>` + end + inG + `--></noscript>`,
		"a style left open in a noscript":   f + `<noscript><style></noscript>` + end + inG + `</style></noscript>`,
		"an svg left open in a noscript":    `<noscript><svg></noscript>` + inG,
		"a tag left open in a noscript":     f + `<noscript><p a="</noscript>` + end + inG + `"></noscript>`,
		"a tag cut by a noscript's end":     `<noscript>` + g + `<p a="</noscript><p a="</noscript>` + end + pin + `<p a="">`,
		"a tag cut by an svg style's end":   `<svg><style><p a="</style></svg><p a="</style></svg>` + pin + `<p a="">`,
		"a noscript in a template":          g + `<template><noscript>` + pin + `</noscript></template>` + end,
		"a script in a script's comment":    f + `<script><!--<script></script>` + end + g + `--></script>` + pin + end,
		"after a tag in a declaration":      `<!x <title>` + pin,
		"after a tag in an instruction":     f + `<?x ` + end + inG + end + `<?x <title>` + pin,
		"after a tag in a broken end tag":   `</ <title>` + pin,
		"a title after a cdata section":     `<svg><![CDATA[></svg><title>]]></svg>` + pin,
		"a quote after a stray equals sign": `<p =">` + pin + `<p title="">`,
		// An element of f open after f's end tag holds the input, which is f's
		// once a navigation has moved the page's nodes into the document shown.
		"in an element of f left open":          f + `<div></form>` + g + end + `<section>` + g + `</section>` + pin + over,
		"in one, g closed by its element":       cut + `<div>` + pin + `</div>` + over,
		"in one, g in a table":                  f + `<div></form><table>` + g + `<tr><td>` + pin + `</td></tr></form></table></div>`,
		"in one, an end tag the parser ignores": f + `<span><div></span></form><table>` + g + `</table>` + pin + over,
		"in one, a self-closing div":            f + `<div/></form><table>` + g + `</table>` + pin + over,
		"in one, an end tag after its element":  f + `<dl><dt>a<dd></dt></form><table>` + g + `</table>` + pin + over,
		"in a format opened again in f":         `<p><b>x` + f + `y</form><table>` + g + `<tr><td>` + pin + `</td></tr></form></table></b>`,
		// The end tag of a formatting element that closes across others, or a
		// second start tag of one, moves what the parser has made already: here
		// f stays an ancestor of what follows its end tag, "</section>" closes g,
		// and the input, moved, is f's.
		"moved by an end tag":                   cut + `<b><p>` + pin + `</b>` + over,
		"moved, g closed by a p":                f + `<div></form><p>` + g + `</p><b><p>` + pin + `</b>` + over,
		"moved, a list item left open":          cut + `<ul><b><li>` + pin + `</b></ul>` + over,
		"moved, a self-closing div":             cut + `<b><div/>` + pin + `</b>` + over,
		"moved by a second link":                cut + `<a><div>` + pin + `<a>x</a></div>` + over,
		"moved by a second nobr":                cut + `<nobr><div>` + pin + `<nobr>x</nobr></div>` + over,
		"moved, an end tag the parser ignores":  cut + `<b><span><div>` + pin + `</span></b></div>` + over,
		"moved, an end tag after its element":   cut + `<b><dt>a<dd>` + pin + `</dt></b></dd>` + over,
		"moved, the element opened again":       cut + `<ul><li><b><div><li>x<p>` + pin + `</div></b></ul>` + over,
		"moved, more than three alike":          cut + `<b id="x"><div><p><b><b><b><b><p>` + pin + `</p></b></b></b></b></b></div>` + over,
		"moved, an svg closed by html":          cut + `<b><svg><p></p><div/></svg>` + pin + `</b></div>` + over,
		"moved, an svg closed by an end tag":    cut + `<b><svg></p><section/></svg>` + pin + `</b></section>` + over,
		"moved, a self-closing svg":             cut + `<b><svg/><section/>` + pin + `</b></section>` + over,
		"moved, an svg closed by an input":      cut + `<b><select><svg><input><section/></svg></select>` + pin + `</b></section>` + over,
		"moved, a slash in a value in an svg":   cut + `<b><svg><g a=b/></svg><div/>` + pin + `</b></div>` + over,
		"moved in a noscript":                   cut + `<noscript><b><p>` + pin + `</b></noscript>` + over,
		"elements deeper than the scan follows": g + `<b>` + strings.Repeat(`<span>`, maxOpen) + strings.Repeat(`</span>`, maxOpen) + `</b>` + pin + end,
		// A doubt found after the input counts too.
		"a form in an svg after it":      inG + `<svg>` + f + end + `</svg>`,
		"markup in an svg's title after": inG + `<svg><title><b></title></svg>`,
		"a form left open after it":      inG + f,
		// Only white space, "/" and ">" end a tag's name: these name no form
		// and no title.
		"a control byte in a form's end tag": f + "</form\x0b>" + g + pin + end,
		"a control byte in a title's tag":    "<title\x01>" + pin,
		"a letter that lowers to an i":       "<t\u0130tle>" + pin,
	} {
		rc, o, page := scanned(t, page)
		rc.WithholdPasswords(page)
		if _, travels := o.shownTexts()["Pin"]; travels {
			t.Errorf("%s: Pin travels", what)
		}
		if _, travels := o.shownTexts()["Code"]; !travels {
			t.Errorf("%s: Code is withheld", what)
		}
	}
}

// What a browser places as the scan does stays with its form: what pages
// hold around their forms makes no password input count for another.
func TestPasswordInputsOfReadForms(t *testing.T) {
	const pin = `<input type="password" name="Pin">`
	inG := formTag("g") + pin + `</form>`
	for what, around := range map[string]string{
		"an icon":             `<svg class="i"><title>Eye &lt;3</title><desc>An eye</desc><g><path d="M0 0"/></g></svg>`,
		"an svg in an svg":    `<svg><svg><path/></svg><style>a{}</style></svg>`,
		"an image in an svg":  `<svg><image href="/a"></image></svg>`,
		"a formula":           `<math><mi>x</mi><mo>+</mo></math>`,
		"a select":            `<select name="Code"><optgroup><option>a</option></optgroup></select>`,
		"a table":             `<table><tr><td>` + formTag("f") + `<input name="Pin"></form></td></tr></table>`,
		"form tags in texts":  `<script>"<form>"</script><style>/*<form>*/</style><textarea><form></textarea><title></form></title><iframe><form></iframe><!-- <form> -->`,
		"a noscript":          `<noscript><style>p{}</style><!-- a --><svg></svg><img src="/a">` + formTag("f") + `<input name="Pin"></form></noscript>`,
		"a template":          `<template><svg><path/></svg><form></template>`,
		"a script's comment":  `<script><!-- a --></script>`,
		"a doctype":           `<!DOCTYPE html><?x y?>a < b`,
		"formatting elements": `<p>a <b>b<br>c<img src="/a"><hr/></b> <i>d <a href="/">e <code>f</code></a></i> <small><STRONG>g</strong ></small></p>`,
		"an icon in a link":   `<a href="/"><svg><g><path d="M0 0"/><title>x</title></g></svg> <span>x</span></a><svg><a><use href=#a /></a></svg><b><math><mi>x</mi></math></b>`,
		"blocks in a link":    `<a href="/"><div><h2>x</h2><p>y</p><ul><li>z</li></ul></div></a><a href="/">x</a>`,
		"ends left out":       `<p>a<b>x</b><p>b<ul><li><b>x</b><li>y</ul><dl><dt><i>x</i><dd>y</dl><select><option>a<option>b</select><blockquote><p>c</blockquote>`,
		"a control in a link": `<b><label>x <input name="Code"><button type="submit"><i class="i"></i> y</button></label><select><option>a</option></select></b><select><option>a<option>b</select>`,
	} {
		for place, page := range map[string]string{
			"before": around + inG, "after": inG + around, "in": strings.Replace(inG, pin, pin+strings.NewReplacer(formTag("f"), "", `</form></td>`, `</td>`, `</form></noscript>`, `</noscript>`).Replace(around), 1),
		} {
			rc, o, page := scanned(t, page)
			rc.WithholdPasswords(page)
			if _, travels := o.shownTexts()["Pin"]; !travels {
				t.Errorf("%s %s: Pin is withheld", what, place)
			}
		}
	}
}

// In raw text elements that are markup to a browser, each in the one before,
// deeper than the scan follows, it cannot name the page's password inputs:
// nothing that was sent travels.
func TestPasswordInputsDeeperThanRead(t *testing.T) {
	const pin = `<input type="password" name="Pin">`
	deep := `<svg>` + strings.Repeat(`<style>`, maxMarkup) + `<p>`
	for what, c := range map[string]struct {
		page    string
		travels bool
	}{
		"a comment in a textarea":   {formTag("f") + deep + `<textarea><!--</textarea>` + pin + `</form>`, false},
		"a quote in a textarea":     {formTag("f") + deep + `<textarea><a b="</textarea>` + pin + `</form>`, false},
		"after a quote in a script": {`<script>a<b && c="</script>` + deep + `<title><i>` + pin, false},
		"less deep":                 {formTag("f") + `<svg>` + strings.Repeat(`<style>`, maxMarkup-1) + `<p><textarea><!--</textarea>` + pin + `</form>`, true},
	} {
		rc, o, page := scanned(t, c.page)
		rc.WithholdPasswords(page)
		if got := len(rc.outcomeMember()) > 0; got != c.travels {
			t.Errorf("%s: the outcome travels: %v, want %v", what, got, c.travels)
		}
		if _, travels := o.shownTexts()["Pin"]; c.travels && travels {
			t.Errorf("%s: Pin travels", what)
		}
		if form, _ := rc.UnshownFields(page); (form != "") != c.travels {
			t.Errorf("%s: unshown fields of %q", what, form)
		}
	}
}

// The scan is linear in the page, also where raw text elements never closed
// are markup to a browser, each in the one before: each took a pass over the
// rest of the page.
func TestPasswordScanManyRawTexts(t *testing.T) {
	for what, before := range map[string]func(n int) string{
		"in an svg":          func(int) string { return `<svg>` },
		"in a page in doubt": func(int) string { return formTag("g") + formTag("g") },
		"of a form":          func(int) string { return formTag("g") + `</form><svg>` },
		"in a deep page":     func(n int) string { return formTag("g") + `<b>` + strings.Repeat(`<div>`, 10*n) },
		"many in a deep page": func(n int) string {
			return formTag("g") + `<b>` + strings.Repeat(`<div>`, maxOpen-2) + strings.Repeat(`<span></span>`, 5*n)
		},
	} {
		linear(t, what, 1000, func(n int) func() {
			rc, _, page := scanned(t, before(n)+strings.Repeat(`<title>`, n)+`<p><input type="password" name="Pin">`)
			return func() {
				rc.WithholdPasswords(page)
				if len(rc.outcomeMember()) > 0 {
					t.Errorf("%s: the outcome travels", what)
				}
			}
		})
	}
}
