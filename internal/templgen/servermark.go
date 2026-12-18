package templgen

import (
	"fmt"
	"go/ast"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The server mark on a component (design-pages-islands.md 1.1):
// //templstack:server above a templ component keeps it out of the
// universal rule: it is never built for the browser, and a block or a view
// that calls it stops, naming how to place it as an island.

// stopServerMarked is the stop of a call of a marked component; %s is the
// component as called, then how to place it as an island.
const stopServerMarked = "calls %s, which is marked //templstack:server, so the browser cannot render it; place it as an island: %s, or mark the page //templstack:server"

// islandHint returns, for fd, the function of a component marked
// //templstack:server, how to place it as an island: the shard to declare
// and its placement, for a caller of its own package and for one of
// another, which places the shard its package declares by an exported
// handle; "" when it is not marked.
func (r *rewriter) islandHint(fd *ast.FuncDecl) (own, other string) {
	if !hasDirective(fd.Doc, serverDirective) {
		return "", ""
	}
	var params []string
	for _, id := range paramsOf(fd) {
		params = append(params, id.Name)
	}
	name := fd.Name.Name
	if len(params) > 3 {
		hint := fmt.Sprintf("a shard of %s with at most three arguments (ui.NewShard0 to ui.NewShard3)", name)
		return hint, hint
	}
	first, size := utf8.DecodeRuneInString(name)
	v := string(unicode.ToLower(first)) + name[size:]
	if v == name {
		v += "Shard"
	}
	pkg, args := r.pkg.Types.Name(), strings.Join(params, ", ")
	shard := fmt.Sprintf("ui.NewShard%d(%q, %s)", len(params), pkg+"."+v, name)
	own = fmt.Sprintf("var %s = %s and @%s.Component(%s)", v, shard, v, args)
	other = fmt.Sprintf("declare it as a shard in package %s: var %sShard = %s, and place it with @%s.%sShard.Component(%s)", pkg, name, shard, pkg, name, args)
	return own, other
}
