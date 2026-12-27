package templgen

import (
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/routes"
)

// The marks of files that the generator does not read: a Go file that the
// generating build leaves out (a build constraint, the system or the
// architecture in its name, cgo off), or a symbolic link. Another build
// compiles such a file, and a guard it declares would be in the binary and
// never run: the route handler was written without it. So a lost
// //templstack:middleware or //templstack:attach is an error, and so is a
// lost //templstack:server above the package clause, without which the
// directory's pages become browser code, which is public. No other mark
// needs it. The loss of a page, a layout, an error page, an endpoint, a
// parameter, a group, the slash or the links shows: an address does not
// answer, or answers otherwise. //templstack:server above a component and
// //templstack:static keep templates out of the browser's code, and stand
// in templates, which the generator always reads; a component written in Go
// never becomes browser code.

const (
	middlewareMark = "templstack:middleware"
	attachMark     = "templstack:attach"
)

// compiledElsewhere reports whether the file name in dir, which the
// generator does not read, may be compiled by some build of the package: a
// Go file that is no test, and whose name the go command does not ignore.
func compiledElsewhere(dir, name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") && !isHidden(name) &&
		gosrc.Regular(filepath.Join(dir, name)) == nil
}

// lostMarks reports the middleware, the attachments and the server mark of
// the package that the file name in dir, one compiledElsewhere holds for,
// has. Middleware is not lost when one of read, the files of dir that the
// generator reads, marks a function of the same name: of a pair such as
// guard_prod.go and guard_dev.go every build compiles one, and the handler
// calls it by that name; the two marks must then be the same (publiccode in
// both or in none). An attachment has no such pair, since the route tree refuses one
// in a file with a constraint. A server mark of the package is not lost
// when a file of read has one. The file is only parsed, not type-checked.
func lostMarks(dir, name string, read []routes.File) (ErrorList, error) {
	path := filepath.Join(dir, name)
	src, err := gosrc.ReadRegular(path)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return unparsedMarks(path, string(src), err), nil
	}
	why := leftOutBy(dir, name, f)
	var errs ErrorList
	add := func(pos token.Pos, msg string) {
		p := fset.Position(pos)
		errs = append(errs, Error{File: p.Filename, Line: p.Line, Column: p.Column, Msg: msg})
	}
	for _, group := range f.Comments {
		for _, c := range group.List {
			msg := lostSpelling(c.Text, placeOf(f, group))
			if msg == "" {
				msg = misplacedMark(f, group, c)
			}
			switch _, attach := directiveRest(c.Text, attachMark); {
			case msg != "":
				add(c.Slash, msg+"; and "+name+" is a file the generator does not read ("+why+")")
			case attach:
				add(c.Slash, "//"+attachMark+" is in "+name+", which the generator does not read ("+why+"): the packages it attaches would be served without "+
					"the middleware of this directory; move the directive to a file every build includes")
			}
		}
	}
	if _, c := fileServerMark(f); c != nil && !slices.ContainsFunc(read, func(r routes.File) bool {
		_, mark := fileServerMark(r.Syntax)
		return mark != nil
	}) {
		add(c.Slash, "//"+serverDirective+" is in "+name+", which the generator does not read ("+why+"): the pages of this directory would be browser code, "+
			"which is public; move the mark to a file every build includes")
	}
	for _, fd := range middlewares(f) {
		words, c := directive(fd.Doc, middlewareMark)
		if other, otherWords, ok := counterpart(fd.Name.Name, read); ok {
			if words != otherWords {
				add(c.Slash, "middleware "+fd.Name.Name+" is marked "+strings.TrimSpace("//"+middlewareMark+" "+words)+" in "+name+" and "+
					strings.TrimSpace("//"+middlewareMark+" "+otherWords)+" in "+other+": the marks of the two files must be the same, since the generated handler is one for every build")
			}
			continue
		}
		add(c.Slash, "middleware "+fd.Name.Name+" is in "+name+", which the generator does not read ("+why+"): its mark is read by no build the generator sees, "+
			"and a build that compiles the file would serve this directory without it; declare the same function, with the mark, in a file without that constraint "+
			"or with the opposite one, or, where a system, an architecture or cgo leaves the file out, generate with the GOOS, GOARCH and CGO_ENABLED the binary is built with")
	}
	return errs, nil
}

// counterpart returns the file among read that marks a function name as
// middleware, and the words of its mark.
func counterpart(name string, read []routes.File) (file, words string, ok bool) {
	for _, r := range read {
		for _, fd := range middlewares(r.Syntax) {
			if fd.Name.Name == name {
				words, _ = directive(fd.Doc, middlewareMark)
				return r.Name, words, true
			}
		}
	}
	return "", "", false
}

// misplacedMark returns the error for c, a comment of the group g of f,
// when it is a middleware or an attach mark where none is read, or "": the
// error that the route tree gives such a mark in a file it reads.
func misplacedMark(f *ast.File, g *ast.CommentGroup, c *ast.Comment) string {
	if _, ok := directiveRest(c.Text, attachMark); ok && c.Slash > f.Package {
		return "//" + attachMark + " must be above the package clause: put it in the comment above package " + f.Name.Name
	}
	if _, ok := directiveRest(c.Text, middlewareMark); !ok {
		return ""
	}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Doc == g {
			if fd.Recv != nil {
				return "//" + middlewareMark + " marks a method; it must mark a function"
			}
			return ""
		}
	}
	return "//" + middlewareMark + " must be in the doc comment of a function declaration: directly above it, with no blank line between"
}

// middlewares returns the functions of f marked //templstack:middleware.
func middlewares(f *ast.File) []*ast.FuncDecl {
	var out []*ast.FuncDecl
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Recv == nil && hasDirective(fd.Doc, middlewareMark) {
			out = append(out, fd)
		}
	}
	return out
}

// lostSpelling is misspelledMark for the marks that lostMarks looks for
// alone: middleware, attach, and server above the package clause.
func lostSpelling(text string, place markPlace) string {
	if words := markWords(text); len(words) > 0 && (words[0] == "middleware" || words[0] == "attach" || words[0] == "server" && place == abovePackage) {
		return misspelledMark(text, place)
	}
	return ""
}

// unparsedMarks reports the first line of src, a file at path that does not
// parse, that is one of the marks, also misspelled: what it guards cannot
// be told.
func unparsedMarks(path, src string, err error) ErrorList {
	n := 0
	for line := range strings.Lines(src) {
		n++
		text := strings.TrimSpace(line)
		for _, mark := range []string{middlewareMark, attachMark, serverDirective} {
			if _, ok := directiveRest(text, mark); ok || lostSpelling(text, abovePackage) != "" && markWords(text)[0] == strings.TrimPrefix(mark, "templstack:") {
				return ErrorList{{File: path, Line: n, Column: 1, Msg: "//" + mark + " is in a file that the generator does not read and that does not parse: " + err.Error()}}
			}
		}
	}
	return nil
}

// leftOutBy says why the generator does not read the file name of dir,
// parsed as f.
func leftOutBy(dir, name string, f *ast.File) string {
	byName := build.Default
	byName.OpenFile = func(string) (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("package p")), nil }
	if ok, err := byName.MatchFile(dir, name); err != nil || !ok {
		return "the system or architecture in its name"
	}
	if ok, err := build.Default.MatchFile(dir, name); err != nil || !ok {
		for _, group := range f.Comments {
			for _, c := range group.List {
				if c.Slash < f.Package && (constraint.IsGoBuild(c.Text) || constraint.IsPlusBuild(c.Text)) {
					return c.Text
				}
			}
		}
	}
	if !isGoFile(dir, name) {
		return `import "C", with cgo off`
	}
	return "a symbolic link"
}
