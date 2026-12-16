package templgen

import (
	"go/ast"
	"go/scanner"
	"go/token"

	"github.com/a-h/templ/parser/v2"
)

// Finding the Go that templ wrote for a template expression, shared by the
// implicit pass and the rewrite.

// findExpr is goExpr in the generated Go af of f, whose file is tf.
func findExpr(f *file, af *ast.File, tf *token.File, e parser.Expression) (expr ast.Expr, start, end int) {
	pos, ok := templTarget(f, tf, e)
	if !ok {
		return nil, 0, 0
	}
	start, end, ok = tokenSpan(e.Value)
	if !ok {
		return nil, 0, 0
	}
	from, to := pos+token.Pos(start), pos+token.Pos(end)
	ast.Inspect(af, func(n ast.Node) bool {
		if expr != nil || n == nil || n.End() <= from || n.Pos() > from {
			return false
		}
		if x, ok := n.(ast.Expr); ok && n.Pos() == from && n.End() == to {
			expr = x
		}
		return true
	})
	return expr, start, end
}

// tokenSpan returns where the Go tokens of value start and end, without the
// spaces and comments around them.
func tokenSpan(value string) (start, end int, ok bool) {
	fset := token.NewFileSet()
	var s scanner.Scanner
	s.Init(fset.AddFile("", -1, len(value)), []byte(value), nil, 0)
	start = -1
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return start, end, start >= 0
		}
		if tok == token.SEMICOLON && lit == "\n" {
			continue // inserted by the scanner
		}
		offset := int(pos) - 1 // the file's base is 1
		if start < 0 {
			start = offset
		}
		if lit == "" {
			lit = tok.String()
		}
		end = offset + len(lit)
	}
}

// templTarget returns the position in tf, the generated Go of f, where templ
// wrote e.
func templTarget(f *file, tf *token.File, e parser.Expression) (token.Pos, bool) {
	tgt, ok := f.sourceMap.TargetPositionFromSource(e.Range.From.Line, e.Range.From.Col)
	if !ok || int(tgt.Line)+1 > tf.LineCount() {
		return token.NoPos, false
	}
	return tf.LineStart(int(tgt.Line)+1) + token.Pos(tgt.Col), true
}
