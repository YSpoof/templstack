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
// every form, and so do all of a page whose forms a browser may read
// otherwise than the scan (formScan). An input inside a noscript element
// counts, since a browser without scripting shows it. Of a page whose password
// inputs the scan cannot name (formScan.unread) the whole outcome is withheld.
// The page render calls it before it writes the table; without a failed
// submission it does nothing.
func (rc *Context) WithholdPasswords(page []byte) {
	o := rc.outcome()
	if o == nil {
		return
	}
	controls, all := pageControls(string(page), rc.Token())
	o.withheld = !all
	for _, c := range controls {
		if c.password && (c.form.name == "" || c.form.name == o.Name) {
			o.Withhold(c.name)
		}
	}
}

// UnshownFields returns the form whose failed submission the table of rc
// carries (member o), and its fields, sorted, a row's without its index,
// whose text travels there though page, html as rendered, holds no control
// of the instance named so; "" when the table carries none. It comes after
// WithholdPasswords. It is not reliable on a page whose forms are in doubt
// (formScan): a control of any form there counts as one of the instance, so a
// field another form names is not told.
func (rc *Context) UnshownFields(page []byte) (form string, fields []string) {
	if len(rc.outcomeMember()) == 0 {
		return "", nil
	}
	o := rc.outcome()
	named := map[string]bool{}
	controls, _ := pageControls(string(page), rc.Token())
	for _, c := range controls {
		if c.form.name == "" || c.form.name == o.Name && c.form.key == o.Key {
			named[rowless(c.name)] = true
		}
	}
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
// one outside a form, in a template, that names a form by its form
// attribute, or of a page whose forms are in doubt.
type pageControl struct {
	form     pageForm
	name     string
	password bool
}

// controlTags are the elements a page's controls are.
var controlTags = []string{"input", "select", "textarea", "button"}

// withoutScripting is rawText to a browser with scripting off, which reads a
// noscript's content as markup.
var withoutScripting = slices.DeleteFunc(slices.Clone(rawText), func(name string) bool { return name == "noscript" })

// pageControls returns the controls of page, whose markers carry token, as a
// browser with scripting reads them and as one without. When either reading
// is in doubt they stand in no form, and those of a third are among them,
// to which no element's content is raw text. all is false when there may be
// others, which the scan did not read.
func pageControls(page, token string) (controls []pageControl, all bool) {
	on := formScan{token: token, raw: rawText}
	off := formScan{token: token, raw: withoutScripting}
	on.read(page)
	off.read(page)
	controls = append(on.controls, off.controls...)
	if on.doubt || on.form.open || off.doubt || off.form.open {
		var markup formScan
		markup.read(page)
		controls = append(controls, markup.controls...)
		for i := range controls {
			controls[i].form = pageForm{}
		}
	}
	return controls, !on.unread && !off.unread
}

// formScan reads the controls of a page and the forms they stand in as the
// HTML parser does: a form's end tag closes the form whatever stands
// between, and no form's tag counts in a template. It is no whole parser:
// doubt is set by what a browser may read otherwise, so that a control may
// stand in another form than the scan says. That is a form in a form (one
// never closed is seen at the end of the page), a form's tag or a template
// in an svg, a math or a select, markup in an element of theirs that holds
// HTML or raw text, a script in a script's comment, an element in a form or in
// a formatting element closed otherwise than in order (openElements), and an
// element that may leave a marker (leavesMarker). A self-closing svg, math or
// select counts as left open.
type formScan struct {
	token     string
	raw       []string // the raw text elements
	controls  []pageControl
	doubt     bool
	unread    bool // the scan left out a part of the page, deeper than maxMarkup
	form      pageForm
	templates int                  // the templates around
	regions   [len(regionTags)]int // the open elements of each of regionTags
	htmlPoint string               // the open element of htmlPoints in an svg or a math
	open      openElements         // the elements open in a form or a formatting element
	depth     int                  // the raw text elements around whose text is read as markup
	text      string               // the element whose raw text it is in, "<!--" for a comment never closed
}

// regionTags are the elements in which a browser may take a form's tag for
// none and a raw text element's content for markup: svg and math, and a
// select in all but recent browsers.
var regionTags = [...]string{"svg", "math", "select"}

// htmlPoints are the elements of svg and math whose content is HTML, but for
// title, which the scan reads as raw text.
var htmlPoints = []string{"foreignobject", "desc", "annotation-xml", "mi", "mo", "mn", "ms", "mtext"}

// maxMarkup is how many raw text elements, each in the one before, the scan
// reads as markup: a page of raw text elements never closed takes a pass for
// each.
const maxMarkup = 8

// inRegion reports whether an element of regionTags is open.
func (s *formScan) inRegion() bool { return s.regions != [len(regionTags)]int{} }

// read reads part, a page or the text of a raw text element of one.
func (s *formScan) read(part string) {
	around := s.templates
	for seg := range segmentsBy(part, s.raw) {
		s.templates = around + seg.templates
		// A tag that part cuts.
		s.doubt = s.doubt || seg.name != "" && tagEnd(seg.text+" ") > len(seg.text)
		switch seg.kind {
		case textSegment:
			s.readText(seg.text)
		case tagSegment:
			s.readTag(seg)
		case endTagSegment:
			s.readEndTag(seg.name)
		}
	}
}

// readText reads a segment that is no tag and no comment.
func (s *formScan) readText(text string) {
	switch {
	case s.text != "" && (s.doubt || s.inRegion()) && strings.Contains(text, "<"):
		// Markup to a browser that has no raw text there.
		s.doubt = true
		s.text = ""
		s.readMarkup(text)
	case s.text == "script":
		// After "<!--" and "<script" the first end tag does not end it.
		_, comment, _ := strings.Cut(text, "<!--")
		s.doubt = s.doubt || indexASCIIFold(comment, "<script") >= 0
	case s.text != "":
	case strings.HasPrefix(text, "<!--"):
		s.text = "<!--"
	case strings.HasPrefix(text, "<!"):
		// In an svg or a math a CDATA section, which ends elsewhere.
		s.doubt = s.doubt || s.inRegion()
	}
}

// readMarkup reads the text of a raw text element as markup, unless maxMarkup
// others are around.
func (s *formScan) readMarkup(text string) {
	if s.depth == maxMarkup {
		s.unread = true
		return
	}
	s.depth++
	s.read(text)
	s.depth--
}

func (s *formScan) readTag(seg segment) {
	s.text = ""
	s.doubt = s.doubt || s.htmlPoint != "" || leavesMarker(seg.name, s.templates > 0)
	if s.templates == 0 && seg.name != "template" {
		s.doubt = s.doubt || !s.open.start(seg)
	}
	switch {
	case seg.name == "template":
		s.doubt = s.doubt || s.inRegion()
		s.templates++
	case seg.name == "form" && s.templates == 0:
		s.doubt = s.doubt || s.inRegion() || s.form.open
		if !s.form.open {
			s.form = markedForm(tagAttributes(seg.text)["data-ts-form"], s.token)
		}
	case slices.Contains(controlTags, seg.name):
		attrs := tagAttributes(seg.text)
		c := pageControl{form: s.form, name: attrs["name"], password: seg.name == "input" && strings.EqualFold(attrs["type"], "password")}
		if _, elsewhere := attrs["form"]; elsewhere || s.templates > 0 {
			c.form = pageForm{}
		}
		s.controls = append(s.controls, c)
	case s.inRegion() && slices.Contains(htmlPoints, seg.name):
		s.htmlPoint = seg.name
	}
	if i := slices.Index(regionTags[:], seg.name); i >= 0 {
		s.regions[i]++
	}
	if slices.Contains(s.raw, seg.name) {
		s.text = seg.name
	}
}

func (s *formScan) readEndTag(name string) {
	s.text = ""
	if s.templates == 0 && name != "template" {
		s.doubt = s.doubt || !s.open.end(name)
	}
	if name == s.htmlPoint {
		s.htmlPoint = ""
	}
	if name == "form" && s.templates == 0 {
		s.doubt = s.doubt || s.inRegion()
		s.form = pageForm{}
	}
	if i := slices.Index(regionTags[:], name); i >= 0 && s.regions[i] > 0 {
		s.regions[i]--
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
