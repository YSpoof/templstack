package transpile

import (
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/token"
	"go/types"
	"io"
	"path/filepath"
	"slices"
	"strings"
)

// Package functions: an expression may call a function declared at package
// level in its own package, or in another package that the Sources option
// gives (foreign.go). The body is translated with the expression and
// defined inside its output, once per expression (Expr). A body reads only
// its parameters: they and its result are values, and package variables
// are refused (addCapture), so the function is pure and cannot read or set
// a signal.

// funcDecl is a function declaration, the file that holds it, and the type
// information and syntax of its package, where its body is translated.
type funcDecl struct {
	fn    *types.Func // the function, as its package's own check gives it
	decl  *ast.FuncDecl
	file  *ast.File
	info  *types.Info
	files []*ast.File
	err   error // its package does not type-check; decl is nil
}

// declOf returns the declaration of fn when it is a function, not a
// method, declared in the package's files or in a package Sources gives.
func (t *translator) declOf(fn *types.Func) (funcDecl, bool) {
	if t.decls == nil {
		t.decls = declsOf(t.info, t.files)
	}
	if d, ok := t.decls[fn]; ok {
		return d, true
	}
	return t.foreignDecl(fn)
}

// declsOf returns the declaration of every function, not method, of a
// package's files.
func declsOf(info *types.Info, files []*ast.File) map[*types.Func]funcDecl {
	decls := map[*types.Func]funcDecl{}
	for _, f := range files {
		for _, d := range f.Decls {
			// info.Defs holds methods as *types.Func too.
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil {
				if obj, ok := info.Defs[fd.Name].(*types.Func); ok {
					decls[obj] = funcDecl{fn: obj, decl: fd, file: f, info: info, files: files}
				}
			}
		}
	}
	return decls
}

// enter makes the translator read the package of d until the returned
// function is called.
func (t *translator) enter(d funcDecl) (leave func()) {
	info, files := t.info, t.files
	t.info, t.files = d.info, d.files
	return func() { t.info, t.files = info, files }
}

// current is the function whose body is being translated, or nil at the
// root expression.
func (t *translator) current() *types.Func {
	if len(t.chain) == 0 {
		return nil
	}
	return t.chain[len(t.chain)-1]
}

// pkgCall translates a call of a function declared in the expression's own
// package or in a package Sources gives, or returns false for any other
// call.
func (t *translator) pkgCall(c *ast.CallExpr, obj types.Object) (string, bool) {
	fn, ok := obj.(*types.Func)
	if !ok {
		return "", false
	}
	d, ok := t.declOf(fn)
	if !ok {
		return "", false
	}
	if d.err != nil {
		t.fail(c.Pos(), "calling "+t.goName(fn)+", whose package does not type-check: "+d.err.Error())
		return "", true
	}
	if fn = d.fn; !t.callable(c, fn, d) {
		return "", true
	}
	if i := slices.Index(t.chain, fn); i >= 0 {
		var through []string
		for _, f := range t.chain[i+1:] {
			through = append(through, t.goName(f))
		}
		construct := "recursive call of " + t.goName(fn)
		if len(through) > 0 {
			construct += " through " + strings.Join(through, ", ")
		}
		t.reject(c.Pos(), construct)
		return "", true
	}
	t.define(c, d)
	return t.funcName(fn) + "(" + t.args(c.Args) + ")", true
}

// callable checks the signature of a called function and its file, and
// rejects at the call what cannot be translated.
func (t *translator) callable(c *ast.CallExpr, fn *types.Func, d funcDecl) bool {
	sig, name := fn.Signature(), t.goName(fn)
	before := len(t.errs)
	switch file := t.fileName(d.file); {
	case d.decl.Body == nil:
		t.reject(c.Pos(), "calling "+name+", which has no Go body")
	case sig.TypeParams().Len() > 0:
		t.reject(c.Pos(), "calling generic function "+name)
	case sig.Variadic():
		t.reject(c.Pos(), "calling variadic function "+name)
	case sig.Results().Len() != 1:
		t.reject(c.Pos(), "calling "+name+", which does not return exactly one result")
	case sig.Results().At(0).Name() != "":
		t.reject(c.Pos(), "calling "+name+", which has a named result")
	case constrained(file, d.file):
		t.reject(c.Pos(), "calling "+name+", declared in "+file+", a file with build constraints,")
	default:
		for v := range sig.Params().Variables() {
			if !kindOf(v.Type()).value() {
				t.fail(c.Pos(), "parameter "+v.Name()+" of "+name+" of type "+typeName(v.Type())+notSupported+convertClause(v.Type()))
			}
		}
		if r := sig.Results().At(0).Type(); !kindOf(r).value() {
			t.fail(c.Pos(), "result of "+name+" of type "+typeName(r)+notSupported+convertClause(r))
		}
	}
	return len(t.errs) == before
}

// define translates the body of d's function once per expression, as a
// nested literal in the scope of its declaration, and adds its definition.
// A caller's definition comes before its callees'.
func (t *translator) define(c *ast.CallExpr, d funcDecl) {
	fn := d.fn
	if t.defined[fn] {
		return
	}
	if t.defined == nil {
		t.defined = map[*types.Func]bool{}
	}
	t.defined[fn] = true
	slot := len(t.defs)
	t.defs = append(t.defs, "")
	start, end, callPos := t.start, t.end, t.callPos
	if t.bodyName() == "" {
		t.callPos = c.Pos()
	}
	t.start, t.end = d.decl.Pos(), d.decl.End()
	t.chain = append(t.chain, fn)
	defer t.enter(d)()
	t.literals++
	var params []string
	for _, field := range d.decl.Type.Params.List {
		if len(field.Names) == 0 {
			params = append(params, t.fresh("_"))
		}
		for _, id := range field.Names {
			params = append(params, t.declare(id))
		}
	}
	body := t.block(d.decl.Body.List)
	t.checkOrder(d.decl)
	t.literals--
	t.chain = t.chain[:len(t.chain)-1]
	t.start, t.end, t.callPos = start, end, callPos
	t.defs[slot] = "const " + t.funcName(fn) + " = (" + strings.Join(params, ", ") + ") => " + body + ";"
}

// fileName is the base name of the file f.
func (t *translator) fileName(f *ast.File) string {
	if t.fset == nil {
		return ""
	}
	// Not adjusted by //line comments: the file's own name decides.
	return filepath.Base(t.fset.PositionFor(f.Package, false).Filename)
}

// constrained reports whether the file named name, whose syntax is f, is
// built for some targets only: a //go:build or // +build line before its
// package clause, an import of "C", which only a cgo build compiles, or a
// GOOS or GOARCH suffix in its name, by go/build's rule. The server may
// then be built with another body than the one translated.
func constrained(name string, f *ast.File) bool {
	for _, spec := range f.Imports {
		if spec.Path.Value == `"C"` {
			return true
		}
	}
	for _, g := range f.Comments {
		if g.Pos() > f.Package {
			break
		}
		for _, c := range g.List {
			if constraint.IsGoBuild(c.Text) || constraint.IsPlusBuild(c.Text) {
				return true
			}
		}
	}
	if name == "" {
		return false // no file set: the name is unknown
	}
	// A target that is no system and no architecture matches no suffix.
	nowhere := build.Context{GOOS: "none", GOARCH: "none", OpenFile: func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("package p\n")), nil
	}}
	ok, err := nowhere.MatchFile(".", name)
	return err != nil || !ok
}

// packageVar rejects a variable declared outside the body of a called
// function, named goExpr at pos: in a body, that is a variable of a
// package. It reports whether it rejected.
func (t *translator) packageVar(pos token.Pos, goExpr string) bool {
	if t.current() == nil {
		return false
	}
	t.reject(pos, "using package variable "+goExpr)
	return true
}
