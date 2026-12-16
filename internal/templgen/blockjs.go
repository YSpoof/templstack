package templgen

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"html"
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
// is a JavaScript constant v_NAME, any other a capture.

// blockBuilder builds the function of one block, or of one component that a
// block calls.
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
	// state tells that the block declares state: rows and branches name
	// their slots (browser/blockRender.js blockState).
	state bool
	// loops counts the for loops around the node being written.
	loops int
	// component is the name of the component being built, "" for a block;
	// calls are the components being built around it, for recursion, built
	// the components this block builds, by name, and called every component
	// the block calls.
	component string
	calls     []string
	built     *map[string]*builtComponent
	called    map[string]bool
}

// blockCapture is one capture of a block: the Go expression that passes it,
// its type descriptor, its Go type and where the block first reads it.
type blockCapture struct {
	expr, typ string
	goType    types.Type
	at        token.Pos
}

// captureKey identifies a capture: its variable and field path.
type captureKey struct {
	root types.Object
	path string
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
	names := make([]string, len(*bb.built))
	for name, c := range *bb.built {
		names[c.order] = name
	}
	refs := map[string]string{}
	for i, name := range names {
		refs[placeholder(name)] = r.key + "." + strconv.Itoa(len(r.table)+i)
	}
	resolve := func(s string) string {
		for p, ref := range refs {
			s = strings.ReplaceAll(s, p, strconv.Quote(ref))
		}
		return s
	}
	for _, name := range names {
		r.addSource(resolve((*bb.built)[name].source), nil)
		r.components[name] = refs[placeholder(name)]
	}
	params := make([]string, len(bb.captures))
	exprs := make([]string, len(bb.captures))
	types := make([]string, len(bb.captures))
	for i, c := range bb.captures {
		params[i], exprs[i], types[i] = "c"+strconv.Itoa(i), c.expr, c.typ
	}
	bb.flush()
	source := "(" + strings.Join(params, ", ") + ") => (b) => {\nlet o = \"\";\n" + resolve(bb.out.String()) + "return o;\n}"
	return r.addSource(source, types), exprs
}

// addSource appends an entry to the table, with the type descriptors of its
// captures, and returns its reference.
func (r *rewriter) addSource(source string, captureTypes []string) string {
	return r.add(transpile.JS{Source: source, Types: captureTypes})
}

// fail stops the block at at, a position in the template, with what; only
// the first stop counts.
func (bb *blockBuilder) fail(at parser.Position, what string) {
	if bb.stop == nil {
		bb.stop = &blockStop{what, bb.r.place(at)}
	}
}

// failGo is fail at pos, a position in the generated Go.
func (bb *blockBuilder) failGo(pos token.Pos, what string) {
	if bb.stop == nil {
		bb.stop = &blockStop{what, bb.r.where(pos)}
	}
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
	for _, x := range r.exprs[at] {
		if int(x.End()-x.Pos()) == end-start {
			return x
		}
	}
	return nil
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
	if plain {
		edits, ok := bb.r.productEdits(js)
		if !ok {
			bb.failGo(expr.Pos(), "multiplies floating-point values of a type the generated Go cannot name")
		}
		bb.products = append(bb.products, edits...)
	}
	return bb.apply(js, expr.Pos()), js
}

// translate translates expr, or stops the block with the translator's
// message.
func (bb *blockBuilder) translate(expr ast.Expr) (transpile.JS, bool) {
	if expr == nil || bb.stop != nil {
		return transpile.JS{}, false
	}
	js, err := transpile.Expr(bb.r.pkg.Fset, bb.r.pkg.Info, bb.r.pkg.Files, expr, transpile.Sources(bb.r.f.sources))
	if err != nil {
		bb.translationStop(err, expr.Pos())
		return js, false
	}
	return js, true
}

// apply returns the JavaScript that calls the translation js with its
// captures, read at pos.
func (bb *blockBuilder) apply(js transpile.JS, pos token.Pos) string {
	if body, ok := strings.CutPrefix(js.Source, "() => "); ok && !strings.HasPrefix(body, "{") {
		return "(" + body + ")" // nothing to apply
	}
	return "(" + js.Source + ")(" + bb.args(js, pos) + ")"
}

// captureList returns the JavaScript array of the captures of js, read at
// pos, for a marker's live payload.
func (bb *blockBuilder) captureList(js transpile.JS, pos token.Pos) string {
	return "[" + bb.args(js, pos) + "]"
}

// args returns the JavaScript of the captures of js, read at pos, joined
// by commas.
func (bb *blockBuilder) args(js transpile.JS, pos token.Pos) string {
	args := make([]string, len(js.Captures))
	for i := range js.Captures {
		args[i] = bb.capture(js, i, pos)
	}
	return strings.Join(args, ", ")
}

// translationStop stops the block with the translator's first message.
func (bb *blockBuilder) translationStop(err error, pos token.Pos) {
	e := errorsOf(err)[0]
	msg := e.Error()
	if te, ok := errors.AsType[*transpile.Error](e); ok {
		if te.Pos.IsValid() {
			pos = te.Pos
		}
		if te.At.IsValid() {
			msg += " (at " + bb.r.where(te.At) + ")"
		}
	}
	bb.failGo(pos, "has an expression the browser cannot run: "+msg)
}

// capture returns the JavaScript of capture i of js, read at pos: a local
// of the block with its field path, or a capture of the block.
func (bb *blockBuilder) capture(js transpile.JS, i int, pos token.Pos) string {
	var root types.Object = js.Captures[i]
	text, path := js.CaptureExprs[i], ""
	if dot := strings.IndexByte(text, '.'); dot > 0 && js.Captures[i].IsField() {
		if scope := bb.r.pkg.Types.Scope().Innermost(pos); scope != nil {
			if _, obj := scope.LookupParent(text[:dot], pos); obj != nil {
				if _, isVar := obj.(*types.Var); isVar {
					root, path = obj, text[dot:]
				}
			}
		}
	}
	if name, ok := bb.locals[root]; ok {
		return name + jsPath(path)
	}
	if bb.component != "" {
		bb.failGo(pos, fmt.Sprintf(stopOutside, bb.component, text))
		return "undefined"
	}
	key := captureKey{root, path}
	n, ok := bb.byKey[key]
	if !ok {
		n = len(bb.captures)
		bb.byKey[key] = n
		bb.captures = append(bb.captures, blockCapture{text, js.Types[i], js.Captures[i].Type(), pos})
	}
	return "c" + strconv.Itoa(n)
}

// jsPath writes a field path .A.B in JavaScript.
func jsPath(path string) string {
	var b strings.Builder
	for _, field := range strings.Split(strings.TrimPrefix(path, "."), ".") {
		if field == "" {
			continue
		}
		b.WriteString("[" + transpile.Quote(field) + "]")
	}
	return b.String()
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
		bb.structure(n, next)
	case *parser.GoCode:
		bb.declaration(n)
	case *parser.TemplElementExpression:
		bb.call(n)
	case *parser.CallTemplateExpression:
		bb.fail(n.Range.From, stopComponent)
	case *parser.ChildrenExpression:
		bb.fail(n.Range.From, stopChildrenExpr)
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
// a type without such a text.
func (bb *blockBuilder) text(e parser.Expression, expr ast.Expr, value string) string {
	if bb.stop != nil {
		return ""
	}
	t := bb.r.pkg.Info.TypeOf(expr)
	basic, ok := types.Unalias(t).Underlying().(*types.Basic)
	switch {
	case !ok || types.Implements(t, stringer) || types.Implements(t, errorType):
	case basic.Info()&types.IsString != 0:
		return value
	case basic.Kind() == types.Int || basic.Kind() == types.UntypedInt || basic.Info()&types.IsBoolean != 0:
		return "String(" + value + ")"
	case basic.Kind() == types.Float64 || basic.Kind() == types.UntypedFloat:
		return "b.float(" + value + ")"
	}
	bb.fail(e.Range.From, fmt.Sprintf(stopText, strings.TrimSpace(e.Value), types.TypeString(t, nil)))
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
	stmt := bb.r.blockStatement(n, bb.c)
	if stmt == nil {
		bb.fail(bb.c.at, "has a structure the generator cannot find in templ's code")
	}
	return stmt
}

// body writes a body of an if or switch branch i.
func (bb *blockBuilder) body(nodes []parser.Node, next parser.Node, branch int) {
	bb.depth++
	if bb.state {
		bb.line("b.enter(" + transpile.Quote("b"+strconv.Itoa(branch)) + ");")
	}
	bb.nodes(nodes, next, false)
	if bb.state {
		bb.line("b.leave();")
	}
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
	for i := range conds {
		if stmt == nil {
			bb.fail(conds[i].Range.From, "has an else if the generator cannot find in templ's code")
			return
		}
		if stmt.Init != nil {
			bb.fail(conds[i].Range.From, fmt.Sprintf(stopInit, "if"))
			return
		}
		cond, _ := bb.js(stmt.Cond, true)
		keyword := "} else if ("
		if i == 0 {
			keyword = "if ("
		}
		bb.line(keyword + cond + ") {")
		bb.body(bodies[i], next, i)
		stmt, _ = stmt.Else.(*ast.IfStmt)
	}
	if len(n.Else) > 0 {
		bb.line("} else {")
		bb.body(n.Else, next, len(conds))
	}
	bb.line("}")
}

func (bb *blockBuilder) forStatement(n *parser.ForExpression, stmt ast.Stmt, next parser.Node) {
	r, ok := stmt.(*ast.RangeStmt)
	if ok {
		_, ok = types.Unalias(bb.r.pkg.Info.TypeOf(r.X)).Underlying().(*types.Slice)
	}
	if !ok {
		bb.fail(n.Expression.Range.From, stopFor)
		return
	}
	bb.allow("for")
	list, _ := bb.js(r.X, true)
	row := rowElement(n.Children)
	before, rest := bb.rowParts(n.Children)
	key := bb.rowKey(n.Children)
	if key != nil && bb.keyReads(n.Children, rest) {
		key = nil // the key needs a value the row's state is declared before
	}
	if key == nil && bb.r.declaresState(n.Children) {
		bb.fail(n.Expression.Range.From, stopRowState)
		return
	}
	if row != nil && key == nil && bb.r.focusable(row) {
		bb.warns = append(bb.warns, Error{File: bb.r.f.templPath, Line: int(n.Expression.Range.From.Line) + 1, Column: int(n.Expression.Range.From.Col) + 1, Msg: rowsUnkeyed})
	}
	rows := bb.rowList(n, next)
	if rows {
		bb.write("b.list()")
		bb.products = append(bb.products, bb.rowsEdits(stmt)...)
	}
	bb.line("{")
	bb.depth++
	s := "s" + strconv.Itoa(bb.depth)
	i := "i" + strconv.Itoa(bb.depth)
	bb.line("const " + s + " = " + list + ";")
	bb.line("for (let " + i + " = 0; " + i + " < " + s + ".length; " + i + "++) {")
	bb.depth++
	for j, v := range []ast.Expr{r.Key, r.Value} {
		id, isIdent := v.(*ast.Ident)
		if !isIdent || id.Name == "_" || bb.r.pkg.Info.Defs[id] == nil {
			continue
		}
		obj := bb.r.pkg.Info.Defs[id]
		value := s + "[" + i + "]"
		if j == 0 {
			value = "BigInt(" + i + ")"
		}
		bb.line("const " + bb.local(obj) + " = " + value + ";")
	}
	bb.loops++
	// The declarations before the row's first State write nothing and come
	// first, so that its key may read them.
	after := next
	if len(rest) > 0 {
		after = rest[0]
	}
	bb.nodes(before, after, false)
	k := "String(" + i + ")" // a loop with no state of its own: by index
	if key != nil && (rows || bb.state) {
		k = key()
	}
	switch {
	case rows:
		bb.line("b.row(o.length, " + k + ");")
	case bb.state:
		bb.line("b.enter(\"r\" + " + k + ");")
	}
	bb.nodes(rest, next, false)
	bb.loops--
	switch {
	case rows:
		bb.line("b.rowEnd(o.length);")
	case bb.state:
		bb.line("b.leave();")
	}
	bb.depth--
	bb.line("}")
	bb.depth--
	bb.line("}")
	if rows {
		bb.write("b.listEnd()")
	}
}

func (bb *blockBuilder) switchStatement(n *parser.SwitchExpression, stmt ast.Stmt, next parser.Node) {
	s, ok := stmt.(*ast.SwitchStmt)
	switch {
	case !ok:
		bb.fail(n.Expression.Range.From, stopTypeSwitch)
		return
	case s.Init != nil:
		bb.fail(n.Expression.Range.From, fmt.Sprintf(stopInit, "switch"))
		return
	}
	bb.allow("switch")
	tag := "true"
	if s.Tag != nil {
		tag, _ = bb.js(s.Tag, true)
	}
	bb.line("{")
	bb.depth++
	t := "t" + strconv.Itoa(bb.depth)
	bb.line("const " + t + " = " + tag + ";")
	clauses := s.Body.List
	if len(clauses) != len(n.Cases) {
		bb.fail(n.Expression.Range.From, "has cases the generator cannot find in templ's code")
		return
	}
	def := -1
	first := true
	for i, c := range clauses {
		cc := c.(*ast.CaseClause)
		if cc.List == nil {
			def = i
			continue
		}
		var tests []string
		for _, e := range cc.List {
			v, _ := bb.js(e, true)
			tests = append(tests, t+" === "+v)
		}
		keyword := "} else if ("
		if first {
			keyword = "if ("
		}
		first = false
		bb.line(keyword + strings.Join(tests, " || ") + ") {")
		bb.body(n.Cases[i].Children, next, i)
	}
	if def >= 0 {
		if first {
			bb.line("{")
		} else {
			bb.line("} else {")
		}
		bb.body(n.Cases[def].Children, next, def)
	}
	if !first || def >= 0 {
		bb.line("}")
	}
	bb.depth--
	bb.line("}")
}
