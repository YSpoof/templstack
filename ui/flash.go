package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/render"
)

// Flash messages: one short message for the visitor, delivered by whatever
// answer the request gets (design of add-form-stay-flash-reset): a
// redirect carries it in the reserved cookie flash to the next render, a
// procedure's or a runtime form submission's answer in the header
// X-Templstack-Flash, which the runtime dispatches as templstack:flash, and
// a render of the same request shows it through Flashed.

const (
	// flashCookie is the reserved name of the flash's cookie.
	flashCookie = "flash"
	// flashHeader carries the flash of an answer of the runtime that does
	// not navigate.
	flashHeader = "X-Templstack-Flash"
	// prefetchHeader marks a page request of the runtime that fetches the
	// page ahead of a click.
	prefetchHeader = "X-Templstack-Prefetch"
	// flashLife is how long a flash cookie no render read waits.
	flashLife = 60 * time.Second
	// maxFlashKind and maxFlashText bound a flash: percent-encoded, the
	// cookie stays under maxCookieSize.
	maxFlashKind = 32
	maxFlashText = 1024
)

// Flash sets the flash of the request ctx belongs to: kind, such as
// "success" or "error", and text, shown to the visitor with whatever answer
// the request gets:
//
//   - a redirect (a 303, or the runtime's 204 redirect) carries it in a
//     cookie that lives 60 seconds; the destination's render reads it with
//     Flashed;
//   - the answer of a procedure or of a form submission in place that does
//     not navigate (a result, a stay, a 422) carries it in a header, and
//     the runtime dispatches templstack:flash on the document with detail
//     { kind, text };
//   - a page rendered for the same request (a form's 422 page without
//     JavaScript) shows it when its render calls Flashed;
//   - any other answer carries the cookie, for the next render.
//
// The last call in a request wins. Outside development mode the cookie is
// Secure: a page over plain HTTP gets no flash after a redirect, only the
// event. Behind PlainHTTP the cookie is not Secure there, and the flash
// arrives.
//
// kind is 1 to 32 bytes of a to z, 0 to 9 and -; text is 1 to 1024 bytes
// of UTF-8. Flash panics for another kind or text, without the text in the
// message, in a stream and in a shard rendered on the runtime's request,
// and when the answer's header is already written. ctx is as for Cookie.
func Flash(ctx context.Context, kind, text string) {
	rec := record(ctx, "ui.Flash")
	if !validFlashKind(kind) {
		panic(fmt.Sprintf("ui.Flash: the kind %q is not 1 to %d bytes of a to z, 0 to 9 and -", kind, maxFlashKind))
	}
	if !validFlashText(text) {
		panic(fmt.Sprintf("ui.Flash: the text of kind %q is %d bytes or not UTF-8; 1 to %d bytes of UTF-8 are allowed", kind, len(text), maxFlashText))
	}
	var refused string
	var written bool
	rec.Flash(func(f *render.FlashState, w bool) {
		refused, written = f.Refused, w
		if refused == "" && !written {
			f.Set, f.Shown = &render.Flash{Kind: kind, Text: text}, false
		}
	})
	switch {
	case refused != "":
		panic("ui.Flash: " + refused + " cannot show a flash; set it in a procedure, a form's function or a page")
	case written:
		panic("ui.Flash: the answer's header is already written, so the flash cannot be sent")
	}
}

// Flashed returns the kind and text of the flash set earlier in the
// request, else of the one its cookie carried, else two empty strings. The
// first call decides: every later call of the request returns the same,
// and a flash set after it is not shown by this render, so it goes to the
// next one. When the request carried the cookie, the answer deletes it,
// unless it is a redirect, which carries it on, or a 5xx, or the page's
// render failed. A page whose render got a flash is answered
// Cache-Control: private, no-store. A cookie that does not decode, or whose
// kind or text breaks the rules of Flash, reads as none and is deleted. A
// page is not fetched ahead while the cookie waits: the runtime's prefetch
// of it gets 204 No Content, and the click's fetch renders it. ctx is as
// for Cookie.
func Flashed(ctx context.Context) (kind, text string) {
	rec := record(ctx, "ui.Flashed")
	raw, carried := rec.Incoming(wireName(rec.PlainCookies(), flashCookie))
	var got *render.Flash
	rec.Flash(func(f *render.FlashState, _ bool) {
		if !f.ReadDone {
			f.ReadDone, f.Carried = true, carried
			switch {
			case f.Set != nil:
				f.Read, f.Shown = f.Set, true
			case carried:
				f.Read = decodeFlash(raw)
			}
		}
		got = f.Read
	})
	if got == nil {
		return "", ""
	}
	rec.ReadSession()
	return got.Kind, got.Text
}

// sendFlash adds to the header h of an answer with status what delivers
// the flash f (design decision 7): a 5xx or a failed render gets an empty
// f from the record. An answer that carries a flash, or a flash cookie's
// deletion, is one visitor's: it is answered Cache-Control: private,
// no-store, whatever was set before, so no shared cache hands it to another.
// plain is the form of the request's cookies (wireName).
func sendFlash(h http.Header, status int, f render.FlashState, plain bool) {
	cookie := func(f *render.Flash) {
		value, maxAge := "", time.Duration(-1)
		if f != nil {
			value, maxAge = encodeFlash(f), flashLife
		}
		h.Add("Set-Cookie", newCookie(wireName(plain, flashCookie), value, maxAge).String())
		h.Set("Cache-Control", "private, no-store")
	}
	redirect := redirectAnswer(status, h)
	switch {
	case redirect && f.Set != nil:
		cookie(f.Set)
	case redirect:
		// The flash the request carried goes on to the destination.
	case f.Set != nil && f.Event && (status < 300 || status == http.StatusUnprocessableEntity):
		h.Set(flashHeader, encodeFlash(f.Set))
		h.Set("Cache-Control", "private, no-store")
		if f.Carried {
			cookie(nil)
		}
	case f.Set != nil && !f.Shown:
		// No render showed it: the next one does.
		cookie(f.Set)
	case f.Carried:
		cookie(nil)
	}
}

// declinePrefetch answers r, when it fetches a page ahead (the runtime's
// X-Templstack-Prefetch beside X-Templstack-Navigate) and its flash cookie
// holds a flash, with 204 No Content and Cache-Control: no-store, and
// reports whether it did. Such a page is not fetched ahead: its render
// would show the flash on a page the visitor may never open, or show it
// again when the click fetches the page. The runtime drops the answer and
// the click fetches the page, which shows the flash once. The cookie is
// left alone, also when a middleware read the flash before. A cookie that
// holds no flash does not count: the page is rendered as for any prefetch.
// r carries the request record (install).
func declinePrefetch(rw http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead ||
		r.Header.Get(navigateHeader) != "1" || r.Header.Get(prefetchHeader) != "1" {
		return false
	}
	rec := render.RequestFrom(r.Context())
	if c, err := r.Cookie(wireName(rec.PlainCookies(), flashCookie)); err != nil || decodeFlash(c.Value) == nil {
		return false
	}
	rec.Flash(func(f *render.FlashState, _ bool) { f.Carried = false })
	rw.Header().Set("Cache-Control", "no-store")
	rw.WriteHeader(http.StatusNoContent)
	return true
}

// redirectAnswer reports whether an answer of status and header h is a
// redirect: a 3xx but 304 Not Modified, or a 204 with
// X-Templstack-Redirect.
func redirectAnswer(status int, h http.Header) bool {
	if status == http.StatusNoContent {
		return h.Values(redirectHeader) != nil
	}
	return status >= 300 && status < 400 && status != http.StatusNotModified
}

// flashAsEvent marks the answer of r as one that carries a flash in a
// header: a procedure's, or a runtime form submission's.
func flashAsEvent(r *http.Request) {
	if rec := render.RequestFrom(r.Context()); rec != nil {
		rec.Flash(func(f *render.FlashState, _ bool) { f.Event = true })
	}
}

// refuseFlash makes Flash panic in the request r, naming what, the kind of
// request.
func refuseFlash(r *http.Request, what string) {
	if rec := render.RequestFrom(r.Context()); rec != nil {
		rec.Flash(func(f *render.FlashState, _ bool) { f.Refused = what })
	}
}

// encodeFlash returns the value of the cookie and the header of f: the
// percent-encoding of kind:text.
func encodeFlash(f *render.Flash) string { return url.QueryEscape(f.Kind + ":" + f.Text) }

// decodeFlash returns the flash of raw, a value encodeFlash wrote, or nil
// for one that does not decode or breaks the rules of Flash.
func decodeFlash(raw string) *render.Flash {
	value, ok := decodeCookie(raw)
	kind, text, found := strings.Cut(value, ":")
	if !ok || !found || !validFlashKind(kind) || !validFlashText(text) {
		return nil
	}
	return &render.Flash{Kind: kind, Text: text}
}

// validFlashKind reports whether kind is 1 to 32 bytes of a-z, 0-9 and -.
func validFlashKind(kind string) bool {
	return kind != "" && len(kind) <= maxFlashKind && strings.Trim(kind, "abcdefghijklmnopqrstuvwxyz0123456789-") == ""
}

// validFlashText reports whether text is 1 to 1024 bytes of UTF-8.
func validFlashText(text string) bool {
	return text != "" && len(text) <= maxFlashText && utf8.ValidString(text)
}
