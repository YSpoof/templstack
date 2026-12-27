package templgen

import (
	"bytes"
	"cmp"
	"fmt"
	"go/scanner"
	"go/token"
	"go/types"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// The errors of a generation (templgen.go): a problem at a place in a
// template or a Go file, and the move of a position in the generated or
// rewritten Go back to its template.

// Error is one problem at a place in a template or a Go file.
type Error struct {
	// File is the absolute path of the file.
	File string
	// Line and Column count from 1; Column counts bytes. Both are 0 when
	// the problem has no position.
	Line, Column int
	Msg          string
}

func (e Error) Error() string {
	if e.Line == 0 {
		return e.File + ": " + e.Msg
	}
	return fmt.Sprintf("%s:%d:%d: %s", e.File, e.Line, e.Column, e.Msg)
}

// ErrorList is every problem found in a package, sorted by position.
type ErrorList []Error

func (l ErrorList) Error() string {
	lines := make([]string, len(l))
	for i, e := range l {
		lines[i] = e.Error()
	}
	return strings.Join(lines, "\n")
}

// sorted sorts l by position, with the names that rx, imported with a dot,
// meets first: other errors may follow from them.
func (l ErrorList) sorted() ErrorList {
	slices.SortStableFunc(l, func(a, b Error) int {
		return cmp.Or(cmp.Compare(laterThanCollision(a), laterThanCollision(b)),
			cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
	})
	return l
}

// laterThanCollision is 0 for the report of a name that rx, imported with a
// dot, meets, and 1 for any other error.
func laterThanCollision(e Error) int {
	if strings.Contains(e.Msg, dotCollision) {
		return 0
	}
	return 1
}

// errorAt returns an error at p, a position in the unformatted generated
// Go, moved to the template. templ's source map has 0-based lines and byte
// columns and maps every byte of a Go expression copied from the template,
// so the column is exact there; a position outside any copied expression
// stays in the generated file.
func (f *file) errorAt(p token.Position, msg string) Error {
	if src, ok := f.sourceMap.SourcePositionFromTarget(uint32(p.Line-1), uint32(p.Column-1)); ok {
		for _, s := range f.shifts {
			if src.Line == s.line && s.from <= src.Col && src.Col < s.to {
				src.Line, src.Col = s.line+1, s.col
			}
		}
		return Error{File: f.templPath, Line: int(src.Line) + 1, Column: int(src.Col) + 1, Msg: msg}
	}
	return Error{File: f.templPath, Msg: fmt.Sprintf("%s (at %s:%d:%d of the generated Go)", msg, f.goName, p.Line, p.Column)}
}

// templateError returns the error msg at at, a position in the template.
func (f *file) templateError(at parser.Position, msg string) Error {
	return Error{File: f.templPath, Line: int(at.Line) + 1, Column: int(at.Col) + 1, Msg: msg}
}

// sourcePosition returns the template position of p, if the source map has
// one.
func (f *file) sourcePosition(p token.Position) (position, bool) {
	src, ok := f.sourceMap.SourcePositionFromTarget(uint32(p.Line-1), uint32(p.Column-1))
	return position{src.Line, src.Col}, ok
}

// rewrittenErrorAt returns an error at p, a position in the rewritten Go,
// moved to the template: through the rewrite's edits to the generated Go,
// where text inside a rewritten call stands for the call, and then through
// errorAt. A position in text that only the generator wrote has no
// template position, so the error is the generator's own.
func (f *file) rewrittenErrorAt(p token.Position, msg string) Error {
	if off, ok := f.unedit(p.Offset); ok {
		line := 1 + bytes.Count(f.src[:off], []byte("\n"))
		col := off - bytes.LastIndexByte(f.src[:off], '\n')
		if e := f.errorAt(token.Position{Line: line, Column: col}, msg); e.Line > 0 {
			return e
		}
	}
	return Error{File: f.templPath, Msg: fmt.Sprintf("%s (at %s:%d:%d of the rewritten Go; this is a defect of templstack generate)", msg, f.goName, p.Line, p.Column)}
}

// unedit returns the offset in src of off, an offset in the rewritten Go.
func (f *file) unedit(off int) (int, bool) {
	delta := 0 // how much longer the rewritten Go is up to here
	for _, e := range f.edits {
		start := e.start + delta
		if off < start {
			break
		}
		if off < start+len(e.text) {
			return e.start, e.start < e.end // an insertion is the generator's own
		}
		delta += len(e.text) - (e.end - e.start)
	}
	return off - delta, off-delta < len(f.src)
}

// remap moves the positions of syntax and type errors in generated files to
// their templates.
func remap(err error, files []*file) error {
	return remapAt(err, files, (*file).errorAt)
}

// dotCollision ends the type checker's message for a name of the package
// that rx, imported with a dot, also brings.
const dotCollision = ` already declared through dot-import of package rx ("` + rxPath + `")`

// remapAt is remap with at moving a position in a file to its template. An
// error repeated at one place is reported once: the type checker reports a
// collision with a dot-imported name once per file that has the import.
// An error that names a colliding name follows from the collision, as the
// files with the import see rx's object, and is dropped.
func remapAt(err error, files []*file, at func(*file, token.Position, string) Error) error {
	var out ErrorList
	collisions := map[string]bool{}
	seen := map[Error]bool{}
	add := func(e Error) {
		if !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	for _, e := range errorsOf(err) {
		var p token.Position
		var msg string
		switch e := e.(type) {
		case types.Error:
			if strings.HasPrefix(e.Msg, "\t") {
				// A continuation, such as "other declaration of x"; it
				// often points outside the package.
				continue
			}
			p, msg = e.Fset.Position(e.Pos), e.Msg
			if name, ok := strings.CutSuffix(msg, dotCollision); ok {
				collisions[name] = true
				msg += "; rx imported with a dot brings " + name + " into each file that imports it so: rename this declaration, or import rx by its name in each of those files"
			}
		case *scanner.Error:
			p, msg = e.Pos, e.Msg
		default:
			return err
		}
		i := slices.IndexFunc(files, func(f *file) bool { return filepath.Base(p.Filename) == f.goName })
		if i < 0 {
			add(Error{File: p.Filename, Line: p.Line, Column: p.Column, Msg: msg})
			continue
		}
		add(at(files[i], p, msg))
	}
	out = slices.DeleteFunc(out, func(e Error) bool { return laterThanCollision(e) == 1 && namesAny(e.Msg, collisions) })
	return out.sorted()
}

// identifier matches a Go identifier in an error message.
var identifier = regexp.MustCompile(`[\p{L}_][\p{L}\p{N}_]*`)

// namesAny reports whether msg names one of names as a name of the package:
// a whole identifier, not a selected one such as the Join of strings.Join.
func namesAny(msg string, names map[string]bool) bool {
	for _, m := range identifier.FindAllStringIndex(msg, -1) {
		if names[msg[m[0]:m[1]]] && (m[0] == 0 || msg[m[0]-1] != '.') {
			return true
		}
	}
	return false
}
