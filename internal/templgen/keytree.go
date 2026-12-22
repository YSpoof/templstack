package templgen

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
)

// A page renders inside its layouts in one render (ui.Wrap in the route
// handler), and so does an error page, in place of a page: the server
// panics on a key of URL state or of a snapshot that the page, or an inner
// layout, declares where a layout around it declares it too
// (docs/urlstate.md). When both declare it exactly once (keytwice.go), not
// after a return that may run, the route tree is refused at generation,
// at the inner declaration: the page is broken however it is requested
// (the server's render fails; an ssr=false page's document load renders
// it in the browser, which refuses the second binding). Not where a
// request may succeed: a page that ends the render (ui.Redirect, ui.Moved,
// ui.Fail), for a key a layout declares after its children; nor where both
// declare it through one handle (rx.NewQueryState, NewQueryFlagState,
// NewSnapshotState), the way to share a key. The keys of each template are
// kept when its package is generated, so a layout's are found once for all
// its pages.

// templKeys are the keys a template declares exactly once, the name of
// its package, and whether it ends the render unconditionally.
type templKeys struct {
	pkg  string
	keys []placedKey
	ends bool
}

// placedKey is a key a template declares exactly once: its kind and key
// (keyDecl), what declares it (keyDecl.by), the direct call that is and
// the handle's identity (keyDecl.lowered, keyDecl.handle), its place in the
// template, and whether it comes after the template's children.
type placedKey struct {
	key, by, fn, handle string
	at                  Error
	late                bool
}

// keepKeys keeps the keys of the template qualified as name; a file
// rewritten alone has no generator, and no tree to check.
func (g *Generator) keepKeys(name string, keys templKeys) {
	if g == nil {
		return
	}
	if g.stateKeys == nil {
		g.stateKeys = map[string]templKeys{}
	}
	g.stateKeys[name] = keys
}

// layoutKeys returns an error for each key that a page, an error page or a
// layout of chains declares where a layout around it declares it too, once
// each, sorted by place, then by text.
func (g *Generator) layoutKeys(chains []routes.Chain) ErrorList {
	type layoutKey struct {
		named  string // the layout and its declaration, as the error names them
		handle string
	}
	var errs ErrorList
	for _, c := range chains {
		names := append(slices.Clone(c.Layouts), c.Component)
		// The innermost template that ends the render: no layout around
		// it reaches what it declares after its children.
		ends := -1
		for i, name := range names {
			if g.stateKeys[name].ends {
				ends = i
			}
		}
		first := map[string]layoutKey{} // by key: the first layout that declares it
		for i, name := range names {
			t := g.stateKeys[name]
			for _, k := range t.keys {
				if k.late && i < ends {
					continue
				}
				f, ok := first[k.key]
				switch {
				case ok && k.handle != "" && k.handle == f.handle:
					// One handle: the way to share a key.
				case ok:
					e := k.at
					e.Msg = fmt.Sprintf("%s declares the key %q that the layout %s: one render, where the server panics: use another key, or %s", k.by, k.key[2:], f.named, shareHint(k.fn))
					if !slices.Contains(errs, e) {
						errs = append(errs, e)
					}
				case i < len(c.Layouts):
					named := fmt.Sprintf("%s.%s around it declares too (by %s at %s)", t.pkg, name[strings.LastIndex(name, ".")+1:], k.by, fromModuleRoot(k.at))
					first[k.key] = layoutKey{named, k.handle}
				}
			}
		}
	}
	slices.SortFunc(errs, func(a, b Error) int {
		return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column), strings.Compare(a.Msg, b.Msg))
	})
	return errs
}

// fromModuleRoot writes the place of e from its module's root: FILE:L:C.
func fromModuleRoot(e Error) string {
	file := e.File
	if rel, err := filepath.Rel(moduleRoot(filepath.Dir(file)), file); err == nil {
		file = rel
	}
	return filepath.ToSlash(file) + ":" + strconv.Itoa(e.Line) + ":" + strconv.Itoa(e.Column)
}
