package templgen

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"strconv"

	"github.com/a-h/templ/parser/v2"
)

// templPath is the package that templ's generator imports into every file,
// as templ.
const templPath = "github.com/a-h/templ"

// dropTemplImport blanks, in the Go of t, the import of templ itself without
// an alias, or as templ, which the generated file already has: a second one
// would be a redeclaration. A grouped import loses only that spec, and an
// import left empty goes whole. The Go keeps its length and its lines, as
// the source map describes them, so no later position moves; an import
// under another alias stays.
func dropTemplImport(t *parser.TemplateFile) {
	for _, n := range t.Nodes {
		if g, ok := n.(*parser.TemplateFileGoExpression); ok {
			g.Expression.Value = withoutTemplImport(g.Expression.Value)
		}
	}
}

// withoutTemplImport returns src, Go between templates, with the import of
// templ blanked. Imports come first, so ImportsOnly stops after them; Go that
// does not parse is left for the generator to report.
func withoutTemplImport(src string) string {
	const head = "package p\n"
	fset := token.NewFileSet()
	file, err := goparser.ParseFile(fset, "", head+src, goparser.ImportsOnly)
	if err != nil {
		return src
	}
	out := []byte(src)
	offset := func(p token.Pos) int { return fset.Position(p).Offset - len(head) }
	blank := func(from, to int) {
		for i := from; i < to; i++ {
			if out[i] != '\n' {
				out[i] = ' '
			}
		}
	}
	for _, d := range file.Decls {
		decl, ok := d.(*ast.GenDecl)
		if !ok || decl.Tok != token.IMPORT {
			continue
		}
		var own []ast.Spec
		for _, s := range decl.Specs {
			if isTemplImport(s.(*ast.ImportSpec)) {
				own = append(own, s)
			}
		}
		if len(own) == len(decl.Specs) {
			blank(offset(decl.Pos()), offset(decl.End()))
			continue
		}
		for _, s := range own {
			from, to := offset(s.Pos()), offset(s.End())
			// Specs on one line are separated by ";": the one after the
			// spec goes with it, or the one before when the spec is last.
			if i := skipSpaces(out, to, 1); i < len(out) && out[i] == ';' {
				to = i + 1
			} else if i := skipSpaces(out, from-1, -1); i >= 0 && out[i] == ';' {
				from = i
			}
			blank(from, to)
		}
	}
	return string(out)
}

// isTemplImport reports whether spec imports templ as templ.
func isTemplImport(spec *ast.ImportSpec) bool {
	path, err := strconv.Unquote(spec.Path.Value)
	return err == nil && path == templPath && (spec.Name == nil || spec.Name.Name == "templ")
}

// skipSpaces returns the index of the first byte of src from i on, stepping
// by step, that is not a space or a tab.
func skipSpaces(src []byte, i, step int) int {
	for i >= 0 && i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i += step
	}
	return i
}
