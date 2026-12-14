package transpile

import "go/ast"

// isShardRefresh reports a Refresh on a shard.
func (t *translator) isShardRefresh(sel *ast.SelectorExpr) bool {
	return t.method(sel, isShard) == "Refresh"
}

// shardRefresh translates s.Refresh() to a call of the capture's refresh,
// which queues the shard's instances on the page and returns: no await. It
// runs only in a handler or the function of an Effect, the expressions whose
// root is a function literal, nested literals included; a reactive value
// would ask the server whenever it is computed.
func (t *translator) shardRefresh(c *ast.CallExpr, sel *ast.SelectorExpr) string {
	if _, ok := ast.Unparen(t.root).(*ast.FuncLit); !ok {
		t.reject(c.Pos(), "refreshing a shard outside a handler")
		return ""
	}
	return t.procReceiver(sel.X) + ".refresh()"
}
