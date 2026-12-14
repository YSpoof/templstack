package transpile

import (
	"go/ast"
	"go/types"
)

// stdCalls maps the standard functions an expression may call to the
// helpers of browser/expr.js that give Go's result, by package path and
// name. They neither panic nor change state, so the order rules count them
// as plain calls.
var stdCalls = map[[2]string]string{
	{"strings", "HasPrefix"}:  "hasPrefix",
	{"strings", "HasSuffix"}:  "hasSuffix",
	{"strings", "Contains"}:   "contains",
	{"strings", "Index"}:      "index8",
	{"strings", "ReplaceAll"}: "replaceAll",
	{"strings", "Split"}:      "split",
	{"strings", "TrimSpace"}:  "trimSpace",
	{"strings", "Join"}:       "join",
	{"strconv", "Itoa"}:       "itoa",
	{rxPath, "ParseInt"}:      "parseInteger",
	{rxPath, "ParseDecimal"}:  "parseDecimal",
}

// stdCall translates a call of a mapped standard function, recognized by
// the object it names, so an import under another name works too, or
// returns false for any other call.
func (t *translator) stdCall(c *ast.CallExpr, obj types.Object) (string, bool) {
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Signature().Recv() != nil {
		return "", false
	}
	helper, ok := stdCalls[[2]string{fn.Pkg().Path(), fn.Name()}]
	if !ok {
		return "", false
	}
	return "$." + helper + "(" + t.args(c.Args) + ")", true
}
