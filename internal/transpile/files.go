package transpile

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/types"
)

// Files of a set: SET.URL(NAME), where SET is a package-level variable of
// type *ui.FileSet and NAME a constant string, is $.file(ID): the address
// the server's URL gives depends on the content of the whole set, read at
// run time, so the generated code registers the pair (ui/gen RegisterFile)
// and the server writes, into the module that holds the code, the address
// of each file the code names by ID (ui/fileurls.go).

// FileURL reports whether c calls the URL method of a *ui.FileSet that a
// package-level variable holds, as SET.URL(NAME), and returns that
// variable and NAME's value when NAME is a constant string ("" and false
// otherwise).
func FileURL(info *types.Info, c *ast.CallExpr) (set *types.Var, name string, isConst bool, ok bool) {
	sel, isSel := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !isSel || sel.Sel.Name != "URL" || len(c.Args) != 1 {
		return nil, "", false, false
	}
	if s := info.Selections[sel]; s == nil || s.Kind() != types.MethodVal || !isFileSet(s.Recv()) {
		return nil, "", false, false
	}
	var id *ast.Ident
	switch x := ast.Unparen(sel.X).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	}
	if id == nil {
		return nil, "", false, false
	}
	set, isVar := info.Uses[id].(*types.Var)
	if !isVar || set.Pkg() == nil || set.Parent() != set.Pkg().Scope() {
		return nil, "", false, false
	}
	name, isConst = constString(info, c.Args[0])
	return set, name, isConst, true
}

// FileID returns the identity of the file name of the set held by the
// package variable set in generated code: 16 hexadecimal digits of a
// SHA-256 over the variable's package and name and the file's name. It
// names no package in the browser's code.
func FileID(set *types.Var, name string) string {
	sum := sha256.Sum256([]byte(set.Pkg().Path() + "." + set.Name() + "\x00" + name))
	return hex.EncodeToString(sum[:8])
}

// isFileSet reports whether t is *ui.FileSet.
func isFileSet(t types.Type) bool {
	p, ok := types.Unalias(t).(*types.Pointer)
	return ok && isNamed(p.Elem(), uiPath, "FileSet")
}

// fileCall translates c, SET.URL(NAME) (FileURL), and reports whether it
// is one: a constant NAME in the expression is $.file(ID); a NAME that is
// not constant, or the call in the body of a called function, which the
// generator does not register, is refused.
func (t *translator) fileCall(c *ast.CallExpr) (string, bool) {
	set, name, isConst, ok := FileURL(t.info, c)
	switch {
	case !ok:
		return "", false
	case len(t.chain) > 0:
		t.fail(c.Pos(), fmt.Sprintf("calling %s inside a called function: write it in the template", types.ExprString(c.Fun)))
	case !isConst:
		t.fail(c.Pos(), fmt.Sprintf("%s: the file's name is not a constant: return the URL from the resource (%s.URL(name) in the resource's function), or write the constant name",
			types.ExprString(c), set.Name()))
	default:
		t.sameEverywhere(c.Args[0])
	}
	return "$.file(" + quote(FileID(set, name)) + ")", true
}
