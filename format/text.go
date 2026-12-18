package format

import (
	"unicode"
	"unicode/utf8"
)

// UpperFirst maps the first code point of s through unicode.ToUpper, the
// simple mapping strings.ToUpper uses, and leaves the rest as it is. An
// invalid first byte becomes U+FFFD, as strings.ToUpper writes it.
//
//	UpperFirst("quinta-feira") // "Quinta-feira"
//	UpperFirst("ǆemal")        // "Ǆemal": upper case, not title case
func UpperFirst(s string) string {
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
