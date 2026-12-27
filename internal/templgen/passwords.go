package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"path"
	"slices"
	"strings"
)

// Password inputs: the server never writes a value on <input
// type="password" { f.Field(path)... }> (formControl gives it kind
// "password"), and nothing a page carries gives one back: such a field is
// sensitive, as ui.Sensitive makes it, in every form of its input type.
// Each file's init registers, by the input type (inputName), the paths
// of the password inputs its templates write, and of those the components
// they call write with the input type or the path passed in
// (templstackui.RegisterPasswords): the server treats them as sensitive
// from start-up, also on a page whose render reaches none of them. A
// component whose password input takes its form's input type from a type
// parameter, or its path from a parameter, leaves the field to its
// callers: a call resolves it from its arguments, or leaves it to its own
// caller in turn. A call or a spread that cannot (a path that is no
// constant, an input type without a name of its package) stops the block
// or the view that holds it; on the server, the render keeps a password
// input it writes out of the outcome of a failed submission whatever the
// generator resolved (ref.FormField, NotePassword).

// passwordField is a password input of a component, or one that a component
// it calls writes, as far as the component's own parameters leave it open:
// its form's input type, by key, or, for an input type that is a type
// parameter, the index of the component's parameter that passes the form;
// its path, a row's field with the index 0, or the index of the parameter
// that passes it.
type passwordField struct {
	input string
	form  int
	path  string
	param int
	// literal tells that the input is written by hand (literalpasswords.go);
	// its path may be valuesWithheld.
	literal bool
}

// stopPasswordField is the stop of a password input whose form's input
// type or path the generator cannot follow; %s are the spread or the call
// and what it cannot follow.
const stopPasswordField = "writes a password input with %s, whose %s the generator cannot follow to keep it from ever being given back: pass a constant path (or f.Name with constant parts) and a form of a named input type, or write the input in the explicit style and name its field in ui.Sensitive"

// passwords resolves the password inputs of the files of rs, the rewriters
// of one package after their first phase, to a fixed point: each file's
// registration (passwordsInit), the stops of the spreads and calls that
// cannot be resolved (passwordStops), and, in the run's generator, what
// each component leaves to its callers, by qualified name.
func passwords(rs []*rewriter) {
	open := map[*types.Func][]passwordField{}
	byFile := map[*rewriter]map[string][]string{}
	for changed := true; changed; {
		changed = false
		for _, r := range rs {
			for _, fd := range r.funcDecls() {
				fn, _ := r.pkg.Info.Defs[fd.Name].(*types.Func)
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					fields, stop := r.passwordsAt(call, fn, open)
					if stop != "" {
						r.pf.passwordStops[call] = stop
					}
					for _, p := range fields {
						switch {
						case p.form < 0 && p.param < 0 && r.inputName(p.input) == "":
							r.pf.passwordStops[call] = fmt.Sprintf(stopPasswordField, types.ExprString(call), "input type")
						case p.form < 0 && p.param < 0:
							byFile[r] = addPath(byFile[r], p.input, p.path)
						case !slices.Contains(open[fn], p):
							open[fn], changed = append(open[fn], p), true
						}
					}
					return true
				})
			}
		}
	}
	for r, byType := range byFile {
		r.passwordsInit = passwordsRegistration(r, byType)
	}
	if len(rs) > 0 && rs[0].f.gen != nil {
		for fn, fields := range open {
			rs[0].f.gen.passwords[rs[0].qualified(funcKey(fn))] = fields
		}
		var notes ErrorList
		for _, r := range rs {
			notes = append(notes, r.withheld...)
		}
		rs[0].f.gen.withheld[rs[0].pkgPath] = notes
	}
}

// funcDecls returns the functions and methods with a body that the file's
// Go declares and its package defines; none for a file that did not parse.
// A method component writes its password inputs as a function does.
func (r *rewriter) funcDecls() []*ast.FuncDecl {
	var fds []*ast.FuncDecl
	if r.ast == nil {
		return nil
	}
	for _, d := range r.ast.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil && r.pkg.Info.Defs[fd.Name] != nil {
			fds = append(fds, fd)
		}
	}
	return fds
}

// funcKey returns the name of fn in its package: Type.Method for a method,
// of the type's generic origin for a method of an instance.
func funcKey(fn *types.Func) string {
	recv := fn.Signature().Recv()
	if recv == nil {
		return fn.Name()
	}
	t := recv.Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if n, ok := types.Unalias(t).(*types.Named); ok {
		return n.Origin().Obj().Name() + "." + fn.Name()
	}
	return fn.Name()
}

// addPath returns byType with path added to the paths of input, once.
func addPath(byType map[string][]string, input, path string) map[string][]string {
	if byType == nil {
		byType = map[string][]string{}
	}
	if !slices.Contains(byType[input], path) {
		byType[input] = append(byType[input], path)
	}
	return byType
}

// passwordsAt returns the password inputs that call, in the component fn,
// writes: a spread of f.Field on a password input, or a call of a component
// that leaves password inputs open (open for the package's own), resolved
// from its arguments as far as fn's parameters allow; and the stop of one
// it cannot follow, or ""; of a spread of f.Attrs(), the password inputs
// written by hand in the form (literalPasswords).
func (r *rewriter) passwordsAt(call *ast.CallExpr, fn *types.Func, open map[*types.Func][]passwordField) (fields []passwordField, stop string) {
	if fields = r.literalPasswords(call, fn); len(fields) > 0 {
		return fields, ""
	}
	if r.fields[call].kind == "password" {
		p := passwordField{form: -1, param: -1}
		var ok, pathOK bool
		form := ast.Unparen(call.Fun).(*ast.SelectorExpr).X
		if p.input, p.form, ok = r.passwordInput(fn, form); ok {
			p.path, p.param, pathOK = r.passwordPath(fn, call.Args[0], form)
			fields = r.targetPath(fields, p, call.Args[0])
		}
		return r.passwordFollowed(fields, p, ok, pathOK, call)
	}
	callee := funcOf(r.pkg.Info, call)
	if callee == nil {
		return nil, ""
	}
	for _, e := range r.openPasswords(callee, call, open) {
		p, ok, pathOK := e, true, true
		var form ast.Expr // the form passed for an input type that is a type parameter
		if e.form >= 0 {
			if ok = passedAt(call, e.form); ok {
				form = call.Args[e.form]
				p.input, p.form, ok = r.passwordInput(fn, form)
			}
		}
		if e.literal {
			switch {
			case form != nil && !literalNames(formInput(r.pkg.Info.TypeOf(form)), e.path):
				continue // no field of this form: a submission of it is refused
			case !ok || p.form < 0 && r.inputName(p.input) == "":
				r.noteUnregistered(r.f.errorAt(r.pkg.Fset.Position(call.Pos()), ""), form, e.path, fn)
				continue // written as Field's stop advises already
			}
		}
		switch {
		case e.param >= 0 && !passedAt(call, e.param):
			pathOK = false
		case e.param >= 0:
			p.path, p.param, pathOK = r.passwordPath(fn, call.Args[e.param], form)
			if ok {
				fields = r.targetPath(fields, p, call.Args[e.param])
			}
		}
		var s string
		if fields, s = r.passwordFollowed(fields, p, ok, pathOK, call); s != "" {
			stop = s
		}
	}
	return fields, stop
}

// passwordFollowed returns fields with p added when its input type (ok) and its
// path (pathOK) could be followed, else fields and the stop of call.
func (r *rewriter) passwordFollowed(fields []passwordField, p passwordField, ok, pathOK bool, call *ast.CallExpr) ([]passwordField, string) {
	switch {
	case !ok:
		return fields, fmt.Sprintf(stopPasswordField, types.ExprString(call), "input type")
	case !pathOK:
		return fields, fmt.Sprintf(stopPasswordField, types.ExprString(call), "path")
	}
	return append(fields, p), ""
}

// passwordInput returns the key of the input type of x, a form in the
// component fn, or, for an input type that is a type parameter, the index
// of fn's parameter that x is; false for any other.
func (r *rewriter) passwordInput(fn *types.Func, x ast.Expr) (key string, form int, ok bool) {
	switch t := types.Unalias(formInput(r.pkg.Info.TypeOf(x))).(type) {
	case *types.Named:
		key = r.typeKey(t)
		return key, -1, key != ""
	case *types.TypeParam:
		form = paramIndex(r.pkg.Info, fn, x)
		return "", form, form >= 0
	}
	return "", -1, false
}

// paramIndex returns the index of the parameter of fn that x is, or -1.
func paramIndex(info *types.Info, fn *types.Func, x ast.Expr) int {
	v, _ := info.Uses[identOf(x)].(*types.Var)
	if v == nil {
		return -1
	}
	return slices.Index(slices.Collect(fn.Type().(*types.Signature).Params().Variables()), v)
}

// passedAt reports whether call passes its parameter i as an argument of
// its own.
func passedAt(call *ast.CallExpr, i int) bool {
	return i < len(call.Args) && !call.Ellipsis.IsValid()
}

// passwordPath returns the field path that arg, a path in the component
// fn, names: a constant, or f.Name with constant parts (a row's field with
// the index 0), which must name a field of the input of form when its type
// is known; or the index of fn's parameter that arg is; false for any
// other.
func (r *rewriter) passwordPath(fn *types.Func, arg, form ast.Expr) (field string, param int, ok bool) {
	field, ok = r.constString(arg)
	if !ok {
		field, ok = r.namePath(arg)
	}
	if ok {
		input := types.Type(nil)
		if form != nil {
			input = formInput(r.pkg.Info.TypeOf(form))
		}
		_, generic := types.Unalias(input).(*types.TypeParam)
		return field, -1, input == nil || generic || pathType(input, strings.Split(field, ".")) != nil
	}
	param = paramIndex(r.pkg.Info, fn, arg)
	return "", param, param >= 0
}

// targetPath returns fields with the values of the input type of p withheld,
// with a note, when arg, the constant path of p, a password input, depends on
// the build target: the registration holds the path of the machine that
// generates, so a server of another target would not know its own field as a
// password's. literalPasswords does so for an input it finds in its form;
// this one may stand outside, as in a component the form is passed to.
func (r *rewriter) targetPath(fields []passwordField, p passwordField, arg ast.Expr) []passwordField {
	at, msg := r.targetPart(arg)
	if msg == "" {
		return fields
	}
	r.note(r.f.errorAt(r.pkg.Fset.Position(at.Pos()), pathOfTarget+msg+valuesOfTarget))
	return append(fields, passwordField{input: p.input, form: p.form, path: valuesWithheld, param: -1, literal: true})
}

// targetPart returns the part of arg, the path of a field, that is a constant
// of the build target, arg itself or one of f.Name's, and the message about
// it, or "".
func (r *rewriter) targetPart(arg ast.Expr) (at ast.Expr, msg string) {
	parts := []ast.Expr{arg}
	if _, ok := r.namePath(arg); ok {
		args := ast.Unparen(arg).(*ast.CallExpr).Args
		parts = []ast.Expr{args[0], args[2]} // not the index of the row
	}
	for _, x := range parts {
		if msg := r.targetConstantOnly(declSite{r.pkg.Info, r.pkg.Files}, x, "a constant"); msg != "" {
			return x, msg
		}
	}
	return nil, ""
}

// pathOfTarget starts the note of targetPath, before the message about the
// constant, and valuesOfTarget ends it: f.Values withholds by the registered
// path alone, on the server too, where a template may write what it gives.
const (
	pathOfTarget   = "after a failed submission the browser shows the form's initial values, not what was typed, wherever it renders them itself on the 422 page: no form of this input type sends its values with that page, since this path of a password input may name another field on the server: "
	valuesOfTarget = "; f.Values on the server may still give the password on another target: name the field in ui.Sensitive, with a constant that is the same on every target"
)

// typeKey returns the key of a form's input type t, by which the generator
// follows it from package to package: import path, dot, name, "main" for
// the import path of a command; "" for a type that is not declared at the
// level of its package, or is generic. The registration names the type
// itself (inputName).
func (r *rewriter) typeKey(t *types.Named) string {
	obj := t.Obj()
	switch {
	case obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() || t.TypeArgs().Len() > 0 || t.TypeParams().Len() > 0:
		return ""
	case obj.Pkg().Name() == "main":
		return "main." + obj.Name()
	case obj.Pkg() == r.pkg.Types: // checked as its name (gosrc)
		return r.qualified(obj.Name())
	}
	return obj.Pkg().Path() + "." + obj.Name()
}

// openPasswords returns the password inputs that the component callee
// leaves to its callers: open's for one of the package, the run's for one
// of another package of the module, generated in memory when the call
// passes a form and no run generated it.
func (r *rewriter) openPasswords(callee *types.Func, call *ast.CallExpr, open map[*types.Func][]passwordField) []passwordField {
	if callee.Pkg() == r.pkg.Types {
		return open[callee.Origin()]
	}
	g := r.f.gen
	if g == nil || callee.Pkg() == nil {
		return nil
	}
	key := callee.Pkg().Path() + "." + funcKey(callee)
	r.generateFor(callee, call, g.passwords[key] == nil)
	return g.passwords[key]
}

// generateFor generates in memory the package of callee, a component of
// another package, when call passes it a form, missing tells that no run
// generated what the caller needs of it, and the package is of the
// module: a package that does not generate leaves nothing open.
func (r *rewriter) generateFor(callee *types.Func, call *ast.CallExpr, missing bool) {
	g := r.f.gen
	passesForm := slices.ContainsFunc(call.Args, func(a ast.Expr) bool { return isNamed(r.pkg.Info.TypeOf(a), uiPath, "Form") })
	if dir := g.loader.Dir(callee.Pkg()); passesForm && missing && r.sameModule(callee.Pkg().Path(), dir) {
		_ = g.generated(dir)
	}
}

// passwordsRegistration returns the init of the file of r that registers
// byType, the paths of its password inputs by input type, each type as a
// nil pointer to it (inputName), and withholds the values of the forms of
// each input type that holds valuesWithheld.
func passwordsRegistration(r *rewriter, byType map[string][]string) string {
	var b strings.Builder
	var withheld []string
	for _, input := range slices.Sorted(maps.Keys(byType)) {
		paths := slices.Sorted(slices.Values(byType[input]))
		if i := slices.Index(paths, valuesWithheld); i >= 0 {
			paths, withheld = slices.Delete(paths, i, i+1), append(withheld, "(*"+r.inputName(input)+")(nil)")
		}
		if len(paths) > 0 {
			fmt.Fprintf(&b, "\t\t(*%s)(nil): {%s},\n", r.inputName(input), quoteAll(paths))
		}
	}
	out := ""
	if len(withheld) > 0 {
		out = "\n// init withholds the values of the forms whose templates in " + path.Base(r.f.templPath) + " write an input that may be a\n" +
			"// password's, whose name or type is not constant, from the page of a failed submission.\nfunc init() {\n\ttemplstackui.WithholdValues(" + strings.Join(withheld, ", ") + ")\n}\n"
	}
	if b.Len() == 0 {
		return out
	}
	return out + "\n// init registers the fields that the templates of " + path.Base(r.f.templPath) + " write as password inputs, by the type of their form's input,\n" +
		"// which every form of that input never gives back.\nfunc init() {\n\ttemplstackui.RegisterPasswords(map[any][]string{\n" + b.String() + "\t})\n}\n"
}

// inputName returns how the generated code of the file names the input type
// of key (typeKey): by its name in the file's package, else through an
// import of its package of the generated code's own (handleImport); "" for
// an unexported type of another package, which it cannot name.
func (r *rewriter) inputName(key string) string {
	i := strings.LastIndex(key, ".")
	pkg, name := key[:i], key[i+1:]
	switch {
	case pkg == r.pkgPath || pkg == "main": // a command's types are its own
		return name
	case !token.IsExported(name):
		return ""
	}
	return r.handleImport(pkg) + "." + name
}
