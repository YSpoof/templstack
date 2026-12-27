package transpile

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
)

// Constants of the build target: the generated code holds the value a
// constant has where the generator runs, while the server may be built for
// another target. A constant whose value depends on the target is refused,
// wherever it is folded (sameEverywhere): one of targetConstants, one
// declared in a file with build constraints (targeted), and one whose
// declaration reads such a constant. A file that imports "C" alone is not
// one: cgo is no part of the target, and its plain constants are Go's.
//
// go/types keeps only the value of a constant, so its declaration is read
// in the syntax of its package: the expression's own, or one that Sources
// gives. Of a constant of any other package only its file's constraints are
// known: one derived there from a constant of the target is not found.
//
// Constants of the word size, such as math.MaxInt and strconv.IntSize, are
// deliberately not refused: the framework does not compile where int has
// fewer than 64 bits (internal/render), so no two servers differ in them.
//
// A value that reads no state is rendered once, by the server, and no
// JavaScript is kept for it: there such a constant stands (KeptIfReactive).

// targetConstants are the constants of the standard library whose value
// differs between the 64-bit targets of Go 1.27, by package path; those of
// package syscall, which describes the target, all count. Any other is
// judged by its file, as another module's.
var targetConstants = map[string][]string{
	"runtime":       {"GOARCH", "GOOS"},
	"os":            {"DevNull", "O_APPEND", "O_CREATE", "O_EXCL", "O_SYNC", "O_TRUNC", "PathListSeparator", "PathSeparator"},
	"path/filepath": {"ListSeparator", "Separator"},
}

// syntax is the type information and files of one package.
type syntax struct {
	info  *types.Info
	files []*ast.File
}

// targetState is the translator state for constants of the build target.
type targetState struct {
	targets        map[*types.Const]string // each constant read: how the refusal names it, "" for one that does not depend on the target
	keptIfReactive bool                    // KeptIfReactive
	ofTarget       []error                 // the refusals under keptIfReactive, which stand when the expression is reactive
}

// sameEverywhere reports whether e, a constant expression, has the same
// value on every target, and reports the constant that does not. Whoever
// writes the value of a constant asks it first.
func (t *translator) sameEverywhere(e ast.Expr) bool {
	msg := t.targetMessage(e)
	if msg == "" {
		return true
	}
	before := len(t.errs)
	t.fail(e.Pos(), msg)
	if t.keptIfReactive {
		// Refused once the whole expression is known to read state (finish).
		t.ofTarget = append(t.ofTarget, t.errs[before:]...)
		t.errs = t.errs[:before]
		return true
	}
	return false
}

// targetMessage is the message that refuses e, an expression that reads a
// constant of the target, or "" for any other.
func (t *translator) targetMessage(e ast.Expr) string {
	name := t.targetConst(syntax{t.info, t.files}, e)
	if name == "" {
		return ""
	}
	return "the constant " + name + " depends on the target the binary is built for: " +
		"the browser would get the value of the machine that generates the code; read it from a variable, whose value the server sends"
}

// TargetConstant returns the message with which Expr refuses expr, a
// constant expression whose value depends on the target the server is built
// for, or "" when every target gives it the same value. A caller that
// writes the value of a constant into the browser's code itself asks it
// first. It takes what Expr takes: the syntax of expr's package, and
// Sources for the constants of others.
//
// Constants that depend on the width of int alone, such as math.MaxInt,
// strconv.IntSize and unsafe.Sizeof(0), are deliberately not refused: the
// framework does not compile where int has fewer than 64 bits
// (internal/render), so every server gives them the same value.
func TargetConstant(fset *token.FileSet, info *types.Info, files []*ast.File, expr ast.Expr, options ...Option) string {
	if info == nil || expr == nil {
		return ""
	}
	return newTranslator(fset, info, files, expr, nil, options).targetMessage(expr)
}

// targetConst describes the first constant that n, of the package s, reads
// and that depends on the target, or returns "".
func (t *translator) targetConst(s syntax, n ast.Node) (found string) {
	ast.Inspect(n, func(n ast.Node) bool {
		if found != "" {
			return false
		}
		switch n := n.(type) {
		case *ast.Ident:
			if c, ok := s.info.Uses[n].(*types.Const); ok && c.Pkg() != nil {
				found = t.constOfTarget(s, c)
			}
		case *ast.CallExpr:
			// len and cap of an array are constant: only its length counts,
			// which stands where the array or its type is declared.
			id, _ := ast.Unparen(n.Fun).(*ast.Ident)
			if b, ok := s.info.Uses[id].(*types.Builtin); ok && (b.Name() == "len" || b.Name() == "cap") && kindOf(s.info.TypeOf(n.Args[0])) != stringKind {
				found = t.lengthOfTarget(s, n.Args[0], map[ast.Node]bool{})
				return false
			}
		}
		return true
	})
	return found
}

// constOfTarget describes c, a constant that a node of the package s reads,
// when it depends on the target, or returns "".
func (t *translator) constOfTarget(s syntax, c *types.Const) string {
	if found, ok := t.targets[c]; ok {
		return found
	}
	name, found := c.Name(), ""
	if fileAt(s.files, c.Pos()) == nil {
		name = c.Pkg().Name() + "." + name
	}
	in, file, pos := t.declaration(s, c)
	if path := c.Pkg().Path(); file == nil && (path == "syscall" || slices.Contains(targetConstants[path], c.Name())) {
		found = name
	} else if base, ok := t.targetFile(file, c.Pos()); ok {
		found = name + ", declared in " + base + ", a file with build constraints,"
	} else if init := constInit(file, pos); init != nil {
		if read := t.targetConst(in, init); read != "" {
			found = name + ", which reads " + strings.TrimSuffix(read, ",") + ","
		}
	}
	if t.targets == nil {
		t.targets = map[*types.Const]string{}
	}
	t.targets[c] = found
	return found
}

// lengthOfTarget describes a constant of the target that n, the operand of
// len in the package s, has in the length of an array: one written in n, or
// in the declaration of a variable, field or type n names. The keys of
// [...]T{key: value} give its length. seen holds the declarations read.
func (t *translator) lengthOfTarget(s syntax, n ast.Node, seen map[ast.Node]bool) (found string) {
	ast.Inspect(n, func(n ast.Node) bool {
		if found != "" {
			return false
		}
		switch n := n.(type) {
		case *ast.ArrayType:
			if n.Len != nil {
				found = t.targetConst(s, n.Len)
			}
		case *ast.CompositeLit:
			a, _ := n.Type.(*ast.ArrayType)
			if a == nil {
				break
			}
			if _, counted := a.Len.(*ast.Ellipsis); counted {
				for _, elt := range n.Elts {
					if kv, ok := elt.(*ast.KeyValueExpr); ok && found == "" {
						found = t.targetConst(s, kv.Key)
					}
				}
			}
		case *ast.Ident:
			obj := s.info.Uses[n]
			switch obj.(type) {
			case *types.Var, *types.TypeName:
				in, file, pos := t.declaration(s, obj)
				if d := declaring(file, pos); d != nil && !seen[d] {
					seen[d] = true
					found = t.lengthOfTarget(in, d, seen)
				}
			}
		}
		return true
	})
	return found
}

// declaration returns the package, the file and the position where obj,
// which a node of the package s names, is declared; a nil file when the
// translator does not get the syntax of its package.
func (t *translator) declaration(s syntax, obj types.Object) (syntax, *ast.File, token.Pos) {
	if f := fileAt(s.files, obj.Pos()); f != nil {
		return s, f, obj.Pos()
	}
	pkg := obj.Pkg()
	if pkg == nil || obj.Parent() != pkg.Scope() {
		return syntax{}, nil, token.NoPos
	}
	// The package's own check declares another object of the same name.
	in := t.foreignPackage(pkg).syntax
	for _, f := range in.files {
		if scope := in.info.Scopes[f]; scope != nil {
			if obj := scope.Parent().Lookup(obj.Name()); obj != nil {
				return in, fileAt(in.files, obj.Pos()), obj.Pos()
			}
		}
	}
	return syntax{}, nil, token.NoPos
}

// fileAt returns the file that holds pos, or nil.
func fileAt(files []*ast.File, pos token.Pos) *ast.File {
	for _, f := range files {
		if f.FileStart <= pos && pos < f.FileEnd {
			return f
		}
	}
	return nil
}

// declaring returns the innermost declaration of file at pos: of a
// constant, a variable, a type, a field or a parameter; nil without one.
func declaring(file *ast.File, pos token.Pos) (found ast.Node) {
	if file == nil {
		return nil
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil || pos < n.Pos() || n.End() <= pos {
			return false
		}
		switch n := n.(type) {
		case *ast.ValueSpec, *ast.TypeSpec, *ast.Field, *ast.AssignStmt:
			found = n
		case *ast.GenDecl:
			if n.Tok == token.CONST {
				found = n
				return false
			}
		}
		return true
	})
	return found
}

// constInit returns the expression that gives the constant declared at pos
// in file its value: its own, or the one it repeats of a constant above.
func constInit(file *ast.File, pos token.Pos) ast.Expr {
	decl, _ := declaring(file, pos).(*ast.GenDecl)
	if decl == nil {
		return nil
	}
	var values []ast.Expr
	for _, spec := range decl.Specs {
		spec := spec.(*ast.ValueSpec)
		if len(spec.Values) > 0 {
			values = spec.Values
		}
		for i, name := range spec.Names {
			if name.Pos() == pos && i < len(values) {
				return values[i]
			}
		}
	}
	return nil
}

// targetFile returns the base name of the file that declares pos and
// whether it is targeted. A nil file, of a package whose syntax the
// translator does not get, is read for its comments.
func (t *translator) targetFile(file *ast.File, pos token.Pos) (string, bool) {
	if t.fset == nil {
		return "", false
	}
	path := t.filePath(pos)
	if file == nil {
		file, _ = parser.ParseFile(token.NewFileSet(), path, nil, parser.PackageClauseOnly|parser.ParseComments)
	}
	if file == nil {
		file = &ast.File{} // cannot be read: its name decides
	}
	base := filepath.Base(path)
	return base, targeted(base, file)
}
