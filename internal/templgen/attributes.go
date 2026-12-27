package templgen

import (
	"html"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ/parser/v2"
)

// The attributes an element of a template writes, as the implicit pass reads
// and rewrites them (boundselect.go): their names, their constant values and
// where they start.

// inputType returns the constant type attrs write, in lower case, or "".
func inputType(attrs []parser.Attribute) string {
	for _, a := range attrs {
		if c, ok := a.(*parser.ConstantAttribute); ok && attrName(c) == "type" {
			return strings.ToLower(attrValue(c.Value))
		}
	}
	return ""
}

// inputStream normalises newlines and NULs as the browser's input stream
// and attribute value states do.
var inputStream = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\x00", "\uFFFD")

// attrValue returns the text of the attribute value raw as the browser
// reads it: html.UnescapeString's, but for the rule of attributes, by which
// a named reference without its ; followed by = or an ASCII letter or digit
// stays as written (&copy=2, &copy2, &notit;). The input stream's CRLF and
// CR are LF and a NUL is U+FFFD before that, as in the browser's tokenizer.
// A numeric reference out of Unicode's range (&#4294967361;) may decode
// otherwise than in browsers: left as Go's decoder reads it.
func attrValue(raw string) string {
	raw = inputStream.Replace(raw)
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] != '&' {
			b.WriteByte(raw[i])
			continue
		}
		j := i + 1
		for j < len(raw) && isAlnum(raw[j]) {
			j++
		}
		name, next := raw[i+1:j], byte(0)
		if j < len(raw) {
			next = raw[j]
		}
		// A whole reference with its ; is decoded; else the longest legacy
		// one is, one character, unless a letter, a digit or = follows it.
		legacy := html.UnescapeString("&" + name)
		_, size := utf8.DecodeRuneInString(legacy)
		whole := next == ';' && !strings.HasSuffix(html.UnescapeString("&"+name+";"), ";")
		if !whole && legacy != "&"+name && (len(legacy) > size || next == '=') {
			b.WriteString("&amp;")
			continue
		}
		b.WriteByte('&')
	}
	return html.UnescapeString(b.String())
}

// isAlnum reports an ASCII letter or digit.
func isAlnum(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

// splitAttr returns attrs without the attributes that write name, also
// inside a conditional attribute that writes no value (its element reports
// that one), and those.
func splitAttr(attrs []parser.Attribute, name string) (rest, written []parser.Attribute) {
	for _, a := range attrs {
		if one := []parser.Attribute{a}; hasAttr(one, name) && !hasAttr(one, "value") {
			written = append(written, a)
		} else {
			rest = append(rest, a)
		}
	}
	return rest, written
}

// insertAttr returns attrs with a inserted at i.
func insertAttr(attrs []parser.Attribute, i int, a parser.Attribute) []parser.Attribute {
	return append(attrs[:i], append([]parser.Attribute{a}, attrs[i:]...)...)
}

// hasAttr reports whether attrs write the attribute name, also inside a
// conditional attribute.
func hasAttr(attrs []parser.Attribute, name string) bool {
	for _, a := range attrs {
		if attrName(a) == name {
			return true
		}
		if c, ok := a.(*parser.ConditionalAttribute); ok && (hasAttr(c.Then, name) || hasAttr(c.Else, name)) {
			return true
		}
	}
	return false
}

// attrName returns the constant name of a, in lower case, or "" for a
// spread, a conditional attribute and a name computed at run time.
func attrName(a parser.Attribute) string {
	var key parser.AttributeKey
	switch a := a.(type) {
	case *parser.ConstantAttribute:
		key = a.Key
	case *parser.BoolConstantAttribute:
		key = a.Key
	case *parser.ExpressionAttribute:
		key = a.Key
	case *parser.BoolExpressionAttribute:
		key = a.Key
	}
	if k, ok := key.(parser.ConstantAttributeKey); ok {
		return strings.ToLower(k.Name)
	}
	return ""
}

// attrStart returns where the attribute a starts in the template.
func attrStart(a parser.Attribute) parser.Position {
	switch a := a.(type) {
	case *parser.ConstantAttribute:
		return a.Range.From
	case *parser.BoolConstantAttribute:
		return a.Range.From
	case *parser.ExpressionAttribute:
		return a.Range.From
	case *parser.BoolExpressionAttribute:
		return a.Range.From
	case *parser.ConditionalAttribute:
		return a.Range.From
	}
	return parser.Position{}
}
