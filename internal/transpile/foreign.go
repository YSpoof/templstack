package transpile

import (
	"go/ast"
	"go/types"
	"strings"
)

// Functions of other packages: with the Sources option, an expression may
// call an exported function of another package that the option gives, or
// an exported method of its types, under the rules of a function of its own
// package (funcs.go, methods.go). Its body is read in
// its package's own check, which has the bodies the importer's check leaves
// out; a function is known by the object of that check, so one reached
// directly and through another function is one function.

// Sources lets an expression call functions of the packages resolve gives:
// for a package the expression or a called function refers to, resolve
// returns the type information and syntax of the package checked with its
// function bodies, nil ones for a package whose functions are not
// translated, or the error that keeps the package from type-checking.
// Positions must be in the file set given to Expr or Handler.
func Sources(resolve func(*types.Package) (*types.Info, []*ast.File, error)) Option {
	return func(t *translator) { t.sources = resolve }
}

// foreignPackage is what Sources gave for a package.
type foreignPackage struct {
	syntax
	decls map[string]funcDecl // its functions and methods by declKey; nil when it is not translated
	err   error
}

// foreignPackage returns what Sources gives for pkg, asked once.
func (t *translator) foreignPackage(pkg *types.Package) *foreignPackage {
	if p, ok := t.foreign[pkg.Path()]; ok {
		return p
	}
	p := &foreignPackage{}
	if t.sources != nil {
		info, files, err := t.sources(pkg)
		switch {
		case err != nil:
			if joined, ok := err.(interface{ Unwrap() []error }); ok && len(joined.Unwrap()) > 0 {
				err = joined.Unwrap()[0]
			}
			p.err = err
		case info != nil:
			p.syntax = syntax{info, files}
			p.decls = map[string]funcDecl{}
			for obj, d := range declsOf(info, files) {
				p.decls[declKey(obj)] = d
			}
		}
	}
	if t.foreign == nil {
		t.foreign = map[string]*foreignPackage{}
	}
	t.foreign[pkg.Path()] = p
	return p
}

// foreignDecl returns the declaration of fn, a function or method of
// another package, from that package's own check, or one holding the error
// that keeps the package from type-checking.
func (t *translator) foreignDecl(fn *types.Func) (funcDecl, bool) {
	if fn.Pkg() == nil {
		return funcDecl{}, false
	}
	p := t.foreignPackage(fn.Pkg())
	if p.err != nil {
		return funcDecl{fn: fn, err: p.err}, true
	}
	d, ok := p.decls[declKey(fn)]
	return d, ok
}

// goName is the name of a called function in messages, a method's with
// its type's (declKey): qualified by its package's name when it is not of
// the expression's own package.
func (t *translator) goName(fn *types.Func) string {
	fn = fn.Origin()
	if _, local := t.decls[fn]; local || fn.Pkg() == nil {
		return declKey(fn)
	}
	return fn.Pkg().Name() + "." + declKey(fn)
}

// funcName is the JavaScript name of a called function: a method is named
// after its type, as Order$Total, and a function or method of another
// package after its package, as masks$CPF; `$` cannot occur in a Go name.
func (t *translator) funcName(fn *types.Func) string {
	name := strings.ReplaceAll(declKey(fn), ".", "$")
	if _, local := t.decls[fn]; !local {
		name = fn.Pkg().Name() + "$" + name
	}
	return t.nameAs(fn, name)
}
