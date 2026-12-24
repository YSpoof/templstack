package render

import (
	"slices"
	"strings"
)

// openElements are the elements open from the outermost open form,
// formatting element, svg or math on, and none outside one. A control
// belongs to another form than the last start tag of one says when that other
// form still has an element open after its end tag: the control stands in it,
// and is its own once the page's nodes are moved into another document, as a
// navigation moves them, or once the HTML parser moves the control, as it
// does at the end tag of a formatting element that is not the last open one
// and at the start tag of an a or a nobr in another. A browser may also
// ignore an end tag, close elements at a start tag and open formatting
// elements again. The scan follows none of that: every element here has to
// close in order, an end tag for each start tag but for those of optionalEnds,
// else the page is in doubt. A template's content is no part of it: nothing
// moves out of it.
type openElements struct {
	names []string
	// formats are how many of them are formatting elements, foreign how many
	// an svg or a math.
	formats, foreign int
}

// maxOpen is how many elements openElements holds: with more the page is in
// doubt.
const maxOpen = 512

var (
	// formatting are the elements the parser moves others out of.
	formatting = strings.Fields("a b big code em font i nobr s small strike strong tt u")
	// voids are the elements of HTML without content and without an end tag,
	// those of old pages too; in an svg or a math only a "/" ends an element
	// at its start tag.
	voids = strings.Fields("area base basefont bgsound br col embed frame hr image img input keygen link meta param source track wbr")
	// breakouts are the elements whose start tag closes an svg or a math.
	breakouts = strings.Fields("b big blockquote body br center code dd div dl dt em embed font h1 h2 h3 h4 h5 h6 head hr i img li listing menu meta nobr ol p pre ruby s small span strong strike sub sup table tt u ul var")
)

// optionalEnds are elements whose end tag may be left out before the start tag
// of one of next and the end tag of one of around, in no formatting element.
var optionalEnds = map[string]struct{ next, around []string }{
	"p":      {strings.Fields("p li dt dd"), strings.Fields("form div section article main header footer nav aside fieldset blockquote details ul ol menu li dl dd td th")},
	"li":     {strings.Fields("li"), strings.Fields("ul ol menu")},
	"dt":     {strings.Fields("dt dd"), strings.Fields("dl")},
	"dd":     {strings.Fields("dt dd"), strings.Fields("dl")},
	"option": {strings.Fields("option optgroup"), strings.Fields("optgroup select datalist")},
}

// start reads the start tag seg; false puts the page in doubt. So does a form
// in a formatting element, which may be opened again in the form and stay
// open after it, and a formatting element in another of its name: an a or a
// nobr moves what is between, and of more than three others the parser
// forgets one.
func (o *openElements) start(seg segment) bool {
	name := seg.name
	format, root := slices.Contains(formatting, name), name == "svg" || name == "math"
	if len(o.names) == 0 && !format && !root && name != "form" {
		return true
	}
	for o.formats == 0 && len(o.names) > 0 && slices.Contains(optionalEnds[o.last()].next, name) {
		o.pop()
	}
	switch {
	case o.foreign > 0 && slices.Contains(breakouts, name), format && slices.Contains(o.names, name), name == "form" && o.formats > 0, len(o.names) == maxOpen:
		return false
	case o.foreign == 0 && slices.Contains(voids, name):
		return true
	case (root || o.foreign > 0 && !slices.Contains(o.names, "select")) && selfClosing(seg.text):
		// Outside an svg and a math, and in a select, which an input closes,
		// a browser leaves the element open.
		return true
	}
	o.names = append(o.names, name)
	o.count(name, 1)
	return true
}

// end reads the end tag of name; false puts the page in doubt.
func (o *openElements) end(name string) bool {
	if len(o.names) == 0 {
		return !slices.Contains(formatting, name)
	}
	for o.formats == 0 && slices.Contains(optionalEnds[o.last()].around, name) {
		o.pop()
	}
	if o.last() != name {
		return false
	}
	o.pop()
	return true
}

func (o *openElements) last() string { return o.names[len(o.names)-1] }

func (o *openElements) pop() {
	o.count(o.last(), -1)
	o.names = o.names[:len(o.names)-1]
}

// count adds n to the count that an element name is part of.
func (o *openElements) count(name string, n int) {
	switch {
	case slices.Contains(formatting, name):
		o.formats += n
	case name == "svg", name == "math":
		o.foreign += n
	}
}

// leavesMarker reports whether the element name, in a template or not, may
// leave a marker in the parser's list of formatting elements: the parser puts
// one there at its start tag, and a row's start tag that closes an object, or
// the end of a template around a cell, takes the element without the marker.
// A formatting element before the marker then stays in the list after its end
// tag, and text opens it again, in a form too, which it outlasts. Outside a
// template a cell or a caption always takes its marker with it: whatever
// closes it clears the list up to there.
func leavesMarker(name string, template bool) bool {
	switch name {
	case "object", "applet", "marquee":
		return true
	case "td", "th", "caption":
		return template
	}
	return false
}

// selfClosing reports whether tag, a start tag, ends in "/>" with the "/" in
// no attribute's value.
func selfClosing(tag string) bool {
	if !strings.HasSuffix(tag, "/>") {
		return false
	}
	attrs := attributes(tag)
	return len(attrs) == 0 || attrs[len(attrs)-1].end < len(tag)-1
}
