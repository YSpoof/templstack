package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// The view of a page (pagecheck.go): the block builder in page mode. The
// page's parameters are the view's first captures, c0, c1, ..., and the
// handles it and its components read (resources, procedures, streams,
// forms and shards: heldHandle) follow them, in the order of first read. A
// block of the page, or of a component it calls, is written by reference,
// b.block(REF, [CAPTURES]), with the captures the server passes to
// BlockOpen written in the page's scope.

// pageView is the view of a page: its key, the page's function qualified
// by its package's import path; its source, a table entry's form
// [FUNCTION, TYPES] with the components built for it alone as constants
// before it,
//
//	(() => { const k0 = () => (b, v_x) => { ... }; return [(c0, c1) => (b) => { ... }, ["t", "q"]]; })()
//
// the Go expressions of its captures, the page's parameters and then the
// handles it reads; the page's function; its reads, the
// function of its parameters that lists the reads of its first render
// (pagereads.go), or null with navigation, why the page navigates through
// the server.
type pageView struct {
	key, source string
	args        []string
	fd          *ast.FuncDecl
	notes       []string // the builder's notes (Verdict.Notes)
	reads       string
	navigation  string
	lifted      []unreadRead // the components' reads its reads list (componentreads.go)
}

// view returns the source of the view the builder built and the Go
// expressions of its captures.
func (bb *blockBuilder) view() (string, []string) {
	var b strings.Builder
	b.WriteString("(() => {\n")
	refs := map[string]string{}
	for i, name := range bb.builtNames() {
		refs[placeholder(name)] = "k" + strconv.Itoa(i)
	}
	for i, name := range bb.builtNames() {
		b.WriteString("const k" + strconv.Itoa(i) + " = " + resolve((*bb.built)[name].source, refs) + ";\n")
	}
	fn, exprs, types := bb.function(refs)
	for i, t := range types {
		types[i] = transpile.Quote(t)
	}
	b.WriteString("return [" + fn + ", [" + strings.Join(types, ", ") + "]];\n})()")
	return b.String(), exprs
}

// registerViews turns on the Go side of page views: each view registered
// in its file's init (RegisterView of ui/gen) and recorded in a page's
// render in development (Dev and PageView of rx/ref). A variable so that
// TestPageViewsChangeOnlyTheirLines can compare the output without them.
var registerViews = true

// viewRecords returns the edits that write, at the start of the render of
// each page of r.views, after templ's ctx = templ.ClearChildren(ctx), the
// development record of its view: PageView with the view's key and its
// captures. In production the record costs a call of Dev.
func (r *rewriter) viewRecords() []edit {
	var edits []edit
	for _, v := range r.views {
		at := token.NoPos
		ast.Inspect(v.fd, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok && len(a.Rhs) == 1 && types.ExprString(a.Rhs[0]) == "templ.ClearChildren(ctx)" {
				at = a.End()
			}
			return at == token.NoPos
		})
		if at == token.NoPos {
			r.errorAt(v.fd.Pos(), "internal: page views: templ's generated code changed: ctx = templ.ClearChildren(ctx) not found")
			continue
		}
		args := append([]string{"ctx", strconv.Quote(v.key)}, v.args...)
		edits = append(edits, edit{r.offset(at), r.offset(at), "\nif " + refAlias + ".Dev() {\n" + checked(r.form("PageView", "", args...)) + "\n}"})
	}
	return edits
}

// viewRegistrations returns the lines of the file's init that register
// the views of r.views, each with its reads and its handles: the captures
// after the page's parameters, package variables of resources, procedures,
// streams and forms and the names of shards, named (handleText), and given
// by a function that the runtime calls
// at first use: a generated init reads no package-level value, which an
// init of a later file may assign or a declaration may read through
// another (ui.Refreshes(&list)).
func (r *rewriter) viewRegistrations() string {
	var b strings.Builder
	for _, v := range r.views {
		names, handles := "nil", "nil"
		if hs := v.args[len(paramsOf(v.fd)):]; len(hs) > 0 {
			quoted := make([]string, len(hs))
			for i, h := range hs {
				quoted[i] = strconv.Quote(handleText(h))
			}
			names = "[]string{" + strings.Join(quoted, ", ") + "}"
			handles = "func() []any { return []any{" + strings.Join(hs, ", ") + "} }"
		}
		args := []string{strconv.Quote(v.key), strconv.Quote(v.source), strconv.Quote(v.reads), names, handles}
		b.WriteString("\ttemplstackui.RegisterView(" + strings.Join(args, ", ") + ")\n")
	}
	return b.String()
}

// handleText returns the handle a view's capture h, its Go, names: the
// variable as the page writes it, for one of another package that the
// registry gives (templstackui.Handle("PKGPATH.name")) PKG.name, and for a
// shard passed by its name (heldShard) that name.
func handleText(h string) string {
	if q, ok := strings.CutPrefix(h, "templstackui.Handle("); ok {
		if name, err := strconv.Unquote(strings.TrimSuffix(q, ")")); err == nil {
			return path.Base(name)
		}
	}
	if name, err := strconv.Unquote(h); err == nil {
		return name
	}
	return h
}

// pageBlock is what the blocks pass made of a candidate (blocks): the
// reference and the captures of its function, or what stopped it.
type pageBlock struct {
	ref      string
	captures []blockCapture
	stop     *blockStop
}

// pageBuilder returns the builder of the view of the page template h, whose
// function is fd.
func (r *rewriter) pageBuilder(h *parser.HTMLTemplate, fd *ast.FuncDecl) *blockBuilder {
	built := map[string]*builtComponent{}
	bb := &blockBuilder{r: r, c: &candidate{at: h.Expression.Range.From}, start: fd.Body.Pos(), locals: map[types.Object]string{}, used: map[string]bool{},
		byKey: map[captureKey]int{}, built: &built, called: map[string]bool{}, page: true, notes: new([]string)}
	for i, id := range paramsOf(fd) {
		obj := r.pkg.Info.Defs[id]
		key := captureKey{obj, ""}
		bb.locals[obj], bb.byKey[key] = "c"+strconv.Itoa(i), i
		bb.captures = append(bb.captures, blockCapture{id.Name, transpile.Descriptor(obj.Type()), obj.Type(), id.Pos(), key})
	}
	return bb
}

// build writes the view of the page template h and returns what stops it,
// or nil.
func (bb *blockBuilder) build(h *parser.HTMLTemplate) *blockStop {
	if len(bb.captures) > 0 {
		bb.allow("pageParams")
	}
	bb.state = bb.r.declaresState(h.Children)
	bb.nodes(h.Children, nil, true)
	return bb.stop
}

// pageBlock writes the block the blocks pass built of the candidate n, by
// reference, or stops the page with what stopped the block; the builder
// that collects every stop goes on into the block by the rules of a page,
// which templ writes before next.
func (bb *blockBuilder) pageBlock(n, next parser.Node) {
	pb := bb.r.pageBlocks[n]
	switch {
	case pb.stop != nil && bb.all != nil:
		bb.all.add(Stop{Text: pb.stop.what}, pb.stop.where)
		bb.structure(n, next)
	case pb.stop != nil:
		if bb.stop == nil {
			bb.stop = pb.stop
		}
	default:
		bb.allow("pageBlock")
		bb.table(pb.ref)
		args := make([]string, len(pb.captures))
		for i, c := range pb.captures {
			args[i] = bb.captureOf(c.key, c.expr, c.typ, c.goType, c.at)
		}
		bb.write("b.block(" + transpile.Quote(pb.ref) + ", [" + strings.Join(args, ", ") + "])")
	}
}

// handleDescriptors are the type descriptors of the framework's handles:
// procedures and streams, shards, forms, element references and resources.
var handleDescriptors = []string{"p", "h", "F", "r", "q"}

// handleStop returns what stops a page's view that reads key, written text,
// of type t, from outside the page: anything but a resource, a procedure, a
// stream, a form or a shard of any package, read whole (each read of a data
// request, each call, passes its own endpoint's chain, ui/pagedata.go; a
// view navigation answers only where the page's chain placed each form,
// ui/formview.go).
func (bb *blockBuilder) handleStop(key captureKey, text string, t types.Type) string {
	v, ok := key.root.(*types.Var)
	if _, foreign := bb.r.handleVars[v]; foreign {
		return "" // a handle of another package a form reads (formhandles.go)
	}
	if !ok || !packageLevel(v) {
		return fmt.Sprintf(stopPageLocal, text)
	}
	switch {
	case key.path == "" && heldHandle(t):
		return ""
	case slices.Contains(handleDescriptors, transpile.Descriptor(t)):
		return fmt.Sprintf(stopHandle, text, types.TypeString(t, bb.r.qualifier))
	}
	return fmt.Sprintf(stopPackageVar, text)
}

// pageStatement returns templ's statement of the structure n, or stops the
// page: a page's structures are not blocks, whose statements the blocks
// pass checked.
func (bb *blockBuilder) pageStatement(n parser.Node) ast.Stmt {
	stmt := bb.r.statement(n)
	if stmt == nil {
		bb.fail(bb.c.at, "has a structure the generator cannot find in templ's code")
	}
	return stmt
}

// pageProduct stops a page whose expression at pos multiplies
// floating-point values, and reports whether it did: the conversions that
// keep Go from fusing the product would change the page's Go, which a view
// leaves as it is.
func (bb *blockBuilder) pageProduct(js transpile.JS, pos token.Pos) bool {
	if bb.page && bb.component == "" && len(js.FloatProducts) > 0 {
		bb.failGo(pos, stopFloatPage)
		return true
	}
	return false
}

// noteReads notes, for a page's view, each resource js reads that the view
// evaluates itself, at pos: its whole result reaches the browser on a
// navigation the browser renders (Verdict.Notes).
func (bb *blockBuilder) noteReads(js transpile.JS, pos token.Pos) {
	if bb.notes == nil {
		return
	}
	for i, c := range js.Captures {
		if note := js.CaptureExprs[i] + " (at " + bb.r.where(pos) + ")"; transpile.IsResource(c.Type()) && !slices.Contains(*bb.notes, note) {
			*bb.notes = append(*bb.notes, note)
		}
	}
}
