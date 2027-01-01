package templgen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
)

// FirstPage returns the name and the place, in its template, of the first
// page (//templstack:page) that the templates of dir declare, by file name,
// or "" when they declare none. It checks no types, so it answers also for
// a package that does not compile. A method is no page, and a template that
// does not parse is left to generation to report.
func FirstPage(dir string) (name string, at token.Position) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", at
	}
	paths, err := templates(dir)
	if err != nil {
		return "", at
	}
	fset := token.NewFileSet()
	for _, path := range paths {
		f, ferr := generate(path, filepath.Base(path))
		if ferr != nil {
			continue
		}
		syntax, err := parser.ParseFile(fset, strings.TrimSuffix(path, TemplateExt)+OutputSuffix, f.src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		f.mapPositions(fset.File(syntax.Pos()), syntax)
		for _, decl := range syntax.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Recv == nil && hasDirective(fd.Doc, "templstack:page") {
				return fd.Name.Name, fset.Position(fd.Name.Pos())
			}
		}
	}
	return "", at
}
