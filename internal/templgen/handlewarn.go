package templgen

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
)

// A Set of a render key, or a field bound to one, writes the address and
// renders nothing (renderkeywarn.go): judged per template, it misses a key
// a layout shares with a template inside it through one handle
// (rx.NewQueryState, NewQueryFlagState), where the layout changes the key
// and the page reads it where the browser does not follow it. The route
// tree's check crosses templates through the handle: each template's facts
// about handles are kept when its package is generated (a layout's are
// found once for all its pages), and each chain warns at the layout's Set
// or Bind, once for each template inside it that reads the key so.

// renderKeySetAround and renderKeyBindAround are renderKeySet and
// renderKeyBind for a read in a template inside the layout. %[1]s is the
// signal, %[2]s its key, %[3]s the template that reads it, %[4]s the read,
// %[5]s its place.
const (
	renderKeySetAround  = "%[1]s.Set changes URL state %[2]q, which %[3]s, inside this layout, reads where the browser does not follow it (%[4]s, at %[5]s): the address changes but %[3]s is not rendered again; read it there where the browser follows it (in markup, or inside a block that builds), or link to the address instead (a link, a GET form or ui.Go render the page for it)"
	renderKeyBindAround = "%[1]s is bound to a field, and URL state %[2]q is read by %[3]s, inside this layout, where the browser does not follow it (%[4]s, at %[5]s): typing changes the address but %[3]s is not rendered again, so that read keeps the old value; read it there where the browser follows it (in markup, or inside a block that builds), or submit the field in a GET form (name=%[2]q), which renders the page again"
)

var aroundFormats = map[string]string{renderKeySet: renderKeySetAround, renderKeyBind: renderKeyBindAround}

// handleFact is what a template, qualified as template and named as the
// warnings name it (named), does with a handle's key: reads it where the
// browser does not follow it (read, with its place), or changes it (edit:
// a Set or a Bind, whose format is renderKeySet or renderKeyBind).
type handleFact struct {
	template, named, handle, key string
	read                         string
	edit                         *pendingWarn
	at                           Error
}

// recordHandleFacts replaces the facts about handles the generator holds
// for the file: each key declared through a handle that is a render key,
// and each Set of one or Bind to one, also through a parameter of a
// component of the package the key is given to.
func (r *rewriter) recordHandleFacts() {
	g := r.f.gen
	if g == nil {
		return
	}
	delete(g.handleFacts, r.f.templPath)
	if r.f.renderKeys == nil {
		return
	}
	var facts []handleFact
	fact := func(v *signalVar) handleFact {
		return handleFact{template: r.qualified(v.template), named: r.pkg.Types.Name() + "." + v.template, handle: v.handle, key: v.key}
	}
	for _, v := range r.f.renderKeys.keys {
		if use := r.renderReason(v); v.handle != "" && use != nil {
			f := fact(v)
			f.read, f.at = use.text, use.at
			if use.what != "" {
				f.read += ", " + use.what
			}
			facts = append(facts, f)
		}
	}
	for _, w := range r.f.renderKeys.warns {
		if !w.v.param {
			if w.v.handle != "" {
				f := fact(w.v)
				f.edit, f.at = &w, w.at
				facts = append(facts, f)
			}
			continue
		}
		for _, k := range r.keysGiven(w.v) {
			if k.v.handle != "" {
				f := fact(k.v)
				f.template, f.named = k.owner.qualified(k.v.template), k.owner.pkg.Types.Name()+"."+k.v.template
				f.edit, f.at = &w, w.at
				facts = append(facts, f)
			}
		}
	}
	if len(facts) == 0 {
		return
	}
	if g.handleFacts == nil {
		g.handleFacts = map[string][]handleFact{}
	}
	g.handleFacts[r.f.templPath] = facts
}

// handleWarnings returns a warning for each Set of, or Bind to, a handle's
// key in a layout of chains, for each template inside it that reads the
// key where the browser does not follow it, once each, sorted by place,
// then by text.
func (g *Generator) handleWarnings(chains []routes.Chain) ErrorList {
	byTemplate := map[string][]handleFact{}
	for _, facts := range g.handleFacts {
		for _, f := range facts {
			byTemplate[f.template] = append(byTemplate[f.template], f)
		}
	}
	var warns ErrorList
	type once struct {
		at       Error
		template string
	}
	seen := map[once]bool{}
	for _, c := range chains {
		names := append(slices.Clone(c.Layouts), c.Component)
		for i, layout := range c.Layouts {
			for _, edit := range byTemplate[layout] {
				if edit.edit == nil {
					continue
				}
				for _, name := range names[i+1:] {
					for _, read := range byTemplate[name] {
						if read.edit != nil || read.handle != edit.handle {
							continue
						}
						if seen[once{edit.at, name}] {
							continue
						}
						seen[once{edit.at, name}] = true
						w := edit.at
						w.Msg = fmt.Sprintf(aroundFormats[edit.edit.format], edit.edit.name, edit.key, read.named, read.read, fromModuleRoot(read.at))
						warns = append(warns, w)
					}
				}
			}
		}
	}
	slices.SortFunc(warns, func(a, b Error) int {
		return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column), strings.Compare(a.Msg, b.Msg))
	})
	return warns
}
