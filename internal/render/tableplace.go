package render

import "strings"

// browserRawText are the elements whose content a browser with scripting on
// parses as text up to their end tag; plaintext holds the rest of the
// document.
var browserRawText = []string{"script", "style", "textarea", "title", "noscript", "xmp", "noembed", "noframes", "iframe", "plaintext"}

// PlaceTable returns html, a page, with table inserted before the first
// end tag of the body or of the document that the HTML parser takes as
// one, else at the end. The parser leaves the body there: a comment before
// it lands in the body, which a navigation adopts, while one after </body>
// would land in the html element (content after it is taken back into the
// body, a comment is not). An end tag in raw text, a comment, an attribute
// value or a template is no end tag; after a plaintext start tag nothing
// is one, so a table that follows it reaches the browser as text and binds
// nothing.
func PlaceTable(html []byte, table string) []byte {
	if table == "" {
		return html
	}
	at := len(html)
	templates := 0
	for seg := range segmentsWith(string(html), browserRawText) {
		var name string
		switch seg.kind {
		case tagSegment:
			name = tagName(seg.text[1:])
		case endTagSegment:
			name = tagName(seg.text[2:])
		}
		switch {
		case seg.kind == tagSegment && name == "template":
			templates++
		case seg.kind == endTagSegment && name == "template" && templates > 0:
			templates--
		case seg.kind == endTagSegment && templates == 0 && (name == "body" || name == "html"):
			at = seg.at
		}
		if at < len(html) {
			break
		}
	}
	out := make([]byte, 0, len(html)+len(table))
	out = append(out, html[:at]...)
	out = append(out, table...)
	return append(out, html[at:]...)
}

// tagName returns the name at the start of a tag's text after its "<" or
// "</", lower-case. Only the name is lowered: a tag's attributes, such as
// the upper-case token of a marker, would make a copy of every tag.
func tagName(text string) string {
	if k := strings.IndexFunc(text, func(r rune) bool { return r == '>' || r == '/' || r < '!' }); k >= 0 {
		text = text[:k]
	}
	return strings.ToLower(text)
}
