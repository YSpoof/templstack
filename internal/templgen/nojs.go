package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// A csr=false page (design-pages-islands.md 5.3) loads no runtime: the
// server renders it, and nothing in the browser binds what it writes. So
// the page and the components it calls may not use what only the runtime
// makes work; each such construct is an error at its line, and a component
// of another package of the module that has one, or calls one that has, is
// an error at the call, naming the construct and its place. What the
// generator cannot look into is refused, since a handler in it would
// silently never run: a component of another module; a Go function that
// returns a component, attributes, a handler or a signal of rx; a shard
// whose declaration it cannot read. A Go function that returns a plain
// value may stand there. Resources, Query read by Get, forms (plain HTML
// posts), ui.Head and shards placed with Component (rendered inline, never
// again) work without it. Layouts are
// not checked: their handlers are inert on such a page.

// The errors of a csr=false page: a construct of its own (%s names it), a
// shard whose declaration cannot be read (%s its name, twice), a Go
// function that returns what cannot be checked (%s it, %s the type), a
// component of another module, one of another package that needs the
// runtime (%s its name, then what it needs), one whose package does not
// generate.
const (
	noRuntime           = "csr=false page: %s needs the browser runtime, which this page does not load"
	noRuntimeShard      = "csr=false page: the options of the shard %s cannot be read here: declare it as var %s = ui.NewShardN(NAME, fn, options…) so a page without the runtime can be checked"
	noRuntimeGo         = "csr=false page: %s is written in Go and returns %s, which a page without the runtime cannot check: write it in the template, or remove csr=false"
	noRuntimeUnchecked  = "csr=false page: calls %s, which is not a template of this module: a csr=false page cannot use it"
	noRuntimeCallee     = "csr=false page: calls %s, which %s"
	noRuntimeUnresolved = "csr=false page: calls %s, whose package does not generate: %s"
	noRuntimeComponent  = "csr=false page: %s is a component value the generator cannot check: call the component by name, or remove csr=false"
	noRuntimeAttrs      = "csr=false page: %s are attributes the generator cannot check: write them in the template, or remove csr=false"
)

// runtimeOnly are the functions of package rx that only the runtime makes
// work.
var runtimeOnly = []string{
	"State", "LiveState", "Derived", "LocalStorage", "SessionStorage", "Memory", "Broadcast", "Leader", "Snapshot",
	"Effect", "Keep", "Ref", "ConfirmLeave", "Bind", "BindGroup", "BindAt", "BindField",
}

// need is what a call in a template needs that a csr=false page lacks: a
// construct of the runtime (what, as "on.Click"), a shard whose
// declaration cannot be read (shard), a call that cannot be checked (call,
// as written: a Go function with the type it returns, or a component of
// another module), or a component of another package of the module (call,
// its qualified name and its package's directory), which the facts of
// that package tell.
type need struct {
	what, shard, call, returns, qualified, dir string
	// value is a component (or, with attrs, attributes) that reaches the
	// template without a call, as written (nojsvalues.go).
	value string
	attrs bool
}

// text returns the error of n, not a component of another package of the
// module, at a csr=false page's own line.
func (n need) text() string {
	switch {
	case n.what != "":
		return fmt.Sprintf(noRuntime, n.what)
	case n.value != "" && n.attrs:
		return fmt.Sprintf(noRuntimeAttrs, n.value)
	case n.value != "":
		return fmt.Sprintf(noRuntimeComponent, n.value)
	case n.shard != "":
		return fmt.Sprintf(noRuntimeShard, n.shard, n.shard)
	case n.returns != "":
		return fmt.Sprintf(noRuntimeGo, n.call, n.returns)
	}
	return fmt.Sprintf(noRuntimeUnchecked, n.call)
}

// clause returns n as the fact of a component another package's page
// calls names it: what the component does, and why the page cannot have
// it.
func (n need) clause() (string, string) {
	switch {
	case n.what != "":
		return "uses " + n.what, "it needs the browser runtime, which this page does not load"
	case n.value != "" && n.attrs:
		return "spreads " + n.value + ", attributes the generator cannot check", "write them in the template, or remove csr=false"
	case n.value != "":
		return "renders " + n.value + ", a component value the generator cannot check", "call the component by name, or remove csr=false"
	case n.shard != "":
		return "places the shard " + n.shard + ", whose options cannot be read", "declare it as var " + n.shard + " = ui.NewShardN(NAME, fn, options…) so a page without the runtime can be checked"
	case n.returns != "":
		return "calls " + n.call + ", which is written in Go and returns " + n.returns, "a page without the runtime cannot check it: write it in the template, or remove csr=false"
	}
	return "calls " + n.call + ", which is not a template of this module", "a csr=false page cannot use it"
}

// runtimeFact is what a template needs, in call order, up to its first
// construct of the runtime, each with its place from the module's root:
// kept for the csr=false pages of other packages (keepRuntimeFact).
type runtimeFact []placedNeed

type placedNeed struct {
	need
	where string
}

// noRuntimeChecks reports, as errors, each construct of the page function
// fd and of the components of the package it calls, each followed once,
// that needs the runtime, and each call of a component of another package
// that needs it or cannot be checked.
func (r *rewriter) noRuntimeChecks(fd *ast.FuncDecl) {
	r.needs(fd, func(o *rewriter, pos token.Pos, n need) bool {
		switch {
		case n.qualified == "":
			o.errorOnce(pos, n.text())
		default:
			g := o.f.gen
			if err := g.generated(n.dir); err != nil {
				o.errorOnce(pos, fmt.Sprintf(noRuntimeUnresolved, n.call, firstLine(err)))
			} else if text, ok := g.runtimeUse(n.qualified, map[string]bool{}); !ok {
				o.errorOnce(pos, need{call: n.call, returns: n.returns}.text()) // written in Go
			} else if text != "" {
				o.errorOnce(pos, fmt.Sprintf(noRuntimeCallee, n.call, text))
			}
		}
		return true
	})
}

// keepRuntimeFact keeps the fact of the template h of r, qualified as name,
// in a package rel from the module's root.
func (g *Generator) keepRuntimeFact(name string, r *rewriter, h *parser.HTMLTemplate, rel string) {
	fd := r.templateDecl(h)
	if fd == nil {
		return
	}
	var fact runtimeFact
	r.needs(fd, func(o *rewriter, pos token.Pos, n need) bool {
		fact = append(fact, placedNeed{n, rooted(rel, o.where(pos))})
		return n.qualified != "" // the first construct or unchecked call ends it
	})
	if g.runtimeFacts == nil {
		g.runtimeFacts = map[string]runtimeFact{}
	}
	g.runtimeFacts[name] = fact
}

// runtimeUse returns what the template qualified, or a component it
// calls, needs that a csr=false page lacks, as "uses on.Click (at
// kit/card.templ:3:4): REASON", "" for nothing; false when qualified is no
// template of a package generated. seen holds the templates followed.
func (g *Generator) runtimeUse(qualified string, seen map[string]bool) (string, bool) {
	fact, ok := g.runtimeFacts[qualified]
	if !ok || seen[qualified] {
		return "", ok
	}
	seen[qualified] = true
	for _, n := range fact {
		at := " (at " + n.where + "): "
		if n.qualified == "" {
			clause, reason := n.clause()
			return clause + at + reason, true
		}
		if err := g.generated(n.dir); err != nil {
			return "calls " + n.call + ", whose package does not generate" + at + firstLine(err), true
		}
		text, ok := g.runtimeUse(n.qualified, seen)
		switch {
		case !ok: // written in Go
			clause, reason := need{call: n.call, returns: n.returns}.clause()
			return clause + at + reason, true
		case text != "":
			return text, true
		}
	}
	return "", true
}

// needs calls yield with each need of the function fd and of the
// components of the package it calls, each followed once, with the
// rewriter of its file and its position, until yield returns false.
func (r *rewriter) needs(fd *ast.FuncDecl, yield func(o *rewriter, pos token.Pos, n need) bool) {
	seen := map[*ast.FuncDecl]bool{}
	more := true
	var walk func(r *rewriter, fd *ast.FuncDecl)
	walk = func(r *rewriter, fd *ast.FuncDecl) {
		if fd == nil || seen[fd] {
			return
		}
		seen[fd] = true
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !more {
				return more
			}
			if x, c, ok := r.valueUse(call); ok {
				more = yield(r, x.Pos(), c)
				return more
			}
			if c, ok := r.runtimeConstruct(call); ok {
				more = yield(r, call.Pos(), c)
				return more
			}
			if x, c, ok := r.passedValue(call); ok {
				more = yield(r, x.Pos(), c)
				return more
			}
			if id := identOf(ast.Unparen(call.Fun)); id != nil {
				if owner, h := r.owner(id); h != nil {
					walk(owner, owner.templateDecl(h))
					return more
				}
			}
			if c, ok := r.goCall(call); ok {
				more = yield(r, call.Pos(), c)
			}
			return more
		})
	}
	walk(r, fd)
}

// noRuntimeFramework are the packages whose functions a csr=false page may
// call: templ's, and the framework's, whose constructs of the runtime
// runtimeConstruct names.
var noRuntimeFramework = []string{templPath, uiPath, genPath, rxPath, refPath, onPath}

// frameworkFunc reports whether fn is a function of templ or of the
// framework (noRuntimeFramework).
func frameworkFunc(fn *types.Func) bool {
	return fn.Pkg() != nil && (slices.Contains(noRuntimeFramework, fn.Pkg().Path()) || strings.HasPrefix(fn.Pkg().Path(), templPath+"/"))
}

// goCall returns the need of call when it calls a function, not a template
// of the file's package, that returns what the check cannot look into: a
// component (of another package of the module: its facts tell; written in
// Go; of another module), attributes or a handler (templ.Attributes,
// templ.Attributer), or a value of a type of package rx (a signal). A
// function of templ or of the framework, and one that returns a plain
// value, need nothing.
func (r *rewriter) goCall(call *ast.CallExpr) (need, bool) {
	info := r.pkg.Info
	t := info.TypeOf(call)
	if t == nil || info.Types[call.Fun].IsType() || !r.uncheckable(t) {
		return need{}, false
	}
	fn := funcOf(info, call)
	if fn != nil && frameworkFunc(fn) {
		return need{}, false
	}
	n := need{call: types.ExprString(call.Fun), returns: types.TypeString(t, func(p *types.Package) string { return p.Name() })}
	if fn == nil || fn.Pkg() == nil || fn.Pkg() == r.pkg.Types || fn.Signature().Recv() != nil || !isNamed(t, templPath, "Component") {
		return n, true // written in Go
	}
	if g := r.f.gen; g == nil {
		return need{call: n.call}, true
	} else if dir := g.loader.Dir(fn.Pkg()); r.sameModule(fn.Pkg().Path(), dir) {
		n.qualified, n.dir = fn.Pkg().Path()+"."+fn.Name(), dir // a template, or written in Go
		return n, true
	}
	return need{call: n.call}, true // of another module
}

// uncheckable reports whether t is a type whose values the csr=false check
// cannot look into: a component (componentType), attributes
// (attributesType) or a type of package rx.
func (r *rewriter) uncheckable(t types.Type) bool {
	if n, ok := types.Unalias(t).(*types.Named); ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == rxPath {
		return true
	}
	return r.componentType(t) || r.attributesType(t)
}

// runtimeConstruct returns the need of call when it is a construct that
// needs the runtime: a function of package on, one of rx's runtimeOnly or
// a handle's Use (storedhandle.go), a shard placed with Defer or Lazy, or with Component when it is live or
// its declaration cannot be read.
func (r *rewriter) runtimeConstruct(call *ast.CallExpr) (need, bool) {
	info := r.pkg.Info
	if handle, kind := placement(info, call); handle != nil {
		words, stop := r.shardWords(handle)
		switch {
		case kind == "defer" || kind == "lazy":
			return need{what: types.ExprString(call.Fun)}, true
		case stop != "":
			return need{shard: types.ExprString(handle)}, true
		case words[0] == '[':
			return need{what: "the shard " + types.ExprString(handle) + ", with Live, Every or Debounce,"}, true
		}
		return need{}, false
	}
	fn := funcOf(info, call)
	switch {
	case isStoredUse(info, call) || useType(info, call) == "SnapshotHandle": // as Snapshot (runtimeOnly)
		return need{what: types.ExprString(call.Fun)}, true
	case fn == nil || fn.Pkg() == nil:
	case fn.Pkg().Path() == onPath:
		return need{what: "on." + fn.Name()}, true
	case fn.Pkg().Path() == rxPath && slices.Contains(runtimeOnly, fn.Name()):
		return need{what: fn.Name()}, true
	}
	return need{}, false
}

// firstLine returns the first line of err's text.
func firstLine(err error) string {
	line, _, _ := strings.Cut(err.Error(), "\n")
	return line
}

// errorOnce is errorAt, unless the file has that error already: a
// component called by two pages is checked for each.
func (r *rewriter) errorOnce(pos token.Pos, msg string) {
	n := len(r.errs)
	r.errorAt(pos, msg)
	if slices.Contains(r.errs[:n], r.errs[n]) {
		r.errs = r.errs[:n]
	}
}
