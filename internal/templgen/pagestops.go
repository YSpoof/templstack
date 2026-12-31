package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// Every stop of a page (templstack generate -explain=all): the page check
// in a mode that goes on after a stop. The builder records each stop in a
// stopSet instead of stopping, so that a page's list holds every construct
// that keeps its view from being written, each with a class for counting.
// A call of a component of another file or package of the module is
// followed: that component's own stops are listed below the call. The mode
// measures; it changes nothing that is generated.
//
// The builder goes on after a stop except where it cannot declare the
// variables of what follows: it skips the body of a for loop other than a
// range over a slice, of an if or switch with an initial statement, of a
// type switch and of a loop whose rows declare state without a key. A node
// whose building panics counts one stop, of class skipped, and its subtree
// is skipped.

// Stop is one construct that keeps a page from having a view.
type Stop struct {
	// Class names the kind of the stop, for counting (stopClasses).
	Class string `json:"class"`
	// Text is the stop as -explain writes it after "server: ", without its
	// place.
	Text string `json:"text"`
	// File, Line and Col are its place: the file's absolute path, 1-based.
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
	// Calls is, for a call of a component of another file or package, that
	// component, qualified by its package's import path.
	Calls string `json:"calls,omitempty"`
	// Under are the components of other files and packages whose bodies
	// hold the stop, outermost first; none for the page's own.
	Under []string `json:"under,omitempty"`
	// dir is the directory of the package of Calls.
	dir string
}

// stopClasses gives each stop's text its class: the first whose format
// matches it, or otherStop. Reads of a request's context or values are
// classed where they stop (exprClass); a defect of the builder is classed
// skipped where it is caught, and a page written in Go goPage by the
// command, which lists it.
var stopClasses = []struct{ class, format string }{
	{"callee", stopCallee}, // first: the callee's stop is in its text
	{"server", StopServer},
	{"csrFalse", StopNoRuntime},
	{"serverComponent", stopServerMarked},
	{"paramType", stopParamText},
	{"paramType", stopParamPointer},
	{"paramType", stopParamType},
	{"pageLocal", stopPageLocal},
	{"packageVar", stopPackageVar},
	{"handle", stopHandle},
	{"float", stopFloatPage},
	{"float", stopFloatComponent},
	{"shard", stopShard},
	{"shard", stopShardBlock},
	{"shardDecl", stopShardDecl},
	{"shardDecl", stopShardHeld},
	{"shardDecl", stopShardName},
	{"shardDecl", stopShardOption},
	{"eventName", stopEventName},
	{"shardFallback", stopShardFallback},
	{"shard", stopShardState},
	{"form", stopFormSpread},
	{"form", stopFormValue},
	{"form", stopFieldPath},
	{"form", stopFieldOwn},
	{"form", stopFieldType},
	{"form", stopFieldFloat},
	{"genericComponent", stopFieldGeneric},
	{"genericComponent", stopFormTypeParam},
	{"password", stopPasswordField},
	{"uiHead", stopUIHead},
	{"uiComponent", stopUIComponent},
	{"headBlock", stopHeadBlock},
	{"headChild", "calls ui.Head with %s"},
	{"fail", stopDecision},
	{"derived", stopDerived},
	{"derived", stopDerivedConstant},
	{"attrsSpread", stopAttrsValue},
	{"attrsSpread", stopAttrsOutside},
	{"attrsSpread", stopAttrsLoop},
	{"attrsSpread", stopAttrsFunc},
	{"attrsSpread", stopAttrsMade},
	{"attrsSpread", stopSpreadKey},
	{"attrsSpread", stopSpreadContext},
	{"attrsSpread", stopSpreadValue},
	{"componentValue", stopValueUse},
	{"query", fmt.Sprintf(stopDeclaredBlock, "Query")},
	{"query", fmt.Sprintf(stopDeclaredBlock, "QueryFlag")},
	{"storage", fmt.Sprintf(stopDeclaredBlock, "LocalStorage")},
	{"storage", fmt.Sprintf(stopDeclaredBlock, "SessionStorage")},
	{"storage", fmt.Sprintf(stopDeclaredBlock, "Memory")},
	{"storage", fmt.Sprintf(stopDeclaredBlock, "Broadcast")},
	{"storage", fmt.Sprintf(stopDeclaredBlock, "Leader")},
	{"snapshot", fmt.Sprintf(stopDeclaredBlock, "Snapshot")},
	{"query", fmt.Sprintf(stopInlinePartial, "Query", "Query")},
	{"query", fmt.Sprintf(stopInlinePartial, "QueryFlag", "QueryFlag")},
	{"storage", fmt.Sprintf(stopInlinePartial, "LocalStorage", "LocalStorage")},
	{"storage", fmt.Sprintf(stopInlinePartial, "SessionStorage", "SessionStorage")},
	{"storage", fmt.Sprintf(stopInlinePartial, "Memory", "Memory")},
	{"storage", fmt.Sprintf(stopInlinePartial, "Broadcast", "Broadcast")},
	{"storage", fmt.Sprintf(stopInlinePartial, "Leader", "Leader")},
	{"snapshot", fmt.Sprintf(stopInlinePartial, "Snapshot", "Snapshot")},
	{"query", fmt.Sprintf(stopDeclaredRepeated, "Query", "Query")},
	{"query", fmt.Sprintf(stopDeclaredRepeated, "QueryFlag", "QueryFlag")},
	{"snapshot", fmt.Sprintf(stopDeclaredRepeated, "Snapshot", "Snapshot")},
	{"rowState", stopRowState},
	{"declared", stopDeclared},
	{"rawHtml", fmt.Sprintf(stopForeign, "templ.%s")},
	{"rawHtml", stopRawValue},
	{"rawHtml", stopRawErrors},
	{"foreignComponent", stopForeign},
	{"unresolved", stopUnresolved},
	{"guarded", stopGuarded},
	{"guardedCode", stopGuardedCode},
	{"guardedCode", stopGuardedShard},
	{"guardedCode", stopTreeUnread},
	{"guardedCode", stopTreeUnreadShard},
	{"goComponent", stopGoComponent},
	{"children", stopChildren},
	{"children", stopChildrenExpr},
	{"componentValue", stopComponentField},
	{"componentValue", stopComponentOutside},
	{"componentValue", stopComponentGo},
	{"componentValue", stopStructPart},
	{"componentValue", stopStructValue},
	{"componentValue", stopStructShape},
	{"componentValue", stopStructField},
	{"children", stopGetChildren},
	{"genericComponent", stopTypeParam},
	{"recursive", stopRecursive},
	{"nestedBlock", stopNested},
	{"rawHtml", stopComponent},
	{"script", stopScript},
	{"styleElement", stopRaw},
	{"shadowRoot", stopShadowRoot},
	{"classExpr", stopClass},
	{"classItem", stopClassItem},
	{"styleExpr", stopStyle},
	{"attrName", stopKey},
	{"attrsSpread", stopSpread},
	{"attrContext", stopContext},
	{"stmt", stopStatement},
	{"forLoop", stopFor},
	{"initStmt", stopInit},
	{"typeSwitch", stopTypeSwitch},
	{"fallthrough", stopFallthrough},
	{"doctype", stopDocType},
	{"textType", stopText},
	{"textType", stopStringer},
	{"marker", stopMarker},
	{"outsideVar", stopOutside},
	{"outsideVar", stopKeyLocal},
	{"handleShadowed", stopHandleShadowed},
	{"rawText", stopRawText},
	{"foreignNS", stopForeignNS},
	{"unread", stopUnread},
	{"static", stopStatic},
	{"ctxRead", stopCtx},
	{"requestRead", stopRequest},
	{"expr", exprStop + "%s"},
}

// exprStop starts the stop of an expression the translator rejects.
const exprStop = "has an expression the browser cannot run: "

// classPatterns are the formats of stopClasses as anchored expressions.
var classPatterns = func() []*regexp.Regexp {
	verb := regexp.MustCompile(`%[sdvT]`)
	list := make([]*regexp.Regexp, len(stopClasses))
	for i, c := range stopClasses {
		parts := verb.Split(c.format, -1)
		for j := range parts {
			parts[j] = regexp.QuoteMeta(parts[j])
		}
		list[i] = regexp.MustCompile(`(?s)^` + strings.Join(parts, ".*") + `$`)
	}
	return list
}()

// classOf returns the class of the stop text; an expression's by the types
// its message names when the stop did not class it by what it reads.
func classOf(text string) string {
	for i, p := range classPatterns {
		switch {
		case !p.MatchString(text):
			continue
		case stopClasses[i].class != "expr":
		case strings.Contains(text, "*http.Request"), strings.Contains(text, "url.Values"), strings.Contains(text, "Request(ctx)"):
			return "requestRead"
		case strings.Contains(text, "context.Context"):
			return "ctxRead"
		}
		return stopClasses[i].class
	}
	return "otherStop"
}

// typeClass returns requestRead for a value of the request (its URL, its
// form values, its header), ctxRead for a context, else "".
func typeClass(t types.Type) string {
	switch {
	case t == nil:
	case isNamed(t, "net/http", "Request", "Header"), isNamed(t, "net/url", "Values", "URL"):
		return "requestRead"
	case isNamed(t, "context", "Context"):
		return "ctxRead"
	}
	return ""
}

// exprClass returns the class of a stop at the expression x by the values
// it reads: requestRead before ctxRead, else "".
func exprClass(info *types.Info, x ast.Node) string {
	class := ""
	ast.Inspect(x, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && slices.Contains(pageSignals, rxCall(info, call)) {
			// A page signal's ctx is not a read of the request
			// (inlinesignal.go); its key and initial are classed.
			for _, a := range call.Args[1:] {
				if c := exprClass(info, a); c != "" && class != "requestRead" {
					class = c
				}
			}
			return false
		}
		if e, ok := n.(ast.Expr); ok && class != "requestRead" {
			if c := typeClass(info.TypeOf(e)); c != "" {
				class = c
			}
		}
		return class != "requestRead"
	})
	return class
}

// outermostAt returns the outermost node of x that starts at pos, or x.
func outermostAt(x ast.Node, pos token.Pos) ast.Node {
	var found ast.Node
	ast.Inspect(x, func(n ast.Node) bool {
		if n != nil && n.Pos() == pos && found == nil {
			found = n
		}
		return found == nil && n != nil && n.Pos() <= pos && pos < n.End()
	})
	if found == nil {
		return x
	}
	return found
}

// stopSet collects the stops of one template of r's file, each once.
type stopSet struct {
	r       *rewriter
	pkgPath string // the import path of r's package
	stops   []Stop
}

// add adds s at where, a place as the builder writes it (placed).
func (set *stopSet) add(s Stop, where string) {
	s = placed(s, filepath.Dir(set.r.f.templPath), where)
	if !slices.ContainsFunc(set.stops, func(o Stop) bool {
		return o.Text == s.Text && o.File == s.File && o.Line == s.Line && o.Col == s.Col
	}) {
		set.stops = append(set.stops, s)
	}
}

// placed returns s at where, a place as the builder of a file of dir
// writes it: FILE:L:C, the file's base name for one of the package, its
// path from the module's root for another; with its class by its text when
// it has none.
func placed(s Stop, dir, where string) Stop {
	rest, col := cutLast(where)
	name, line := cutLast(rest)
	s.Line, _ = strconv.Atoi(line)
	s.Col, _ = strconv.Atoi(col)
	if strings.Contains(name, "/") {
		dir = moduleRoot(dir)
	}
	s.File = filepath.Join(dir, filepath.FromSlash(name))
	if s.Class == "" {
		s.Class = classOf(s.Text)
	}
	return s
}

// cutLast cuts s at its last colon.
func cutLast(s string) (before, after string) {
	i := strings.LastIndexByte(s, ':')
	if i < 0 {
		return s, ""
	}
	return s[:i], s[i+1:]
}

// callStop adds the stop what of a call at at of the component obj of
// another file or package, which Generator.Stops follows.
func (set *stopSet) callStop(at parser.Position, what string, obj types.Object) {
	s := Stop{Text: what}
	if fn, ok := obj.(*types.Func); ok && fn != nil && fn.Pkg() != nil {
		path := fn.Pkg().Path()
		if fn.Pkg() == set.r.pkg.Types {
			path = set.pkgPath // checked under another path
		}
		s.Calls = path + "." + fn.Name()
		s.dir = filepath.Dir(set.r.pkg.Fset.Position(fn.Pos()).Filename)
	}
	set.add(s, set.r.place(at))
}

// collectCall is componentFunc for a builder that collects every stop, of
// the form fn of the component of h of another file, owner's: the form is
// built as always; when it stops, the call is a stop, which Stops follows
// to list the component's own.
func (bb *blockBuilder) collectCall(fn string, owner *rewriter, h *parser.HTMLTemplate, at parser.Position, body func(cb *blockBuilder) string) string {
	name := templateName(h)
	switch f := owner.formOf(formKey{fn, bb.page}, h, body, nil); {
	case f.server != "":
		bb.fail(at, fmt.Sprintf(stopServerMarked, name, f.server))
	case f.stop != nil:
		bb.failCall(at, fmt.Sprintf(stopCallee, name, f.stop.what), owner.pkg.Types.Scope().Lookup(name))
	case f.floats:
		bb.fail(at, fmt.Sprintf(stopFloatComponent, name))
	}
	return ""
}

// templateStops returns the stops of each template of the file, by its
// function qualified by pkgPath: for a page those of its view, for any
// other template those it has as a component a page calls. It leaves the
// rewriter's errors and warnings as they were.
func (r *rewriter) templateStops(pkgPath string) map[string][]Stop {
	errs, warns := len(r.errs), len(r.warns)
	defer func() { r.errs, r.warns = r.errs[:errs], r.warns[:warns] }()
	stops := map[string][]Stop{}
	for _, n := range r.f.t.Nodes {
		h, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		if fd := r.templateDecl(h); fd != nil {
			set := &stopSet{r: r, pkgPath: pkgPath}
			set.collect(h, fd)
			stops[pkgPath+"."+fd.Name.Name] = set.stops
		}
	}
	return stops
}

// collect adds the stops of the template h, whose function is fd.
func (set *stopSet) collect(h *parser.HTMLTemplate, fd *ast.FuncDecl) {
	r := set.r
	defer func() {
		if p := recover(); p != nil {
			set.add(Stop{Class: "skipped", Text: fmt.Sprintf(stopDefect, p)}, r.place(h.Range.From))
		}
	}()
	if !hasDirective(fd.Doc, "templstack:page") && hasDirective(fd.Doc, serverDirective) {
		set.add(Stop{Text: StopServer}, r.place(h.Range.From))
		return
	}
	if !hasDirective(fd.Doc, "templstack:page") {
		built := map[string]*builtComponent{}
		bb := &blockBuilder{r: r, c: &candidate{at: h.Expression.Range.From}, built: &built, called: map[string]bool{}, page: true, all: set}
		bb.componentRef(r, h, h.Expression.Range.From)
		return
	}
	if _, ok := r.serverMark(fd); ok {
		set.add(Stop{Text: StopServer}, r.place(h.Range.From))
	}
	if pageMode(fd.Doc) == modeCSROff {
		set.add(Stop{Text: StopNoRuntime}, r.place(h.Range.From))
		return
	}
	for _, s := range r.paramStops(fd) {
		set.add(Stop{Text: s.what}, s.where)
	}
	bb := r.pageBuilder(h, fd)
	bb.all = set
	bb.build(h)
}

// CollectStops turns on, for the packages generated after it, the
// collection of every stop of every template (Stops); without it, only the
// templates of files with a page that stops or is marked //templstack:server
// are collected, for the universal rule (Violations). What is generated
// stays the same.
func (g *Generator) CollectStops() {
	g.collectAll = true
}

// Stops returns every stop of the template component, qualified by its
// package's import path, collected (CollectStops), and, after
// CollectStops, below each call of a component of another file or package
// of its module the stops of that component, each component followed once. A package no run generated is
// generated here, in memory. A call that cannot be followed gets one stop
// below it: goComponent for a component written in Go, unresolved for one
// whose package does not generate. A component of another module is not
// followed.
func (g *Generator) Stops(component string) []Stop {
	var out []Stop
	seen := map[string]bool{component: true}
	var follow func(name string, under []string)
	follow = func(name string, under []string) {
		for _, s := range g.stops[name] {
			s.Under = under
			out = append(out, s)
			if !g.collectAll || s.Calls == "" || seen[s.Calls] || moduleRoot(s.dir) != moduleRoot(filepath.Dir(s.File)) {
				continue
			}
			seen[s.Calls] = true
			below := append(slices.Clone(under), s.Calls)
			if _, ok := g.stops[s.Calls]; !ok {
				if _, done := g.loaded[s.dir]; !done {
					_, g.loaded[s.dir] = g.generateAside(s.dir)
				}
			}
			if _, ok := g.stops[s.Calls]; ok {
				follow(s.Calls, below)
				continue
			}
			u := Stop{Class: "goComponent", Text: s.Calls + " is written in Go", File: s.File, Line: s.Line, Col: s.Col, Under: below}
			if err := g.loaded[s.dir]; err != nil {
				u.Class, u.Text = "unresolved", "the package of "+s.Calls+" does not generate: "+firstLine(err)
			}
			out = append(out, u)
		}
	}
	follow(component, nil)
	return out
}
