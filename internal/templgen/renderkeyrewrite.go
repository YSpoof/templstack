package templgen

import (
	"fmt"
	"go/ast"
	"maps"
	"slices"
)

// The rewrite's side of render keys (renderkeys.go): once every file of the
// package was walked and its blocks built, a traced signal's uses are
// judged across the components it is given to and the blocks that stop.

// RenderKey is a key of URL state that is a render key (docs/urlstate.md),
// as templstack generate -explain lists it: the key, the place of its Query
// or QueryFlag call (File absolute, Line and Col 1-based), and the use the
// browser does not follow that makes it one, with its place.
type RenderKey struct {
	Key       string `json:"key"`
	Component string `json:"-"`
	File      string `json:"file"`
	Line      int    `json:"line"`
	Col       int    `json:"col"`
	// Use is that use as written and what it is: "page.Get(), a read in a
	// statement", "v.Get() in Results, the seed of State shown", or why,
	// for a block that stops or a component the generator does not read.
	Use     string `json:"use"`
	UseFile string `json:"useFile"`
	UseLine int    `json:"useLine"`
	UseCol  int    `json:"useCol"`
}

// RenderKeys returns the render keys of the templates of the packages
// generated so far, by component (as Verdicts names them), each in source
// order.
func (g *Generator) RenderKeys() map[string][]RenderKey {
	out := map[string][]RenderKey{}
	for _, path := range slices.Sorted(maps.Keys(g.renderKeys)) {
		for _, k := range g.renderKeys[path] {
			out[k.Component] = append(out[k.Component], k)
		}
	}
	return out
}

// renderReason returns the first use of v, a signal traced in the file of
// r, that the browser does not follow, through the Derived values of it
// and the components it is given to, or nil when every use is followed.
func (r *rewriter) renderReason(v *signalVar) *keyUse {
	if v.resolved || v.resolving {
		return v.use
	}
	v.resolving = true
	use := v.read
	for _, n := range v.blocks {
		if pb := r.pageBlocks[n]; use == nil && pb != nil && pb.stop != nil {
			at := r.f.candidates[n].at
			use = &keyUse{text: "a read in a block that stops, which the server alone renders", at: Error{File: r.f.templPath, Line: int(at.Line) + 1, Column: int(at.Col) + 1}}
		}
	}
	for _, to := range v.passes {
		if use == nil {
			use = r.passReason(to)
		}
	}
	for _, d := range v.dependents {
		if use == nil {
			use = r.renderReason(d)
			if use != nil && use.what != "" {
				through := *use
				through.what += ", through " + d.name + ", a Derived of it"
				use = &through
			}
		}
	}
	v.resolving, v.resolved, v.use = false, true, use
	return use
}

// passReason returns why a signal given to the component to is a render
// key: the component's own first use of the parameter the browser does not
// follow; or, conservatively, that the generator does not read the
// component (one of another package or module, a method, a component
// value), unread true.
func (r *rewriter) passReason(to passedTo) *keyUse {
	cannot := &keyUse{text: fmt.Sprintf("given to %s, which the generator does not read (a component of another package or module, a method or a component value)", to.text), at: to.at, unread: true}
	owner := r.pf.owners[to.name]
	if to.unread || to.other || owner == nil || owner.f.renderKeys == nil {
		return cannot
	}
	params := owner.f.renderKeys.params[to.name]
	if to.index >= len(params) || params[to.index] == nil {
		return cannot
	}
	if use := owner.renderReason(params[to.index]); use != nil {
		in := *use
		in.text += " in " + to.name
		return &in
	}
	return nil
}

// renderKey reports whether call, a Query or QueryFlag call of the file,
// declares a render key.
func (r *rewriter) renderKey(call *ast.CallExpr) bool {
	if r.f.renderKeys == nil {
		return false
	}
	at := r.source(call.Pos())
	for _, v := range r.f.renderKeys.keys {
		if v.at == at {
			return r.renderReason(v) != nil
		}
	}
	return false
}

// renderKeyEdits returns the edits that write each Query and QueryFlag call
// of a render key as templstackref.RenderKey(call), adds the warnings of
// the Sets of render keys and the fields bound to them, and records the
// file's render keys in the generator (RenderKeys).
func (r *rewriter) renderKeyEdits() []edit {
	r.recordRenderKeys()
	if r.f.renderKeys == nil {
		return nil
	}
	var edits []edit
	ast.Inspect(r.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if name := rxCall(r.pkg.Info, call); (name == "Query" || name == "QueryFlag") && r.renderKey(call) {
			start, end := r.offset(call.Pos()), r.offset(call.End())
			edits = append(edits, edit{start, start, refAlias + ".RenderKey("}, edit{end, end, ")"})
		}
		return true
	})
	for _, w := range r.f.renderKeys.warns {
		use := r.renderReason(w.v)
		switch {
		case use == nil:
			continue
		case use.unread:
			w.at.Msg = fmt.Sprintf(unreadFormats[w.format], w.name, w.v.key, use.text)
		case use.peek != "":
			w.at.Msg = fmt.Sprintf(seedFormats[w.format], w.name, w.v.key, use.text, use.peek)
		default:
			w.at.Msg = fmt.Sprintf(w.format, w.name, w.v.key, use.text)
		}
		r.warns = append(r.warns, w.at)
	}
	return edits
}

// recordRenderKeys replaces the render keys the generator holds for the
// file with those it declares now.
func (r *rewriter) recordRenderKeys() {
	g := r.f.gen
	if g == nil {
		return
	}
	delete(g.renderKeys, r.f.templPath)
	if r.f.renderKeys == nil {
		return
	}
	for _, v := range r.f.renderKeys.keys {
		use := r.renderReason(v)
		if use == nil {
			continue
		}
		text := use.text
		if use.what != "" {
			text += ", " + use.what
		}
		if g.renderKeys == nil {
			g.renderKeys = map[string][]RenderKey{}
		}
		g.renderKeys[r.f.templPath] = append(g.renderKeys[r.f.templPath], RenderKey{
			Key: v.key, Component: r.pkgPath + "." + v.template, File: r.f.templPath, Line: int(v.at.line) + 1, Col: int(v.at.col) + 1,
			Use: text, UseFile: use.at.File, UseLine: use.at.Line, UseCol: use.at.Column,
		})
	}
}
