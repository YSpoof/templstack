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
// it is //templstack:static, which keeps a block that would render the
// marked one on the server too (blockstatic.go). Its header and body must
// hold only what the construct table below allows: elements, text,
// { expr }, attributes, nested if, for and switch, {{ }} declarations and
// statements, calls of components of the module that follow the same rules,
// and the framework's markers.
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
	staticUseless   = "templstack:static stands before a block that reads no state: the mark only keeps this markup out of the blocks that render this component"
	staticAlone     = "templstack:static stands before no if, for or switch; remove it"
	rowsUnkeyed     = "this loop's rows have no data-templstack-key or id: when the list changes, rows are matched by position, so typed text and focus may move to another item"
)

// The phrases of the constructs that stop a block, as its warning names
// them after "its body".
const (
	stopShard          = "places a shard"
	stopFormSpread     = "spreads a form's attributes"
	stopDecision       = "calls ui.%s: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server"
	stopDerived        = "declares a derived value"
	stopDeclared       = "declares %s"
	stopShardState     = "declares state inside a shard"
	stopRowState       = "declares state in a row whose element has no data-templstack-key or id"
	stopForeign        = "calls %s, a component of another module"
	stopUnresolved     = "calls %s, whose package does not generate: %s"
	stopGuarded        = "calls %s, whose expressions are behind the middleware of %s"
	stopGuardedCode    = "calls %s of the package %s, whose code is behind the middleware of %s: its markup would be public; mark the page //templstack:server REASON to render it on the server only, move the component to a package outside that middleware, or put this package behind it"
	stopTreeUnread     = "calls %s of the package %s, whose route tree %s does not generate (see its error): the generator cannot tell whether a middleware guards its code; fix that error, or mark the page //templstack:server REASON"
	stopGoComponent    = "calls %s, a component written in Go"
	stopCallee         = "calls %s, whose body %s"
	stopChildren       = "calls %s with children"
	stopRecursive      = "calls %s, which calls itself"
	stopNested         = "calls %s, which renders a block of its own"
	stopComponent      = "passes a templ.Component"
	stopChildrenExpr   = "renders { children... }"
	stopScript         = "writes a <script> element"
	stopRaw            = "writes a <%s> element"
	stopClass          = "writes %s={ ... }: write the name class in lower case"
	stopClassItem      = "writes class item %s of type %s: %s"
	stopStyle          = "writes style={ ... }, which is removed: write { Style(\"STATIC\", \"property\", value)... } (reactive or not), a constant style=\"…\", or a class"
	stopKey            = "computes an attribute name"
	stopSpread         = "spreads templ.Attributes"
	stopContext        = "writes an attribute in the %s context"
	stopStatement      = "has a {{ }} statement the browser cannot run: %s"
	stopFor            = "has a for loop the browser cannot run: %s"
	stopInit           = "has an initializer the browser cannot run: %s"
	stopTypeSwitch     = "has a type switch: switch on a value"
	stopFallthrough    = "has a fallthrough: list the values in one case, or repeat the markup"
	stopDocType        = "writes a doctype"
	stopText           = "writes { %s }, whose type %s has no text the browser writes as fmt does"
	stopStringer       = "writes { %s }, which templ writes with %s.%s: write { %s.%s() }, or format it in the resource"
	stopMarker         = "uses %s"
	stopOutside        = "calls %s, which reads %s, a variable outside its parameters"
	stopRawText        = "calls a component inside <%s>"
	stopForeignNS      = "is inside <%s>, whose markup the browser cannot render again there"
	stopFloatComponent = "calls %s, which multiplies floating-point values: a block does not change the Go of a component"
	stopStatic         = "holds a block marked //templstack:static, which only the server renders: the whole block stays on the server; move the marked block out of this one, or, to keep its markup out of public code (a page's view renders a marked block too), mark the page //templstack:server REASON or place the markup through a shard"
	stopNoFunction     = "calls %s, whose function the generator cannot find in templ's code"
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

// blockConstructs is the construct table; docs/structurebodies.md lists it.
var blockConstructs = []blockConstruct{
	{key: "text", name: "text, white space, HTML and Go comments", cases: []string{"Texts", "Spaces"}},
	{key: "element", name: "an element, void or not, with constant attributes", cases: []string{"Elements", "ConstantAttributes"}},
	{key: "attribute", name: "an attribute { expr } of a string, int, float64 or bool, or a type based on one, in the default or URL context", cases: []string{"Escaping", "URLs", "Numbers", "Named"}},
	{key: "boolAttribute", name: "a bool attribute name?={ expr }", cases: []string{"BoolAttributes"}},
	{key: "conditionalAttribute", name: "a conditional attribute", cases: []string{"BoolAttributes", "CondAttrs"}},
	{key: "textExpr", name: "{ expr } of a string, int, float64 or bool, or a type based on one", cases: []string{"Escaping", "Numbers", "Named"}},
	{key: "if", name: "if, else if, else", cases: []string{"Branches"}},
	{key: "switch", name: "switch, with default, its tag or any case reading state", cases: []string{"Switch", "SwitchState", "SwitchDerived", "SwitchKind", "SwitchWhole"}},
	{key: "for", name: "for over a slice", cases: []string{"Rows", "RowLists"}},
	{key: "loop", name: "for over an int, for with a condition, the three-clause for", cases: []string{"Loops"}},
	{key: "declaration", name: "{{ x := expr }}", cases: []string{"Declarations"}},
	{key: "initializer", name: "an if or a switch with an initializer", cases: []string{"Initializers"}},
	{key: "statement", name: "{{ }} statements that write the template's own locals: =, op=, ++, var, if, for, switch", cases: []string{"Statements"}},
	{key: "state", name: "{{ x := State(ctx, v) }} in a keyed row or a branch", cases: []string{"RowState", "BranchState"}},
	{key: "component", name: "a call of a component of the module", cases: []string{"Components", "OtherFileComponents", "PackageComponents", "PackageStruct", "HandleParams", "PackageHandle"}},
	{key: "children", name: "a call's children and { children... } in a component: zero, one or more times, forwarded, with state", cases: []string{"Children", "ChildrenInRows", "ChildrenTwice", "ChildrenForwarded", "ChildrenState"}},
	{key: "ref", name: "{{ r := Ref(ctx) }}, its Attr spread or passed on, its methods in handlers, in a component or a keyed row", cases: []string{"Refs", "RefRows", "RefInComponent"}},
	{key: "derived", name: "{{ d := Derived(ctx, expr) }} read by text, attributes and conditions", cases: []string{"DerivedValues"}},
	{key: "spread", name: "a templ.Attributes literal with constant keys: spread, passed on, declared", cases: []string{"Spreads"}},
	{key: "generic", name: "a generic component: one form for every type argument, values of a type parameter's type passed on, a ui.Form of one read by Error, ErrorFor, Attrs, Pending and Failed", cases: []string{"Generics"}},
	{key: "componentValue", name: "a templ.Component made of a template of the module or templ.NopComponent: passed, declared, rendered with @", cases: []string{"ComponentValues"}},
	{key: "attrsArg", name: "handlers and triggers of package on, a ref's Attr and Join of attributes, passed to a component or declared, spread by it", cases: []string{"AttrArgs"}},
	{key: "formHandle", name: "a component reading a procedure, a stream, a resource or a shard its package declares, of the same or another package", cases: []string{"FormHandles", "ShardHandles"}},
	{key: "structComponent", name: "a struct of values and components written at a component's call, its component fields rendered, passed on or the struct passed on whole by the callee", cases: []string{"StructComponents"}},
	{key: "funcArg", name: "a function of the module, a function literal or a function parameter passed on, given to a component's parameter of a function type", cases: []string{"FuncArgs"}},
	{key: "valueMarker", name: "reactive text, Attr, Attrs, reading state or not", cases: []string{"Markers", "StaticAttrs"}},
	{key: "handler", name: "handlers of package on, with constant options, on.Window, on.Document, on.Event", cases: []string{"Markers", "Events"}},
	{key: "trigger", name: "on.Mount, on.Visible, on.SizeChange, on.Interval, on.Leave (with on.BeforeFetch), on.Flash, on.Failure", cases: []string{"Markers", "Triggers"}},
	{key: "classExpr", name: "class={ ... } of strings, []string, templ.KV(string, bool) and templ.Classes(...) of those", cases: []string{"Classes"}},
	{key: "toggles", name: "Class and Style", cases: []string{"Toggles"}},
	{key: "bind", name: "Bind and BindGroup, on any field and on details", cases: []string{"Binds"}},
	{key: "boundSelect", name: "the options of a bound select, OptionValue, the content of a bound textarea", cases: []string{"BoundSelects"}},
	{key: "fieldBind", name: "BindField and BindAt, on any field and on details, with Lazy or Debounce, in a keyed row", cases: []string{"FieldBinds", "FieldBindRows"}},
	{key: "guard", name: "ConfirmLeave whose message the translator translates", cases: []string{"Guards"}},
	{key: "effectKeep", name: "@Effect and Keep", cases: []string{"Markers"}},
	{key: "pageState", name: "{{ x := State(ctx, v) }} at page level", cases: []string{"PageState"}, page: true},
	{key: "pageBlock", name: "a block in the page or in a component of the module it calls", cases: []string{"PageBlocks", "ComponentBlocks", "PackageComponents"}, page: true},
	{key: "handle", name: "a resource, a procedure or a shard, read in {{ }}, an expression or a handler", cases: []string{"PageResources", "PageProcedures", "PageShardHandles"}, page: true},
	{key: "pageParams", name: "the page's parameters of type string, int, []string or *string", cases: []string{"PageParams"}, page: true},
	{key: "urlState", name: "Query and QueryFlag at page level", cases: []string{"PageQuery"}, page: true},
	{key: "stored", name: "LocalStorage, SessionStorage, Memory, Broadcast, Leader and Snapshot at page level", cases: []string{"PageStorage"}, page: true},
	{key: "island", name: "a shard placed with Component, Defer or Lazy, its fallback nil or a call of a component", cases: []string{"PageIslands"}, page: true},
	{key: "head", name: "ui.Head with title, descriptive meta and link elements, constant keys", cases: []string{"PageHead", "PageHeadTitle"}, page: true},
	{name: "a shard placed with Component, Defer or Lazy inside a block", stop: stopShardBlock},
	{key: "form", name: "a form's Attrs, Field and ErrorFor, a form's instance, a form passed to a component", cases: []string{"Forms"}},
	{name: "a form's spread on a form that is no variable", stop: stopFormValue},
	{name: "a form's Field or ErrorFor with a path the generator cannot follow", stop: stopFieldPath},
	{name: "a form's Field on a checkbox or radio whose constant value is not as its field's type writes it", stop: stopFieldOwn},
	{name: "a form's Field on a checkbox or radio whose value's type is not its field's", stop: stopFieldType},
	{name: "a form's Field on a checkbox or radio of a float64 field", stop: stopFieldFloat},
	{name: "ui.Scripts, ui.Styles", stop: stopUIHead},
	{name: "another component of package ui, as ui.Script", stop: stopUIComponent},
	{name: "ui.Head inside a block", stop: stopHeadBlock},
	{key: "notFound", name: "ui.NotFound of a call of a component of the module, or of nil", cases: []string{"NotFound"}},
	{name: "ui.Fail, ui.Redirect, ui.Moved", stop: stopDecision},
	{key: "raw", name: "@templ.Raw(s) of a string the browser computes", cases: []string{"Raw"}},
	{name: "templ.Raw of HTML the browser cannot compute", stop: stopRawValue},
	{name: "templ.Raw with errors", stop: stopRawErrors},
	{name: "Derived outside {{ d := Derived(ctx, expr) }}", stop: stopDerived},
	{name: "a Derived that reads no state", stop: stopDerivedConstant},
	{name: "attributes passed on other than a ref's Attr or a templ.Attributes literal", stop: stopAttrsValue},
	{name: "templ.Attributes from outside the block or the view", stop: stopAttrsOutside},
	{name: "attributes that may hold a handler used inside a for loop they were not made in", stop: stopAttrsLoop},
	{name: "a spread of attributes a Go function makes", stop: stopAttrsFunc},
	{name: "a component value made with attributes that may hold a handler", stop: stopAttrsMade},
	{name: "a templ.Attributes key that is not a constant attribute name", stop: stopSpreadKey},
	{name: "a templ.Attributes key in the event, style, srcset, srcdoc or animation context", stop: stopSpreadContext},
	{name: "a templ.Attributes value other than string, int, float64, bool, templ.SafeURL, templ.KV(string, bool) or nil", stop: stopSpreadValue},
	{name: "attribute text or a component value used otherwise than spread, rendered or passed on", stop: stopValueUse},
	{name: "Query, QueryFlag, LocalStorage, SessionStorage, Memory, Broadcast, Leader, Snapshot inside a block", stop: stopDeclaredBlock},
	{name: "State inside a shard", stop: stopShardState},
	{name: "State in a row without a key", stop: stopRowState},
	{name: "a component of another module", stop: stopForeign},
	{name: "a component of another package of the module whose package does not generate", stop: stopUnresolved},
	{name: "a component of another package of the module behind middleware the block's package is not behind", stop: stopGuarded},
	{name: "a component of another package of the module, with markers or without, whose code middleware guards that does not run for every request of the block or the view", stop: stopGuardedCode},
	{name: "a password input whose path or form's input type the generator cannot follow", stop: stopPasswordField},
	{name: "a component written in Go", stop: stopGoComponent},
	{name: "a component marked //templstack:server", stop: stopServerMarked},
	{name: "a component of another file or package whose body stops, named with its own stop and place", stop: stopCallee},
	{name: "children of a component value, of a marker, of a function of ui or of a function written in Go", stop: stopChildren},
	{name: "a templ.Component from outside the block or the view", stop: stopComponentOutside},
	{name: "a templ.Component in a field of a struct", stop: stopComponentField},
	{name: "a templ.Component written in Go", stop: stopComponentGo},
	{name: "templ.GetChildren written by hand", stop: stopGetChildren},
	{name: "a value of a type parameter's type read in a generic component", stop: stopTypeParam},
	{name: "a form whose type holds a type parameter read other than its Error, ErrorFor, Pending, Failed, Attrs, Progress, Sent and Total, or Reset and Cancel in a handler", stop: stopFormTypeParam},
	{name: "a recursive component", stop: stopRecursive},
	{name: "a component that renders a block of its own", stop: stopNested},
	{name: "a templ.Component value", stop: stopComponent},
	{name: "{ children... } of a block or a page", stop: stopChildrenExpr},
	{name: "<script>", stop: stopScript},
	{name: "<style>", stop: stopRaw},
	{name: "<template> with shadowrootmode, also in the constant HTML of templ.Raw, or with a spread whose names are unknown there", stop: stopShadowRoot},
	{name: "class={ ... } under another case", stop: stopClass},
	{name: "a class item other than a string, a []string, templ.KV(string, bool) or templ.Classes of those", stop: stopClassItem},
	{name: "style={ ... }", stop: stopStyle},
	{name: "a computed attribute name", stop: stopKey},
	{name: "a spread of templ.Attributes, Join", stop: stopSpread},
	{name: "an attribute in the event, srcdoc, srcset or animation context", stop: stopContext},
	{name: "a {{ }} statement the translator rejects", stop: "its message"},
	{name: "a for loop the translator rejects: a range over a map, a string, a channel or a function; a range that assigns variables declared before the loop, for i, x = range xs", stop: "its message"},
	{name: "an initializer of an if or a switch the translator rejects", stop: "its message"},
	{name: "type switch", stop: stopTypeSwitch},
	{name: "fallthrough", stop: stopFallthrough},
	{name: "doctype", stop: stopDocType},
	{name: "{ expr } or an attribute of another type", stop: stopText},
	{name: "{ expr } or an attribute of a type with a String or Error method", stop: stopStringer},
	{name: "handler options, an option or a binding option the browser cannot write; ConfirmLeave whose message the translator cannot translate", stop: stopMarker},
	{name: "a component reading variables outside its parameters", stop: stopOutside},
	{name: "a row's key, through a component, reading a local of it the parameters do not compute", stop: stopKeyLocal},
	{name: "a handle a component reads, hidden where the block passes it by a variable of the same name", stop: stopHandleShadowed},
	{name: "a component inside <textarea> or <title>", stop: stopRawText},
	{name: "a block inside <svg> or <math> (not in a foreignObject)", stop: stopForeignNS},
	{name: "a component whose float product would need a conversion in its Go", stop: stopFloatComponent},
	{name: "a capture that is not state holding a struct with an exported field the block does not read", stop: stopUnread},
	{name: "a block marked //templstack:static, in it or in a component it calls", stop: stopStatic},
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
	for _, e := range headers {
		p.framedHeader(e)
	}
	for i := range headers {
		if p.headerReads(headers[i]) {
			reads = &headers[i]
			break
		}
	}
	switch {
	case optOut != nil:
		if reads == nil && p.inBlock == 0 { // in a block the mark stops it (stopStatic)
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

func (p *implicitPass) warnAt(at parser.Position, msg string) {
	p.warns = append(p.warns, Error{File: p.f.templPath, Line: int(at.Line) + 1, Column: int(at.Col) + 1, Msg: msg})
}

// blocks builds the file's blocks: every outermost candidate whose body
// builds. It returns the edits that write BlockOpen and BlockClose around
// their statements, and warns for each candidate that does not build, whose
// nested candidates are tried in turn. A misspelled opt-out is an error
// (staticMarks).
func (r *rewriter) blocks() []edit {
	for _, n := range r.f.t.Nodes {
		if h, ok := n.(*parser.HTMLTemplate); ok {
			r.staticMarks(h.Children)
		}
	}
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
				r.warns = append(r.warns, r.templateError(c.at, c.head+fmt.Sprintf(blockStops, stop.what, stop.where)+c.tail))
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
	bb.state, bb.effects = r.holdsState([]parser.Node{n}), r.runsEffect([]parser.Node{n})
	bb.hidden = r.hidesState([]parser.Node{n})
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
	open := r.form("BlockOpen", "", append([]string{"ctx", "templ_7745c5c3_Buffer", strconv.Quote(ref)}, args...)...)
	edits := append([]edit{{r.offset(stmt.Pos()), r.offset(stmt.Pos()), r.useForms(bb) + checked(open) + "\n"}}, bb.products...)
	return append(edits, edit{r.offset(stmt.End()), r.offset(stmt.End()), "\n" + checked(r.form("BlockClose", "", "ctx", "templ_7745c5c3_Buffer"))}), nil
}

// checked returns the Go statement that runs call, a generated form that
// returns an error, and returns its error as templ's code does.
func checked(call string) string {
	return "if templ_7745c5c3_Err = " + call + "; templ_7745c5c3_Err != nil {\nreturn templ_7745c5c3_Err\n}"
}

// blockStatement returns templ's statement of the structure n in the
// generated Go (statement). It reports an internal error when there is
// none.
func (r *rewriter) blockStatement(n parser.Node, c *candidate) ast.Stmt {
	found := r.statement(n)
	if found == nil {
		r.errs = append(r.errs, r.templateError(c.at, "internal: block check and build disagree: templ's statement of this block is not in the generated Go"))
	}
	return found
}

// statement returns templ's statement of the structure n in the generated
// Go (structureStatement).
func (r *rewriter) statement(n parser.Node) ast.Stmt { return structureStatement(r.f, r.tf, r.ast, n) }

// structureStatement returns templ's statement of the structure n of f in
// file, its generated Go, of token file tf: the innermost if, for, range
// or switch statement whose header holds n's header, or nil.
func structureStatement(f *file, tf *token.File, file *ast.File, n parser.Node) ast.Stmt {
	var header parser.Expression
	switch n := n.(type) {
	case *parser.IfExpression:
		header = n.Expression
	case *parser.ForExpression:
		header = n.Expression
	case *parser.SwitchExpression:
		header = n.Expression
	}
	pos, ok := templTarget(f, tf, header)
	if !ok {
		return nil
	}
	var found ast.Stmt
	ast.Inspect(file, func(x ast.Node) bool {
		if x == nil || x.Pos() > pos || x.End() <= pos {
			return false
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
