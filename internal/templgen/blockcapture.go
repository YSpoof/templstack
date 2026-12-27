package templgen

// The captures of a block or a page's view: what its JavaScript reads from
// outside it, as locals or captures, and the calls that apply a
// translation to them.

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/transpile"
)

// blockCapture is one capture of a block: the Go expression that passes it,
// its type descriptor, its Go type, where the block first reads it, and its
// variable and field path.
type blockCapture struct {
	expr, typ string
	goType    types.Type
	at        token.Pos
	key       captureKey
}

// captureKey identifies a capture: its variable and field path.
type captureKey struct {
	root types.Object
	path string
}

// apply returns the JavaScript that calls the translation js with its
// captures, read at pos.
func (bb *blockBuilder) apply(js transpile.JS, pos token.Pos) string {
	bb.noteReads(js, pos)
	if body, ok := strings.CutPrefix(js.Source, "() => "); ok && !strings.HasPrefix(body, "{") {
		return "(" + body + ")" // nothing to apply
	}
	return "(" + js.Source + ")(" + bb.args(js, pos) + ")"
}

// captureList returns the JavaScript array of the captures of js, read at
// pos, for a marker's live payload.
func (bb *blockBuilder) captureList(js transpile.JS, pos token.Pos) string {
	return "[" + bb.args(js, pos) + "]"
}

// args returns the JavaScript of the captures of js, read at pos, joined
// by commas.
func (bb *blockBuilder) args(js transpile.JS, pos token.Pos) string {
	args := make([]string, len(js.Captures))
	for i := range js.Captures {
		args[i] = bb.capture(js, i, pos)
	}
	return strings.Join(args, ", ")
}

// capture returns the JavaScript of capture i of js, read at pos: a local
// of the block with its field path, or a capture of the block.
func (bb *blockBuilder) capture(js transpile.JS, i int, pos token.Pos) string {
	return bb.captureOf(bb.captureKeyOf(js, i, pos), js.CaptureExprs[i], js.Types[i], js.Captures[i].Type(), pos)
}

// captureKeyOf returns the key of capture i of js, read at pos: its
// variable and field path.
func (bb *blockBuilder) captureKeyOf(js transpile.JS, i int, pos token.Pos) captureKey {
	var root types.Object = js.Captures[i]
	text, path := js.CaptureExprs[i], ""
	if dot := strings.IndexByte(text, '.'); dot > 0 && js.Captures[i].IsField() {
		if scope := bb.r.pkg.Types.Scope().Innermost(pos); scope != nil {
			if _, obj := scope.LookupParent(text[:dot], pos); obj != nil {
				if _, isVar := obj.(*types.Var); isVar {
					root, path = obj, text[dot:]
				}
			}
		}
	}
	return captureKey{root, path}
}

// captureOf returns the JavaScript of the value of key, written text in the
// Go, of type descriptor typ and Go type goType, read at pos: a local of the
// block with its field path, or a capture of the block.
func (bb *blockBuilder) captureOf(key captureKey, text, typ string, goType types.Type, pos token.Pos) string {
	if name, ok := bb.locals[key.root]; ok {
		if t := key.root.Type(); isAttributes(t) || bb.r.isComponent(t) {
			// Attribute text or a builder function (blockspread.go).
			bb.failGo(pos, fmt.Sprintf(stopValueUse, text))
		}
		return name + jsPath(key.path)
	}
	if bb.component != "" {
		if name, ok := bb.formHandleOf(key, pos); ok {
			return name
		}
		bb.failAs(pos, fmt.Sprintf(stopOutside, bb.component, text), typeClass(goType))
		return "undefined"
	}
	if bb.page {
		what := bb.handleStop(key, text, goType)
		if what == "" {
			bb.heldTarget(key, goType, pos)
			text, what = bb.heldShard(key, text, goType)
		}
		if what != "" {
			bb.failAs(pos, what, typeClass(goType))
			return "undefined"
		}
		bb.allow("handle")
	}
	n, ok := bb.byKey[key]
	if !ok {
		n = len(bb.captures)
		bb.byKey[key] = n
		bb.captures = append(bb.captures, blockCapture{text, typ, goType, pos, key})
	}
	return "c" + strconv.Itoa(n)
}

// captureVar is captureOf for the variable v whole, written id.
func (bb *blockBuilder) captureVar(v *types.Var, id *ast.Ident) string {
	return bb.captureOf(captureKey{v, ""}, id.Name, transpile.Descriptor(v.Type()), v.Type(), id.Pos())
}

// jsPath writes a field path .A.B in JavaScript.
func jsPath(path string) string {
	var b strings.Builder
	for _, field := range strings.Split(strings.TrimPrefix(path, "."), ".") {
		if field == "" {
			continue
		}
		b.WriteString("[" + transpile.Quote(field) + "]")
	}
	return b.String()
}
