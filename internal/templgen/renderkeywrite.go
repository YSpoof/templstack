package templgen

import (
	"cmp"
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
)

// The writes of render keys (docs/urlstatewrites.md): a Set of one, or a field
// bound to one, writes the address, and the page is rendered again for it
// (browser/navigateRefresh.js). That costs a request per change, so
// templstack generate -explain names each write under the key it writes
// (RenderKey.Writes): in the template that declares the key, in a component
// of the package the key is given to, and in a layout around the template,
// which shares the key with it through one handle (rx.NewQueryState,
// NewQueryFlagState). Only the route tree knows the last: each template's
// facts about handles are kept when its package is generated (a layout's
// are found once for all its pages), and the tree's chains join them.

// RenderKeyWrite is a write of a render key: a Set, or a field bound to the
// key, as written ("q.Set", "Bind(q)"), with its place (File absolute,
// Line and Col 1-based). Typed tells a field that writes on each change of
// its text, which Lazy or Debounce would hold back; Chosen one that writes
// once per choice, which takes neither: a select, a checkbox, a radio
// button.
type RenderKeyWrite struct {
	Write string `json:"write"`
	File  string `json:"file"`
	Line  int    `json:"line"`
	Col   int    `json:"col"`

	Typed, Chosen bool `json:"-"`
}

// keyPlace is the place of a key's declaration, which names the key: that of
// its RenderKey.
type keyPlace struct {
	file      string
	line, col int
}

// placedWrite is a write of the key declared at key.
type placedWrite struct {
	key   keyPlace
	write RenderKeyWrite
}

// handleFact is what the template named template does with a key: declares
// it at key, through handle ("" for a direct call), where the frame counts
// it with framed (layoutframe.go), or writes it through the handle (write).
type handleFact struct {
	template, handle string
	key              keyPlace
	framed           bool
	write            *RenderKeyWrite
}

// treeFacts are what a route tree's chains tell of its render keys: their
// writes in layouts, and the keys a layout reads where its frame counts
// them.
type treeFacts struct {
	writes  []placedWrite
	layouts map[keyPlace]bool
}

// keyAt returns the place of v, a key of the file, as its RenderKey has it.
func (r *rewriter) keyAt(v *signalVar) keyPlace {
	return keyPlace{r.f.templPath, int(v.at.line) + 1, int(v.at.col) + 1}
}

// recordKeyWrites replaces the writes the generator holds for the file:
// those of keys of the package, also through a parameter of a component the
// key is given to, and its facts for the route tree.
func (r *rewriter) recordKeyWrites() {
	g := r.f.gen
	if g == nil {
		return
	}
	delete(g.keyWrites, r.f.templPath)
	delete(g.handleFacts, r.f.templPath)
	if r.f.renderKeys == nil {
		return
	}
	var writes []placedWrite
	var facts []handleFact
	for _, v := range r.f.renderKeys.keys {
		facts = append(facts, handleFact{template: r.qualified(v.template), handle: v.handle, key: r.keyAt(v), framed: r.framed(v, map[*signalVar]bool{})})
	}
	for _, w := range r.f.renderKeys.writes {
		keys := []givenKey{{w.v, r}}
		if w.v.param {
			keys = r.keysGiven(w.v)
		}
		for _, k := range keys {
			writes = append(writes, placedWrite{k.owner.keyAt(k.v), w.write})
			if k.v.handle != "" {
				facts = append(facts, handleFact{template: k.owner.qualified(k.v.template), handle: k.v.handle, write: &w.write})
			}
		}
	}
	if g.keyWrites == nil {
		g.keyWrites, g.handleFacts = map[string][]placedWrite{}, map[string][]handleFact{}
	}
	g.keyWrites[r.f.templPath], g.handleFacts[r.f.templPath] = writes, facts
}

// chainFacts returns, for the route tree of chains, each write of a
// handle's key in a template of a chain, for each other template of it that
// declares the key (a layout's for a page's and a page's for its layout's),
// and the keys a layout reads where its frame counts them, itself or for a
// template inside it through one handle: its frame may differ with them
// (docs/layouts.md, "The rule").
func (g *Generator) chainFacts(chains []routes.Chain) treeFacts {
	byTemplate := map[string][]handleFact{}
	for _, facts := range g.handleFacts {
		for _, f := range facts {
			byTemplate[f.template] = append(byTemplate[f.template], f)
		}
	}
	out := treeFacts{layouts: map[keyPlace]bool{}}
	for _, c := range chains {
		names := append(slices.Clone(c.Layouts), c.Component)
		for i, layout := range c.Layouts {
			for _, f := range byTemplate[layout] {
				if f.framed {
					out.layouts[f.key] = true
				}
				for _, name := range names[i+1:] {
					for _, inner := range byTemplate[name] {
						switch {
						case f.handle == "" || inner.handle != f.handle:
						case f.write != nil && inner.write == nil:
							out.writes = append(out.writes, placedWrite{inner.key, *f.write})
						case f.write == nil && inner.write != nil:
							out.writes = append(out.writes, placedWrite{f.key, *inner.write})
						case f.framed:
							out.layouts[inner.key] = true
						}
					}
				}
			}
		}
	}
	return out
}

// withWrites returns k with what the packages and route trees generated so
// far tell of it: its writes, once each, in the order of their places, and
// whether a layout's frame counts it.
func (g *Generator) withWrites(k RenderKey) RenderKey {
	at := keyPlace{k.File, k.Line, k.Col}
	var out []RenderKeyWrite
	add := func(writes []placedWrite) {
		for _, w := range writes {
			if w.key == at {
				out = append(out, w.write)
			}
		}
	}
	for _, writes := range g.keyWrites {
		add(writes)
	}
	for _, tree := range g.treeFacts {
		add(tree.writes)
		k.InLayout = k.InLayout || tree.layouts[at]
	}
	slices.SortFunc(out, func(a, b RenderKeyWrite) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col), cmp.Compare(a.Write, b.Write))
	})
	k.Writes = slices.Compact(out)
	return k
}

// fieldWrites reports how a field bound by call, Bind or BindGroup of a
// signal of type t, writes it: as the visitor types, or once per choice;
// neither where the call is not a spread of an element read here, or holds
// the write back (Lazy, Debounce).
func (p *implicitPass) fieldWrites(name string, call *ast.CallExpr, t types.Type) (typed, chosen bool) {
	at, ok := p.f.sourcePosition(p.tf.Position(call.Pos()))
	el := p.f.spreads[at]
	if !ok || el == nil {
		return false, false
	}
	written, fixed := el.values["type"]
	kind, err := strconv.Unquote(written)
	switch {
	case el.name == "select" || name == "BindGroup":
		return false, true
	case name != "Bind" || len(call.Args) != 1 || fixed && err != nil || el.attrs["type"] && !fixed:
		return false, false
	case el.name == "input" && (strings.EqualFold(kind, "checkbox") || strings.EqualFold(kind, "radio")):
		return false, true
	}
	return isText(t), false
}

// isText reports whether t is a signal of a text or a number, which a
// field bound to it changes as the visitor types.
func isText(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.TypeArgs().Len() != 1 {
		return false
	}
	basic, ok := named.TypeArgs().At(0).Underlying().(*types.Basic)
	return ok && basic.Info()&(types.IsString|types.IsNumeric) != 0
}
