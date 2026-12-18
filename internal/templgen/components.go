package templgen

import (
	"slices"
	"strings"
)

// ComponentVerdict is whether blocks and pages' views of other packages
// render a component in the browser (templstack generate -explain).
type ComponentVerdict struct {
	// Component is the template's function, qualified by its package's
	// import path.
	Component string
	// Stop is what keeps it rendered on the server, with its place from
	// the module's root, "" when it renders in the browser.
	Stop string
	// ViewsOnly tells that it renders a block of its own: only a page's
	// view writes it, the block by reference.
	ViewsOnly bool
}

// ComponentVerdicts returns the verdict of every template of the packages
// generated so far, sorted by component, as a page's view of another
// package would render it.
func (g *Generator) ComponentVerdicts() []ComponentVerdict {
	var out []ComponentVerdict
	for key, f := range g.forms {
		if !key.page || strings.HasSuffix(key.name, "#key") {
			continue
		}
		v := ComponentVerdict{Component: key.name, ViewsOnly: f.nested}
		switch {
		case f.server != "":
			v.Stop = StopServer
		case f.stop != nil:
			v.Stop = f.stop.what + " (at " + f.stop.where + ")"
		case f.floats:
			v.Stop = strings.TrimPrefix(stopFloatComponent, "calls %s, which ")
		}
		out = append(out, v)
	}
	slices.SortFunc(out, func(a, b ComponentVerdict) int { return strings.Compare(a.Component, b.Component) })
	return out
}
