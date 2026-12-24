package templgen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

// The implicit pass makes plain templ expressions reactive when they read
// state, so a template needs no markers for the common cases:
//
//	{ expr }               becomes  @templstackrx.Text(expr)
//	name={ expr }          becomes  { templstackrx.Attr("name", expr)... }
//	name?={ expr }         becomes  { templstackrx.Attr("name", expr)... }
//
// An on... attribute is templ's: an event handler of this framework is a
// spread of package on, { on.Click(fn)... }. The rewrite changes templ's parsed tree
// in memory and generates again; nothing in templ is patched and the .templ
// file stays plain templ. An
// expression that does not translate, or reads no signal, stays as templ
// generates it, so ordinary templ code is never an error. A reactive text
// renders the shared text form (Format) while templ's own { expr } uses
// fmt. fmt prints the String or Error method of a type that has one, which
// the browser cannot run, so such an expression stays with templ; for the
// other types the two forms differ only for floating-point values.

// rxAlias is the name under which rewritten templates import package rx, so
// the rewrite needs no assumption about how, or whether, the template
// imports it.
const rxAlias = "templstackrx"

// toggleForms names the form that makes class or style follow state.
var toggleForms = map[string]string{
	"class": "{ Class(static, name, condition)... }",
	"style": "{ Style(static, property, value)... }",
}

// rendersOnce is the warning for template code that reads state where the
// browser cannot follow it.
const rendersOnce = "reads state but is rendered once on the server"

// rendersOnceHint follows rendersOnce for if, for and switch outside a
// shard.
const rendersOnceHint = "; to render it again when the state changes, make the component a shard with ui.NewShard1 (or NewShard0 to NewShard3) and pass the signal as its argument"

// shardRule follows rendersOnceHint in a component that takes a signal
// but is not recognized as a shard.
const shardRule = "; a component is treated as a shard when its package passes it directly to ui.NewShard0 to NewShard3"

// shardLocal is the warning for if, for and switch in a shard that read
// state the shard does not take as an argument; shardLocalHint ends it.
const (
	shardLocal     = shardLocalHead + shardLocalHint
	shardLocalHead = "reads state that is not an argument of this shard, so a change of it does not render the shard again"
	shardLocalHint = "; pass the signal as an argument of the shard, or read it in a reactive text"
)

// prefixColumn is where the source map places the text a rewrite adds: far
// beyond the end of any template line.
const prefixColumn = 1 << 24

// shift records the text a rewrite added: it maps to columns from up to to
// of line, and a position there is reported at column col of the next line,
// where the template's expression starts.
type shift struct{ line, from, to, col uint32 }

// implicitPass holds the state of the pass over one file.
type implicitPass struct {
	f       *file
	r       *rewriter // reads the declarations of handles (renderkeys.go queryKey)
	info    *types.Info
	fset    *token.FileSet
	files   []*ast.File // the package's syntax, for the bodies of called functions
	where   func(token.Pos) string
	ast     *ast.File
	tf      *token.File
	errs    ErrorList
	warns   ErrorList
	changed bool
	// boundText is set inside a textarea that has a Bind spread, inSelect
	// inside a select whose options the pass marks, to its kind; refs tells
	// that the pass wrote code of package rx/ref, insertions counts what it
	// inserted and initials the options of a form's multiple select that
	// write selected of their own (boundselect.go); edited, that it changed
	// the markup alone (the line feed of a textarea with content of its own).
	boundText, refs, edited        bool
	inSelect, insertions, initials int
	// shard is set while the pass is inside the template of a shard.
	shard *shardScope
	// signalParams is set inside a template that takes a signal.
	signalParams bool
	// inBlock counts the candidates for a block around the node (blockcheck.go);
	// static counts the structures opted out with //templstack:static.
	inBlock, static int
	// stale are the values declared from state outside every block
	// (staledecl.go).
	stale staleLocals
	// vars are the signals the render keys' analysis traces, by variable
	// (renderkeys.go).
	vars map[types.Object]*signalVar
	// lits are the function literals the file's statements declare, by
	// variable, whose calls run during the render (renderkeys.go).
	lits map[types.Object]*ast.FuncLit
}

// implicit rewrites the reactive plain expressions of f's tree, using the
// types of pkg, which was checked with f's current generated Go. It reports
// whether the tree changed.
// shards names the components of the package that are shards; where gives
// the place of a position in the package (places).
func (f *file) implicit(pkg *gosrc.Package, shards map[string]map[int]bool, where func(token.Pos) string) (changed bool, errs, warns ErrorList) {
	p := &implicitPass{f: f, r: &rewriter{f: f, pkg: pkg}, info: pkg.Info, fset: pkg.Fset, files: pkg.Files, where: where}
	f.candidates, f.renderKeys = map[parser.Node]*candidate{}, nil
	var err *Error
	if p.ast, p.tf, err = f.syntax(pkg); err != nil {
		return false, ErrorList{*err}, nil
	}
	for _, n := range f.t.Nodes {
		if h, ok := n.(*parser.HTMLTemplate); ok {
			p.shard = nil
			name := templateName(h)
			if args := shards[name]; args != nil {
				p.shard = p.shardScope(name, args)
			}
			p.signalParams = p.hasSignalParam(name)
			p.traceParams(name)
			h.Children = p.nodes(h.Children, nil, true)
			p.markersReadAgain(name)
			p.boundAndSet(name)
		}
	}
	p.staleReads()
	p.blockUses()
	if p.changed { // every change is a marker written through rxAlias, or rx/ref's code through refAlias
		f.alias(rxPath, rxAlias)
	}
	if p.refs {
		f.alias(refPath, refAlias)
	}
	return p.changed || p.refs || p.edited, p.errs, p.warns
}

// nodes rewrites the reactive plain expressions among nodes and returns
// the new list. after is the node that templ's generator writes after the
// list: the node after an if, for or switch for its bodies, else nil. all
// tells that it drops every white space node of the list (the children of
// a template or an element), not only the leading and trailing ones.
func (p *implicitPass) nodes(nodes []parser.Node, after parser.Node, all bool) []parser.Node {
	out := make([]parser.Node, 0, len(nodes))
	prevRewritten := false       // then the space after it is written already
	var static *parser.GoComment // //templstack:static before the node
	for i, n := range nodes {
		if all && isWhitespace(n) {
			out = append(out, n) // templ drops it
			continue
		}
		if isWhitespace(n) {
			out = append(out, n)
			prevRewritten = false
			continue
		}
		optOut := static
		static = staticDirectiveOf(n)
		if optOut != nil && !isStructure(n) {
			p.warnAt(optOut.Range.From, staticAlone)
		}
		rewritten := prevRewritten
		prevRewritten = false
		next := nextNode(nodes, i, after, all)
		switch n := n.(type) {
		case *parser.StringExpression:
			if p.boundText {
				// The content of a bound textarea: its first value, written
				// once as text; the binding keeps the field current.
				break
			}
			start, end, ok := p.reactive(n.Expression)
			if !ok {
				break
			}
			// templ decides on the space between two nodes by their kinds,
			// so the spaces it wrote around the plain expression are
			// written as text around the component call.
			text := &parser.TemplElementExpression{Expression: p.wrap(n.Expression, rxAlias+".Text(", start, end)}
			prev := prevNode(nodes, i, all)
			blockSpaces(prev, n, text)
			if !rewritten && spaceBetween(prev, n) && !spaceBetween(prev, text) {
				// Before text templ writes the space after prev itself.
				space := &parser.Text{}
				if !spaceBetween(prev, space) {
					space.Value = " "
				}
				out = append(out, space)
			}
			out = append(out, text)
			if spaceBetween(n, next) {
				out = append(out, &parser.Text{Value: " "})
			}
			prevRewritten = true
			continue
		case *parser.Element:
			p.option(n) // before attributes: its value is the binding's (boundselect.go)
			p.checked(n)
			attrs := selectAttrs(n) // before attributes, which make a reactive disabled a spread
			p.attributes(n.Attributes)
			bound, inSelect, kind, initials := p.boundText, p.inSelect, p.selectKind(n), p.initials
			p.boundText = bound || strings.EqualFold(n.Name, "textarea") && p.binds(n.Attributes)
			p.inSelect = cmp.Or(kind, inSelect)
			n.Children = p.nodes(n.Children, nil, true)
			p.boundText, p.inSelect = bound, inSelect
			p.boundContent(n, kind, attrs, p.initials > initials)
		case *parser.TemplElementExpression:
			p.componentArgs(n.Expression)
			n.Children = p.nodes(n.Children, nil, false)
		case *parser.CallTemplateExpression:
			p.componentArgs(n.Expression)
		case *parser.GoCode:
			p.declaration(n)
			p.statement(n)
		case *parser.IfExpression:
			headers := []parser.Expression{n.Expression}
			for _, e := range n.ElseIfs {
				headers = append(headers, e.Expression)
			}
			leave := p.structure(n, headers, optOut)
			n.Then = p.nodes(n.Then, next, false)
			for j := range n.ElseIfs {
				n.ElseIfs[j].Then = p.nodes(n.ElseIfs[j].Then, next, false)
			}
			n.Else = p.nodes(n.Else, next, false)
			leave()
		case *parser.ForExpression:
			leave := p.structure(n, []parser.Expression{n.Expression}, optOut)
			n.Children = p.nodes(n.Children, next, false)
			leave()
		case *parser.SwitchExpression:
			// A case reads state as an else if does: also a tagless one.
			headers := []parser.Expression{n.Expression}
			for _, c := range n.Cases {
				headers = append(headers, c.Expression)
			}
			leave := p.structure(n, headers, optOut)
			for j := range n.Cases {
				n.Cases[j].Children = p.nodes(n.Cases[j].Children, next, false)
			}
			leave()
		}
		out = append(out, n)
	}
	return out
}

// nextNode returns the node templ's generator writes after nodes[i], with
// the white space nodes it drops (see nodes) left out: the following node,
// or after when only white space follows.
func nextNode(nodes []parser.Node, i int, after parser.Node, all bool) parser.Node {
	for _, n := range nodes[i+1:] {
		if !isWhitespace(n) {
			if all {
				return n
			}
			return nodes[i+1]
		}
	}
	return after
}

// prevNode returns the node templ's generator writes before nodes[i], with
// the white space nodes it drops (see nodes) left out, or nil.
func prevNode(nodes []parser.Node, i int, all bool) parser.Node {
	for j := i - 1; j >= 0; j-- {
		if !all || !isWhitespace(nodes[j]) {
			return nodes[j]
		}
	}
	return nil
}

// blockSpaces keeps, when block is an if, a for or a switch before the
// plain expression n, the space templ writes after the last node of each
// of its bodies when n follows: text, the component call n becomes, does
// not take it, so an empty text after that node does.
func blockSpaces(block, n, text parser.Node) {
	var bodies []*[]parser.Node
	switch b := block.(type) {
	case *parser.IfExpression:
		bodies = append(bodies, &b.Then, &b.Else)
		for j := range b.ElseIfs {
			bodies = append(bodies, &b.ElseIfs[j].Then)
		}
	case *parser.ForExpression:
		bodies = append(bodies, &b.Children)
	case *parser.SwitchExpression:
		for j := range b.Cases {
			bodies = append(bodies, &b.Cases[j].Children)
		}
	}
	for _, body := range bodies {
		j := len(*body) - 1
		for j >= 0 && isWhitespace((*body)[j]) {
			j--
		}
		if j < 0 {
			continue
		}
		last := (*body)[j]
		blockSpaces(last, n, text) // a body that ends in a block ends in its bodies
		if spaceBetween(last, n) && !spaceBetween(last, text) {
			*body = slices.Insert(*body, j+1, parser.Node(&parser.Text{}))
		}
	}
}

func isWhitespace(n parser.Node) bool {
	_, ok := n.(*parser.Whitespace)
	return ok
}

// spaceBetween reports whether templ writes a space between current and
// next, by the rule of its generator (isTrailingSpaceNeeded and the
// functions it calls, in generator.go of templ v0.3): current has trailing
// whitespace, and both are inline content, or a component call without
// children meets text or a text expression; after text, only a space on
// the same line counts.
func spaceBetween(current, next parser.Node) bool {
	ws, ok := current.(parser.WhitespaceTrailer)
	if !ok || ws.Trailing() == parser.SpaceNone || next == nil {
		return false
	}
	switch {
	case isInline(current) && isInline(next):
		return true
	case isCallWithoutChildren(current) && isTextLike(next):
		return true
	case isTextLike(current) && isCallWithoutChildren(next):
		return ws.Trailing() == parser.SpaceHorizontal
	}
	return false
}

func isInline(n parser.Node) bool {
	switch n := n.(type) {
	case *parser.IfExpression, *parser.SwitchExpression, *parser.ForExpression, *parser.Text, *parser.StringExpression:
		return true
	case *parser.Element:
		return !n.IsBlockElement()
	}
	return false
}

func isTextLike(n parser.Node) bool {
	switch n.(type) {
	case *parser.Text, *parser.StringExpression:
		return true
	}
	return false
}

func isCallWithoutChildren(n parser.Node) bool {
	call, ok := n.(*parser.TemplElementExpression)
	return ok && len(call.Children) == 0
}

func (p *implicitPass) attributes(attrs []parser.Attribute) {
	for i, a := range attrs {
		switch a := a.(type) {
		case *parser.ExpressionAttribute:
			key, ok := a.Key.(parser.ConstantAttributeKey)
			if !ok {
				continue // a name computed at run time; not covered
			}
			lower := strings.ToLower(key.Name)
			switch {
			case isEventHandler(lower):
				continue // script, templ's business; handlers of templstack are spreads of On
			case lower == "class" || lower == "style":
				// Inside a candidate for a block, the block's warning names it.
				expr, _, _ := p.goExpr(a.Expression)
				p.framed(expr)
				if expr != nil && p.inBlock == 0 && p.readsState(expr) {
					p.warn(a.Expression, rendersOnce+"; "+lower+" does not follow state, write it with "+toggleForms[lower])
				}
			default:
				expr, _, _ := p.goExpr(a.Expression)
				if expr != nil && isBool(p.info.Types[expr].Type) {
					// templ writes a bool here as the text true or false,
					// while a binding adds or removes the attribute.
					p.framed(expr)
					if p.inBlock == 0 && p.readsState(expr) {
						p.warn(a.Expression, rendersOnce+"; write "+key.Name+"?={ ... } for an attribute that follows it")
					}
					continue
				}
				if start, end, ok := p.reactive(a.Expression); ok {
					attrs[i] = &parser.SpreadAttributes{Expression: p.attr(key.Name, a.Expression, start, end), Range: a.Range}
				}
			}
		case *parser.BoolExpressionAttribute:
			key, ok := a.Key.(parser.ConstantAttributeKey)
			if !ok {
				continue
			}
			if start, end, ok := p.reactive(a.Expression); ok {
				attrs[i] = &parser.SpreadAttributes{Expression: p.attr(key.Name, a.Expression, start, end), Range: a.Range}
			}
		case *parser.SpreadAttributes:
			p.framedSpread(a.Expression)
		case *parser.ConditionalAttribute:
			p.framedHeader(a.Expression)
			if p.inBlock == 0 && p.static == 0 {
				p.structureWarning(a.Expression)
			}
			p.attributes(a.Then)
			p.attributes(a.Else)
		}
	}
}

// attr returns the expression of the attribute marker for name, around
// e.Value[start:end].
func (p *implicitPass) attr(name string, e parser.Expression, start, end int) parser.Expression {
	return p.wrap(e, rxAlias+".Attr("+strconv.Quote(name)+", ", start, end)
}

// wrap returns the expression prefix + e.Value[start:end] + ")", laid out
// so that templ's source map gives the kept text the exact positions it has
// in the template: the prefix stands alone on the line before, and the kept
// text is indented to its column. The prefix maps to the line above the
// expression at a column no template line reaches, so it cannot be taken
// for template text; errorAt moves positions there to the expression.
func (p *implicitPass) wrap(e parser.Expression, prefix string, start, end int) parser.Expression {
	p.changed = true
	line, col := e.Range.From.Line, e.Range.From.Col+uint32(start)
	from := parser.Position{Index: e.Range.From.Index, Line: line - 1, Col: prefixColumn + col}
	p.f.shifts = append(p.f.shifts, shift{line: from.Line, from: from.Col, to: from.Col + uint32(len(prefix)), col: col})
	return parser.Expression{
		Value: prefix + "\n" + strings.Repeat(" ", int(col)) + e.Value[start:end] + ")",
		Range: parser.Range{From: from, To: e.Range.To},
	}
}

func (p *implicitPass) errorAt(pos token.Pos, msg string) {
	p.errs = append(p.errs, p.f.errorAt(p.tf.Position(pos), msg))
}

func (p *implicitPass) warn(e parser.Expression, msg string) {
	p.warnAt(e.Range.From, msg)
}

func isBool(t types.Type) bool {
	if t == nil {
		return false
	}
	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Info()&types.IsBoolean != 0
}

// errorsOf returns the errors that err joins, or err alone.
func errorsOf(err error) []error {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		return joined.Unwrap()
	}
	return []error{err}
}

// translationErrors reports each error of the translator in err through
// errorAt, at its own position or, when it has none, at pos. An error in
// the body of a called function names the place of the rejected node,
// which where gives.
func translationErrors(err error, pos token.Pos, errorAt func(token.Pos, string), where func(token.Pos) string) {
	for _, e := range errorsOf(err) {
		at, msg := pos, e.Error()
		if te, ok := e.(*transpile.Error); ok {
			if te.Pos.IsValid() {
				at = te.Pos
			}
			if te.At.IsValid() && where != nil {
				msg += " (at " + where(te.At) + ")"
			}
		}
		errorAt(at, msg)
	}
}

// places returns where for translationErrors: the place of a position, as
// the template's base name, line and column for a file generated for the
// package in dir, as the file's base name, line and column for another file
// of dir, and as the file's path relative to root, the module's root, for a
// file of another package. The source map of each template is the one it has
// now, which is the one fset's positions were read from.
func places(fset *token.FileSet, dir, root string, list []*file) func(token.Pos) string {
	now := map[string]file{}
	for _, f := range list {
		now[filepath.Join(dir, f.goName)] = *f
	}
	return func(pos token.Pos) string {
		p := fset.Position(pos)
		if f, ok := now[p.Filename]; ok {
			if e := f.errorAt(p, ""); e.Line > 0 {
				return fmt.Sprintf("%s:%d:%d", filepath.Base(f.templPath), e.Line, e.Column)
			}
		}
		name := filepath.Base(p.Filename)
		if filepath.Dir(p.Filename) != dir {
			name, _ = filepath.Rel(root, p.Filename)
			name = filepath.ToSlash(name)
		}
		return fmt.Sprintf("%s:%d:%d", name, p.Line, p.Column)
	}
}

// binds reports whether attrs spread Bind, BindAt or BindField of package rx.
func (p *implicitPass) binds(attrs []parser.Attribute) bool {
	for _, a := range attrs {
		if spread, ok := a.(*parser.SpreadAttributes); ok {
			if expr, _, _ := p.goExpr(spread.Expression); slices.Contains([]string{"Bind", "BindAt", "BindField"}, rxCall(p.info, expr)) {
				return true
			}
		}
	}
	return false
}
