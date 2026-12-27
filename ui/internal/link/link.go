// Package link connects package ui with its two users inside the module:
// ui/gen, which holds what generated code calls, and ui/uitest, the test
// helpers. Both import ui for its types; what they need of ui's unexported
// parts, so that there is one registry of expressions, one page renderer
// and one implementation of the wire format, ui gives through these
// functions, which it sets when it is initialized. Nothing else may use
// them.
package link

import (
	"net/http"
	"net/url"
	"reflect"
	"time"

	"github.com/a-h/templ"
)

// Middleware is the middleware chain of a directory of a route tree: the
// chain of the directory above it, Parent, then the directory's own
// middleware, Own, outermost first. Package is the import path of the
// directory's package, or main for a root package named main. PublicCode
// is set for a directory whose own middleware does not guard code: the
// code of its packages is grouped as if it had none. ErrorPages lists the
// error pages that serve the directory, its own and those above it, which
// ui.ErrorPage renders; nil for a chain built by a handler generated before
// it.
type Middleware struct {
	Parent     *Middleware
	Package    string
	Own        []func(http.Handler) http.Handler
	PublicCode bool
	ErrorPages ErrorPages
}

// TreeSpec describes a route tree as its generated handler registers it:
// Name is the root package as its functions are named at run time (main
// for a package main, else Path), Path its import path, Package its
// package name, Pages its page list (pages.js), Imports the packages
// outside the tree that register expression tables and that the root
// package imports, directly or not, in any module, and Views the page
// component of each page with a page region, by its route's pattern
// without the method (/posts/{id}): its qualified name, the key its view
// is registered under when it has one (RegisterView). Slash is set for a
// tree whose page addresses end in a slash (//templstack:slash), which
// pages.js tells the browser beside the views it names, so that a
// navigation goes to the address the server answers. Modes gives the page
// mode of each route that has one, by the same pattern as Views.
// ErrorPages lists the error pages of the root directory, nil for none,
// which ui.ErrorPage renders for a request that ran no chain.
type TreeSpec struct {
	Name, Path, Package string
	Pages, Imports      []string
	Views               map[string]string
	Slash               bool
	Modes               map[string]PageMode
	ErrorPages          ErrorPages
}

// PageMode is a page's mode, written on its directive: the default, SSR
// and CSR, is no mode.
type PageMode string

// The page modes: CSROff, csr=false, renders the page on the server only,
// without the browser runtime; SSROff, ssr=false, makes the server send
// the layouts and an empty page region on a document load, which the
// runtime fills by rendering the page's view.
const (
	CSROff PageMode = "csr=false"
	SSROff PageMode = "ssr=false"
)

// Tree is a registered route tree. Its identity is its pointer.
type Tree struct{ Spec TreeSpec }

// Probe, under ProbeKey in a request's context, asks the route handler the
// request reaches for its tree: the handler sets Tree as it marks the
// request as its own, and ends the request there, answered 400 by its mux
// before any middleware or page runs (uitest, for the helpers that answer by
// page pattern). Only code of this module can put a probe in a context: it
// is not a header, a query or any other part of a request from the network,
// and it reveals the tree to the caller that made the request, nothing more.
type Probe struct{ Tree *Tree }

// ProbeKey is the context key of a Probe.
type ProbeKey struct{}

// StandInKey is the context key of a stand-in for the middleware chains of a
// route tree, a func(http.Handler) http.Handler (uitest.Client.PastGuards):
// wherever its request would run behind a directory's chain, it runs behind
// the stand-in instead, which counts as that chain having run. As for a
// Probe, only code of this module can put one in a context: no part of a
// request from the network sets it.
type StandInKey struct{}

// ErrorPages lists the error pages of a route for a status, nearest first.
type ErrorPages = func(r *http.Request, status int) []func() templ.Component

var (
	// RegisterScript adds the expression table of a generated file.
	RegisterScript func(key, source string)
	// RegisterUses records the tables of other packages that the blocks
	// of a generated file use, and checks their fingerprints.
	RegisterUses func(key string, uses map[int][]string, fingerprints map[string]string)
	// RegisterForms records the fingerprints of the browser forms of the
	// components of a generated package.
	RegisterForms func(fingerprints map[string]string)
	// RegisterPasswords records the fields that generated code writes as
	// password inputs, by the type of the forms' input, (*T)(nil).
	RegisterPasswords func(byType map[any][]string)
	// WithholdValues keeps the values of the forms of the input types out
	// of the page of a failed submission, each (*T)(nil).
	WithholdValues func(types ...any)
	// RegisterStyles sets the program's stylesheet.
	RegisterStyles func(css string)
	// RegisterView adds the view of a page that passed the page check,
	// with its reads and the names of its handles, which handles gives at
	// first use.
	RegisterView func(key, source, reads string, names []string, handles func() []any)
	// RegisterFile records a file of a set, a *ui.FileSet, that generated
	// browser code names by its identity.
	RegisterFile func(id string, set any, name, at string)
	// Route serves a page of a route tree, with its error pages.
	Route func(page func(r *http.Request) templ.Component, errorPages ErrorPages) http.Handler
	// RouteNotFound serves a path that names no page.
	RouteNotFound func(errorPages ErrorPages) http.Handler
	// NoPage is the component a page function returns for a path that
	// names no page.
	NoPage templ.Component
	// Protect puts a handler behind the cross-origin protection.
	Protect func(h http.Handler) http.Handler
	// RouteRedirect answers a redirect of a route handler's path step.
	RouteRedirect func(w http.ResponseWriter, r *http.Request, to string, status int)
	// RouteAnswer marks a request with the answer the route handler gives
	// it once the chain of its route handed it on: its 405, or its
	// redirect to the other form of a page's address.
	RouteAnswer func(r *http.Request, h http.Handler) *http.Request
	// Chain builds and registers the middleware chain of a directory.
	Chain func(parent *Middleware, pkg string, own ...func(http.Handler) http.Handler) *Middleware
	// PublicCodeChain is Chain for a directory whose middleware does not
	// guard the code of its packages.
	PublicCodeChain func(parent *Middleware, pkg string, own ...func(http.Handler) http.Handler) *Middleware
	// RootPackage proves at start that attribution works, for the root
	// package of a tree with middleware.
	RootPackage func(name, path string)
	// Behind puts a handler behind a chain.
	Behind func(m *Middleware, h http.Handler) http.Handler
	// FormPost puts a page's handler behind the checks of a form
	// submission.
	FormPost func(h http.Handler) http.Handler
	// RefuseDevHost answers 403 to a request for a name development mode
	// does not serve, and reports whether it did.
	RefuseDevHost func(w http.ResponseWriter, r *http.Request) bool
	// Install puts the request record in a request, once.
	Install func(w http.ResponseWriter, r *http.Request) (http.ResponseWriter, *http.Request)
	// RegisterTree proves attribution from the root package and registers
	// a route tree.
	RegisterTree func(spec TreeSpec) *Tree
	// InTree marks a request as served by the handler of t.
	InTree func(r *http.Request, t *Tree) *http.Request
	// CheckModes panics unless every ssr=false page of t has a view the
	// browser can render.
	CheckModes func(t *Tree)
	// Attach puts pkg and the packages below it in t, behind chain.
	Attach func(t *Tree, chain *Middleware, pkg string)
	// TreeWorker is the service worker wrapper of t.
	TreeWorker func(t *Tree, next http.Handler, publicFiles, network []string, source string) http.Handler
)

// RequestKind is a kind of request the test helpers send, for
// RequestHeaders.
type RequestKind int

// The kinds of requests of RequestHeaders.
const (
	DocumentLoad      RequestKind = iota // a page loaded as a document
	Navigation                           // a page fetched by the runtime's navigation
	CallRequest                          // a procedure call
	ShardRequest                         // a shard rendered again
	StreamRequest                        // a stream
	Submission                           // a form submitted without JavaScript
	SubmissionInPlace                    // a form submitted by the runtime
)

// Rider is a shard instance a call or a submission carries
// (uitest.Client.Showing): the shard's name and the body of its request.
type Rider struct {
	Name string
	Body []byte
}

// ResourceRead is a set of arguments of a declared resource a call or a
// submission carries (uitest.Client.ShowingResources): the resource and
// its arguments, checked when the request is made.
type ResourceRead struct {
	Resource any
	Args     []any
}

// DeclaredLimit is the time limit one declaration of kind (procedure, form,
// resource or shard) named Name was given: ui.NoLimit for no limit.
type DeclaredLimit struct {
	Kind, Name string
	Limit      time.Duration
}

// ResourceInfo is a resource a tree serves, as Resources lists it: its
// name, the types of its parameters and of its result, whether it is live,
// and Encode, which returns the path and the body of a request of it with
// args, checked against its parameters.
type ResourceInfo struct {
	Name   string
	Params []reflect.Type
	Result reflect.Type
	Live   bool
	Encode func(args []any) (path string, body []byte, err error)
}

// LiveResource is a resource the live connection lists
// (uitest.Client.Live): the declared resource and its generation, the one
// the page's table carries unless AtGen is set.
type LiveResource struct {
	Resource any
	AtGen    bool
	Gen      uint64
}

// Inline is the render of a shard instance a mutation's answer carries:
// HTML nil for an unchanged digest, Poll nil when the render asked none.
type Inline struct {
	Name, Instance, Token, Digest string
	HTML                          *string
	Poll                          *int64
}

// LiveFrame is a line of a live connection: its kind, and what its kind
// carries. Open fills Shards, Events, Resources and Conn, refresh and
// resource Name, event Name and Detail, attach Stream and Type, value
// Stream and Value, end and fail Stream. Resources is nil for an open frame
// that holds no list of resources, which the server sends when the body
// listed none.
type LiveFrame struct {
	Kind, Name, Detail, Type, Conn string
	Shards, Events, Resources      []string
	Stream                         int
	Value                          []byte
}

// What ui/uitest calls: the encoders of requests (ui/testwire.go) and the
// readers of answers (ui/testread.go).
var (
	// EncodeCall returns the path and the body of a call of the declared
	// procedure proc with args, checked against its parameters, carrying
	// riders and reads, checked against the shards and resources it
	// declares, and the type of its result.
	EncodeCall func(proc any, args []any, riders []Rider, reads []ResourceRead) (path string, body []byte, result reflect.Type, err error)
	// FormRiders returns the pairs of a submission in place of the form
	// name that carry riders and reads, checked against the shards and
	// resources it declares.
	FormRiders func(name string, riders []Rider, reads []ResourceRead) (pairs url.Values, err error)
	// ResourceSet returns the name of the declared resource, the key of
	// its set of args, checked against its parameters, and the type of its
	// result: the key tells which read of a call or submission an item of
	// the answer is for.
	ResourceSet func(resource any, args []any) (name, key string, result reflect.Type, err error)
	// ReadRidden returns the items the answer of a call or of a stay
	// carries for its reads, one per read in order, each [TYPE, VALUE],
	// [STATUS] or null; none for an answer without.
	ReadRidden func(status int, h http.Header, body []byte) (items [][]byte, err error)
	// EncodeResource returns the path and the body of a request of the
	// declared resource with one set of args, checked against its
	// parameters, and the type of its result.
	EncodeResource func(resource any, args []any) (path string, body []byte, result reflect.Type, err error)
	// Resources returns the resources the handler of t serves, sorted by
	// name (uitest.Client.Resources).
	Resources func(t *Tree) []ResourceInfo
	// EncodeStream is EncodeCall for a declared stream; the type is the one
	// of its values.
	EncodeStream func(stream any, args []any) (path string, body []byte, value reflect.Type, err error)
	// EncodeShard returns the path and the body of a request of the shard
	// name for its instance, from the placed arguments or args, with
	// signals, the JSON object of the instance's scope ("" for none).
	EncodeShard func(name, instance, placed, signals string, args []any) (path string, body []byte, err error)
	// EncodeLive returns the path and the body of the live connection the
	// page, an answer's body, holds while shown: its live shards, read from
	// the markers of token, the resources listed, and the server events its
	// handlers listen to.
	EncodeLive func(page, token string, resources []LiveResource) (path string, body []byte, err error)
	// FormTarget returns the URL the declared form posts to from page, and
	// the form's name.
	FormTarget func(page string, form any) (target, name string, err error)
	// FormFiles returns the file fields of the form name.
	FormFiles func(name string) []string
	// RequestHeaders returns the headers of a request of kind from a page
	// of origin.
	RequestHeaders func(kind RequestKind, origin string) http.Header
	// ReadToken returns the token of an answer's markers.
	ReadToken func(h http.Header, body string) string
	// Shaped reports whether v has the exact shape the framework writes a
	// value of kind in: "session" a session token, "flash" the expiry and
	// tag of a flash cookie, "upload" a sealed token of a direct upload.
	Shaped func(kind, v string) bool
	// ReadRedirect returns an answer's redirect destination, or "".
	ReadRedirect func(status int, h http.Header) string
	// ReadRefresh returns the shards an answer refreshes.
	ReadRefresh func(h http.Header) []string
	// ReadResources returns the resources an answer refreshes.
	ReadResources func(h http.Header) []string
	// ReadResourceItem returns the one item of a resource's answer of
	// status 200: [TYPE, VALUE] as item, or the status of [STATUS]; none
	// for any other answer.
	ReadResourceItem func(status int, h http.Header, body []byte) (item []byte, itemStatus int, err error)
	// ReadEmbedded returns the result a page of body, whose markers carry
	// token, carries for the declared resource with args, as a value of
	// type t, and whether it carries one.
	ReadEmbedded func(body, token string, resource any, args []any, t reflect.Type) (v reflect.Value, ok bool, err error)
	// HasView returns how many route trees have a page of pattern, t
	// alone unless nil, and whether that page has a registered view (of
	// the last of them).
	HasView func(t *Tree, pattern string) (trees int, has bool)
	// RendersInBrowser returns how many route trees have a page of
	// pattern, t alone unless nil, and whether its tree's pages.js names
	// that page's view (of the last of them).
	RendersInBrowser func(t *Tree, pattern string) (trees int, renders bool)
	// ReadRefreshPage reports whether an answer refreshes the page.
	ReadRefreshPage func(h http.Header) bool
	// ReadEmits returns an answer's events as [name, detail] pairs.
	ReadEmits func(h http.Header) ([][2]string, error)
	// ReadStay reports whether an answer stays, and keeps the values.
	ReadStay func(status int, h http.Header) (stayed, keep bool)
	// ReadFlash returns the flash an answer delivers. plain: the client is
	// on a plain HTTP page.
	ReadFlash func(status int, h http.Header, plain bool) (kind, text string)
	// ReadFormErrors returns the field errors of a submission's answer.
	ReadFormErrors func(status int, h http.Header, body []byte) (map[string]string, error)
	// ReadInline returns the shard renders an answer carries, none for an
	// answer without them.
	ReadInline func(status int, h http.Header, body []byte) ([]Inline, error)
	// InlineAnswer returns the answer of the shard's own request that the
	// render e stands for.
	InlineAnswer func(e Inline) (status int, h http.Header, body string)
	// ReadResult returns a call's result as a value of type t.
	ReadResult func(status int, h http.Header, body []byte, t reflect.Type) (reflect.Value, error)
	// ReadFrames returns a stream's values of type t and whether it failed
	// (["fail"], or ["shutdown"]); cut allows a body without its last
	// frame, read up to a value. IsValueFrame reports whether a line is
	// a value frame.
	ReadFrames   func(status int, h http.Header, body []byte, t reflect.Type, cut bool) (values []reflect.Value, failed bool, err error)
	IsValueFrame func(line []byte) bool
	// WatchEmits has fn see each accepted ui.Emit and ui.EmitFor until
	// stop is called.
	WatchEmits func(fn func(name, audience, detail string)) (stop func())
	// AttachHeader returns the header of a stream request that attaches the
	// stream id to the live connection conn.
	AttachHeader func(conn string, id int) http.Header
	// ReadLiveValue returns the value of an attached stream's value frame,
	// its type text typ from the attach frame, as a value of type t.
	ReadLiveValue func(typ string, value []byte, t reflect.Type) (reflect.Value, error)
	// ReadLiveFrame reads a line of a live connection.
	ReadLiveFrame func(line []byte) (LiveFrame, error)
	// CookieName returns a cookie's name in the browser in this mode.
	// plain: the client is on a plain HTTP page (uitest.NewPlain).
	CookieName func(name string, plain bool) (string, error)
	// DecodeCookie decodes the value of the cookie wire, its name in the
	// browser, as ui.Cookie, or ui.Flashed for the flash's, does.
	DecodeCookie func(wire, raw string) (string, bool)
	// TestCookie returns the cookie name with value as ui.SetCookie writes
	// it. plain: the client is on a plain HTTP page (uitest.NewPlain).
	TestCookie func(name, value string, plain bool) (*http.Cookie, error)
	// LocalHost reports whether host, a Host header value, names the local
	// machine itself, which a browser treats as a secure context.
	LocalHost func(host string) bool
	// BadHost returns why host cannot be an entry of ui.Hosts, or "".
	BadHost func(host string) string
	// DeclaredLimits lists the time limits the program's declarations name,
	// by kind, then name.
	DeclaredLimits func() []DeclaredLimit
	// SetTimeCap sets the cap of every limit timer the runtime of the
	// pages this process serves arms, in milliseconds (ui/uitest
	// CapTimeLimits), 0 for none; it returns the cap it replaced.
	SetTimeCap func(ms int64) (previous int64)
)
