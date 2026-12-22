package templgen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"html"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// The builder of a block's function (blockcheck.go), a port of templ's
// generator (generator.go of templ v0.3.1118) to JavaScript that appends to
// a string: the same walk over the same tree, the same white space rule
// (spaceBetween), the same escaping. The function is
//
//	(c0, c1, ...) => (b) => { let o = ""; ...; return o; }
//
// where c0... are the block's captures from outside it and b the render
// context of browser/blockRender.js. Each Go expression is translated alone
// and applied in place to its captures: a variable declared in the block
// is a JavaScript local v_NAME, any other a capture.

// blockBuilder builds the function of one block or of one page's view
// (pageview.go), or of one component that either calls.
type blockBuilder struct {
	r          *rewriter
	c          *candidate
	start, end token.Pos // the block's statement in the generated Go
	out        strings.Builder
	pending    strings.Builder // constant text not written yet
	depth      int
	locals     map[types.Object]string
	used       map[string]bool
	captures   []blockCapture
	byKey      map[captureKey]int
	stop       *blockStop
	products   []edit
	warns      ErrorList
	// state tells that state may run in the function (holdsState):
	// branches, loops, rows and call sites name their slots
	// (browser/blockRender.js blockState); scopes counts the names given
	// (scope).
	state  bool
	scopes int
	// loops counts the for loops around the node being written, inner the
	// builder functions of children or of a fallback (writeWith), whose
	// markup is a string of their own.
	loops, inner int
	// component is the name of the component being built, "" for a block
	// or a view; form is then its form (componentform.go), and cycle tells
	// that its stop is a call of a component being built. built are the
	// forms a block or a view copied, by qualified name, and called every
	// component it calls, by qualified name.
	component string
	form      *componentForm
	cycle     bool
	built     *map[string]*builtComponent
	called    map[string]bool
	// page builds a page's view (pageview.go), or a component it calls;
	// notes are then the resource reads the view evaluates itself, whose
	// whole result reaches the browser on a navigation it renders, and
	// which -explain lists (Verdict.Notes).
	page  bool
	notes *[]string
	// all collects every stop instead of stopping at the first, in the
	// mode that lists them all (pagestops.go).
	all *stopSet
	// uses are the tables of other packages that the forms a block or a
	// view copied refer to, forms the components of other packages whose
	// forms it copied, and reads the fields of named structs those forms
	// read (useForm).
	uses, forms map[string]bool
	reads       []string
	// inHead tells that the nodes being written are children of ui.Head
	// (blockhead.go).
	inHead bool
	// readForms are the forms it renders that read a resource as a handle
	// of their package, by name, with the first such handle and the place
	// of the first call (formhandles.go); lifted are, for a page's view,
	// the reads of components its reads list (componentreads.go).
	readForms map[string]formRead
	lifted    []unreadRead
	// carried are the attributes locals and parameters that may hold a
	// handler or a trigger, by the loop depth they were made at
	// (blockattrargs.go).
	carried map[types.Object]int
	// lazy counts the places around the node being written that the page
	// evaluates not exactly once (inlinesignal.go).
	lazy int
}

// builtComponent is the function of a component a block calls.
type builtComponent struct {
	order  int
	source string
}

func (r *rewriter) newBlockBuilder(stmt ast.Stmt, c *candidate) *blockBuilder {
	built := map[string]*builtComponent{}
	return &blockBuilder{r: r, c: c, start: stmt.Pos(), end: stmt.End(), locals: map[types.Object]string{}, used: map[string]bool{},
		byKey: map[captureKey]int{}, built: &built, called: map[string]bool{}}
}

// placeholder stands for the reference of component name in built code,
// until the block is added to the table.
func placeholder(name string) string { return "\x00" + name + "\x00" }

// finish adds the block's function and the functions of the components it
// calls to the table, and returns the block's reference and the Go
// expressions of its captures.
func (bb *blockBuilder) finish() (string, []string) {
	r := bb.r
	names := bb.builtNames()
	refs := map[string]string{}
	for i, name := range names {
		ref := r.key + "." + strconv.Itoa(len(r.table)+i)
		refs[placeholder(name)] = transpile.Quote(ref)
		r.components[name] = ref
	}
	for _, name := range names {
		r.add(transpile.JS{Source: resolve((*bb.built)[name].source, refs)})
	}
	source, exprs, types := bb.function(refs)
	ref := r.add(transpile.JS{Source: source, Types: types})
	if len(bb.uses) > 0 {
		r.uses[len(r.table)-1] = slices.Sorted(maps.Keys(bb.uses))
		maps.Copy(r.fileUses, bb.uses)
	}
	maps.Copy(r.fileUses, bb.forms)
	return ref, exprs
}

// builtNames returns the components the builder built, in the order built.
func (bb *blockBuilder) builtNames() []string {
	names := make([]string, len(*bb.built))
	for name, c := range *bb.built {
		names[c.order] = name
	}
	return names
}

// resolve returns s with each placeholder of refs replaced by its
// JavaScript.
func resolve(s string, refs map[string]string) string {
	for p, ref := range refs {
		s = strings.ReplaceAll(s, p, ref)
	}
	return s
}

// function returns the builder's function, with the placeholders of refs
// resolved, and the Go expressions and type descriptors of its captures.
func (bb *blockBuilder) function(refs map[string]string) (source string, exprs, types []string) {
	params := make([]string, len(bb.captures))
	exprs = make([]string, len(bb.captures))
	types = make([]string, len(bb.captures))
	for i, c := range bb.captures {
		params[i], exprs[i], types[i] = "c"+strconv.Itoa(i), c.expr, c.typ
	}
	bb.flush()
	return "(" + strings.Join(params, ", ") + ") => (b) => {\nlet o = \"\";\n" + resolve(bb.out.String(), refs) + "return o;\n}", exprs, types
}

// fail stops the block at at, a position in the template, with what; only
// the first stop counts, unless the builder collects them all.
func (bb *blockBuilder) fail(at parser.Position, what string) {
	switch {
	case bb.all != nil:
		bb.all.add(Stop{Text: what}, bb.r.place(at))
	case bb.stop == nil:
		bb.stop = &blockStop{what, bb.r.place(at)}
	}
}

// failGo is fail at pos, a position in the generated Go.
func (bb *blockBuilder) failGo(pos token.Pos, what string) { bb.failAs(pos, what, "") }

// failAs is failGo with the stop's class when the builder collects every
// stop; "" classes it by its text.
func (bb *blockBuilder) failAs(pos token.Pos, what, class string) {
	switch {
	case bb.all != nil:
		bb.all.add(Stop{Class: class, Text: what}, bb.r.where(pos))
	case bb.stop == nil:
		bb.stop = &blockStop{what, bb.r.where(pos)}
	}
}

// failCall is fail for a call of obj, a component of another file or
// package, which the builder that collects every stop follows.
func (bb *blockBuilder) failCall(at parser.Position, what string, obj types.Object) {
	if bb.all != nil {
		bb.all.callStop(at, what, obj)
		return
	}
	bb.fail(at, what)
}

// line writes one line of JavaScript, after the constant text before it.
func (bb *blockBuilder) line(code string) {
	bb.flush()
	bb.out.WriteString(strings.Repeat("  ", bb.depth) + code + "\n")
}

// flush writes the constant text not written yet, as one string.
func (bb *blockBuilder) flush() {
	if bb.pending.Len() > 0 {
		text := bb.pending.String()
		bb.pending.Reset()
		bb.line("o += " + transpile.Quote(text) + ";")
	}
}

// write writes JavaScript that appends the text of value, a JavaScript
// string expression.
func (bb *blockBuilder) write(value string) { bb.line("o += " + value + ";") }

// literal writes constant text.
func (bb *blockBuilder) literal(text string) { bb.pending.WriteString(text) }

// local declares a JavaScript constant for obj, a variable declared in the
// block, and returns its name.
func (bb *blockBuilder) local(obj types.Object) string {
	base := "v_" + obj.Name()
	if strings.ContainsFunc(obj.Name(), func(r rune) bool { return r >= 0x80 }) {
		base = "v_"
	}
	name := base
	for i := 2; bb.used[name]; i++ {
		name = base + "_" + strconv.Itoa(i)
	}
	bb.used[name] = true
	bb.locals[obj] = name
	return name
}

// expr finds the Go expression templ wrote for e.
func (bb *blockBuilder) expr(e parser.Expression) ast.Expr {
	x := bb.r.goExprAt(e)
	if x == nil {
		bb.fail(e.Range.From, "has an expression the generator cannot find in templ's code")
	}
	return x
}

// goExprAt returns the Go expression templ copied from e, found through the
// template position of each expression of the generated Go: the source
// map's other direction is ambiguous on a line where the implicit pass
// wrapped an expression, whose indentation maps over the line (wrap).
func (r *rewriter) goExprAt(e parser.Expression) ast.Expr {
	start, end, ok := tokenSpan(e.Value)
	if !ok {
		return nil
	}
	for _, x := range r.exprsAt(e) {
		if int(x.End()-x.Pos()) == end-start {
			return x
		}
	}
	return nil
}

// callAt returns the call templ copied from e (goExprAt), or nil when e is
// no call.
func (r *rewriter) callAt(e parser.Expression) *ast.CallExpr {
	call, _ := ast.Unparen(r.goExprAt(e)).(*ast.CallExpr)
	return call
}

// exprsAt returns the expressions of the generated Go that start where the
// code of e does (goExprAt).
func (r *rewriter) exprsAt(e parser.Expression) []ast.Expr {
	start, _, ok := tokenSpan(e.Value)
	if !ok {
		return nil
	}
	if r.exprs == nil {
		r.exprs = map[position][]ast.Expr{}
		ast.Inspect(r.ast, func(n ast.Node) bool {
			if x, ok := n.(ast.Expr); ok {
				at := r.source(x.Pos())
				r.exprs[at] = append(r.exprs[at], x)
			}
			return true
		})
	}
	at := position{e.Range.From.Line, e.Range.From.Col + uint32(start)}
	if before := e.Value[:start]; strings.Contains(before, "\n") {
		at = position{at.line + uint32(strings.Count(before, "\n")), uint32(len(before) - strings.LastIndex(before, "\n") - 1)}
	}
	return r.exprs[at]
}

// js translates expr and returns the JavaScript of its value in the block's
// function. plain marks an expression templ evaluates itself, whose
// floating-point products are then protected against fusion in the Go too
// (value.go wrapped); a marker's arguments are protected by the rewrite.
func (bb *blockBuilder) js(expr ast.Expr, plain bool) (string, transpile.JS) {
	js, ok := bb.translate(expr)
	if !ok {
		return "", js
	}
	if plain && !bb.protect(js, expr.Pos()) {
		return "", js
	}
	return bb.apply(js, expr.Pos()), js
}

// protect protects the floating-point products of js, translated at pos,
// against fusion in the generated Go (value.go wrapped), or stops the
// builder and returns false.
func (bb *blockBuilder) protect(js transpile.JS, pos token.Pos) bool {
	if bb.pageProduct(js, pos) {
		return false
	}
	edits, ok := bb.r.productEdits(js)
	if !ok {
		bb.failGo(pos, "multiplies floating-point values of a type the generated Go cannot name")
	}
	bb.products = append(bb.products, edits...)
	return true
}

// translate translates expr, or stops the block with the translator's
// message.
func (bb *blockBuilder) translate(expr ast.Expr) (transpile.JS, bool) {
	if expr == nil || bb.stop != nil || bb.typeParamStop(expr) {
		return transpile.JS{}, false
	}
	hoisted, ok := bb.hoistSignals(expr)
	if !ok {
		return transpile.JS{}, false
	}
	js, err := bb.localTranslation(func(options ...transpile.Option) (transpile.JS, error) {
		return transpile.Expr(bb.r.pkg.Fset, bb.r.pkg.Info, bb.r.pkg.Files, expr, append(options, hoisted)...)
	}, expr.Pos())
	if err != nil {
		bb.translationStop(err, expr, exprStop+"%s")
		return js, false
	}
	return js, true
}

// nodes writes a list of nodes as templ's writeNodes does: all drops every
// white space node (the children of an element or a component), else only
// the leading and trailing ones (a body of if, for or switch); after is the
// node templ writes after the list.
func (bb *blockBuilder) nodes(list []parser.Node, after parser.Node, all bool) {
	if all {
		list = stripAll(list)
	} else {
		list = stripEnds(list)
	}
	for i, n := range list {
		next := after
		if i+1 < len(list) {
			next = list[i+1]
		}
		bb.node(n, next)
		if spaceBetween(n, next) {
			bb.literal(" ")
		}
	}
}

func stripAll(list []parser.Node) []parser.Node {
	var out []parser.Node
	for _, n := range list {
		if !isWhitespace(n) {
			out = append(out, n)
		}
	}
	return out
}

func stripEnds(list []parser.Node) []parser.Node {
	for len(list) > 0 && isWhitespace(list[0]) {
		list = list[1:]
	}
	for len(list) > 0 && isWhitespace(list[len(list)-1]) {
		list = list[:len(list)-1]
	}
	return list
}

// node writes one node.
func (bb *blockBuilder) node(n, next parser.Node) {
	if bb.stop != nil {
		return
	}
	if bb.all != nil {
		defer func() {
			if p := recover(); p != nil {
				bb.all.add(Stop{Class: "skipped", Text: fmt.Sprintf(stopDefect, p)}, bb.r.place(bb.c.at))
			}
		}()
	}
	if bb.inHead && bb.headNode(n) || bb.boundNode(n) {
		return
	}
	switch n := n.(type) {
	case *parser.Text:
		bb.allow("text")
		bb.literal(n.Value)
	case *parser.Whitespace:
		bb.allow("text")
		if n.Value != "" {
			bb.literal(" ")
		}
	case *parser.GoComment:
		bb.allow("text")
	case *parser.HTMLComment:
		bb.allow("text")
		bb.literal("<!--" + n.Contents + "-->")
	case *parser.Element:
		bb.element(n)
	case *parser.StringExpression:
		bb.allow("textExpr")
		if strings.TrimSpace(n.Expression.Value) == "" {
			return
		}
		expr := bb.expr(n.Expression)
		value, _ := bb.js(expr, true)
		if text := bb.text(n.Expression, expr, value); text != "" {
			bb.write("b.esc(" + text + ")")
		}
	case *parser.IfExpression, *parser.ForExpression, *parser.SwitchExpression:
		bb.varyAround(n.(parser.CompositeNode), func() {
			if bb.page && bb.r.f.candidates[n] != nil {
				bb.pageBlock(n, next)
				return
			}
			bb.structure(n, next)
		})
	case *parser.GoCode:
		bb.declaration(n)
	case *parser.TemplElementExpression:
		bb.call(n)
	case *parser.CallTemplateExpression:
		bb.fail(n.Range.From, stopComponent)
	case *parser.ChildrenExpression:
		bb.childrenExpr(n)
	case *parser.ScriptElement:
		bb.fail(n.Range.From, stopScript)
	case *parser.RawElement:
		bb.fail(n.Range.From, fmt.Sprintf(stopRaw, n.Name))
	case *parser.Fallthrough:
		bb.fail(n.Range.From, stopFallthrough)
	case *parser.DocType:
		bb.fail(n.Range.From, stopDocType)
	default:
		bb.fail(bb.c.at, fmt.Sprintf("has a %T", n))
	}
}

// text returns the JavaScript of the text fmt.Sprint writes for value, the
// translation of expr, written in the template as e; it stops the block for
// a type without such a text, or whose text a method of its own writes
// (String, Error, Format).
func (bb *blockBuilder) text(e parser.Expression, expr ast.Expr, value string) string {
	if bb.stop != nil {
		return ""
	}
	t := bb.r.pkg.Info.TypeOf(expr)
	basic, ok := types.Unalias(t).Underlying().(*types.Basic)
	switch {
	case !ok || types.Implements(t, stringer) || types.Implements(t, errorType) || formats(t):
	case basic.Info()&types.IsString != 0:
		return value
	case basic.Kind() == types.Int || basic.Kind() == types.UntypedInt || basic.Info()&types.IsBoolean != 0:
		return "String(" + value + ")"
	case basic.Kind() == types.Float64 || basic.Kind() == types.UntypedFloat:
		return "b.float(" + value + ")"
	}
	bb.fail(e.Range.From, textStop(strings.TrimSpace(e.Value), t))
	return ""
}

// element writes an element as templ's writeElement does.
func (bb *blockBuilder) element(n *parser.Element) {
	// templ's parser takes only <script> and <style> in lower case as raw
	// elements; the browser takes any case.
	switch {
	case strings.EqualFold(n.Name, "script"):
		bb.fail(n.Range.From, stopScript)
		return
	case strings.EqualFold(n.Name, "style"):
		bb.fail(n.Range.From, fmt.Sprintf(stopRaw, "style"))
		return
	}
	bb.allow("element")
	bb.literal("<" + html.EscapeString(n.Name))
	bb.attributes(n.Name, n.Attributes)
	bb.literal(">")
	if n.IsVoidElement() && len(n.Children) == 0 {
		return
	}
	if raw := strings.ToLower(n.Name); raw == "textarea" || raw == "title" {
		for _, c := range n.Children {
			if _, ok := c.(*parser.TemplElementExpression); ok {
				bb.fail(n.Range.From, fmt.Sprintf(stopRawText, raw))
			}
		}
	}
	bb.nodes(n.Children, nil, true)
	bb.literal("</" + html.EscapeString(n.Name) + ">")
}

// structure writes an if, a for or a switch.
func (bb *blockBuilder) structure(n, next parser.Node) {
	stmt := bb.statementOf(n)
	if stmt == nil {
		return
	}
	switch n := n.(type) {
	case *parser.IfExpression:
		bb.ifStatement(n, stmt.(*ast.IfStmt), next)
	case *parser.ForExpression:
		bb.forStatement(n, stmt, next)
	case *parser.SwitchExpression:
		bb.switchStatement(n, stmt, next)
	}
}

// statementOf returns templ's statement of n in the generated Go.
func (bb *blockBuilder) statementOf(n parser.Node) ast.Stmt {
	if bb.page {
		return bb.pageStatement(n)
	}
	stmt := bb.r.blockStatement(n, bb.c)
	if stmt == nil {
		bb.fail(bb.c.at, "has a structure the generator cannot find in templ's code")
	}
	return stmt
}

// scope returns the name of the next statement or call site of the
// builder's function that opens a scope of state: kind and an ordinal no
// other in the function has, so that siblings never share a slot, and the
// same in every render (browser/blockRender.js blockState).
func (bb *blockBuilder) scope(kind string) string {
	bb.scopes++
	return kind + strconv.Itoa(bb.scopes-1)
}

// enter opens the scope name, when state may run in the function.
func (bb *blockBuilder) enter(name string) {
	if bb.state {
		bb.line("b.enter(" + transpile.Quote(name) + ");")
	}
}

// leave closes the scope enter opened.
func (bb *blockBuilder) leave() {
	if bb.state {
		bb.line("b.leave();")
	}
}

// scoped writes what write writes inside the scope name (enter).
func (bb *blockBuilder) scoped(name string, write func()) {
	bb.enter(name)
	write()
	bb.leave()
}

// body writes a body of branch i of the if or switch named at.
func (bb *blockBuilder) body(nodes []parser.Node, next parser.Node, at string, branch int) {
	bb.depth++
	bb.lazily(func() { bb.scoped(at+"b"+strconv.Itoa(branch), func() { bb.nodes(nodes, next, false) }) })
	bb.depth--
}

func (bb *blockBuilder) ifStatement(n *parser.IfExpression, stmt *ast.IfStmt, next parser.Node) {
	bb.allow("if")
	conds := []parser.Expression{n.Expression}
	bodies := [][]parser.Node{n.Then}
	for _, e := range n.ElseIfs {
		conds = append(conds, e.Expression)
		bodies = append(bodies, e.Then)
	}
	// An initializer opens a JavaScript block around the rest of the
	// chain, where its locals live, as Go scopes them.
	at, first, opened := bb.scope("i"), true, 0
	for i := range conds {
		if i == 1 { // an else if runs only when the conditions before it are false
			bb.lazy++
			defer func() { bb.lazy-- }()
		}
		if stmt == nil {
			bb.fail(conds[i].Range.From, "has an else if the generator cannot find in templ's code")
			return
		}
		if stmt.Init != nil {
			if first {
				bb.line("{")
			} else {
				bb.line("} else {")
			}
			bb.depth++
			opened++
			if !bb.initializer(stmt.Init) {
				return
			}
			first = true
		}
		cond, _ := bb.js(stmt.Cond, true)
		keyword := "} else if ("
		if first {
			keyword = "if ("
		}
		first = false
		bb.line(keyword + cond + ") {")
		bb.body(bodies[i], next, at, i)
		stmt, _ = stmt.Else.(*ast.IfStmt)
	}
	if len(n.Else) > 0 {
		bb.line("} else {")
		bb.body(n.Else, next, at, len(conds))
	}
	bb.line("}")
	for ; opened > 0; opened-- {
		bb.depth--
		bb.line("}")
	}
}

func (bb *blockBuilder) switchStatement(n *parser.SwitchExpression, stmt ast.Stmt, next parser.Node) {
	s, ok := stmt.(*ast.SwitchStmt)
	if !ok {
		bb.fail(n.Expression.Range.From, stopTypeSwitch)
		return
	}
	bb.allow("switch")
	bb.line("{")
	bb.depth++
	if s.Init != nil && !bb.initializer(s.Init) {
		return
	}
	// A tagless switch compares true with each case, as Go does.
	tag, typ := "true", types.Type(types.Typ[types.Bool])
	if s.Tag != nil {
		tag, _ = bb.js(s.Tag, true)
		typ = bb.r.pkg.Info.TypeOf(s.Tag)
	}
	t := "t" + strconv.Itoa(bb.depth)
	bb.line("const " + t + " = " + tag + ";")
	clauses := s.Body.List
	if len(clauses) != len(n.Cases) {
		bb.fail(n.Expression.Range.From, "has cases the generator cannot find in templ's code")
		return
	}
	at, def, first := bb.scope("s"), -1, true
	bb.lazy++ // a case's values run only until one matches
	defer func() { bb.lazy-- }()
	for i, c := range clauses {
		cc := c.(*ast.CaseClause)
		if cc.List == nil {
			def = i
			continue
		}
		var tests []string
		for _, e := range cc.List {
			v := "null" // case nil of an optional tag, as Go compares it
			if !bb.r.pkg.Info.Types[e].IsNil() || !strings.HasPrefix(transpile.Descriptor(typ), "?") {
				v, _ = bb.js(e, true)
			}
			test, ok := transpile.Equal(typ, t, v)
			if !ok {
				bb.failGo(e.Pos(), exprStop+cmp.Or(transpile.PointerComparison(typ), "operator == on "+types.TypeString(typ, bb.r.qualifier)+" is not supported in a reactive expression"))
				return
			}
			tests = append(tests, test)
		}
		keyword := "} else if ("
		if first {
			keyword = "if ("
		}
		first = false
		bb.line(keyword + strings.Join(tests, " || ") + ") {")
		bb.body(n.Cases[i].Children, next, at, i)
	}
	if def >= 0 {
		if first {
			bb.line("{")
		} else {
			bb.line("} else {")
		}
		bb.body(n.Cases[def].Children, next, at, def)
	}
	if !first || def >= 0 {
		bb.line("}")
	}
	bb.depth--
	bb.line("}")
}
