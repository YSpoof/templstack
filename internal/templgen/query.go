package templgen

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strconv"

	"github.com/yspoof/templstack/internal/render"
)

// queries checks every call of Query, QueryFlag and Snapshot of package rx
// in the file: the key a constant string by the key rule, and no
// declaration in a shard component, where the URL cannot be the source and
// a key could meet a second signal (add-url-state, add-snapshots,
// add-query-flag). The type of the initial
// value is the type checker's: Query's constraint names the four allowed
// types.
func (r *rewriter) queries() {
	shards := shardComponents(r.pkg)
	for _, d := range r.ast.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, _, _ := callee(nil, nil, call.Fun)
			fn, ok := r.pkg.Info.Uses[id].(*types.Func)
			if !ok || !isRxFunc(fn) || !slices.Contains([]string{"Query", "QueryFlag", "Snapshot"}, fn.Name()) || len(call.Args) < 2 {
				return true
			}
			name, what := fn.Name(), "URL state"
			if name == "Snapshot" {
				what = "snapshot state"
			}
			if shards[fd.Name.Name] != nil {
				r.errorAt(call.Pos(), name+" declares "+what+" inside the shard "+fd.Name.Name+"; declare it in the page and pass the signal as an argument")
				return true
			}
			key := call.Args[1]
			if !r.constantName(key, "key of "+name, "q") {
				return true
			}
			if k := constant.StringVal(r.pkg.Info.Types[key].Value); !render.ValidStateKey(k) {
				r.errorAt(key.Pos(), "the key "+strconv.Quote(k)+" of "+name+" is not an ASCII letter followed by ASCII letters, digits, -, _ and ., at most 32 bytes")
			}
			return true
		})
	}
}
