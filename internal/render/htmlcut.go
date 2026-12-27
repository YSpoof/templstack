package render

// The cut of a document, as rendered, into text, comments and tags, as the
// HTML parser cuts it (segments), and of a start tag into its attributes:
// what the readers of markerparse.go, PlaceTable and the scan for password
// inputs (passwordscan.go) share.

import (
	"slices"
	"strings"
)

// attribute is an attribute of a start tag: its name, its value as written
// (quotes included, "" for none) and the span it takes in the tag, the
// white space before it included.
type attribute struct {
	name, value string
	start, end  int
}

// attributes returns the attributes of tag, a start tag as written, cut as
// the HTML parser cuts them.
func attributes(tag string) []attribute {
	var out []attribute
	i := 1
	for i < len(tag) && !isSpaceByte(tag[i]) && tag[i] != '>' && tag[i] != '/' {
		i++ // the element's name
	}
	for i < len(tag) {
		start := i
		for i < len(tag) && (isSpaceByte(tag[i]) || tag[i] == '/') {
			i++
		}
		if i >= len(tag) || tag[i] == '>' {
			break
		}
		nameStart := i
		i++ // an "=" where a name starts is its first character
		for i < len(tag) && !isSpaceByte(tag[i]) && tag[i] != '=' && tag[i] != '>' && tag[i] != '/' {
			i++
		}
		a := attribute{name: tag[nameStart:i], start: start}
		j := i
		for j < len(tag) && isSpaceByte(tag[j]) {
			j++
		}
		if j < len(tag) && tag[j] == '=' {
			j++
			for j < len(tag) && isSpaceByte(tag[j]) {
				j++
			}
			valueStart := j
			switch {
			case j < len(tag) && (tag[j] == '"' || tag[j] == '\''):
				end := strings.IndexByte(tag[j+1:], tag[j])
				if end < 0 {
					j = len(tag)
				} else {
					j += end + 2
				}
			default:
				for j < len(tag) && !isSpaceByte(tag[j]) && tag[j] != '>' {
					j++
				}
			}
			a.value = tag[valueStart:j]
			i = j
		}
		a.end = i
		out = append(out, a)
	}
	return out
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

// The kinds of the segments of a document.
const (
	textSegment    = iota // text, raw text, anything else, as written
	commentSegment        // a comment: text holds what is between <!-- and -->
	tagSegment            // a start tag as written
	endTagSegment         // an end tag as written
)

type segment struct {
	kind int
	text string
	raw  string // the segment as written: a comment with its delimiters
	at   int    // where the segment starts in html
	// name is a tag's element name, lower-case; templates how many template
	// elements' contents the segment stands in, a template's own tags
	// counted outside it.
	name      string
	templates int
}

// rawText are the elements whose content a browser with scripting on, as
// the runtime's is, parses as text up to their end tag; plaintext holds the
// rest of the document. A marker, a table or an end tag inside one is text
// to the runtime, so to every reader here and to PlaceTable. An svg or a math
// has no raw text (foreignContent).
var rawText = []string{"script", "style", "textarea", "title", "noscript", "xmp", "noembed", "noframes", "iframe", "plaintext"}

// segments returns html cut into text, comments and tags, in order; joined,
// they give html back. A template's content is counted by its tags alone; one
// in foreign content (svg, math) is no template to the HTML parser, and none
// here.
func segments(html string) func(yield func(segment) bool) { return cut(html, rawText, true) }

// segmentsBy is segments with raw as the raw text elements, in foreign content
// too, where a template counts as one: the reading of the scan for password
// inputs, which doubts a page with either in an svg or a math (formScan).
func segmentsBy(html string, raw []string) func(yield func(segment) bool) {
	return cut(html, raw, false)
}

// cut is segments with raw as the raw text elements, and with foreign content
// told from HTML or not.
func cut(html string, raw []string, foreign bool) func(yield func(segment) bool) {
	return func(yield func(segment) bool) {
		templates := 0
		var around *foreignContent
		if foreign {
			around = &foreignContent{html: map[string]int{}}
		}
		// plain is a segment of kind whose text is html[i:i+n].
		plain := func(kind, i, n int) segment {
			return segment{kind: kind, text: html[i : i+n], raw: html[i : i+n], at: i, templates: templates}
		}
		for i := 0; i < len(html); {
			lt := strings.IndexByte(html[i:], '<')
			if lt != 0 {
				end := len(html)
				if lt > 0 {
					end = i + lt
				}
				if !yield(plain(textSegment, i, end-i)) {
					return
				}
				i = end
				continue
			}
			rest := html[i:]
			switch {
			case strings.HasPrefix(rest, "<!--"):
				data, size, closed := CommentAt(rest)
				if !closed {
					yield(plain(textSegment, i, len(rest)))
					return
				}
				if !yield(segment{kind: commentSegment, text: data, raw: rest[:size], at: i, templates: templates}) {
					return
				}
				i += size
			case len(rest) > 2 && rest[1] == '/' && isLetter(rest[2]):
				end := tagEnd(rest)
				name := tagName(rest[2:end])
				if around.end(name) && name == "template" && templates > 0 {
					templates--
				}
				seg := plain(endTagSegment, i, end)
				seg.name = name
				if !yield(seg) {
					return
				}
				i += end
			case len(rest) > 1 && isLetter(rest[1]):
				end := tagEnd(rest)
				seg := plain(tagSegment, i, end)
				seg.name = tagName(rest[1:end])
				if !yield(seg) {
					return
				}
				i += end
				name, isHTML := seg.name, around.start(seg)
				if isHTML && name == "template" {
					templates++
				}
				if outermost := around.tooDeep(); outermost != "" {
					name = outermost
				} else if !isHTML || !slices.Contains(raw, name) {
					continue
				}
				stop := RawTextEnd(html[i:], name)
				if stop < 0 || name == "plaintext" {
					stop = len(html) - i
				}
				if stop > 0 && !yield(plain(textSegment, i, stop)) {
					return
				}
				i += stop
			case around.cdata() && strings.HasPrefix(rest, "<![CDATA["):
				end := len(rest)
				if k := strings.Index(rest, "]]>"); k >= 0 {
					end = k + len("]]>")
				}
				if !yield(plain(textSegment, i, end)) {
					return
				}
				i += end
			case len(rest) > 1 && strings.IndexByte("!?/", rest[1]) >= 0:
				// A doctype or a malformed comment: up to the first ">".
				end := strings.IndexByte(rest, '>') + 1
				if end == 0 {
					end = len(rest)
				}
				if !yield(plain(textSegment, i, end)) {
					return
				}
				i += end
			default:
				if !yield(plain(textSegment, i, 1)) {
					return
				}
				i++
			}
		}
	}
}

// CommentAt reads the comment that starts rest, at "<!--", as the HTML
// parser does: "<!-->" and "<!--->" are empty comments, and a comment ends
// at the first "-->" or "--!>". It returns the comment's text, its length
// as written, and false when it is not closed.
func CommentAt(rest string) (data string, size int, closed bool) {
	switch {
	case strings.HasPrefix(rest, "<!-->"):
		return "", len("<!-->"), true
	case strings.HasPrefix(rest, "<!--->"):
		return "", len("<!--->"), true
	}
	body := rest[4:]
	// One pass over the comment: a search for each end through the rest of
	// the document would be quadratic in a page of many comments.
	for end := 0; ; end++ {
		dashes := strings.Index(body[end:], "--")
		if dashes < 0 {
			return "", 0, false
		}
		end += dashes
		switch after := body[end+2:]; {
		case strings.HasPrefix(after, ">"):
			return body[:end], 4 + end + len("-->"), true
		case strings.HasPrefix(after, "!>"):
			return body[:end], 4 + end + len("--!>"), true
		}
	}
}

// RawTextEnd returns the index in s of the end tag of the raw text element
// name, "</name" before white space, "/" or ">", regardless of ASCII case,
// or -1. Any other "</name", as in "</stylex>" or at the end of s, is text
// to the HTML parser, and what follows it still raw text.
func RawTextEnd(s, name string) int {
	for from := 0; ; {
		k := indexASCIIFold(s[from:], "</"+name)
		if k < 0 {
			return -1
		}
		end := from + k + len("</") + len(name)
		if end < len(s) && (isSpaceByte(s[end]) || s[end] == '/' || s[end] == '>') {
			return from + k
		}
		from = end
	}
}

// indexASCIIFold returns the index of the first sub, lower-case ASCII, in s
// regardless of ASCII case, or -1.
func indexASCIIFold(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for j := 0; j < len(sub) && match; j++ {
			c := s[i+j]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			match = c == sub[j]
		}
		if match {
			return i
		}
	}
	return -1
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// tagEnd returns the length of the tag that starts tag, a start or an end
// tag: up to its ">" outside a quoted attribute value, or all of tag. As to
// the HTML parser, a quote opens a value only right after the "=" of an
// attribute's name: elsewhere, as in `a==">` or `="`, it is a character.
func tagEnd(tag string) int {
	const (
		element   = iota // in the element's name
		between          // before an attribute's name
		name             // in it
		afterName        // in white space after it
		equals           // after its "=", before the value
		value            // in an unquoted value
	)
	at := element
	for j := 2; j < len(tag); j++ {
		c := tag[j]
		space := isSpaceByte(c)
		switch {
		case c == '>':
			return j + 1
		case at == equals && (c == '"' || c == '\''):
			k := strings.IndexByte(tag[j+1:], c)
			if k < 0 {
				return len(tag)
			}
			j += k + 1
			at = between
		case at == equals:
			if !space {
				at = value
			}
		case at == value:
			if space {
				at = between
			}
		case c == '/' || at == element && space:
			at = between
		case at == name && space:
			at = afterName
		case c == '=' && (at == name || at == afterName):
			at = equals
		case at != element && !space:
			at = name
		}
	}
	return len(tag)
}
