package templgen

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/routes"
)

// The browser renders nothing of a csr=false page again, so the warnings of
// a value read once, which hold where it renders again, are not said there.

// quietFuncs returns the functions of pkg whose markup the browser never
// renders: a page marked csr=false and an unexported component (another
// package may place an exported one) that such a page places, directly or
// through others, where every use of the function in the package is a call in
// another of these. The calls of the generated route handler, which renders a
// page as itself, are no uses. Not seen: a page that another package places,
// or mounts with ui.Page, on a page with the runtime. A page below the root
// is exported by necessity, so an exported page cannot be told apart.
func quietFuncs(pkg *gosrc.Package) map[types.Object]bool {
	// callers holds, for each function of the package that is used, those
	// that call it, nil for a use that is no call in a function.
	callers := map[types.Object][]types.Object{}
	// reached are the pages of quiet, then what they place.
	quiet, reached := map[types.Object]bool{}, map[types.Object]bool{}
	for _, file := range pkg.Files {
		if filepath.Base(pkg.Fset.File(file.Pos()).Name()) == routes.FileName && ast.IsGenerated(file) {
			continue
		}
		for _, d := range file.Decls {
			var in types.Object
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil {
				in = pkg.Info.Defs[fd.Name]
				if in != nil && mayBeQuiet(fd) {
					quiet[in] = true
					if hasDirective(fd.Doc, "templstack:page") {
						reached[in] = true
					}
				}
			}
			called := map[*ast.Ident]bool{}
			ast.Inspect(d, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					fun, _, _ := genericFun(n.Fun)
					if id, ok := fun.(*ast.Ident); ok {
						called[id] = true
					}
				case *ast.Ident:
					if fn, ok := pkg.Info.Uses[n].(*types.Func); ok && fn.Pkg() == pkg.Types {
						by := in
						if !called[n] {
							by = nil
						}
						callers[fn] = append(callers[fn], by)
					}
				}
				return true
			})
		}
	}
	// A component no such page places, in a cycle too, is one still to be
	// placed.
	for changed := true; changed; {
		changed = false
		for fn := range quiet {
			if !reached[fn] && slices.ContainsFunc(callers[fn], func(c types.Object) bool { return reached[c] }) {
				reached[fn], changed = true, true
			}
		}
	}
	maps.DeleteFunc(quiet, func(fn types.Object, _ bool) bool { return !reached[fn] })
	for changed := true; changed; {
		changed = false
		for fn := range quiet {
			if slices.ContainsFunc(callers[fn], func(c types.Object) bool { return !quiet[c] }) {
				delete(quiet, fn)
				changed = true
			}
		}
	}
	return quiet
}

// mayBeQuiet reports a function whose markup the browser never renders, if
// no other markup places it: a csr=false page, or an unexported function
// that is no page, layout or error page.
func mayBeQuiet(fd *ast.FuncDecl) bool {
	switch {
	case hasDirective(fd.Doc, "templstack:page"):
		return pageMode(fd.Doc) == modeCSROff
	case hasDirective(fd.Doc, "templstack:layout"), hasDirective(fd.Doc, "templstack:error"):
		return false
	}
	return !fd.Name.IsExported()
}

// readOnce tells how the warning of a value read once at pos, in the file's
// Go, is said: not at all in a function whose markup the browser never
// renders; in a component, or a csr=false page that other markup places,
// followed by where there is nothing to do, why naming what does not happen
// there.
func (p *implicitPass) readOnce(pos token.Pos, why string) (clause string, said bool) {
	clause = "; nothing to do where every page that shows it is marked csr=false (" + why + ")"
	for _, d := range p.ast.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || pos < d.Pos() || d.End() <= pos {
			continue
		}
		switch {
		case p.f.quiet[p.info.Defs[fd.Name]]:
			return "", false
		case hasDirective(fd.Doc, "templstack:page") && pageMode(fd.Doc) != modeCSROff,
			// An error page keeps the runtime wherever it is shown.
			hasDirective(fd.Doc, "templstack:error"):
			return "", true
		}
	}
	return clause, true
}

// Why a value read once has nothing to follow on a csr=false page.
const (
	noSubmitInPlace = "no form is submitted in place there"
	noRenderAgain   = "the browser renders nothing again there"
)
