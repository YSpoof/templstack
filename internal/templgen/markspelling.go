package templgen

import (
	"errors"
	"go/ast"
	"go/scanner"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/gosrc"
)

// The spelling of marks. A //templstack: comment with white space after its
// colon is no directive for gofmt, which rewrites it as a comment that
// marks nothing: a component kept on the server would become public in
// silence. The route tree refuses one, and a near spelling of a mark whose
// loss shows nowhere, in the packages it serves; the generator refuses both
// in every package it generates, as a library belongs to no tree. The check
// is internal/routes' own, unexported (readFile, nearMark), written again
// here; TestMarkSpellingAsTheRouteTree feeds both the same comments.

// markPlace is where a comment stands, which decides the marks it may be.
type markPlace int

const (
	elsewhere    markPlace = iota
	abovePackage           // above the package clause
	inFuncDoc              // in the doc comment of a function or a template
	inTemplate             // among the nodes of a template
	beforeBlock            // there, right before an if, a for or a switch
)

// nearMark is a mark that the generator reads: the places where a near
// spelling of it counts, none for every one, how a message calls it, and
// what is lost with it.
type nearMark struct {
	places     []markPlace
	name, loss string
}

var nearMarks = map[string]nearMark{
	"middleware": {nil, "a middleware mark", "and the directory would be served without the middleware"},
	"attach":     {[]markPlace{abovePackage}, "an attach mark", "its packages would not be attached, and their browser code would be public"},
	"server":     {[]markPlace{abovePackage, inFuncDoc}, "a server mark", "and what it keeps on the server would be browser code, which is public"},
	"static":     {[]markPlace{inTemplate, beforeBlock}, "a static mark", "and the browser would render the block below it"},
	"page":       {[]markPlace{inFuncDoc}, "a page mark", "and the page would not be served"},
	"layout":     {[]markPlace{inFuncDoc}, "a layout mark", "and no page would be rendered in the layout"},
	"error":      {[]markPlace{inFuncDoc}, "an error mark", "and the error page would not be served"},
}

// misspelledMark returns the error for text, a comment at place that marks
// nothing and reads as a mark: a //templstack: comment with white space
// between the colon and its word, whatever the word; or a mark of nearMarks
// but for white space after the slashes or around the colon, or for being a
// block comment, with at most one word after it, or only words the mark
// takes. It returns "" for longer text, which is prose, for a mark and for
// any other comment. Server and static take a reason in free words, so
// where the mark is read (static: right before a block) any text after
// their word counts.
func misspelledMark(text string, place markPlace) string {
	words := markWords(text)
	if len(words) == 0 {
		return ""
	}
	word, rest := words[0], words[1:]
	if after, ok := strings.CutPrefix(text, "//templstack:"); ok {
		if strings.TrimLeft(after, " \t") == after {
			return ""
		}
		return "//templstack: " + word + " has white space after the colon, so gofmt takes it for a comment and rewrites it as one, " +
			"which marks nothing: write //templstack:" + word
	}
	m, ok := nearMarks[word]
	if !ok || m.places != nil && !slices.Contains(m.places, place) || len(rest) > 1 && !takesAll(word, rest, place) {
		return ""
	}
	colon := "or the colon"
	if word == "middleware" {
		colon += ", and nothing after it but the word publiccode"
	}
	return "this comment reads as " + m.name + ", but a mark is a line comment that starts //templstack:" + word +
		", with no white space after the slashes " + colon + ": as written it marks nothing, " + m.loss
}

// takesAll reports whether the mark word at place takes words, more than
// one of them: import paths, which hold a slash, for attach, the words of a
// page, and a reason in any words for server, and for static before a block.
func takesAll(word string, words []string, place markPlace) bool {
	if word == "server" || word == "static" && place == beforeBlock {
		return true
	}
	return !slices.ContainsFunc(words, func(w string) bool {
		switch word {
		case "attach":
			return !strings.Contains(w, "/")
		case "page":
			return !slices.Contains([]string{"root", "bare", modeSSROff, modeCSROff}, w)
		}
		return true
	})
}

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

// placeOf returns the place of the comment group g of f.
func placeOf(f *ast.File, g *ast.CommentGroup) markPlace {
	switch {
	case g.Pos() < f.Package:
		return abovePackage
	case slices.ContainsFunc(f.Decls, func(d ast.Decl) bool {
		fd, ok := d.(*ast.FuncDecl)
		return ok && fd.Doc == g
	}):
		return inFuncDoc
	}
	return elsewhere
}

// misspelledMarks reports the misspelled marks of the package pkg, whose
// templates are list: in its Go, and among the nodes of its templates,
// whose comments are in no Go.
func misspelledMarks(pkg *gosrc.Package, list []*file) ErrorList {
	var found []error
	for _, f := range pkg.Files {
		for _, g := range f.Comments {
			for _, c := range g.List {
				if msg := misspelledMark(c.Text, placeOf(f, g)); msg != "" {
					found = append(found, &scanner.Error{Pos: pkg.Fset.Position(c.Slash), Msg: msg})
				}
			}
		}
	}
	errs, _ := errors.AsType[ErrorList](remap(errors.Join(found...), list))
	for _, f := range list {
		var walk func(nodes []parser.Node)
		walk = func(nodes []parser.Node) {
			for i, n := range nodes {
				if c, ok := n.(*parser.GoComment); ok {
					text := "//" + c.Contents
					if c.Multiline {
						text = "/*" + c.Contents + "*/"
					}
					place := inTemplate
					if next := slices.IndexFunc(nodes[i+1:], func(n parser.Node) bool { return !isWhitespace(n) }); next >= 0 && isStructure(nodes[i+1+next]) {
						place = beforeBlock
					}
					if msg := misspelledMark(text, place); msg != "" {
						errs = append(errs, f.templateError(c.Range.From, msg))
					}
				}
				forBodies(n, nil, func(nodes []parser.Node, _ parser.Node, _ bool) { walk(nodes) })
			}
		}
		for _, n := range f.t.Nodes {
			if h, ok := n.(*parser.HTMLTemplate); ok {
				walk(h.Children)
			}
		}
	}
	return errs
}
