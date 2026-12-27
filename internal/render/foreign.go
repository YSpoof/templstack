package render

import "slices"

// foreignContent follows a document's tags in and out of foreign content
// (svg, math), where the HTML parser knows no raw text and no template and
// closes an element at a start tag that ends in "/>". It keeps the elements
// open from the outermost svg or math on, and of HTML only how many of a name
// are open. A nil foreignContent takes all for HTML.
//
// So it is no whole parser. Its limits, by the direction they err in. Toward
// markup, where a marker counts that is text to a browser:
//   - The end tag of an element that holds HTML, or of its svg or math, closes
//     it here with HTML left open in it, where a browser ignores the tag:
//     <svg><foreignObject><p></foreignObject><style>.
//   - A template's end tag does not close an svg from inside such an element:
//     <template><svg><foreignObject></template></foreignObject><style>.
//   - HTML in such an element whose end tag is left out counts as open, so a
//     CDATA section after it ends at its first ">":
//     <svg><desc><p>x<p>y</p><![CDATA[.
//   - A browser whose select takes no svg reads a script there as HTML's:
//     <select><svg><script>.
//   - Deeper than maxOpen all is text up to the first end tag of the outermost
//     svg or math, also where a browser reads that end tag as text.
//
// Toward text, where a marker is missed, or the end tag of the body:
//   - The svg or math in that depth, but for its end tag.
//   - An mglyph or a malignmark in math's text is taken for HTML:
//     <math><mi><mglyph><style>.
//   - The end tag of an HTML element around the svg or math closes that, also
//     where a browser leaves it open: <form><svg></form><style>,
//     <span><div><svg></span><style>.
type foreignContent struct {
	open []foreignElement
	html map[string]int
}

// foreignElement is an open element of an svg, or of a math; html tells
// whether its children are HTML again (the parser's integration points), inner
// how many elements of HTML are open in it.
type foreignElement struct {
	name       string
	math, html bool
	inner      int
}

// inside reports whether a tag here is one of foreign content.
func (f *foreignContent) inside() bool {
	n := len(f.open)
	return n > 0 && !f.open[n-1].html
}

// leave closes elements up to the nearest that holds HTML.
func (f *foreignContent) leave() {
	for f.inside() {
		f.open = f.open[:len(f.open)-1]
	}
}

// cdata reports whether "<![CDATA[" here opens a section, as it does right in
// any foreign element; in an element of HTML it is a malformed comment.
func (f *foreignContent) cdata() bool {
	return f != nil && len(f.open) > 0 && f.open[len(f.open)-1].inner == 0
}

// tooDeep returns the name of the outermost svg or math once more than maxOpen
// elements are open, and closes all in it: what follows is to be read as text
// up to its end tag. Else it returns "".
func (f *foreignContent) tooDeep() string {
	if f == nil || len(f.open) <= maxOpen {
		return ""
	}
	f.open = f.open[:1]
	return f.open[0].name
}

// countHTML adds n to how many HTML elements of name are open, in the element
// that holds them too.
func (f *foreignContent) countHTML(name string, n int) {
	f.html[htmlName(name)] = max(0, f.html[htmlName(name)]+n)
	if i := len(f.open) - 1; i >= 0 && !slices.Contains(voids, name) {
		f.open[i].inner = max(0, f.open[i].inner+n)
	}
}

// htmlName returns name, and one name for all headings, any of which the end
// tag of any other closes.
func htmlName(name string) string {
	if len(name) == 2 && name[0] == 'h' && name[1] >= '1' && name[1] <= '6' {
		return "h1"
	}
	return name
}

// start reads the start tag seg and reports whether it opens an element of
// HTML.
func (f *foreignContent) start(seg segment) bool {
	if f == nil {
		return true
	}
	if f.inside() && breaksOut(seg) {
		f.leave()
	}
	inside := f.inside()
	if !inside && seg.name != "svg" && seg.name != "math" {
		f.countHTML(seg.name, 1)
		return true
	}
	if selfClosing(seg.text) {
		return false
	}
	math := seg.name == "math"
	if inside {
		around := f.open[len(f.open)-1]
		math = around.math && !(seg.name == "svg" && around.name == "annotation-xml")
	}
	f.open = append(f.open, foreignElement{name: seg.name, math: math, html: holdsHTML(seg, math)})
	return false
}

// end reads the end tag of name and reports whether it is one of HTML. One of
// an HTML element around the svg or math closes that too; one of nothing open
// is ignored.
func (f *foreignContent) end(name string) bool {
	if f == nil {
		return true
	}
	for i, e := range slices.Backward(f.open) {
		if e.name == name {
			f.open = f.open[:i]
			return false
		}
		if e.html && name != "svg" && name != "math" {
			break
		}
	}
	if f.inside() {
		if !f.closesHTML(name) {
			return false
		}
		f.leave()
	}
	f.countHTML(name, -1)
	return true
}

// closesHTML reports whether the end tag of name, in foreign content that has
// none of it open, is one of HTML around it: of an open element, of a tbody or
// a tr, which a table opens without a start tag, or of a p or a br, which
// closes foreign content anywhere.
func (f *foreignContent) closesHTML(name string) bool {
	switch name {
	case "p", "br":
		return true
	case "tbody", "tr":
		return f.html["table"] > 0
	}
	return f.html[htmlName(name)] > 0
}

// holdsHTML reports whether the children of the element that seg opens, in a
// math or else in an svg, are HTML.
func holdsHTML(seg segment, math bool) bool {
	switch seg.name {
	case "foreignobject", "desc", "title":
		return !math
	case "mi", "mo", "mn", "ms", "mtext":
		return math
	case "annotation-xml":
		encoding := lowerASCII(tagAttributes(seg.text)["encoding"])
		return math && (encoding == "text/html" || encoding == "application/xhtml+xml")
	}
	return false
}

// breaksOut reports whether the start tag seg, in foreign content, is one of
// HTML that closes it: a font only with an attribute of HTML's.
func breaksOut(seg segment) bool {
	if seg.name != "font" {
		return slices.Contains(breakouts, seg.name)
	}
	return slices.ContainsFunc(attributes(seg.text), func(a attribute) bool {
		return slices.Contains([]string{"color", "face", "size"}, lowerASCII(a.name))
	})
}
