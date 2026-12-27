package templgen

import (
	"cmp"
	"go/ast"
	"go/types"
	"html"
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
// the file of r, with its declaration, and the call that led to it from up,
// nil for the one that writes the form; or a Go function of the package one
// of them calls, without a call. known holds, for all of them, what the
// expressions read so far come from (literaltypes.go), and cycle the
// parameters followed so far through components that render themselves
// (cycled).
type templateScope struct {
	r     *rewriter
	fn    *types.Func
	decl  *ast.FuncDecl
	call  *ast.CallExpr
	up    *templateScope
	known map[sourceOf]*sourceList
	cycle map[*types.Var]bool
}

// text returns the constant that x, an expression of the template, is: a
// constant, f.Name with constant parts, or a parameter given one. Without ok
// it is a guess, "" for none (source).
func (s *templateScope) text(x ast.Expr) (string, bool) {
	if x == nil {
		return "", false
	}
	if v, ok := s.constant(x); ok || v != "" {
		return v, ok
	}
	if v, ok := s.r.namePath(x); ok {
		args := ast.Unparen(x).(*ast.CallExpr).Args
		return v, s.everyBuild(args[0]) && s.everyBuild(args[2])
	}
	if up, arg := s.argument(x); up != nil {
		v, ok := up.text(arg)
		_, given := s.sources(x)
		return v, ok && given
	}
	return "", false
}

// targetName reports whether x, the path of a password input's f.Field, which
// text guesses at, is a constant of the build target, there or where the
// component is called: the reading of the calls withholds the form's values
// and has the note, which names the constant (targetPath).
func (s *templateScope) targetName(x ast.Expr) bool {
	if up, arg := s.argument(x); up != nil {
		_, given := s.sources(x)
		return given && up.targetName(arg)
	}
	_, msg := s.r.targetPart(x)
	return msg != ""
}

// texts returns the constants that x, an expression of the template, may be;
// false when it may be anything else.
func (s *templateScope) texts(x ast.Expr) ([]literalText, bool) {
	list, ok := s.sources(x)
	var values []literalText
	for _, src := range list {
		v := literalText{guess: src.guess}
		if src.x != nil {
			var constant bool
			v.text, constant = src.s.constant(src.x)
			ok, v.guess = ok && constant, v.guess || !constant
		}
		values = append(values, v)
	}
	return values, ok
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
				s.r.noteUnregistered(s.r.elementPlace(n), sel.X, path, fn)
			}
			return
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
					if unread := in.unread(); unread || in.target {
						add(s, n, valuesWithheld)
						if unread && named { // targetPath notes the other
							s.r.noteWithheld(s.r.elementPlace(n), sel.X, fn)
						}
					}
				}
			case *parser.TemplElementExpression:
				if owner, h := s.r.calledTemplate(n); h != nil {
					at := s.r.callAt(n.Expression)
					if called := funcOf(s.r.pkg.Info, at); called != nil && !s.within(called.Origin()) {
						walk(&templateScope{owner, called.Origin(), owner.declOf(called), at, s, s.known, nil}, h.Children)
					}
				}
			}
			forBodies(n, nil, func(nodes []parser.Node, _ parser.Node, _ bool) { walk(s, nodes) })
		}
	}
	walk(&templateScope{r: r, fn: fn, decl: r.declOf(fn), known: map[sourceOf]*sourceList{}}, el.node.Children)
	return fields
}

// literalNames reports whether a control named path sends a field of the
// form's input type t: a submission of any other name is refused. A type
// parameter's callers tell (passwordsAt).
func literalNames(t types.Type, path string) bool {
	return path == valuesWithheld || isTypeParam(t) || t != nil && pathFault(t, path, "Field") == ""
}

// value returns what x may be as the value of the attribute name: a type is
// followed (texts), a name must be written there, or be a guess at what a
// component that renders itself gives its own parameter (cycled).
func (s *templateScope) value(name string, x ast.Expr) ([]literalText, bool) {
	if strings.EqualFold(name, "type") {
		return s.texts(x)
	}
	v, ok := s.text(x)
	values := []literalText{{v, !ok}}
	for at, y := s, x; at != nil; at, y = at.argument(y) {
		for _, src := range at.cycled(y) {
			v, _ := src.s.text(src.x)
			values = append(values, literalText{v, true})
		}
	}
	return values, ok
}

// noteWithheld notes, once, that the input at place withholds the values of
// form, one of the component fn, and of every other form of its input type:
// what a visitor sees, why, and the ways out.
func (r *rewriter) noteWithheld(place Error, form ast.Expr, fn *types.Func) {
	f, t := types.ExprString(form), formInput(r.pkg.Info.TypeOf(form))
	of := "the input type " + typeName(t)
	if isTypeParam(t) {
		of = "the input types that the component " + fn.Name() + " is called with (its type parameter " + typeName(t) + ")"
	}
	place.Msg = "after a failed submission the browser shows the form's initial values, not what was typed, wherever it renders " + f + ".Values or " + f +
		".Field itself on the 422 page (the HTML the server sent, and a submission in place, still show what was typed): this <input> may be a password input, since generation cannot read its name or its type, so no form of " +
		of + ", " + f + " among them, sends its values with that page; write it with " + f +
		".Field(path) and a constant type, before any attributes that generation cannot read, or give it a constant name (or f.Name with constant parts) and a type that is a constant or that generation can follow to constants (docs/formfields.md, \"A password input written by hand\"); name a password's field in ui.Sensitive in any case"
	r.note(place)
}

// noteUnregistered notes, once, that the password input of the field path,
// or valuesWithheld, that a template writes by hand at place, or in a
// component called there, stays unregistered: the generated code cannot name
// the input type of form, one of the component fn, nil where the generator
// cannot tell it.
func (r *rewriter) noteUnregistered(place Error, form ast.Expr, path string, fn *types.Func) {
	what, typ, values := "an input that may be a password's", "its form's input type", "the form's values"
	if path != valuesWithheld {
		what = "the password input " + strconv.Quote(path)
	}
	if form != nil {
		values = types.ExprString(form) + ".Values"
		if t := formInput(r.pkg.Info.TypeOf(form)); t != nil {
			typ += ", " + typeName(t)
			if isTypeParam(t) {
				typ += ", a type parameter of the component " + fn.Name()
			}
		}
	}
	place.Msg = "after a failed submission the browser shows this field empty, not what was typed, wherever it renders " + values +
		" itself, if the 422 page holds the input as a password input, and may be sent what was typed if it does not (a closed block): " + what +
		", written by hand, cannot be registered, since the generated code cannot name " + typ +
		" (generic, declared in a function, or unexported in another package); name its field in ui.Sensitive"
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

// literalText is a constant an attribute may be, or a guess at one.
type literalText struct {
	text  string
	guess bool
}

// literalAttr is what the attributes of an <input> say of one of them, as
// far as HTML reads them, where the first of a name wins, in the order templ
// writes them: the constants it may be, that it may be one the generator
// cannot read, and that an attribute it could read, written whatever the
// data, settled it. One bound to a signal is unread whatever the tag writes
// first: the browser sets it later.
type literalAttr struct {
	values          []literalText
	unread, settled bool
}

// add adds the values an attribute may have, all of them with ok.
func (a *literalAttr) add(values []literalText, ok, conditional bool) {
	if a.settled {
		return
	}
	a.values, a.unread, a.settled = append(a.values, values...), a.unread || !ok, ok && !conditional
}

// literalInput is what the attributes of an <input> say of its type and
// name; target tells that f.Field gives a password input a name of the build
// target, read as this build has it (targetName).
type literalInput struct {
	typ, name literalAttr
	target    bool
}

// anything notes that a spread may write any attribute.
func (in *literalInput) anything() {
	in.typ.add(nil, false, true)
	in.name.add(nil, false, true)
}

// isPassword reports whether password is one of the types the input may
// have, guesses included unless read.
func (in *literalInput) isPassword(read bool) bool {
	return slices.ContainsFunc(in.typ.values, func(t literalText) bool {
		return strings.EqualFold(strings.TrimSpace(t.text), "password") && !(read && t.guess)
	})
}

// passwordNames returns the names, guesses included, of an input one of
// whose types is password, or a guess at it.
func (in *literalInput) passwordNames() []string {
	var names []string
	for _, name := range in.name.values {
		if name.text != "" && in.isPassword(false) {
			names = append(names, name.text)
		}
	}
	return names
}

// unread reports whether the input may be a password input that registering
// passwordNames does not cover: its name is not read whole, or its type is
// not and password none it read. One without a name sends nothing.
func (in *literalInput) unread() bool {
	named := in.name.unread || slices.ContainsFunc(in.name.values, func(name literalText) bool { return name.text != "" })
	return named && (in.typ.unread || in.isPassword(false)) && (in.name.unread || !in.isPassword(true))
}

// input reads the attributes of the <input> n of the template.
func (s *templateScope) input(n *parser.Element) *literalInput {
	in := &literalInput{}
	var read func(attrs []parser.Attribute, conditional bool)
	read = func(attrs []parser.Attribute, conditional bool) {
		for _, a := range attrs {
			var key parser.AttributeKey
			var values []literalText
			ok, maybe := true, conditional
			switch a := a.(type) {
			case *parser.ConstantAttribute:
				key, values = a.Key, []literalText{{text: html.UnescapeString(a.Value)}} // written as it is
			case *parser.BoolConstantAttribute:
				key = a.Key
			case *parser.BoolExpressionAttribute:
				key, maybe = a.Key, true
			case *parser.ExpressionAttribute:
				key = a.Key
				values, ok = s.value(a.Key.String(), s.r.goExprAt(a.Expression))
			case *parser.ConditionalAttribute:
				read(a.Then, true)
				read(a.Else, true)
			case *parser.SpreadAttributes:
				s.spread(in, s.r.goExprAt(a.Expression), conditional)
			}
			switch key := key.(type) {
			case parser.ConstantAttributeKey:
				if at := in.attr(key.Name); at != nil {
					at.add(values, ok, maybe)
				}
			case parser.ExpressionAttributeKey: // may be either
				in.anything()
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

// spread adds to in what the spread x may write of its type and name, from
// each of the expressions its attributes come from (sources): f.Field a
// name; Attr and Attrs those they name; any other of the framework's calls
// neither; a templ.Attributes written there, or a key added to one, its
// constant keys; anything else, attributes passed in among them, both.
func (s *templateScope) spread(in *literalInput, x ast.Expr, conditional bool) {
	list, ok := s.sources(x)
	if !ok {
		in.anything()
	}
	conditional = conditional || !ok || len(list) > 1
	for _, src := range list {
		switch {
		case src.key != nil:
			src.named(in, conditional)
		case src.x != nil: // nil: no map, which writes nothing
			src.spread(in, conditional)
		}
	}
}

// spread is templateScope.spread for one of its sources.
func (src source) spread(in *literalInput, conditional bool) {
	s, info := src.s, src.s.r.pkg.Info
	if lit, ok := src.x.(*ast.CompositeLit); ok {
		src.literal(in, lit, conditional)
		return
	}
	call, _ := src.x.(*ast.CallExpr)
	if call == nil {
		in.anything()
		return
	}
	fn := funcOf(info, call)
	switch {
	case fn == nil || fn.Pkg() == nil || !slices.Contains([]string{uiPath, rxPath, onPath}, fn.Pkg().Path()):
		in.anything()
	case fn.Name() == "Field" && fn.Pkg().Path() == uiPath:
		name, ok := s.text(call.Args[0])
		if s.r.fields[call].kind == "password" && (ok || name == "") {
			name, ok = "", true // registered as Field's, or a stop there (passwordsAt)
		} else if s.r.fields[call].kind == "password" && !in.name.settled && s.targetName(call.Args[0]) {
			in.name.add([]literalText{{name, true}}, true, conditional)
			in.target = true
			return
		}
		in.name.add([]literalText{{name, !ok}}, ok, conditional)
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
			s.bound(in, call.Args[i])
		}
	}
}

// literal is spread for the composite literal lit: a map's keys, in the
// order templ writes them, sorted; those of any other type are guesses.
func (src source) literal(in *literalInput, lit *ast.CompositeLit, conditional bool) {
	var entries []source
	if !isAttributeMap(src.s.r.pkg.Info.TypeOf(lit)) {
		in.anything()
		src.guess = true
	}
	for _, e := range lit.Elts {
		if e, ok := e.(*ast.KeyValueExpr); ok {
			entries = append(entries, source{src.s, e.Key, e.Value, src.guess})
			_, ok := src.s.text(e.Key)
			conditional = conditional || !ok // it may stand before any other
		}
	}
	slices.SortFunc(entries, func(a, b source) int {
		x, _ := a.s.text(a.key)
		y, _ := b.s.text(b.key)
		return cmp.Compare(x, y)
	})
	for _, e := range entries {
		e.named(in, conditional || src.guess)
	}
}

// named adds to in the attribute src.key of a map that is spread.
func (src source) named(in *literalInput, conditional bool) {
	name, ok := src.s.text(src.key)
	if !ok {
		in.anything()
	}
	at := in.attr(name)
	if at == nil {
		return
	}
	values, all := src.s.value(name, src.x)
	for i := range values {
		values[i].guess = values[i].guess || src.guess || !ok
	}
	at.add(values, all, conditional || !ok)
}

// bound notes the attribute whose name is the expression key, which a signal
// decides: the browser sets it later, whatever the tag writes first.
func (s *templateScope) bound(in *literalInput, key ast.Expr) {
	name, ok := s.text(key)
	if !ok {
		in.typ.unread, in.name.unread = true, true
	}
	if at := in.attr(name); at != nil {
		at.unread = true
	}
}
