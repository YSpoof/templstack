package ui

import (
	"context"
	"crypto/hmac"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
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
	// maxFlashKind and maxFlashText bound a flash: percent-encoded and
	// sealed, the cookie stays under maxCookieSize.
	maxFlashKind = 32
	maxFlashText = 1024
	// flashTagSep separates the encoded flash, its expiry and its tag in
	// the cookie's value. None of them can hold it: the encoding
	// (decodeCookie accepts only url.QueryEscape's own output) writes A-Z
	// a-z 0-9 - _ . ~ % +, the expiry digits, the tag unpadded base64url
	// A-Z a-z 0-9 - _.
	flashTagSep = "|"
)

// flashKey returns the key of the flash cookie's tag, derived from the
// program's secret: the one Secret set, else the random one of the
// process.
func flashKey() []byte { return secretKeys.Load().flash }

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
// in a resource's function, and when the answer's header is already
// written. ctx is as for Cookie.
func Flash(ctx context.Context, kind, text string) {
	rec := writeRecord(ctx, "ui.Flash")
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
// Cache-Control: private, no-store. The cookie is sealed with a key of the
// process, or of the secret Secret set (sealFlash), and holds its expiry:
// one whose tag is missing or wrong, whose 60 seconds have passed, that
// does not decode, or whose kind or text breaks the rules of Flash, reads
// as none and is deleted. A page is not fetched ahead while the cookie
// waits: the runtime's prefetch of it gets 204 No Content, and the click's
// fetch renders it. Nor does a navigation in place to a page the runtime
// would load as a document consume it: one marked csr=false or of another
// head digest gets 204 No Content and the cookie stays (Page). ctx is as
// for Cookie. It panics in a resource's
// function: reading the flash consumes it.
func Flashed(ctx context.Context) (kind, text string) {
	rec := writeRecord(ctx, "ui.Flashed")
	wire := wireName(rec.PlainCookies(), flashCookie)
	raw, carried := rec.Incoming(wire)
	var got *render.Flash
	rec.Flash(func(f *render.FlashState, _ bool) {
		if !f.ReadDone {
			f.ReadDone, f.Carried = true, carried
			switch {
			case f.Set != nil:
				f.Read, f.Shown = f.Set, true
			case carried:
				f.Read = openFlash(wire, raw)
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

// flashShown reports whether a render of the request ctx belongs to got a
// flash from Flashed. Its page announces it (data-templstack-flashed,
// finishHead): what it showed is gone from the next render of the same
// address, so the runtime fetches the next navigation from it, one that
// changes URL state alone too, and the frames' digests differ: the
// layouts are replaced.
func flashShown(ctx context.Context) (shown bool) {
	if rec := render.RequestFrom(ctx); rec != nil {
		rec.Flash(func(f *render.FlashState, _ bool) { shown = f.Read != nil })
	}
	return shown
}

// sendFlash adds to the header h of an answer with status what delivers
// the flash f (design decision 7): a 5xx or a failed render gets an empty
// f from the record. An answer that carries a flash, or a flash cookie's
// deletion, is one visitor's: it is answered Cache-Control: private,
// no-store, whatever was set before, so no shared cache hands it to another; a
// failure's no-store takes its place (markFailure).
// plain is the form of the request's cookies (wireName).
func sendFlash(h http.Header, status int, f render.FlashState, plain bool) {
	wire := wireName(plain, flashCookie)
	cookie := func(f *render.Flash) {
		value, maxAge := "", time.Duration(-1)
		if f != nil {
			value, maxAge = sealFlash(wire, encodeFlash(f)), flashLife
		}
		h.Add("Set-Cookie", newCookie(wire, value, maxAge).String())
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
// X-Templstack-Prefetch on the page's GET or its data request, read as
// IsPrefetch reads it; never the browser's Sec-Purpose, whose prefetch is
// rendered) and its flash cookie
// holds a flash its tag vouches for, with 204 No Content and
// Cache-Control: no-store, and reports whether it did. Such a page is not
// fetched ahead: its render would show the flash on a page the visitor may
// never open, or show it again when the click fetches the page. The
// runtime drops the answer and the click fetches the page, which shows the
// flash once. The cookie is left alone, also when a middleware read the
// flash before. A cookie that holds no flash, whose tag is missing or
// wrong, or whose life has passed, does not count: the page is rendered as
// for any prefetch. r carries the request record (install).
func declinePrefetch(rw http.ResponseWriter, r *http.Request) bool {
	if !runtimePrefetch(r) || !flashWaiting(r) {
		return false
	}
	rw.Header().Set("Cache-Control", "no-store")
	rw.WriteHeader(http.StatusNoContent)
	return true
}

// flashWaiting reports whether the flash cookie of r, which carries the
// request record (install), holds a flash its tag vouches for
// (flashHeld); the cookie is then left alone for the page that shows it:
// a prefetch (declinePrefetch) and a page data request (serveData) decline
// it.
func flashWaiting(r *http.Request) bool {
	if !flashHeld(r) {
		return false
	}
	keepFlash(r)
	return true
}

// keepFlash has the answer of r, which carries the request record
// (install), leave the flash cookie r carried alone, also when a
// middleware or a render read the flash: no deletion is sent.
func keepFlash(r *http.Request) {
	render.RequestFrom(r.Context()).Flash(func(f *render.FlashState, _ bool) { f.Carried = false })
}

// flashHeld reports whether the flash cookie of r, which carries the
// request record (install), holds a flash its tag vouches for; a view
// navigation then answers the page, which shows it (viewnav.go).
func flashHeld(r *http.Request) bool {
	wire := wireName(render.RequestFrom(r.Context()).PlainCookies(), flashCookie)
	c, err := r.Cookie(wire)
	return err == nil && openFlash(wire, c.Value) != nil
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

// encodeFlash returns the value of the header of f, and the flash in its
// cookie's: the percent-encoding of kind:text.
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

// sealFlash returns the value of the cookie wire for the encoded flash:
// encoded, its expiry and its tag, each after flashTagSep. The expiry is
// the unix second the flash's life ends, so a value the program wrote is
// not shown after it. The tag binds the value to wire, so one written for
// __Host-flash is no value of flash, nor the reverse.
func sealFlash(wire, encoded string) string {
	body := encoded + flashTagSep + strconv.FormatInt(time.Now().Add(flashLife).Unix(), 10)
	return body + flashTagSep + flashTag(wire, body)
}

// openFlash returns the flash of raw, the value of the cookie wire, or nil
// when raw is longer than maxCookieSize, which no sealed flash reaches (so
// a long value is not hashed), its tag, after the last flashTagSep, is not
// the one sealFlash writes, its expiry is not 1 to 12 digits or has
// passed, or the flash does not decode.
func openFlash(wire, raw string) *render.Flash {
	i := strings.LastIndex(raw, flashTagSep)
	if len(raw) > maxCookieSize || i < 0 || !hmac.Equal([]byte(raw[i+1:]), []byte(flashTag(wire, raw[:i]))) {
		return nil
	}
	encoded, exp, _ := strings.Cut(raw[:i], flashTagSep)
	until, err := strconv.ParseUint(exp, 10, 64)
	if err != nil || len(exp) > 12 || time.Now().Unix() > int64(until) {
		return nil
	}
	return decodeFlash(encoded)
}

// flashTag returns the tag of body, a sealed value without its tag, in the
// cookie wire: HMAC-SHA256 under flashKey of wire=body, as the cookie is
// sent, in unpadded base64url. = is no character of a cookie name.
func flashTag(wire, body string) string { return sealTag(flashKey(), wire+"="+body) }

// validFlashKind reports whether kind is 1 to 32 bytes of a-z, 0-9 and -.
func validFlashKind(kind string) bool {
	return kind != "" && len(kind) <= maxFlashKind && strings.Trim(kind, "abcdefghijklmnopqrstuvwxyz0123456789-") == ""
}

// validFlashText reports whether text is 1 to 1024 bytes of UTF-8.
func validFlashText(text string) bool {
	return text != "" && len(text) <= maxFlashText && utf8.ValidString(text)
}
