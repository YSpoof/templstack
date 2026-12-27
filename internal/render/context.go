// Package render is the machinery that packages rx and ui share: the render
// context carried in a context.Context, signal identities and scopes, the
// text form of values, the value codec and the payload encoder of the wire
// format, the markers with the render's token and the signal table, the
// frame digest's cuts, the rules both sides of the wire follow (URLs,
// redirects, class and style, handler options, state and storage keys,
// application events), the decoding of form submissions, the record of a
// request's cookies and flash, and a reader of what a render wrote, for
// test helpers. It exports nothing to applications; rx and ui wrap what
// they need.
package render

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"
)

// A reactive expression treats int as 64 bits wide, because the browser does.
// This constant does not compile where int is narrower, so a 32-bit build
// fails here instead of disagreeing with the browser at run time.
const _ uint = 1 << 63

// Context is the state of one render.
type Context struct {
	// Request is the HTTP request being rendered for, or nil outside HTTP.
	Request *http.Request
	// Status is the response status the render asked for; 0 means 200.
	Status int
	// Outcome is how the render ended early, recorded by the component that
	// ended it, which then returns ErrEnded. A recorded outcome decides the
	// answer, whatever error the render returned; the last one recorded
	// wins.
	Outcome Outcome
	// signals counts the identities created so far in every scope; the
	// count is the next ID.Key.
	signals int
	// token is the render's marker token, made on first use under
	// tokenOnce.
	token     string
	tokenOnce sync.Once
	// actionBase is what the actions of the page's forms start with, read
	// from the request's address on first use under actionOnce
	// (Context.FormAction, form.go).
	actionBase string
	actionOnce sync.Once
	// page is the scope of the identities outside shards and the page
	// region; region the page region's, nil until the region is entered
	// (EnterRegion).
	page   scope
	region *scope
	// regionDepth counts the renders of the page region under way
	// (InRegion).
	regionDepth int
	// varying counts the bodies of a template's if, else, for and switch
	// cases under way around the render's position (Vary).
	varying int
	// opaque counts the opaque spans under way (Opaque); cuts are the
	// spans the frame digest leaves out (frame.go).
	opaque int
	cuts   []Cut
	// NamedVisitor is set by a page render (package ui) that names its
	// visitor, by the framework's session or ui.SnapshotVisitor: only then
	// does the frame digest leave out what the browser keeps current
	// (Cutting), since only then does a change of visitor replace the body.
	NamedVisitor bool
	// RouteView is the key of the view of the route a page render answers
	// (package ui, from its route tree), "" for none: the one view the
	// render records (RecordView).
	RouteView string
	// BrowserView is set by a page render of a route the browser renders
	// the page of from its view whatever the program's setting (an ssr=false
	// route, package ui): the table carries the descriptors of the forms the
	// view reaches, as while FormsInBrowser.
	BrowserView bool
	// sent holds the values a shard request sent for the signals of its
	// scope, by identity text (see Restore).
	sent map[string]Sent
	// ShardRender is set by the shard endpoint: the render is a shard's
	// render again, where a deferred shard renders in place.
	ShardRender bool
	// stateKeys are the keys of URL state and snapshots the render declared,
	// "KIND KEY" (query.go), to the handle that declared it (nil for a
	// direct call).
	stateKeys map[string]any
	// storageKeys are the storage signals the render declared, "KIND KEY"
	// to the signature of the first declaration (storage.go).
	storageKeys map[string]string
	// arguments are the signal arguments of the shards whose content is
	// rendering, the innermost's last (HoldArguments, setrefused.go).
	arguments []setArgument
	// table is the signal table of a page or shard render (table.go), nil
	// in every other render.
	table *table
	// blocks are the State and Ref identities of each open block, innermost
	// last (block.go).
	blocks []openBlock
	// resources holds the resources the render read (resourceresult.go).
	resources resourceMemo
	// Poll is the wait before the next poll that the instance a shard
	// request renders again asked for (ui.PollIn), when PollAsked.
	Poll      time.Duration
	PollAsked bool
	// choice is what the render knows of the select or textarea it binds
	// (Bound).
	choice choice
}

// choice is the value of the last binding of a select or a textarea, known
// unless the binding gave none (a form's field shows a failed submission
// only), the values of a form's field, every text shown for it, given when
// the page gives them back, and, while the options of a bound select are
// written, open, multiple and disabled for a form's multiple one, with
// matched once one of them was marked, last whether the last option
// written was, and blocks, the blocks open around the select.
type choice struct {
	value                                                        string
	values                                                       []string
	known, given, open, matched, multiple, disabled, shown, last bool
	blocks                                                       int
}

// Bound records value, the text form of the value of a binding that writes
// the marker alone (rx/ref fieldContent, FormField on a select or a
// textarea), or that it knows none: what OpenSelect and BoundText take.
func (rc *Context) Bound(value string, known bool) {
	rc.choice = choice{value: value, known: known}
}

// BoundTexts records texts, the texts a form's field shows (rx/ref
// formBound): the first as Bound's value, known when there is one, and all
// of them for a multiple select (OpenMultiple), given when the page gives
// the field's texts back: it shows an outcome of the form, and the field is
// not sensitive.
func (rc *Context) BoundTexts(texts []string, given bool) {
	var first string
	if len(texts) > 0 {
		first = texts[0]
	}
	rc.Bound(first, len(texts) > 0)
	rc.choice.values, rc.choice.given = texts, given
}

// OpenSelect opens the bound select whose binding Bound recorded last: its
// options are written next.
func (rc *Context) OpenSelect() {
	c := &rc.choice
	c.open, c.matched, c.multiple, c.disabled, c.blocks = true, false, false, false, len(rc.blocks)
}

// OpenMultiple opens a multiple select with a form's Field, whose field
// BoundTexts recorded last: while the page gives its texts back, every
// option whose value is among them is marked, none when none was sent, and
// the selected its author writes gives way, unless the select is disabled,
// which sends nothing (Matched).
func (rc *Context) OpenMultiple(disabled bool) {
	rc.OpenSelect()
	rc.choice.multiple, rc.choice.disabled = true, disabled
}

// CloseSelect closes the bound select: an option written after it is no
// option of it.
func (rc *Context) CloseSelect() { rc.choice.open = false }

// Choose reports whether the option of value v is one the open bound
// select marks selected: the first whose value equals the bound one; in a
// multiple select, each whose value is among the bound values. An option
// of a block inside the select is none: the browser renders the block
// again alone, where no select is open.
func (rc *Context) Choose(v string) bool {
	c := &rc.choice
	switch {
	case !rc.Marking():
		c.last = false
	case c.multiple:
		c.last = slices.Contains(c.values, v)
	case c.matched || v != c.value:
		c.last = false
	default:
		c.matched, c.last = true, true
	}
	return c.last
}

// Chosen reports whether Choose marked the option written last: its
// author's selected is written once (MultipleInitialRef).
func (rc *Context) Chosen() bool { return rc.choice.last }

// Marking reports whether the open bound select marks the options of its
// value here: it knows one, a multiple one that its texts are given, and no
// block opened inside it.
func (rc *Context) Marking() bool {
	c := &rc.choice
	known := c.known
	if c.multiple {
		known = c.given
	}
	return c.open && known && len(rc.blocks) == c.blocks
}

// Matched reports whether the selected an author writes on an option of
// the open bound select, marking here, gives way (OptionInitialRef,
// MultipleInitialRef): an earlier option holds its value, or the select is
// an enabled multiple one, whose options the texts given decide alone.
func (rc *Context) Matched() bool {
	c := &rc.choice
	return rc.Marking() && (c.matched || c.multiple && !c.disabled)
}

// Sent reports whether the value Bound recorded last is known: a form's
// field shows a text sent for it (CheckedInitialRef).
func (rc *Context) Sent() bool { return rc.choice.known }

// BoundOutcome records that the form of the field Bound recorded last
// shows an outcome: a failed submission, or ui.Again's (CheckboxInitialRef).
func (rc *Context) BoundOutcome() { rc.choice.shown = true }

// ShowsOutcome reports what BoundOutcome recorded.
func (rc *Context) ShowsOutcome() bool { return rc.choice.shown }

// BoundText returns the value Bound recorded last, "" when it knows none.
func (rc *Context) BoundText() string { return rc.choice.value }

// AskPoll records an ask for the next poll in d: of several asks the
// shortest positive one wins, zero only when every ask was zero.
func (rc *Context) AskPoll(d time.Duration) {
	if !rc.PollAsked || (d > 0 && (rc.Poll == 0 || d < rc.Poll)) {
		rc.Poll = d
	}
	rc.PollAsked = true
}

type plainKey struct{}

// WithPlainText returns ctx marked as rendering the content of an element
// whose content the browser shows as text (<textarea>, <title>), where a
// reactive text has to be written without its marker comments.
func WithPlainText(ctx context.Context) context.Context {
	return context.WithValue(ctx, plainKey{}, true)
}

// PlainText reports whether ctx was marked by WithPlainText.
func PlainText(ctx context.Context) bool {
	plain, _ := ctx.Value(plainKey{}).(bool)
	return plain
}

type key struct{}

// With returns ctx carrying rc.
func With(ctx context.Context, rc *Context) context.Context {
	return context.WithValue(ctx, key{}, rc)
}

// From returns the render context in ctx, or nil.
func From(ctx context.Context) *Context {
	rc, _ := ctx.Value(key{}).(*Context)
	return rc
}

// Must returns the render context in ctx. Without one, signals could not get
// identities that are unique in the page, so it panics with a message that
// names caller, the function the application called.
func Must(ctx context.Context, caller string) *Context {
	rc := From(ctx)
	if rc == nil {
		panic(caller + ": the context carries no render context; render the component through ui.Page, or with a context from ui.NewContext outside HTTP")
	}
	return rc
}

// NextSignal returns a number unique in the render, which ID.Key holds.
func (rc *Context) NextSignal() int {
	rc.signals++
	return rc.signals - 1
}

// Outcome is how a render ended early: a redirect, by ui.Redirect or
// ui.Moved, or a failure with a status, by ui.Fail. A redirect wins over a
// failure: ui.Fail records nothing once a redirect is recorded. The zero
// Outcome is none.
type Outcome struct {
	// Redirected marks a redirect, whatever its destination: an empty one
	// is refused as any other refused destination, not taken for none.
	Redirected bool
	// Redirect is the destination as written, "" for a failure.
	Redirect string
	// Status is the response status: 303 or 308 for a redirect, the status
	// ui.Fail was given for a failure.
	Status int
	// Failed marks a failure, whatever its status.
	Failed bool
}

// Ended reports whether the render recorded an outcome.
func (o Outcome) Ended() bool { return o.Redirected || o.Failed }

// ErrEnded is the error a component that records an Outcome returns to stop
// the render; templ passes it up through every component. It is not what
// decides: the recorded Outcome is, also when a component swallowed the
// error.
var ErrEnded = errors.New("templstack: the render ended early")

// Vary raises (by 1) or lowers (by -1) the count of the bodies of a
// template's if, else, for and switch cases under way, which the generated
// code says at the start and the end of each body that holds a State, a
// component call, the children or a component value (rx/ref VaryIn,
// VaryOut). A State made while it is above zero is the same one on another
// render only by chance (another branch, another row, the same component
// elsewhere): member k lists it unknown, never kept (keepMember). A body
// left early, by an error, leaves the count raised: the safe direction.
func (rc *Context) Vary(by int) {
	if rc != nil {
		rc.varying += by
	}
}
