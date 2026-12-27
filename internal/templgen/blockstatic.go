package templgen

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/a-h/templ/parser/v2"
)

// The mark //templstack:static before an if, a for or a switch (blockcheck.go):
// the structure is no block, and a block that would render it stops
// (stopStatic), since the browser would render the marked one with it. A
// page's view renders it in place: its code is the page's markup.

// staticDirectiveOf returns n when it is the comment //templstack:static,
// alone or with a reason after it.
func staticDirectiveOf(n parser.Node) *parser.GoComment {
	c, ok := n.(*parser.GoComment)
	if !ok || c.Multiline || !strings.HasPrefix(c.Contents, staticDirective) {
		return nil
	}
	if _, ok := directiveRest("//"+c.Contents, staticDirective); !ok {
		return nil
	}
	return c
}

// staticMarkOf returns the mark //templstack:static before nodes[i], with only
// white space and other comments between, or nil: that of a structure, or one
// that stands before anything else and marks nothing.
func staticMarkOf(nodes []parser.Node, i int) *parser.GoComment {
	for i--; i >= 0 && (isWhitespace(nodes[i]) || isComment(nodes[i])); i-- {
		if mark := staticDirectiveOf(nodes[i]); mark != nil {
			return mark
		}
	}
	return nil
}

// isComment reports whether n is a comment, Go's or HTML's.
func isComment(n parser.Node) bool {
	switch n.(type) {
	case *parser.GoComment, *parser.HTMLComment:
		return true
	}
	return false
}

// nearStatic returns the error for c, a comment before a structure, when it
// reads as the mark //templstack:static but is none, or "": as written it
// would leave the structure a block, whose code is public. The words are the
// route tree's for its marks (internal/routes readFile, nearMark).
func nearStatic(c *parser.GoComment) string {
	rest, name := strings.CutPrefix(strings.TrimSpace(c.Contents), "templstack")
	rest, colon := strings.CutPrefix(strings.TrimSpace(rest), ":")
	rest, word := strings.CutPrefix(strings.TrimSpace(rest), "static")
	next, _ := utf8.DecodeRuneInString(rest)
	switch {
	case !name || !colon || !word || unicode.IsLetter(next) || unicode.IsDigit(next) || next == '-' || next == '_' || staticDirectiveOf(c) != nil:
		return "" // a mark, another word or prose
	case !c.Multiline && strings.HasPrefix(c.Contents, staticDirective):
		return "this static mark has no white space after its word, so it marks nothing, and the browser would render the block below it: " +
			"write //templstack:static, then a space and the reason"
	case !c.Multiline && strings.HasPrefix(c.Contents, "templstack:"):
		return "//templstack: static has white space after the colon, so gofmt takes it for a comment and rewrites it as one, " +
			"which marks nothing: write //templstack:static"
	}
	return "this comment reads as a static mark, but a mark is a line comment that starts //templstack:static, with no white space after the slashes " +
		"or the colon: as written it marks nothing, and the browser would render the block below it"
}

// staticMarks adds an error for each comment among those before an if, a for
// or a switch of nodes, at any depth, that is nearly //templstack:static.
func (r *rewriter) staticMarks(nodes []parser.Node) {
	var comments []*parser.GoComment
	for _, n := range nodes {
		if c, ok := n.(*parser.GoComment); ok {
			comments = append(comments, c)
			continue
		}
		if isWhitespace(n) || isComment(n) {
			continue
		}
		for _, c := range comments {
			if msg := nearStatic(c); msg != "" && isStructure(n) {
				r.errs = append(r.errs, r.templateError(c.Range.From, msg))
			}
		}
		comments = nil
		forBodies(n, nil, func(nodes []parser.Node, _ parser.Node, _ bool) { r.staticMarks(nodes) })
	}
}

// isStructure reports whether n is an if, a for or a switch.
func isStructure(n parser.Node) bool {
	switch n.(type) {
	case *parser.IfExpression, *parser.ForExpression, *parser.SwitchExpression:
		return true
	}
	return false
}
