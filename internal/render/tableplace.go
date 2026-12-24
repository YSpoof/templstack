package render

import "strings"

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
	for seg := range segments(string(html)) {
		if seg.kind == endTagSegment && seg.templates == 0 && (seg.name == "body" || seg.name == "html") {
			at = seg.at
			break
		}
	}
	out := make([]byte, 0, len(html)+len(table))
	out = append(out, html[:at]...)
	out = append(out, table...)
	return append(out, html[at:]...)
}

// tagName returns the name at the start of a tag's text after its "<" or
// "</", lower-case. As to the HTML parser, only white space, "/" and ">" end
// it: a control byte is part of it. Only the name is lowered: a tag's
// attributes, such as the upper-case token of a marker, would make a copy of
// every tag.
func tagName(text string) string {
	if k := strings.IndexAny(text, "\t\n\f\r />"); k >= 0 {
		text = text[:k]
	}
	return lowerASCII(text)
}

// lowerASCII returns s with A to Z lowered and every other letter as it is:
// to the HTML parser "t\u0130tle" is no title.
func lowerASCII(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		return r
	}, s)
}
