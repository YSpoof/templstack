package routes

import (
	"slices"
	"strings"
)

// nearMark returns the error for text, a comment that is no directive but
// reads as a middleware or an attach mark, or "": a whole mark but for
// white space after its slashes or around its colon, in a line or a block
// comment. A middleware mark counts wherever it stands, with no word after
// it or one, publiccode or a slip of it; an attach mark above the package
// clause, where attachments are read, with no word after it, one, or
// import paths only. Longer text is prose. Such a comment marks nothing,
// and these are the two marks whose loss shows nowhere: without its
// middleware a directory is served unguarded, and a package that is not
// attached has its browser code in the public files.
func nearMark(text string, abovePackage bool) string {
	words := markWords(text)
	var mark, loss string
	switch {
	case len(words) == 0:
		return ""
	case words[0] == "middleware" && len(words) <= 2:
		mark, loss = "a middleware mark, but a mark is a line comment that starts //templstack:middleware, with no white space after the slashes "+
			"or the colon, and nothing after it but the word publiccode", "and the directory would be served without the middleware"
	case words[0] == "attach" && abovePackage && (len(words) <= 2 || !slices.ContainsFunc(words[1:], notPath)):
		mark, loss = "an attach mark, but a mark is a line comment that starts //templstack:attach, with no white space after the slashes or the colon",
			"its packages would not be attached, and their browser code would be public"
	default:
		return ""
	}
	return "this comment reads as " + mark + ": as written it marks nothing, " + loss
}

// notPath reports whether word cannot be the import path of a package to
// attach, which is never a module's root: it holds no slash.
func notPath(word string) bool { return !strings.Contains(word, "/") }

// markWords returns the words after templstack and a colon in text, a line
// or block comment that starts with them, white space aside; none for any
// other comment.
func markWords(text string) []string {
	rest, line := strings.CutPrefix(text, "//")
	if !line {
		rest = strings.TrimSuffix(strings.TrimPrefix(text, "/*"), "*/")
	}
	rest, name := strings.CutPrefix(strings.TrimSpace(rest), "templstack")
	rest, colon := strings.CutPrefix(strings.TrimSpace(rest), ":")
	if !name || !colon {
		return nil
	}
	return strings.Fields(rest)
}
