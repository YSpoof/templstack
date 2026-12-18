package differ

import (
	"slices"
	"strings"
)

// sortedAttributes returns markup, serialized DOM, with each element's
// attributes in the order of their names. Both runs are read from the live
// DOM after the runtime has run, where an attribute a binding removed and
// set again comes last (a Pending binding on an island that loads after the
// bind does so): the order there is no fact of rendering. The byte order
// each renderer writes is held by the coherence suites (internal/coherence).
// Comments and the text of script and style elements stay as they are.
func sortedAttributes(markup string) string {
	var b strings.Builder
	for i := 0; i < len(markup); {
		switch {
		case strings.HasPrefix(markup[i:], "<!--"):
			end := strings.Index(markup[i:], "-->")
			if end < 0 {
				end = len(markup) - i - 3
			}
			b.WriteString(markup[i : i+end+3])
			i += end + 3
		case markup[i] == '<' && i+1 < len(markup) && isLetter(markup[i+1]):
			name, attrs, rest, ok := startTag(markup[i+1:])
			if !ok {
				b.WriteString(markup[i:])
				return b.String()
			}
			slices.SortStableFunc(attrs, func(x, y [2]string) int { return strings.Compare(x[0], y[0]) })
			b.WriteString("<" + name)
			for _, a := range attrs {
				b.WriteString(" " + a[0] + a[1])
			}
			b.WriteString(rest[:tagEnd(rest)])
			i = len(markup) - len(rest) + tagEnd(rest)
			if raw := strings.ToLower(name); raw == "script" || raw == "style" {
				end := strings.Index(strings.ToLower(markup[i:]), "</"+raw)
				if end < 0 {
					end = len(markup) - i
				}
				b.WriteString(markup[i : i+end])
				i += end
			}
		default:
			b.WriteByte(markup[i])
			i++
		}
	}
	return b.String()
}

// startTag reads the start tag s begins (after its "<"): its name, its
// attributes, each as its name and the rest of it (="value" or ""), and
// what follows the last attribute; false when the tag does not end.
func startTag(s string) (name string, attrs [][2]string, rest string, ok bool) {
	n := strings.IndexAny(s, " \t\n\r\f/>")
	if n < 0 {
		return "", nil, "", false
	}
	name, s = s[:n], s[n:]
	for {
		s = strings.TrimLeft(s, " \t\n\r\f")
		if s == "" {
			return "", nil, "", false
		}
		if s[0] == '>' || strings.HasPrefix(s, "/>") {
			return name, attrs, s, true
		}
		n := strings.IndexAny(s, " \t\n\r\f/>=")
		switch {
		case n < 0:
			return "", nil, "", false
		case n == 0: // a stray "/"
			s = s[1:]
			continue
		}
		attr, value := s[:n], ""
		s = s[n:]
		if strings.HasPrefix(s, `="`) {
			end := strings.IndexByte(s[2:], '"')
			if end < 0 {
				return "", nil, "", false
			}
			value, s = s[:end+3], s[end+3:]
		}
		attrs = append(attrs, [2]string{attr, value})
	}
}

// tagEnd returns the length of the end of a start tag, ">" or "/>", that s
// begins with.
func tagEnd(s string) int {
	if strings.HasPrefix(s, "/>") {
		return 2
	}
	return 1
}

// isLetter reports whether c is an ASCII letter.
func isLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }
