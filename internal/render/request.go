package render

import (
	"bytes"
	"context"
	"net/http"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
)

// Request is the record of one HTTP request the framework serves: the
// cookies set so far, whether the answer's header is written, whether the
// request's code read the session, and the values kept for it. Every entry of the framework (a
// generated route handler, ui.Page, ui.Assets) installs one, once: an
// entry inside another finds the outer one's in the request's context.
type Request struct {
	mu sync.Mutex
	// request is the request as it arrived, for its cookies.
	request *http.Request
	// kept names the cookie whose deletion is sent with any answer, a
	// failed one included: the session's, so a sign-out that fails after
	// ending the session still signs out.
	kept string
	// plain reports that the request's cookies go without the __Host-
	// prefix and Secure (package ui decides).
	plain bool
	// cookies are the cookies set so far, one per name, the last value,
	// in the order their names were first set.
	cookies []*http.Cookie
	// onceCookies are the cookies set while a function of Once ran that
	// returned, in the order set: they belong to its kept value, so Reset
	// keeps them and a failed answer (Write) sends them.
	onceCookies []*http.Cookie
	// written is set once the answer's header is written: a cookie set
	// after it would be lost.
	written bool
	// sessionRead is set when code of the request read the session or a
	// flash.
	sessionRead bool
	// flash is the request's flash (ui.Flash, ui.Flashed), apart from
	// cookies, so a flash set and the deletion of the one read never
	// overwrite each other.
	flash FlashState
	// visitor is the name ui.SnapshotVisitor gave the request's visitor,
	// visitorNamed whether it was called.
	visitor      string
	visitorNamed bool
	// values are the values kept for the request (Once), by key.
	values map[any]*onceValue
}

// onceValue is a value kept for a request under a key (Once).
type onceValue struct {
	mu    sync.Mutex
	done  bool
	value any
	// running is the id of the goroutine running fn, 0 when none: set
	// and cleared while mu is held.
	running atomic.Uint64
}

type requestKey struct{}

// WithRequest returns ctx carrying rec.
func WithRequest(ctx context.Context, rec *Request) context.Context {
	return context.WithValue(ctx, requestKey{}, rec)
}

// RequestFrom returns the request record in ctx, or nil.
func RequestFrom(ctx context.Context) *Request {
	rec, _ := ctx.Value(requestKey{}).(*Request)
	return rec
}

// NewRequest returns the record of r; plain says its cookies go without the
// __Host- prefix and Secure. The deletion of the cookie kept is sent with
// any answer.
func NewRequest(r *http.Request, kept string, plain bool) *Request {
	return &Request{request: r, kept: kept, plain: plain}
}

// PlainCookies reports whether the request's cookies go without the
// __Host- prefix and Secure, as NewRequest was told.
func (rec *Request) PlainCookies() bool { return rec.plain }

// keptDeletion returns the deletion of the kept cookie set so far, or nil.
// The caller holds mu.
func (rec *Request) keptDeletion() *http.Cookie {
	for _, c := range rec.cookies {
		if c.Name == rec.kept && c.MaxAge < 0 {
			return c
		}
	}
	return nil
}

// Incoming returns the value of the request's cookie named name as it
// arrived, and whether there is one.
func (rec *Request) Incoming(name string) (string, bool) {
	c, err := rec.request.Cookie(name)
	if err != nil {
		return "", false
	}
	return c.Value, true
}

// Path returns the path of the request as it arrived.
func (rec *Request) Path() string { return rec.request.URL.Path }

// Set records c, replacing a cookie of its name set before. It reports
// false when the answer's header is already written.
func (rec *Request) Set(c *http.Cookie) bool {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if rec.written {
		return false
	}
	rec.set(c)
	return true
}

// Lookup returns the cookie named name set in this request, or nil.
func (rec *Request) Lookup(name string) *http.Cookie {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	for _, c := range rec.cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// Flash is a flash message: a kind and a text.
type Flash struct{ Kind, Text string }

// FlashState is the flash of a request. Package ui holds its rules
// (ui/flash.go); the record keeps it under its lock, returns it with the
// cookies when the header is written and saves and restores it with them.
type FlashState struct {
	// Set is the flash ui.Flash set last, nil for none; Shown reports that
	// the render showed it (ui.Flashed returned it).
	Set   *Flash
	Shown bool
	// Read is what the first ui.Flashed returned, nil for none, once
	// ReadDone.
	Read     *Flash
	ReadDone bool
	// Carried reports that ui.Flashed found the request's flash cookie,
	// valid or not: the answer deletes it.
	Carried bool
	// Event reports an answer that carries a flash in a header: a
	// procedure's, or a runtime form submission's.
	Event bool
	// Refused, when set, is the kind of request that cannot set a flash.
	Refused string
}

// Flash calls fn with the request's flash state, under the record's lock,
// and whether the answer's header is already written.
func (rec *Request) Flash(fn func(f *FlashState, written bool)) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	fn(&rec.flash, rec.written)
}

// Saved is what Cookies returns and Reset restores: the cookies and the
// flash set so far, and how many cookies Once kept.
type Saved struct {
	cookies []*http.Cookie
	flash   FlashState
	once    int
}

// Cookies returns the cookies and the flash set so far, for Reset.
func (rec *Request) Cookies() Saved {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return Saved{cookies: slices.Clone(rec.cookies), flash: rec.flash, once: len(rec.onceCookies)}
}

// Reset makes the cookies and the flash set so far saved, as Cookies
// returned them: those of a render that failed are dropped, but for the
// cookies a function of Once set since, which stay with its kept value
// (every later call returns it without setting them again), and a
// deletion of the kept cookie.
func (rec *Request) Reset(saved Saved) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	deletion := rec.keptDeletion()
	rec.cookies = slices.Clone(saved.cookies)
	rec.flash = saved.flash
	for _, c := range rec.onceCookies[saved.once:] {
		rec.set(c)
	}
	if deletion != nil {
		rec.set(deletion)
	}
}

// set records c, replacing a cookie of its name. The caller holds mu.
func (rec *Request) set(c *http.Cookie) { rec.cookies = withCookie(rec.cookies, c) }

// withCookie returns cookies with c last, in place of a cookie of its name.
func withCookie(cookies []*http.Cookie, c *http.Cookie) []*http.Cookie {
	cookies = slices.DeleteFunc(cookies, func(old *http.Cookie) bool { return old.Name == c.Name })
	return append(cookies, c)
}

// Write marks the answer's header as written and returns the cookies to
// send with it, with the flash state: those set so far, or, when send is
// false (a failed answer), no flash and only the cookies a function of
// Once set, which belong to its kept value (no later call sets them
// again), and a deletion of the kept cookie: never one set outside such a
// function. Only the first call returns any.
func (rec *Request) Write(send bool) ([]*http.Cookie, FlashState) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if rec.written {
		return nil, FlashState{}
	}
	rec.written = true
	if send {
		return slices.Clone(rec.cookies), rec.flash
	}
	var cookies []*http.Cookie
	for _, c := range rec.onceCookies {
		cookies = withCookie(cookies, c)
	}
	if deletion := rec.keptDeletion(); deletion != nil {
		cookies = withCookie(cookies, deletion)
	}
	return cookies, FlashState{}
}

// ReadSession records that code of the request read the session or a
// flash: its page is private, no-store.
func (rec *Request) ReadSession() {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.sessionRead = true
}

// SessionRead reports whether code of the request read the session or a
// flash.
func (rec *Request) SessionRead() bool {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return rec.sessionRead
}

// SetVisitor names the request's visitor for snapshots (ui.SnapshotVisitor).
func (rec *Request) SetVisitor(id string) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.visitor, rec.visitorNamed = id, true
}

// Once returns the value kept for the request under key, a comparable
// value, calling fn and keeping its result when there is none yet (package
// ui checks its type). Calls for one key wait for each other; fn runs
// outside the record's lock, so it may set cookies: those set while it
// runs are kept with its value (Reset). When fn panics nothing is kept: a
// later call calls fn again. A call from the goroutine running fn for key
// (fn calls Once for its own key, maybe through another key's fn) would
// wait for itself: it returns false instead.
func (rec *Request) Once(key any, fn func() any) (value any, ok bool) {
	rec.mu.Lock()
	v := rec.values[key]
	if v == nil {
		if rec.values == nil {
			rec.values = map[any]*onceValue{}
		}
		v = &onceValue{}
		rec.values[key] = v
	}
	rec.mu.Unlock()
	if !v.mu.TryLock() { // held: when by this goroutine, inside fn, waiting never ends
		if v.running.Load() == goroutineID() {
			return nil, false
		}
		v.mu.Lock()
	}
	defer v.mu.Unlock()
	if !v.done {
		v.running.Store(goroutineID())
		defer v.running.Store(0)
		before := rec.current()
		v.value, v.done = fn(), true
		rec.keep(before)
	}
	return v.value, true
}

// goroutineID returns the id of the calling goroutine, which Go shows only
// in a stack trace: "goroutine 7 [running]:".
func goroutineID() uint64 {
	var buf [64]byte
	line := buf[:runtime.Stack(buf[:], false)]
	line = bytes.TrimPrefix(line, []byte("goroutine "))
	id, _, _ := bytes.Cut(line, []byte(" "))
	n, err := strconv.ParseUint(string(id), 10, 64)
	if err != nil {
		panic("render: no goroutine id in the stack trace " + string(line))
	}
	return n
}

// current returns the cookies set so far.
func (rec *Request) current() []*http.Cookie {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return slices.Clone(rec.cookies)
}

// keep adds to the cookies of Once those set since before, which current
// returned.
func (rec *Request) keep(before []*http.Cookie) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	for _, c := range rec.cookies {
		if !slices.Contains(before, c) {
			rec.onceCookies = append(rec.onceCookies, c)
		}
	}
}

// Visitor returns the name SetVisitor gave, and whether it was called.
func (rec *Request) Visitor() (string, bool) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return rec.visitor, rec.visitorNamed
}
