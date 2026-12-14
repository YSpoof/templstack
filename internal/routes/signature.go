package routes

import (
	"go/ast"
	"go/types"
	"path"
	"strconv"
	"strings"
)

// field is one parameter or result of a function type.
type field struct {
	name *ast.Ident // nil when unnamed
	typ  ast.Expr
}

func fields(list *ast.FieldList) []field {
	var out []field
	if list == nil {
		return nil
	}
	for _, f := range list.List {
		if len(f.Names) == 0 {
			out = append(out, field{typ: f.Type})
		}
		for _, name := range f.Names {
			out = append(out, field{name: name, typ: f.Type})
		}
	}
	return out
}

// signature checks the form of a marked function, from its syntax: path
// parameters, or the status for an error page, and the component type as
// the only result. It reports whether the form is right.
func (t *tree) signature(f *fn, fd *ast.FuncDecl, file *ast.File) bool {
	component, odd := importNames(file, t.config.ComponentPath)
	isComponent := func(e ast.Expr) bool { return isSelector(e, component, t.config.ComponentName) }

	params, results := fields(fd.Type.Params), fields(fd.Type.Results)
	http, _ := importNames(file, "net/http")
	if f.kind == middlewareKind {
		if fd.Type.TypeParams != nil || len(params) != 1 || len(results) != 1 ||
			!isSelector(params[0].typ, http, "Handler") || !isSelector(results[0].typ, http, "Handler") {
			return t.badForm(f)
		}
		return true
	}
	if f.kind == handlerKind {
		isRequest := func(e ast.Expr) bool {
			star, ok := e.(*ast.StarExpr)
			return ok && isSelector(star.X, http, "Request")
		}
		if fd.Type.TypeParams != nil || len(results) != 0 || len(params) < 2 ||
			!isSelector(params[0].typ, http, "ResponseWriter") || !isRequest(params[1].typ) {
			return t.badForm(f)
		}
		return t.pathParams(f, params[2:], file, isComponent)
	}
	if fd.Type.TypeParams != nil || len(results) != 1 || !isComponent(results[0].typ) {
		if odd != nil {
			p, _ := strconv.Unquote(odd.Path.Value)
			t.errorAt(odd.Pos(), f.describe()+": "+p+" is imported as "+odd.Name.Name+", which is not supported: import it with a name, such as "+path.Base(p))
			return false
		}
		return t.badForm(f)
	}
	if f.kind == errorKind {
		if len(params) != 1 || types.ExprString(params[0].typ) != "int" {
			return t.badForm(f)
		}
		return true
	}
	return t.pathParams(f, params, file, isComponent)
}

// badForm reports that f has not the form of its kind, and returns false.
func (t *tree) badForm(f *fn) bool {
	t.errorAt(f.pos, f.describe()+" must be "+t.form(f.kind))
	return false
}

// pathParams records params, the path parameters of f, and reports whether
// they are right.
func (t *tree) pathParams(f *fn, params []field, file *ast.File, isComponent func(ast.Expr) bool) bool {
	for i, p := range params {
		typ := types.ExprString(p.typ)
		if p.name == nil || p.name.Name == "_" {
			t.errorAt(f.pos, "parameters of "+f.describe()+" must be named: each one is a path parameter")
			return false
		}
		pr := param{name: p.name.Name, typ: typ, pos: p.name.Pos(), where: f.where}
		last := i == len(params)-1
		old := oldParam(p.typ, isComponent)
		elem := p.typ
		if star, ok := p.typ.(*ast.StarExpr); ok && !old {
			pr.optional, pr.typ, elem = true, types.ExprString(star.X), star.X
		}
		pr.rest = typ == "[]string"
		typeMsg := ""
		if !pr.rest {
			pr.pkg, pr.tname, typeMsg = t.resolveType(f.dir, file, elem)
		}
		of := "parameter " + pr.name + " of " + f.describe()
		msg := ""
		switch {
		case old:
			msg = f.describe() + " takes a " + typ + ", as the signatures before templ did; it must be " + t.form(f.kind)
		case (pr.rest || pr.optional) && f.kind == layoutKind:
			msg = of + " is " + typ + ": a layout takes directory parameters, which are always present; write " + pr.name + " " + strings.TrimPrefix(pr.typ, "*")
		case (pr.rest || pr.optional) && !last && isTail(params[len(params)-1].typ, isComponent):
			kinds := map[bool]string{true: "a rest parameter", false: "an optional parameter"}
			lastName := ""
			if n := params[len(params)-1].name; n != nil {
				lastName = " " + n.Name
			}
			msg = of + " is " + typ + ", " + kinds[pr.rest] + ", not together with " +
				kinds[types.ExprString(params[len(params)-1].typ) == "[]string"] + lastName + ": a page or handler takes one of them, as its last parameter"
		case pr.rest && !last:
			msg = of + " is []string, a rest parameter for the segments after the URL: only the last parameter may be one"
		case pr.optional && !last:
			msg = of + " is " + typ + ", an optional parameter: only the last parameter may be one"
		case typeMsg == dirParamTypes:
			msg = of + " has type " + typ + "; " + paramTypes + convertClause(elem)
		case typeMsg != "":
			msg = of + " has type " + typ + "; " + typeMsg
		}
		if msg != "" {
			t.errorAt(p.typ.Pos(), msg)
			return false
		}
		if pr.rest {
			pr.typ = "string"
		}
		f.params = append(f.params, pr)
	}
	return true
}

// isTail reports whether a parameter type is []string or a pointer, the
// types of a rest or an optional parameter.
func isTail(typ ast.Expr, isComponent func(ast.Expr) bool) bool {
	_, star := typ.(*ast.StarExpr)
	return types.ExprString(typ) == "[]string" || star && !oldParam(typ, isComponent)
}

// The types a path parameter may have, for messages.
const (
	dirParamTypes = "path parameters must be string, int or a named type whose pointer implements encoding.TextUnmarshaler"
	paramTypes    = dirParamTypes + "; the last may also be []string (rest) or a pointer such as *string (optional)"
)

// convertClause names what to write instead of a sized or unsigned integer
// type or float32, written as expr: one integer type keeps the Go and
// JavaScript sides identical. It is empty for any other type.
func convertClause(expr ast.Expr) string {
	id, ok := expr.(*ast.Ident)
	if !ok {
		return ""
	}
	switch id.Name {
	case "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "byte", "rune":
		return "; use int and convert at the boundary, as int(id)"
	case "float32":
		return "; use float64"
	}
	return ""
}

// resolveType reads the type of a path parameter, written as expr in file
// of d: string or int, for which pkg is empty, or a named type, of which it
// returns the declaring package's import path and the name. Whether the
// type's pointer implements encoding.TextUnmarshaler is checked by the
// compiler, on the generated file. msg says what is wrong, or is empty.
func (t *tree) resolveType(d *dir, file *ast.File, expr ast.Expr) (pkg, name, msg string) {
	switch e := expr.(type) {
	case *ast.Ident:
		switch {
		case e.Name == "string" || e.Name == "int":
			return "", "", ""
		case types.Universe.Lookup(e.Name) != nil:
			return "", "", dirParamTypes
		case d.Rel != "" && !ast.IsExported(e.Name):
			return "", "", "the route handler names the type from the root package, so it must be exported"
		}
		return d.ImportPath, e.Name, ""
	case *ast.SelectorExpr:
		x, ok := e.X.(*ast.Ident)
		if !ok {
			break
		}
		for _, spec := range file.Imports {
			p, _ := strconv.Unquote(spec.Path.Value)
			if spec.Name != nil && spec.Name.Name == x.Name || spec.Name == nil && importName(p) == x.Name {
				return p, e.Sel.Name, ""
			}
		}
		return "", "", "the file imports no package as " + x.Name + "; if one of its imports is a package named " + x.Name +
			" whose import path ends otherwise, name that import: import " + x.Name + ` "path"`
	}
	return "", "", dirParamTypes
}

// oldParam reports a parameter of the signatures before templ: the render
// context *ui.Cx, or the view a layout wrapped, now its children.
func oldParam(typ ast.Expr, isComponent func(ast.Expr) bool) bool {
	if star, ok := typ.(*ast.StarExpr); ok {
		typ = star.X
	}
	sel, ok := typ.(*ast.SelectorExpr)
	return isComponent(typ) || ok && (sel.Sel.Name == "Cx" || sel.Sel.Name == "View")
}

// form writes the expected signature of a kind of function, for messages.
func (t *tree) form(k kind) string {
	component := path.Base(t.config.ComponentPath) + "." + t.config.ComponentName
	switch k {
	case layoutKind:
		return "func(path parameters...) " + component + ", which renders its children"
	case errorKind:
		return "func(status int) " + component
	case handlerKind:
		return "func(w http.ResponseWriter, r *http.Request, path parameters...), with no result"
	case middlewareKind:
		return "func(next http.Handler) http.Handler"
	}
	return "func(path parameters...) " + component
}

// importNames returns the names under which file imports the package at
// importPath, and an import of it as . or _, which names cannot refer to.
func importNames(file *ast.File, importPath string) (names map[string]bool, odd *ast.ImportSpec) {
	names = map[string]bool{}
	for _, spec := range file.Imports {
		if p, _ := strconv.Unquote(spec.Path.Value); p != importPath {
			continue
		}
		switch {
		case spec.Name == nil:
			names[importName(importPath)] = true
		case spec.Name.Name == "." || spec.Name.Name == "_":
			odd = spec
		default:
			names[spec.Name.Name] = true
		}
	}
	return names, odd
}

// importName returns the name under which an import without a name is
// used, as the go command's conventions give it from the path: the last
// element, after dropping a major version element (/v5) or suffix (.v3),
// and a go- prefix or -go suffix. A package whose name follows none of
// these needs a named import.
func importName(importPath string) string {
	elems := strings.Split(importPath, "/")
	name := elems[len(elems)-1]
	if len(elems) > 1 && isMajor(name) {
		name = elems[len(elems)-2]
	}
	if base, suffix, found := strings.Cut(name, "."); found && isMajor(suffix) {
		name = base
	}
	return strings.TrimSuffix(strings.TrimPrefix(name, "go-"), "-go")
}

// isMajor reports whether s is a major version element such as v2.
func isMajor(s string) bool {
	return len(s) > 1 && s[0] == 'v' && strings.Trim(s[1:], "0123456789") == ""
}

func isSelector(e ast.Expr, pkgNames map[string]bool, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && pkgNames[x.Name]
}
