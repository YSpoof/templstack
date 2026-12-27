package ui

import (
	"bytes"
	"html"
)

// tag is one start or end tag of a document.
type tag struct {
	end     int    // the offset after its '>'
	name    string // in lower case
	closing bool
	attrs   []attr
}

// attr is one attribute of a tag: its name and value in lower case, the
// value with character references decoded, and where the value is in the
// document; valueStart is -1 for an attribute without a value.
type attr struct {
	name, value          string
	valueStart, valueEnd int
}

// get returns the lower-case value of the attribute name, and whether the
// tag has it.
func (t tag) get(name string) (string, bool) {
	for _, a := range t.attrs {
		if a.name == name {
			return a.value, true
		}
	}
	return "", false
}

// text returns the tag as written at doc[i:], without the value of a nonce
// attribute on script, style and link.
func (t tag) text(doc []byte, i int) []byte {
	if t.name != "script" && t.name != "style" && t.name != "link" {
		return doc[i:t.end]
	}
	for _, a := range t.attrs {
		if a.name == "nonce" && a.valueStart >= 0 {
			return append(bytes.Clone(doc[i:a.valueStart]), doc[a.valueEnd:t.end]...)
		}
	}
	return doc[i:t.end]
}

// scanTag reads the tag that starts at doc[i], '<'; ok is false for a tag
// without its '>'.
func scanTag(doc []byte, lower string, i int) (t tag, ok bool) {
	j := i + 1
	if j < len(doc) && doc[j] == '/' {
		t.closing = true
		j++
	}
	start := j
	for j < len(doc) && !isSpaceByte(doc[j]) && doc[j] != '>' && doc[j] != '/' {
		j++
	}
	t.name = lower[start:j]
	for j < len(doc) {
		switch c := doc[j]; {
		case c == '>':
			t.end = j + 1
			return t, true
		case isSpaceByte(c) || c == '/':
			j++
		default:
			// An attribute: name, then = and a value, quoted or not.
			// An "=" where the name starts is its first character.
			attrStart := j
			j++
			for j < len(doc) && !isSpaceByte(doc[j]) && doc[j] != '=' && doc[j] != '>' && doc[j] != '/' {
				j++
			}
			a := attr{name: lower[attrStart:j], valueStart: -1}
			k := j
			for k < len(doc) && isSpaceByte(doc[k]) {
				k++
			}
			if k >= len(doc) || doc[k] != '=' {
				t.attrs = append(t.attrs, a)
				continue
			}
			j = k + 1
			for j < len(doc) && isSpaceByte(doc[j]) {
				j++
			}
			if j < len(doc) && (doc[j] == '"' || doc[j] == '\'') {
				q := doc[j]
				k := bytes.IndexByte(doc[j+1:], q)
				if k < 0 {
					return t, false
				}
				a.valueStart, a.valueEnd = j+1, j+1+k
				j += k + 2
			} else {
				a.valueStart = j
				for j < len(doc) && !isSpaceByte(doc[j]) && doc[j] != '>' {
					j++
				}
				a.valueEnd = j
			}
			// Decoded first, as the browser reads it: rel="&#115;tylesheet"
			// is a stylesheet.
			a.value = string(asciiLower([]byte(html.UnescapeString(string(doc[a.valueStart:a.valueEnd])))))
			t.attrs = append(t.attrs, a)
		}
	}
	return t, false
}

func isSpaceByte(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// asciiLower returns a copy of b with A to Z lowered and every other byte
// unchanged, so it has b's length.
func asciiLower(b []byte) []byte {
	out := make([]byte, len(b))
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return out
}
