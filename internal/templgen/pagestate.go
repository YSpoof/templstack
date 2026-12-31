package templgen

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// URL state, storage signals and snapshots in a page's view
// (design-pages-islands.md 3). The view declares each as a page state
// whose binding the render context keeps (browser/blockIsland.js
// viewSlots):
//
//	const v_page = $.query(b, "page", "i", (1n));
//	const v_all = $.queryFlag(b, "all");
//	const v_n = $.query(b, "n", "i", (1n), true); // a render key (renderkeys.go)
//	const v_theme = b.stored("l", "theme", "t", ("light"));
//	const v_leads = b.stored("e", "sync", "b", (false)); // Leader: no initial
//	const v_draft = b.snapshot("draft", "t", (""));
//
// A Query starts from the destination URL's query, as the server's does; a
// storage signal and a snapshot render their initial, as the server does,
// and are restored at the bind. A storage key may be computed; the others
// are constants (queries). Inside
// a block, which renders again in the browser, they stop it: the builder
// throws there.

// stopDeclaredBlock: Query, QueryFlag, LocalStorage, SessionStorage,
// Memory, Broadcast, Leader and Snapshot inside a block; %s is the function.
const stopDeclaredBlock = "declares %s inside a block, which renders again in the browser: declare it at page level"

// stopDeclaredRepeated: Query, QueryFlag and Snapshot declared in a loop's
// body or a component's children, which the page may evaluate more than
// once; the server panics on the second declaration of a key in one render
// (keytwice.go). The format names the function twice.
const stopDeclaredRepeated = "declares %s where the page may evaluate it more than once (a loop's body, a component's children), and the server refuses a key declared twice: declare it before, {{ x := %s(ctx, …) }}, and use x there"

// pageSignals are the rx functions a page's view declares as page state
// bound to the URL, to storage, to the document's memory, to the origin's tabs
// or to a snapshot.
var pageSignals = []string{"Query", "QueryFlag", "LocalStorage", "SessionStorage", "Memory", "Broadcast", "Leader", "Snapshot"}

// pageSignal returns the JavaScript of the declaration of the page signal
// that call of name declares, after "const v_x = ".
func (bb *blockBuilder) pageSignal(name string, call *ast.CallExpr) string {
	key, _ := bb.js(call.Args[1], true) // a storage key may be computed (queries)
	render := ""
	if bb.r.renderKey(call) {
		render = ", true"
	}
	if name == "QueryFlag" {
		bb.allow("urlState")
		return "$.queryFlag(b, " + key + render + ")"
	}
	typ := transpile.Quote(signalType(bb.r.pkg.Info.TypeOf(call)))
	initial := leaderInitial
	if name != "Leader" {
		initial, _ = bb.js(call.Args[2], true)
	}
	switch name {
	case "Query":
		bb.allow("urlState")
		return "$.query(b, " + key + ", " + typ + ", " + initial + render + ")"
	case "Snapshot":
		bb.allow("stored")
		return "b.snapshot(" + key + ", " + typ + ", " + initial + ")"
	}
	bb.allow("stored")
	return "b.stored(" + storageKinds[name] + ", " + key + ", " + typ + ", " + initial + ")"
}

// stateDeclaration writes the declaration of obj that h, a handle of URL
// state or of a snapshot, lowers to, as pageSignal writes the direct
// call's, with shared true, which binds every Use of the handle to one
// signal (browser/urlState.js); or stops as storedDeclaration does. call is
// the Use call. The server declares a handle's key more than once in a
// render, so a loop's body is no stop.
func (bb *blockBuilder) stateDeclaration(obj types.Object, h *storedHandle, call *ast.CallExpr, at parser.Position) {
	switch {
	case h.stop != "" || h.err != "":
		bb.fail(at, h.stop+h.err)
		return
	case !bb.page:
		bb.fail(at, fmt.Sprintf(stopDeclaredBlock, h.name))
		return
	}
	render := strconv.FormatBool(bb.r.renderKey(call))
	typ := transpile.Quote(signalType(bb.r.pkg.Info.TypeOf(call)))
	var value string
	switch h.name {
	case "Query":
		bb.allow("urlState")
		value = "$.query(b, " + h.keyJS + ", " + typ + ", " + h.initial + ", " + render + ", true)"
	case "QueryFlag":
		bb.allow("urlState")
		value = "$.queryFlag(b, " + h.keyJS + ", " + render + ", true)"
	default:
		bb.allow("stored")
		value = "b.snapshot(" + h.keyJS + ", " + typ + ", " + h.initial + ", true)"
	}
	bb.line("const " + bb.local(obj) + " = " + value + ";")
}

// storageKinds are the kinds of the storage signals, as a view writes
// them, by the rx function that declares one.
var storageKinds = map[string]string{"LocalStorage": `"l"`, "SessionStorage": `"t"`, "Memory": `"m"`, "Broadcast": `"b"`, "Leader": `"e"`}

// leaderInitial is the JavaScript of the value of a Leader, which takes no
// initial one, until the browser sets it.
const leaderInitial = "(false)"

// signalType returns the type text of the value of a signal of type t.
func signalType(t types.Type) string {
	return strings.TrimPrefix(transpile.Descriptor(t), "s")
}

// stateValue returns the JavaScript of the value the first render of the
// page-level state obj holds, value the JavaScript of its initial: for
// URL state the one the query $q gives, as the view's $.query reads it.
func (a *readArgs) stateValue(obj types.Object, value string) string {
	info := a.bb.r.pkg.Info
	call := ast.Unparen(a.decls[obj].Rhs[0]).(*ast.CallExpr)
	name, key := rxCall(info, call), ""
	if h := a.bb.r.stateUse(call); h != nil {
		name, key = h.name, h.keyJS
	} else if name == "Query" || name == "QueryFlag" {
		key = transpile.Quote(constant.StringVal(info.Types[call.Args[1]].Value))
	}
	switch name {
	case "Query":
		return "$.readQuery($q, " + key + ", " + transpile.Quote(signalType(info.TypeOf(call))) + ", " + value + ")"
	case "QueryFlag":
		return "$.readFlag($q, " + key + ")"
	}
	return value
}
