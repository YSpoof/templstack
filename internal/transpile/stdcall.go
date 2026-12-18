package transpile

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// stdCalls maps the standard functions an expression may call to the
// helpers of browser/expr.js that give Go's result, by package path and
// name. They neither panic nor change state, so the order rules count them
// as plain calls. The functions of package format and the case, escape and
// URL calls have their twins in browser/format.js.
var stdCalls = map[[2]string]string{
	{"strings", "HasPrefix"}:   "hasPrefix",
	{"strings", "HasSuffix"}:   "hasSuffix",
	{"strings", "Contains"}:    "contains",
	{"strings", "ContainsAny"}: "containsAny",
	{"strings", "Index"}:       "index8",
	{"strings", "ReplaceAll"}:  "replaceAll",
	{"strings", "Split"}:       "split",
	{"strings", "TrimSpace"}:   "trimSpace",
	{"strings", "TrimPrefix"}:  "trimPrefix",
	{"strings", "Join"}:        "join",
	{"strings", "ToUpper"}:     "toUpper",
	{"strings", "ToLower"}:     "toLower",
	{"strconv", "Itoa"}:        "itoa",
	{"strconv", "FormatBool"}:  "formatBool",
	{"net/url", "QueryEscape"}: "queryEscape",
	{"net/url", "PathEscape"}:  "pathEscape",
	{templPath, "URL"}:         "url",
	{rxPath, "ParseInt"}:       "parseInteger",
	{rxPath, "ParseDecimal"}:   "parseDecimal",
	{formatPath, "Date"}:       "date",
	{formatPath, "Number"}:     "number",
	{formatPath, "Decimal"}:    "decimal",
	{formatPath, "Money"}:      "money",
	{formatPath, "Fixed"}:      "fixed",
	{formatPath, "Plural"}:     "plural",
	{formatPath, "UpperFirst"}: "upperFirst",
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
	if fn.Pkg().Path() == formatPath {
		t.formatConstants(c, fn)
	}
	return "$." + helper + "(" + t.args(c.Args) + ")", true
}

// formatConstants rejects a constant argument of one of format's own types
// (Layout, Style, Currency) that none of the package's constants of that
// type holds: it would give "" on both sides, so it is a mistake. A value
// that is not constant is checked when the call runs.
func (t *translator) formatConstants(c *ast.CallExpr, fn *types.Func) {
	params := fn.Signature().Params()
	for i, arg := range c.Args {
		named, ok := types.Unalias(params.At(i).Type()).(*types.Named)
		value := t.info.Types[arg].Value
		if !ok || value == nil || named.Obj().Pkg() != fn.Pkg() {
			continue
		}
		if !hasConstant(fn.Pkg(), named, value) {
			t.fail(arg.Pos(), fn.Pkg().Name()+"."+fn.Name()+": "+value.ExactString()+" is not one of the constants of "+fn.Pkg().Name()+"."+named.Obj().Name())
		}
	}
}

// hasConstant reports whether pkg declares a constant of type named with
// the value v.
func hasConstant(pkg *types.Package, named *types.Named, v constant.Value) bool {
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		if c, ok := scope.Lookup(name).(*types.Const); ok && types.Identical(c.Type(), named) && constant.Compare(c.Val(), token.EQL, v) {
			return true
		}
	}
	return false
}
