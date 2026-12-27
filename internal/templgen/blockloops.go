package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Loops of a block's body or a page's view: a range over a slice, whose
// rows may be a list the browser renders again one by one (blockrows.go);
// and the other loops of Go, a range over an int n, a for with a
// condition and the three-clause for, which are never such a list: when
// what they read changes, the whole block is rendered again, so their rows
// need no key. The operand of a range is evaluated once, as Go does, an
// int's translated by transpile.Range; the initial and post statements of a
// three-clause for by transpile.Statements, the initial one in a
// JavaScript block around the loop, which scopes its locals as Go does,
// the post one in the loop's header, after the body:
//
//	{
//	  let v_i;
//	  [v_i] = (() => { let i = 0n; return [i]; })();
//	  for (let i2 = 0; ((i) => (i < 3n))(v_i); i2++, [v_i] = ((i) => { i = $.add(i, 1n); return [i]; })(v_i)) {
//	    ...
//	  }
//	}
//
// i2 counts the iterations: a row's key when it has none of its own.

// stopRangeAssigns is the message of a range loop that assigns variables
// declared before it: the loop's header declares its own in JavaScript
// (loopHeader), so the ones before it would keep their values.
const stopRangeAssigns = "its range assigns variables declared before the loop, with =: declare the loop's own, with :="

// assignsBefore reports whether the range loop r assigns a variable declared
// before it, for i, x = range, other than the blank one.
func assignsBefore(r *ast.RangeStmt) bool {
	if r.Tok != token.ASSIGN {
		return false
	}
	for _, v := range []ast.Expr{r.Key, r.Value} {
		if v != nil && !isIdent(v, "_") {
			return true
		}
	}
	return false
}

func (bb *blockBuilder) forStatement(n *parser.ForExpression, stmt ast.Stmt, next parser.Node) {
	r, _ := stmt.(*ast.RangeStmt)
	operand, slice := "", false
	if r != nil {
		if assignsBefore(r) {
			bb.fail(n.Expression.Range.From, fmt.Sprintf(stopFor, stopRangeAssigns))
			return
		}
		if operand, slice = bb.rangeOperand(r, n.Expression.Range.From); bb.stop != nil {
			return
		}
	}
	bb.lazy++ // a condition, a post statement and a body run once per iteration
	defer func() { bb.lazy-- }()
	if slice {
		bb.allow("for")
	} else {
		bb.allow("loop")
	}
	row := rowElement(n.Children)
	before, rest := bb.rowParts(n.Children)
	key := bb.rowKey(n.Children)
	if key != nil && bb.keyReads(n.Children, rest) {
		key = nil // the key needs a value the row's state is declared before
	}
	if key == nil && bb.r.declaresState(n.Children) {
		bb.fail(n.Expression.Range.From, stopRowState)
		return
	}
	if row != nil && key == nil && bb.r.focusable(row) {
		bb.warns = append(bb.warns, bb.r.templateError(n.Expression.Range.From, rowsUnkeyed))
	}
	rows := slice && bb.rowList(n, next)
	// The loop's scope holds its rows' slots apart from those of another
	// loop of the same parent whose rows have the same keys.
	bb.enter(transpile.Quote(bb.scope("l")))
	if rows {
		bb.write("b.list()")
		bb.products = append(bb.products, bb.rowsEdits(stmt)...)
	}
	bb.line("{")
	bb.depth++
	i := "i" + strconv.Itoa(bb.depth)
	if !bb.loopHeader(stmt, operand, slice, i) {
		return
	}
	bb.loops++
	// The declarations before the row's first State write nothing and come
	// first, so that its key may read them.
	after := next
	if len(rest) > 0 {
		after = rest[0]
	}
	bb.nodes(before, after, false)
	// An Effect or a hidden State alone takes only a key the row writes
	// anyway: another may be one the generator cannot express, which stops the
	// block, and which hiddenKey tries.
	if key != nil && !rows && !bb.state && (row == nil || rest[0] != parser.Node(row)) {
		key = nil
	}
	k := ""
	switch {
	case key != nil && (rows || bb.state || bb.effects || bb.hidden):
		k = key()
	case bb.hidden && !rows:
		k = bb.hiddenKey(n.Children)
	}
	if k == "" { // a loop with no state of its own, or none it can key: by index
		k = "String(" + i + ")"
		if bb.effects {
			k += ", true" // an Effect's path tells it from a key (blockSlots.js blockState)
		}
	}
	if rows {
		bb.line("b.row(o.length, " + k + ");")
	} else {
		bb.enter("\"r\" + " + k)
	}
	bb.nodes(rest, next, false)
	bb.loops--
	if rows {
		bb.line("b.rowEnd(o.length);")
	} else {
		bb.leave()
	}
	bb.depth--
	bb.line("}")
	bb.depth--
	bb.line("}")
	if rows {
		bb.write("b.listEnd()")
	}
	bb.leave()
}

// loopHeader writes the header of the loop stmt, whose operand is the
// JavaScript of a range's, a slice when slice, counting its iterations in
// i, and the declarations of its variables at the start of its body, one
// level deeper; false when it stops the builder.
func (bb *blockBuilder) loopHeader(stmt ast.Stmt, operand string, slice bool, i string) bool {
	info := bb.r.pkg.Info
	switch s := stmt.(type) {
	case *ast.RangeStmt:
		list := "s" + strconv.Itoa(bb.depth)
		bb.line("const " + list + " = " + operand + ";")
		key, value := "BigInt("+i+")", list+"["+i+"]"
		if slice {
			bb.line("for (let " + i + " = 0; " + i + " < " + list + ".length; " + i + "++) {")
		} else {
			bb.line("for (let " + i + " = 0n; " + i + " < " + list + "; " + i + "++) {")
			key = i
		}
		bb.depth++
		for j, v := range []ast.Expr{s.Key, s.Value} {
			id, isIdent := v.(*ast.Ident)
			if !isIdent || id.Name == "_" || info.Defs[id] == nil {
				continue
			}
			obj := info.Defs[id]
			text := value
			if j == 0 {
				text = key
			}
			bb.line(bb.binding(obj) + bb.local(obj) + " = " + text + ";")
		}
		return true
	case *ast.ForStmt:
		if s.Init != nil && !bb.run([]ast.Stmt{s.Init}, stopFor) {
			return false
		}
		cond := "true"
		if s.Cond != nil {
			if cond, _ = bb.js(s.Cond, true); bb.stop != nil {
				return false
			}
		}
		post := ""
		if s.Post != nil {
			js, ok := bb.translateStmts([]ast.Stmt{s.Post}, stopFor)
			if !ok {
				return false
			}
			post = ", " + bb.assignment(js, s.Post.Pos())
		}
		bb.line("for (let " + i + " = 0; " + cond + "; " + i + "++" + post + ") {")
		bb.depth++
		return true
	}
	bb.fail(bb.c.at, "has a loop the generator cannot find in templ's code")
	return false
}

// rangeOperand returns the JavaScript of the operand of the range loop r,
// written at at, and whether it is a slice, translated as an expression;
// any other operand through transpile.Range, which takes an int and
// refuses the rest with what to write instead, its message the builder's
// stop at at.
func (bb *blockBuilder) rangeOperand(r *ast.RangeStmt, at parser.Position) (string, bool) {
	if _, ok := types.Unalias(bb.r.pkg.Info.TypeOf(r.X)).Underlying().(*types.Slice); ok {
		js, _ := bb.js(r.X, true)
		return js, true
	}
	if bb.stop != nil {
		return "", false
	}
	hoisted, ok := bb.hoistSignals(r.X)
	if !ok {
		return "", false
	}
	p := bb.r.pkg
	js, err := transpile.Range(p.Fset, p.Info, p.Files, r, transpile.Sources(bb.r.f.sources), hoisted)
	if err != nil {
		bb.fail(at, fmt.Sprintf(stopFor, errorsOf(err)[0].Error()))
		return "", false
	}
	if !bb.protect(js, r.X.Pos()) {
		return "", false
	}
	return bb.apply(js, r.X.Pos()), false
}
