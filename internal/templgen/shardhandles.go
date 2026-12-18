package templgen

import (
	"fmt"
	"go/types"
	"strconv"
)

// Shard handles in views (heldHandle): a page's view, or a component's
// form, holds a shard's handle for Refresh in a handler, Pending and Failed
// read in the template and the handle passed to a component. On the wire a
// shard is its name (type h), and the browser reaches every instance of the
// shard on the page by that name, the islands a view placed included
// (browser/wire.js shardState, shardRefresh.js). A shard of the view's
// package is passed by the name its declaration gives (shardName), not by
// its variable. A component of another package reads its shard through
// that package's registry, which holds a pointer to the variable, read at
// first use (handlesRegistration).

// stopShardHeld is the stop of a shard handle whose name the generator
// cannot read.
const stopShardHeld = "holds the shard %s, whose declaration the generator cannot read: declare it in its package as var %s = ui.NewShardN(\"name\", Component, options), or assign it so once in a func init"

// isShard reports whether t is a shard handle.
func isShard(t types.Type) bool { return isNamed(t, uiPath, "Shard0", "Shard1", "Shard2", "Shard3") }

// shardName returns the name the declaration of v, a shard of the file's
// package, gives it, or "" when the generator cannot read it.
func (r *rewriter) shardName(v *types.Var) string {
	name, _ := r.declaredName(v, 2, "NewShard0", "NewShard1", "NewShard2", "NewShard3")
	return name
}

// heldShard returns the Go a page's view passes for the capture key,
// written text, of type t: for a shard of the page's package its name, else
// text; or the stop of a shard whose name the generator cannot read. A
// shard of another package, named by its exported variable, was set by that
// package's init, which ran before.
func (bb *blockBuilder) heldShard(key captureKey, text string, t types.Type) (string, string) {
	v, ok := key.root.(*types.Var)
	if !ok || !isShard(t) || v.Pkg() != bb.r.pkg.Types {
		return text, ""
	}
	name := bb.r.shardName(v)
	if name == "" {
		return "", fmt.Sprintf(stopShardHeld, text, text)
	}
	return strconv.Quote(name), ""
}
