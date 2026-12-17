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
	"reflect"

	"github.com/a-h/templ"
)

// Middleware is the middleware chain of a directory of a route tree: the
// chain of the directory above it, Parent, then the directory's own
// middleware, Own, outermost first. Package is the import path of the
// directory's package, or main for a root package named main. PublicCode
// is set for a directory whose own middleware does not guard code: the
// code of its packages is grouped as if it had none.
type Middleware struct {
	Parent     *Middleware
	Package    string
	Own        []func(http.Handler) http.Handler
	PublicCode bool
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
// tree whose page addresses end in a slash (//templstack:slash), whose
// views pages.js never names: the browser cannot tell the address the
// server answers.
type TreeSpec struct {
	Name, Path, Package string
	Pages, Imports      []string
	Views               map[string]string
	Slash               bool
}

// Tree is a registered route tree. Its identity is its pointer.
type Tree struct{ Spec TreeSpec }

// ErrorPages lists the error pages of a route for a status, nearest first.
type ErrorPages = func(r *http.Request, status int) []func() templ.Component

var (
	// RegisterScript adds the expression table of a generated file.
	RegisterScript func(key, source string)
	// RegisterStyles sets the program's stylesheet.
	RegisterStyles func(css string)
	// RegisterView adds the view of a page that passed the page check,
	// with its reads and its handles.
	RegisterView func(key, source, reads string, handles []any)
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
	// Attach puts pkg and the packages below it in t, behind chain.
	Attach func(t *Tree, chain *Middleware, pkg string)
	// TreeWorker is the service worker wrapper of t.
	TreeWorker func(t *Tree, next http.Handler, publicFiles []string, source string) http.Handler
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

// Inline is the render of a shard instance a mutation's answer carries:
// HTML nil for an unchanged digest, Poll nil when the render asked none.
type Inline struct {
	Name, Instance, Token, Digest string
	HTML                          *string
	Poll                          *int64
}

// LiveFrame is a line of a live connection: its kind, and what its kind
// carries. Open fills Shards, Events and Conn, refresh Name, event Name and
// Detail, attach Stream and Type, value Stream and Value, end and fail
// Stream.
type LiveFrame struct {
	Kind, Name, Detail, Type, Conn string
	Shards, Events                 []string
	Stream                         int
	Value                          []byte
}

// What ui/uitest calls: the encoders of requests (ui/testwire.go) and the
// readers of answers (ui/testread.go).
var (
	// EncodeCall returns the path and the body of a call of the declared
	// procedure proc with args, checked against its parameters, carrying
	// riders, checked against the shards it declares, and the type of its
	// result.
	EncodeCall func(proc any, args []any, riders []Rider) (path string, body []byte, result reflect.Type, err error)
	// FormRiders returns the pair of a submission in place of the form
	// name that carries riders, checked against the shards it declares.
	FormRiders func(name string, riders []Rider) (pair, value string, err error)
	// EncodeResource returns the path and the body of a request of the
	// declared resource with one set of args, checked against its
	// parameters, and the type of its result.
	EncodeResource func(resource any, args []any) (path string, body []byte, result reflect.Type, err error)
	// EncodeStream is EncodeCall for a declared stream; the type is the one
	// of its values.
	EncodeStream func(stream any, args []any) (path string, body []byte, value reflect.Type, err error)
	// EncodeShard returns the path and the body of a request of the shard
	// name for its instance, from the placed arguments or args, with
	// signals, the JSON object of the instance's scope ("" for none).
	EncodeShard func(name, instance, placed, signals string, args []any) (path string, body []byte, err error)
	// EncodeLive returns the path and the body of the live connection the
	// page, an answer's body, holds while shown: its live shards, read from
	// the markers of token, and the server events its handlers listen to.
	EncodeLive func(page, token string) (path string, body []byte, err error)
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
	// HasView reports whether a route tree has a page of pattern, and
	// whether that page has a registered view.
	HasView func(pattern string) (page, has bool)
	// RendersInBrowser reports whether a route tree has a page of
	// pattern, and whether its pages.js names that page's view.
	RendersInBrowser func(pattern string) (page, renders bool)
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
)
