package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"html"
	"slices"
	"strings"
)

// WithholdPasswords withholds from the outcome the page of rc shows (member
// o, Withhold) every field that the page, html as rendered, holds a password
// input of in the outcome's form, any instance of it, however it was
// written: by hand, by a component of Go code, in raw HTML. One that stands
// in no form of the framework, or that the scan cannot place, counts for
// every form. An input inside a noscript element counts, since a browser
// without scripting shows it. The page render calls it before it writes the
// table; without a failed submission it does nothing.
func (rc *Context) WithholdPasswords(page []byte) {
	o := rc.outcome()
	if o == nil {
		return
	}
	pageControls(string(page), rc.Token(), pageForm{}, func(c pageControl) {
		if c.password && (c.form.name == "" || c.form.name == o.Name) {
			o.Withhold(c.name)
		}
	})
}

// UnshownFields returns the form whose failed submission the table of rc
// carries (member o), and its fields, sorted, a row's without its index,
// whose text travels there though page, html as rendered, holds no control
// of the instance named so; "" when the table carries none. It comes after
// WithholdPasswords.
func (rc *Context) UnshownFields(page []byte) (form string, fields []string) {
	if len(rc.outcomeMember()) == 0 {
		return "", nil
	}
	o := rc.outcome()
	named := map[string]bool{}
	pageControls(string(page), rc.Token(), pageForm{}, func(c pageControl) {
		if c.form.name == "" || c.form.name == o.Name && c.form.key == o.Key {
			named[rowless(c.name)] = true
		}
	})
	for path, texts := range o.shownTexts() {
		if !named[rowless(path)] && slices.ContainsFunc(texts, func(text string) bool { return text != "" }) {
			fields = append(fields, rowless(path))
		}
	}
	slices.Sort(fields)
	return o.Name, slices.Compact(fields)
}

// outcome returns the failed submission the page of rc shows, or nil.
func (rc *Context) outcome() *FormOutcome {
	if rc.Request == nil {
		return nil
	}
	o, _ := rc.Request.Context().Value(formOutcomeKey{}).(*FormOutcome)
	return o
}

// pageForm is the form a control stands in: whether the scan is inside a
// form element, and the form and the instance its marker names, "" for one
// without a marker of the page's token.
type pageForm struct {
	open      bool
	name, key string
}

// pageControl is a control of a page: an input, a select, a textarea or a
// button, its name, whether it is a password input, and its form, zero for
// one outside a form, in a template, or that names a form by its form
// attribute.
type pageControl struct {
	form     pageForm
	name     string
	password bool
}

// controlTags are the elements a page's controls are.
var controlTags = []string{"input", "select", "textarea", "button"}

// pageControls calls found with each control of page, a part of a page whose
// markers carry token that starts inside form. It follows the HTML parser:
// a form's start tag inside a form is none, an end tag closes the form
// whatever stands between, and neither counts in a template.
func pageControls(page, token string, form pageForm, found func(pageControl)) {
	noscript := false
	for seg := range segments(page) {
		if noscript && seg.kind == textSegment {
			pageControls(seg.text, token, form, found)
		}
		noscript = seg.kind == tagSegment && seg.name == "noscript"
		switch {
		case seg.name == "form" && seg.templates > 0:
		case seg.name == "form" && seg.kind == endTagSegment:
			form = pageForm{}
		case seg.name == "form" && !form.open:
			form = markedForm(tagAttributes(seg.text)["data-ts-form"], token)
		case seg.kind == tagSegment && slices.Contains(controlTags, seg.name):
			attrs := tagAttributes(seg.text)
			c := pageControl{form: form, name: attrs["name"], password: seg.name == "input" && strings.EqualFold(attrs["type"], "password")}
			if _, elsewhere := attrs["form"]; elsewhere || seg.templates > 0 {
				c.form = pageForm{}
			}
			found(c)
		}
	}
}

// markedForm returns the form of a form element whose marker data-ts-form
// has the value marker: [NAME, LIMIT, KEY, ...] after token.
func markedForm(marker, token string) pageForm {
	form := pageForm{open: true}
	entry, own := marker, true
	if MarkerTokens {
		entry, own = strings.CutPrefix(marker, tokenField(token))
	}
	var parts []jsontext.Value
	if !own || json.Unmarshal([]byte(entry), &parts) != nil || len(parts) == 0 || json.Unmarshal(parts[0], &form.name) != nil {
		return pageForm{open: true}
	}
	if len(parts) > 2 && json.Unmarshal(parts[2], &form.key) != nil {
		return pageForm{open: true}
	}
	return form
}

// tagAttributes returns the values of the attributes of tag, a start tag as
// written, by name in lower case: the first of a name, as in HTML.
func tagAttributes(tag string) map[string]string {
	out := map[string]string{}
	for _, a := range attributes(tag) {
		if name := strings.ToLower(a.name); name != "" {
			if _, seen := out[name]; !seen {
				out[name] = html.UnescapeString(unquoted(a.value))
			}
		}
	}
	return out
}

// unquoted returns the value of an attribute as written without its quotes.
func unquoted(value string) string {
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		return value[1 : len(value)-1]
	}
	return value
}
