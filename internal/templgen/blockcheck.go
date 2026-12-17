package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// Blocks: an if, a for or a switch whose header reads state is rendered
// again in the browser whenever that state changes, unless the line before
// it is //templstack:static. Its header and body must translate: elements,
// text, { expr }, attributes, nested if, for and switch, {{ x := expr }},
// {{ x := State(ctx, v) }}, calls of components of the same file that follow
// the same rules, and the framework's markers of the construct table below.
// If anything in it does not, the block is rendered once on the server, and
// the generator warns with the construct and its position.
//
// The implicit pass records the candidates (structure); the rewrite builds
// them, outermost first (blocks). The builder is the check: the first
// construct it cannot build stops the block and is the warning's construct.

// blockStops follows rendersOnce for a block whose body cannot be rendered in
// the browser; %s is the construct, %s its place (file.templ:L:C).
const blockStops = "; the browser cannot render it again because its body %s (at %s)"

// The warnings of the opt-out and of a list whose rows the browser matches
// by position.
const (
	staticDirective = "templstack:static"
	staticUseless   = "templstack:static stands before a block that reads no state; remove it"
	staticAlone     = "templstack:static stands before no if, for or switch; remove it"
	rowsUnkeyed     = "this loop's rows have no data-templstack-key or id: when the list changes, rows are matched by position, so typed text and focus may move to another item"
)

// The phrases of the constructs that stop a block, as its warning names
// them after "its body".
const (
	stopShard          = "places a shard"
	stopFormSpread     = "spreads a form's attributes"
	stopHead           = "calls ui.Head"
	stopDecision       = "calls ui.%s: move the decision into a resource (cx.Fail, cx.Redirect)"
	stopDerived        = "declares a derived value"
	stopRef            = "declares an element reference"
	stopRefAttr        = "places an element reference"
	stopDeclared       = "declares %s"
	stopShardState     = "declares state inside a shard"
	stopRowState       = "declares state in a row whose element has no data-templstack-key or id"
	stopForeign        = "calls %s, a component of another package"
	stopOtherFile      = "calls %s, a component of another file"
	stopChildren       = "calls %s with children"
	stopGeneric        = "calls %s, a generic component"
	stopRecursive      = "calls %s, which calls itself"
	stopNested         = "calls %s, which renders a block of its own"
	stopComponent      = "passes a templ.Component"
	stopChildrenExpr   = "renders { children... }"
	stopScript         = "writes a <script> element"
	stopRaw            = "writes a <%s> element"
	stopClass          = "writes class={ ... }"
	stopStyle          = "writes style={ ... }"
	stopKey            = "computes an attribute name"
	stopSpread         = "spreads templ.Attributes"
	stopContext        = "writes an attribute in the %s context"
	stopStatement      = "has a {{ }} statement other than a declaration"
	stopFor            = "has a for loop other than a range over a slice"
	stopInit           = "has an %s with an initial statement"
	stopTypeSwitch     = "has a type switch"
	stopFallthrough    = "has a fallthrough"
	stopDocType        = "writes a doctype"
	stopText           = "writes { %s }, whose type %s has no text the browser writes as fmt does"
	stopMarker         = "uses %s"
	stopOutside        = "calls %s, which reads %s, a variable outside its parameters"
	stopRawText        = "calls a component inside <%s>"
	stopForeignNS      = "is inside <%s>, whose markup the browser cannot render again there"
	stopFloatComponent = "calls %s, which multiplies floating-point values: a block does not change the Go of a component"
)

// blockConstruct is one row of the construct table: a construct of a
// template that may stand in a block's body, with its key, by which the
// builder asks for it (allow), and the cases of the coherence suite
// (internal/coherence/blocks) that prove the browser writes it as the server
// does; or one that stops the block, with its phrase. A construct without a
// case is not allowed. A row marked page is allowed in a page's view only
// (pagecheck.go), and its cases are those of internal/coherence/pages.
type blockConstruct struct {
	key   string
	name  string
	cases []string
	stop  string
	page  bool
}

// blockConstructs is the construct table; docs/structure.md lists it.
var blockConstructs = []blockConstruct{
	{key: "text", name: "text, white space, HTML and Go comments", cases: []string{"Texts", "Spaces"}},
	{key: "element", name: "an element, void or not, with constant attributes", cases: []string{"Elements", "ConstantAttributes"}},
	{key: "attribute", name: "an attribute { expr } of a string, int, float64 or bool, or a type based on one, in the default or URL context", cases: []string{"Escaping", "URLs", "Numbers", "Named"}},
	{key: "boolAttribute", name: "a bool attribute name?={ expr }", cases: []string{"BoolAttributes"}},
	{key: "conditionalAttribute", name: "a conditional attribute", cases: []string{"BoolAttributes", "CondAttrs"}},
	{key: "textExpr", name: "{ expr } of a string, int, float64 or bool, or a type based on one", cases: []string{"Escaping", "Numbers", "Named"}},
	{key: "if", name: "if, else if, else", cases: []string{"Branches"}},
	{key: "switch", name: "switch, with default", cases: []string{"Switch"}},
	{key: "for", name: "for over a slice", cases: []string{"Rows", "RowLists"}},
	{key: "declaration", name: "{{ x := expr }}", cases: []string{"Declarations"}},
	{key: "state", name: "{{ x := State(ctx, v) }} in a keyed row or a branch", cases: []string{"RowState", "BranchState"}},
	{key: "component", name: "a call of a component of the same file", cases: []string{"Components"}},
	{key: "valueMarker", name: "reactive text, Attr, Attrs, reading state or not", cases: []string{"Markers", "StaticAttrs"}},
	{key: "handler", name: "handlers of package on, with constant options, on.Window, on.Document, on.Event", cases: []string{"Markers", "Events"}},
	{key: "trigger", name: "on.Mount, on.Visible, on.SizeChange, on.Interval", cases: []string{"Markers"}},
	{key: "toggles", name: "Class and Style", cases: []string{"Toggles"}},
	{key: "bind", name: "Bind and BindGroup, on any field and on details", cases: []string{"Binds"}},
	{key: "effectKeep", name: "@Effect and Keep", cases: []string{"Markers"}},
	{key: "pageState", name: "{{ x := State(ctx, v) }} at page level", cases: []string{"PageState"}, page: true},
	{key: "pageBlock", name: "a block in the page or in a component of the file it calls", cases: []string{"PageBlocks", "ComponentBlocks"}, page: true},
	{key: "handle", name: "a resource or procedure, read in {{ }}, an expression or a handler", cases: []string{"PageResources", "PageProcedures"}, page: true},
	{key: "pageParams", name: "the page's parameters of type string, int or []string", cases: []string{"PageParams"}, page: true},
	{name: "a shard placed with Component, Defer or Lazy", stop: stopShard},
	{name: "a form's Attrs, Field or ErrorFor", stop: stopFormSpread},
	{name: "ui.Head, ui.Scripts, ui.Styles", stop: stopHead},
	{name: "ui.Fail, ui.Redirect, ui.Moved, ui.NotFound", stop: stopDecision},
	{name: "Derived", stop: stopDerived},
	{name: "Ref", stop: stopRef},
	{name: "an element reference's Attr", stop: stopRefAttr},
	{name: "Query, LocalStorage, SessionStorage, Snapshot", stop: stopDeclared},
	{name: "State inside a shard", stop: stopShardState},
	{name: "State in a row without a key", stop: stopRowState},
	{name: "a component of another package", stop: stopForeign},
	{name: "a component of another file", stop: stopOtherFile},
	{name: "a component with children", stop: stopChildren},
	{name: "a generic component", stop: stopGeneric},
	{name: "a recursive component", stop: stopRecursive},
	{name: "a component that renders a block of its own", stop: stopNested},
	{name: "a templ.Component value", stop: stopComponent},
	{name: "{ children... }", stop: stopChildrenExpr},
	{name: "<script>", stop: stopScript},
	{name: "<style>", stop: stopRaw},
	{name: "class={ ... }", stop: stopClass},
	{name: "style={ ... }", stop: stopStyle},
	{name: "a computed attribute name", stop: stopKey},
	{name: "a spread of templ.Attributes, Join", stop: stopSpread},
	{name: "an attribute in the event, srcdoc, srcset or animation context", stop: stopContext},
	{name: "{{ }} other than a declaration", stop: stopStatement},
	{name: "for other than a range over a slice", stop: stopFor},
	{name: "if or switch with an initial statement", stop: stopInit},
	{name: "type switch", stop: stopTypeSwitch},
	{name: "fallthrough", stop: stopFallthrough},
	{name: "doctype", stop: stopDocType},
	{name: "{ expr } or an attribute of another type, or with a String or Error method", stop: stopText},
	{name: "BindAt, BindField, ConfirmLeave, on.Leave, on.Flash, on.Failure", stop: stopMarker},
	{name: "a component reading variables outside its parameters", stop: stopOutside},
	{name: "a component inside <textarea> or <title>", stop: stopRawText},
	{name: "a block inside <svg> or <math> (not in a foreignObject)", stop: stopForeignNS},
	{name: "a component whose float product would need a conversion in its Go", stop: stopFloatComponent},
	{name: "a capture that is not state holding a struct with an exported field the block does not read", stop: stopUnread},
	{name: "an expression the translator rejects", stop: "its message"},
}

// allow records that the builder writes the allowed construct key; one the
// table does not allow, or a page's construct outside a page, is a defect
// of the generator.
func (bb *blockBuilder) allow(key string) {
	for _, c := range blockConstructs {
		if c.key == key && len(c.cases) > 0 && (bb.page || !c.page) {
			return
		}
	}
	panic("templgen: the block builder writes " + key + ", which the construct table does not allow")
}

// candidate is an if, a for or a switch whose header reads state. at is the
// header the warning stands at; head and tail are the warning for a block
// that does not build, around blockStops; shard is set inside a shard.
type candidate struct {
	at         parser.Position
	head, tail string
	shard      bool
}

// structure records n, an if, a for or a switch with headers, as a candidate
// for a block when a header reads state, unless optOut, the opt-out before
// it, keeps it rendered once. It returns the function to call after n's
// bodies.
func (p *implicitPass) structure(n parser.Node, headers []parser.Expression, optOut *parser.GoComment) (leave func()) {
	var reads *parser.Expression
	for i := range headers {
		if p.headerReads(headers[i]) {
			reads = &headers[i]
			break
		}
	}
	switch {
	case optOut != nil:
		if reads == nil {
			p.warnAt(optOut.Range.From, staticUseless)
		}
		p.static++
		return func() { p.static-- }
	case reads == nil || p.static > 0:
		return func() {}
	}
	head, tail := p.renderedOnce()
	p.f.candidates[n] = &candidate{at: reads.Range.From, head: head, tail: tail, shard: p.shard != nil}
	p.inBlock++
	return func() { p.inBlock-- }
}

// structureWarning warns when the condition e of a conditional attribute
// reads state: the browser never renders it again.
func (p *implicitPass) structureWarning(e parser.Expression) {
	if !p.headerReads(e) {
		return
	}
	head, tail := p.renderedOnce()
	p.warn(e, head+tail)
}

// renderedOnce returns the warning for structure that reads state and is
// rendered once, in two parts: what a block's construct goes between.
func (p *implicitPass) renderedOnce() (head, tail string) {
	switch {
	case p.shard != nil:
		return shardLocalHead, shardLocalHint
	case p.signalParams:
		return rendersOnce, rendersOnceHint + shardRule
	}
	return rendersOnce, rendersOnceHint
}

// headerReads reports whether the header e of an if, for or switch reads
// state.
func (p *implicitPass) headerReads(e parser.Expression) bool {
	start, ok := p.target(e)
	if !ok {
		return false
	}
	end := start + token.Pos(len(e.Value))
	found := false
	ast.Inspect(p.ast, func(n ast.Node) bool {
		if found || n == nil || n.End() <= start || n.Pos() >= end {
			return false
		}
		found = p.isLocalState(n)
		return !found
	})
	return found
}

// staticDirectiveOf returns n when it is the comment //templstack:static.
func staticDirectiveOf(n parser.Node) *parser.GoComment {
	if c, ok := n.(*parser.GoComment); ok && !c.Multiline && strings.TrimRight(c.Contents, " \t\r") == staticDirective {
		return c
	}
	return nil
}

// isStructure reports whether n is an if, a for or a switch.
func isStructure(n parser.Node) bool {
	switch n.(type) {
	case *parser.IfExpression, *parser.ForExpression, *parser.SwitchExpression:
		return true
	}
	return false
}

func (p *implicitPass) warnAt(at parser.Position, msg string) {
	p.warns = append(p.warns, Error{File: p.f.templPath, Line: int(at.Line) + 1, Column: int(at.Col) + 1, Msg: msg})
}

// blocks builds the file's blocks: every outermost candidate whose body
// builds. It returns the edits that write BlockOpen and BlockClose around
// their statements, and warns for each candidate that does not build, whose
// nested candidates are tried in turn.
func (r *rewriter) blocks() []edit {
	var edits []edit
	if len(r.f.candidates) == 0 {
		return nil
	}
	// foreign is the <svg> or <math> element the nodes stand in, or "": the
	// browser parses a block's markup again as HTML, so a block there would
	// lose its namespace. A foreignObject's content is HTML again.
	var walk func(nodes []parser.Node, after parser.Node, all bool, foreign string)
	walk = func(nodes []parser.Node, after parser.Node, all bool, foreign string) {
		for i, n := range nodes {
			next := nextNode(nodes, i, after, all)
			if c := r.f.candidates[n]; c != nil {
				built, stop := r.block(n, c, next, foreign)
				if stop == nil {
					edits = append(edits, built...)
					continue
				}
				r.pageBlocks[n] = &pageBlock{stop: stop}
				r.warns = append(r.warns, Error{File: r.f.templPath, Line: int(c.at.Line) + 1, Column: int(c.at.Col) + 1,
					Msg: c.head + fmt.Sprintf(blockStops, stop.what, stop.where) + c.tail})
			}
			inner := foreign
			if el, ok := n.(*parser.Element); ok {
				switch {
				case strings.EqualFold(el.Name, "svg"), strings.EqualFold(el.Name, "math"):
					inner = strings.ToLower(el.Name)
				case strings.EqualFold(el.Name, "foreignObject"):
					inner = ""
				}
			}
			forBodies(n, next, func(nodes []parser.Node, after parser.Node, all bool) { walk(nodes, after, all, inner) })
		}
	}
	for _, n := range r.f.t.Nodes {
		if h, ok := n.(*parser.HTMLTemplate); ok {
			walk(h.Children, nil, true, "")
		}
	}
	return edits
}

// forBodies calls walk for each list of child nodes of n, with the node
// templ writes after the list and whether it drops every white space node.
func forBodies(n, next parser.Node, walk func(nodes []parser.Node, after parser.Node, all bool)) {
	switch n := n.(type) {
	case *parser.Element:
		walk(n.Children, nil, true)
	case *parser.TemplElementExpression:
		walk(n.Children, nil, false)
	case *parser.IfExpression:
		walk(n.Then, next, false)
		for _, e := range n.ElseIfs {
			walk(e.Then, next, false)
		}
		walk(n.Else, next, false)
	case *parser.ForExpression:
		walk(n.Children, next, false)
	case *parser.SwitchExpression:
		for _, c := range n.Cases {
			walk(c.Children, next, false)
		}
	}
}

// blockStop is the construct that stops a block and its place.
type blockStop struct{ what, where string }

// place returns the place of at, a position in the template, for a warning.
func (r *rewriter) place(at parser.Position) string {
	return filepath.Base(r.f.templPath) + ":" + strconv.Itoa(int(at.Line)+1) + ":" + strconv.Itoa(int(at.Col)+1)
}

// block builds the block of candidate n, which templ writes before next.
// It returns the edits of its statement, or what stops it.
func (r *rewriter) block(n parser.Node, c *candidate, next parser.Node, foreign string) ([]edit, *blockStop) {
	if foreign != "" {
		return nil, &blockStop{fmt.Sprintf(stopForeignNS, foreign), r.place(c.at)}
	}
	stmt := r.blockStatement(n, c)
	if stmt == nil {
		return nil, nil
	}
	bb := r.newBlockBuilder(stmt, c)
	bb.state = r.declaresState([]parser.Node{n})
	bb.structure(n, next)
	if bb.stop == nil {
		bb.stop = bb.unreadStop(stmt)
	}
	if bb.stop != nil {
		return nil, bb.stop
	}
	scope := r.pkg.Types.Scope().Innermost(stmt.Pos())
	for _, name := range []string{"templ_7745c5c3_Buffer", "templ_7745c5c3_Err", "ctx"} {
		if _, obj := scope.LookupParent(name, stmt.Pos()); obj == nil {
			r.errorAt(stmt.Pos(), "internal: block check and build disagree: templ's generated code changed: "+name+" not found")
			return nil, nil
		}
	}
	ref, args := bb.finish()
	r.pageBlocks[n] = &pageBlock{ref: ref, captures: bb.captures}
	r.built = append(r.built, stmt)
	r.warns = append(r.warns, bb.warns...)
	r.reads = append(r.reads, r.blockReads(r.offset(stmt.Pos()), r.offset(stmt.End()))...)
	// BlockOpen first: a list of rows that is the block's statement opens
	// at the same offset.
	edits := append([]edit{{r.offset(stmt.Pos()), r.offset(stmt.Pos()),
		"if templ_7745c5c3_Err = " + r.form("BlockOpen", "", append([]string{"ctx", "templ_7745c5c3_Buffer", strconv.Quote(ref)}, args...)...) +
			"; templ_7745c5c3_Err != nil {\nreturn templ_7745c5c3_Err\n}\n"}}, bb.products...)
	return append(edits, edit{r.offset(stmt.End()), r.offset(stmt.End()),
		"\nif templ_7745c5c3_Err = " + r.form("BlockClose", "", "ctx", "templ_7745c5c3_Buffer") + "; templ_7745c5c3_Err != nil {\nreturn templ_7745c5c3_Err\n}"}), nil
}

// blockStatement returns templ's statement of the structure n in the
// generated Go (statement). It reports an internal error when there is
// none.
func (r *rewriter) blockStatement(n parser.Node, c *candidate) ast.Stmt {
	found := r.statement(n)
	if found == nil {
		r.errs = append(r.errs, Error{File: r.f.templPath, Line: int(c.at.Line) + 1, Column: int(c.at.Col) + 1,
			Msg: "internal: block check and build disagree: templ's statement of this block is not in the generated Go"})
	}
	return found
}

// statement returns templ's statement of the structure n in the generated
// Go: the innermost if, for, range or switch statement whose header holds
// n's header, or nil.
func (r *rewriter) statement(n parser.Node) ast.Stmt {
	var header parser.Expression
	switch n := n.(type) {
	case *parser.IfExpression:
		header = n.Expression
	case *parser.ForExpression:
		header = n.Expression
	case *parser.SwitchExpression:
		header = n.Expression
	}
	pos, ok := r.target(header)
	var found ast.Stmt
	ast.Inspect(r.ast, func(x ast.Node) bool {
		if !ok || x == nil || x.Pos() > pos || x.End() <= pos {
			return x == nil || ok && x.Pos() <= pos && pos < x.End()
		}
		var body *ast.BlockStmt
		switch s := x.(type) {
		case *ast.IfStmt:
			body = s.Body
		case *ast.ForStmt:
			body = s.Body
		case *ast.RangeStmt:
			body = s.Body
		case *ast.SwitchStmt:
			body = s.Body
		case *ast.TypeSwitchStmt:
			body = s.Body
		}
		if body != nil && pos < body.Lbrace {
			found = x.(ast.Stmt)
		}
		return true
	})
	return found
}

// target returns the position in the generated Go where templ wrote e.
func (r *rewriter) target(e parser.Expression) (token.Pos, bool) {
	return templTarget(r.f, r.tf, e)
}
