package templgen

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"strconv"
)

// ownImports returns the edit that adds the generated code's imports after
// the last import of the file, or after the package clause of a file
// without one. They are imports of their own, so the
// generated code needs no assumption about how, or whether, the template
// imports rx/ref; the registration of the expression table is in ui/gen,
// which templates never import.
func (r *rewriter) ownImports() edit {
	var imports string
	if !r.imports(refPath, refAlias) {
		imports += "\n\nimport " + refAlias + " \"" + refPath + "\""
	}
	if len(r.table) > 0 || len(r.views) > 0 || r.filesInit != "" || r.passwordsInit != "" {
		imports += "\n\nimport templstackui \"" + genPath + "\""
	}
	imports += r.handleImportLines()
	end := r.importsEnd()
	return edit{end, end, imports}
}

// importsEnd returns the offset after the file's last import declaration,
// or after its package clause.
func (r *rewriter) importsEnd() int {
	var last *ast.GenDecl
	for _, d := range r.ast.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			last = g
		}
	}
	if last != nil {
		return r.offset(last.End())
	}
	return r.offset(r.ast.Name.End())
}

// imports reports whether the file imports path under name.
func (r *rewriter) imports(path, name string) bool {
	for _, spec := range r.ast.Imports {
		if p, _ := strconv.Unquote(spec.Path.Value); p == path && spec.Name != nil && spec.Name.Name == name {
			return true
		}
	}
	return false
}

// unusedImports returns the edits that remove the imports of the packages
// whose marker calls the rewrite replaces (rx, on; ui for the options of
// a form's Field, formhints.go) when no use of them
// stays after the rewrite: Go refuses an unused import.
func (r *rewriter) unusedImports() []edit {
	selected := map[*ast.Ident]bool{} // the Sel of every selector, not a use through a dot import
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			selected[sel.Sel] = true
		}
		return true
	})
	used := map[string]bool{} // by local name; "." for the dot import
	ast.Inspect(r.ast, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || r.removed[id] {
			return true
		}
		switch obj := r.pkg.Info.Uses[id].(type) {
		case *types.PkgName:
			if p := obj.Imported().Path(); p == rxPath || p == onPath || p == uiPath {
				used[p+" "+id.Name] = true
			}
		case nil:
		default:
			if p := obj.Pkg(); p != nil && (p.Path() == rxPath || p.Path() == onPath || p.Path() == uiPath) && obj.Parent() == p.Scope() && !selected[id] {
				used[p.Path()+" ."] = true
			}
		}
		return true
	})
	var edits []edit
	for _, d := range r.ast.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.IMPORT {
			continue
		}
		for _, spec := range g.Specs {
			spec := spec.(*ast.ImportSpec)
			p, _ := strconv.Unquote(spec.Path.Value)
			if p != rxPath && p != onPath && p != uiPath {
				continue
			}
			name := path.Base(p)
			if spec.Name != nil {
				name = spec.Name.Name
			}
			if used[p+" "+name] || name == "_" {
				continue
			}
			var n ast.Node = spec
			if !g.Lparen.IsValid() {
				n = g // import x "p" without parentheses goes whole
			}
			edits = append(edits, edit{r.offset(n.Pos()), r.offset(n.End()), ""})
		}
	}
	return edits
}
