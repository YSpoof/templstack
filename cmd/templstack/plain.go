package main

import (
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// plain is the writer of what templstack generate and templstack daisyui
// print: it writes every control character but the line feed and the tab as
// text (visible). A file's name, the reason after a //templstack:server, a
// pattern of .gitignore and a compiler's message come from the tree, which
// may be someone else's: none of them moves the cursor, erases a line or
// retitles the terminal the developer reads the verdicts in. JSON stays the
// same JSON: it escapes what it must itself, and \u007f is its own escape.
// Each message is one Write, so no character is split between two.
type plain struct{ w io.Writer }

func (p plain) Write(b []byte) (int, error) {
	if _, err := io.WriteString(p.w, visible(string(b), "\n\t")); err != nil {
		return 0, err
	}
	return len(b), nil
}

// visible returns s with every control character that is not in keep
// written as \u00XX, as JSON writes it, and every byte that is not UTF-8,
// which a terminal may read as a control character, as \xXX.
func visible(s, keep string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && n == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case unicode.IsControl(r) && !strings.ContainsRune(keep, r):
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	return b.String()
}
