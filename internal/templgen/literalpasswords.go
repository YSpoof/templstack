package templgen

import (
	"cmp"
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// Password inputs written by hand, <input type="password" name="Pin">
// inside the element that spreads f.Attrs(): the generator registers their
// constant names as it does those of f.Field (passwords.go), so the server
// knows such a field before any render. An input whose name or type it
// cannot read may be a password's too: the forms of that input type then
// send none of their values with the page of a failed submission
// (templstackui.WithholdValues), and the run has a note for it
// (WithheldValues). It reads the form's own content, the children it gives
// to components, and the components of the package it calls, whose
// parameters it follows to the call; what a component of another package or
// raw HTML writes, and an input of a form whose input type the generated
// code cannot name, which has a note, the server finds in the page it
// rendered (render.Context.WithholdPasswords).

// valuesWithheld stands among the paths of an input type for an input the
// generator cannot read: no field path holds a *.
const valuesWithheld = "*"

// WithheldValues returns the notes of the packages generated so far about
// password inputs written by hand: at an <input> that makes the values of
// every form of its input type stay on the server, and at one, or a call of
// a component that writes one, of an input type the generated code cannot
// name (noteUnregistered).
func (g *Generator) WithheldValues() ErrorList {
	var notes ErrorList
	for _, list := range g.withheld {
		notes = append(notes, list...)
	}
	slices.SortFunc(notes, func(a, b Error) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
	})
	return notes
}

// templateScope is a template literalPasswords reads: the component fn of
// the file of r, and the call that led to it from up, nil for the one that
// writes the form.
type templateScope struct {
	r    *rewriter
	fn   *types.Func
	call *ast.CallExpr
	up   *templateScope
}

// text returns the constant that x, an expression of the template, is: a
// constant, f.Name with constant parts, or a parameter given one.
func (s *templateScope) text(x ast.Expr) (string, bool) {
	if x == nil {
		return "", false
	}
	if v, ok := s.r.constString(x); ok {
		return v, true
	}
	if v, ok := s.r.namePath(x); ok {
		return v, true
	}
	i := paramIndex(s.r.pkg.Info, s.fn, x)
	if i < 0 || s.up == nil || !passedAt(s.call, i) {
		return "", false
	}
	return s.up.text(s.call.Args[i])
}

// within reports whether the scope stands in a call of fn.
func (s *templateScope) within(fn *types.Func) bool {
	return s != nil && (s.fn == fn || s.up.within(fn))
}

// literalPasswords returns the password inputs written by hand in the form
// whose attributes call, f.Attrs() in the component fn, spreads.
func (r *rewriter) literalPasswords(call *ast.CallExpr, fn *types.Func) []passwordField {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Attrs" || !isNamed(r.pkg.Info.TypeOf(sel.X), uiPath, "Form") {
		return nil
	}
	el := r.spread(call)
	if el == nil || el.node == nil {
		return nil
	}
	input, form, ok := r.passwordInput(fn, sel.X)
	named := ok && (form >= 0 || r.inputName(input) != "")
	var fields []passwordField
	add := func(s *templateScope, n *parser.Element, path string) {
		if !named {
			if literalNames(formInput(r.pkg.Info.TypeOf(sel.X)), path) {
				s.r.noteUnregistered(s.r.elementPlace(n), sel.X, path)
			}
			return
		}
		if path == valuesWithheld {
			s.r.noteWithheld(s.r.elementPlace(n), types.ExprString(sel.X))
		}
		p := passwordField{input: input, form: form, path: path, param: -1, literal: true}
		if t := formInput(r.pkg.Info.TypeOf(sel.X)); !slices.Contains(fields, p) && literalNames(t, path) {
			fields = append(fields, p)
		}
	}
	var walk func(s *templateScope, nodes []parser.Node)
	walk = func(s *templateScope, nodes []parser.Node) {
		for _, n := range nodes {
			switch n := n.(type) {
			case *parser.Element:
				if strings.EqualFold(n.Name, "input") {
					in := s.input(n)
					for _, name := range in.passwordNames() {
						add(s, n, name)
					}
					if in.unread() {
						add(s, n, valuesWithheld)
					}
				}
			case *parser.TemplElementExpression:
				if owner, h := s.r.calledTemplate(n); h != nil {
					at := s.r.callAt(n.Expression)
					if called := funcOf(s.r.pkg.Info, at); called != nil && !s.within(called.Origin()) {
						walk(&templateScope{owner, called.Origin(), at, s}, h.Children)
					}
				}
			}
			forBodies(n, nil, func(nodes []parser.Node, _ parser.Node, _ bool) { walk(s, nodes) })
		}
	}
	walk(&templateScope{r: r, fn: fn}, el.node.Children)
	return fields
}

// literalNames reports whether a control named path sends a field of the
// form's input type t: a submission of any other name is refused. A type
// parameter's callers tell (passwordsAt).
func literalNames(t types.Type, path string) bool {
	_, generic := types.Unalias(t).(*types.TypeParam)
	return path == valuesWithheld || generic || t != nil && pathFault(t, path, "Field") == ""
}

// noteWithheld notes, once, that the input at place withholds the values of
// the form written form, and of every other of its input type.
func (r *rewriter) noteWithheld(place Error, form string) {
	place.Msg = "the name or the type of this <input> is not constant, and it may be a password input: every form of this input type, " + form +
		" among them, keeps its values from the browser on the page of a failed submission, where the initial ones are rendered again: write it with " + form +
		".Field(path), or give it a constant name and type (a name may be f.Name with constant parts); name a password's field in ui.Sensitive in any case"
	r.note(place)
}

// noteUnregistered notes, once, that the password input of the field path,
// or valuesWithheld, that a template writes by hand at place, or in a
// component called there, stays unregistered: the generated code cannot name
// the input type of form, nil where the generator cannot tell it.
func (r *rewriter) noteUnregistered(place Error, form ast.Expr, path string) {
	what, typ := "an input that may be a password's", "its form's input type"
	if path != valuesWithheld {
		what = "the password input " + strconv.Quote(path)
	}
	if form != nil {
		if t := formInput(r.pkg.Info.TypeOf(form)); t != nil {
			typ += ", " + typeName(t) + ","
		}
	}
	place.Msg = what + ", written by hand, cannot be registered: the generated code cannot name " + typ +
		" (generic, declared in a function, or unexported in another package); a page that renders the input keeps what was typed in it from the browser, a page that does not (a closed block) may not: name its field in ui.Sensitive"
	r.note(place)
}

// note adds note, about a password input, to those of the file, once.
func (r *rewriter) note(note Error) {
	if !slices.Contains(r.withheld, note) {
		r.withheld = append(r.withheld, note)
	}
}

// elementPlace returns the place of the element n of the file.
func (r *rewriter) elementPlace(n *parser.Element) Error {
	return Error{File: r.f.templPath, Line: int(n.NameRange.From.Line) + 1, Column: int(n.NameRange.From.Col)}
}

// literalAttr is what the attributes of an <input> say of one of them, as
// far as HTML reads them, where the first of a name wins: the constants it
// may be, that it may be one the generator cannot read, and that an
// attribute written whatever the data settled it.
type literalAttr struct {
	values          []string
	unread, settled bool
}

func (a *literalAttr) add(value string, ok, conditional bool) {
	switch {
	case a.settled:
		return
	case ok:
		a.values = append(a.values, value)
	default:
		a.unread = true
	}
	a.settled = !conditional
}

// literalInput is what the attributes of an <input> say of its type and
// name; field tells that f.Field gives the name.
type literalInput struct {
	typ, name literalAttr
	field     bool
}

// mayBePassword reports whether the input's type may be password.
func (in *literalInput) mayBePassword() bool {
	return in.typ.unread || slices.ContainsFunc(in.typ.values, func(t string) bool { return strings.EqualFold(t, "password") })
}

// passwordNames returns the constant names of an input whose type, a
// constant, may be password; none for one of f.Field, which formControl
// judged.
func (in *literalInput) passwordNames() []string {
	if in.field || in.typ.unread || !in.mayBePassword() {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(in.name.values), func(name string) bool { return name == "" })
}

// unread reports whether the input may be a password input whose name or
// type the generator cannot read. One without a name sends nothing.
func (in *literalInput) unread() bool {
	named := in.name.unread || slices.ContainsFunc(in.name.values, func(name string) bool { return name != "" })
	return named && in.mayBePassword() && (in.typ.unread || in.name.unread && !in.field)
}

// input reads the attributes of the <input> n of the template.
func (s *templateScope) input(n *parser.Element) *literalInput {
	in := &literalInput{}
	var read func(attrs []parser.Attribute, conditional bool)
	read = func(attrs []parser.Attribute, conditional bool) {
		for _, a := range attrs {
			var key parser.AttributeKey
			var value string
			ok, maybe := true, conditional
			switch a := a.(type) {
			case *parser.ConstantAttribute:
				key, value = a.Key, a.Value
			case *parser.BoolConstantAttribute:
				key = a.Key
			case *parser.BoolExpressionAttribute:
				key, maybe = a.Key, true
			case *parser.ExpressionAttribute:
				key = a.Key
				value, ok = s.text(s.r.goExprAt(a.Expression))
			case *parser.ConditionalAttribute:
				read(a.Then, true)
				read(a.Else, true)
			case *parser.SpreadAttributes:
				s.spread(in, s.r.goExprAt(a.Expression), conditional)
			}
			switch key := key.(type) {
			case parser.ConstantAttributeKey:
				if at := in.attr(key.Name); at != nil {
					at.add(value, ok, maybe)
				}
			case parser.ExpressionAttributeKey: // may be either
				in.typ.add("", false, true)
				in.name.add("", false, true)
			}
		}
	}
	read(n.Attributes, false)
	return in
}

// attr returns what in says of the attribute name, nil for one it does not
// read.
func (in *literalInput) attr(name string) *literalAttr {
	switch strings.ToLower(name) {
	case "type":
		return &in.typ
	case "name":
		return &in.name
	}
	return nil
}

// spread adds to in what the spread x may write of its type and name:
// f.Field a name; Attr and Attrs those they name; any other of the
// framework's calls neither; a templ.Attributes written there its constant
// keys; anything else, attributes passed in among them, both.
func (s *templateScope) spread(in *literalInput, x ast.Expr, conditional bool) {
	if lit, ok := ast.Unparen(x).(*ast.CompositeLit); ok {
		for _, e := range lit.Elts {
			if e, ok := e.(*ast.KeyValueExpr); ok {
				s.named(in, e.Key, e.Value)
			}
		}
		return
	}
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil {
		in.typ.add("", false, true)
		in.name.add("", false, true)
		return
	}
	info := s.r.pkg.Info
	fn := funcOf(info, call)
	switch {
	case fn == nil || fn.Pkg() == nil || !slices.Contains([]string{uiPath, rxPath, onPath}, fn.Pkg().Path()):
		in.typ.add("", false, true)
		in.name.add("", false, true)
	case fn.Name() == "Field" && fn.Pkg().Path() == uiPath:
		name, ok := s.text(call.Args[0])
		in.name.add(name, ok, conditional)
		in.field = true
	case rxCall(info, call) == "Join":
		for i, a := range call.Args {
			if !passedAt(call, i) {
				a = nil // a list passed whole
			}
			s.spread(in, a, conditional)
		}
	case fn.Name() == "Attr" || fn.Name() == "Attrs":
		step := 2
		if fn.Name() == "Attr" {
			step = max(len(call.Args), 1) // the one name; none for a ref's
		}
		for i := 0; i < len(call.Args); i += step {
			s.named(in, call.Args[i], nil)
		}
	}
}

// named adds to in an attribute whose name is the expression key, written by
// a spread, whose value the generator reads only to tell that a type is
// another than password.
func (s *templateScope) named(in *literalInput, key, value ast.Expr) {
	name, ok := s.text(key)
	if !ok {
		in.typ.add("", false, true)
		in.name.add("", false, true)
		return
	}
	if at := in.attr(name); at != nil {
		v, constant := s.text(value)
		at.add(v, constant && at == &in.typ && !strings.EqualFold(v, "password"), true)
	}
}
