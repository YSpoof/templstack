package ui

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/internal/render"
)

// A test that compares a value sealFlash wrote with sealed runs in a
// testing/synctest bubble: its clock stands still, so both carry one
// expiry.

// sealed returns the cookie pair wire=value of the encoded flash, sealed
// now with the process's key as sendFlash writes it, as the browser sends
// it back.
func sealed(wire, encoded string) string {
	return wire + "=" + sealedUntil(wire, encoded, strconv.FormatInt(time.Now().Add(flashLife).Unix(), 10))
}

// sealedUntil returns the value of the cookie wire that holds the encoded
// flash and the expiry exp, whatever its text, under this process's tag:
// what the reader checks after the tag.
func sealedUntil(wire, encoded, exp string) string {
	body := encoded + flashTagSep + exp
	return body + flashTagSep + flashTag(wire, body)
}

// tagUnder returns the tag of body, a sealed value without its tag, in the
// cookie wire under key: the tag another process, with its own key, writes.
func tagUnder(key []byte, wire, body string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(wire + "=" + body))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// notShown checks that the flash cookie value is no flash: the render
// shows none and deletes it, and a prefetch is not declined.
func notShown(t *testing.T, name, value string) {
	t.Helper()
	rw := getWith(flashPage(nil), "flash="+value)
	if !strings.Contains(rw.Body.String(), "<p>:|:</p>") || flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" {
		t.Errorf("%s: %q %q", name, rw.Body, setCookies(rw))
	}
	var runs int
	rw = navigateWith(countedFlashPage(&runs), http.MethodGet, "flash="+value, "", true)
	if rw.Code != http.StatusOK || runs != 1 || !strings.Contains(rw.Body.String(), "<p>:</p>") {
		t.Errorf("%s, prefetch: %d runs %d %q", name, rw.Code, runs, rw.Body)
	}
}

// Scenarios "Cookie the program did not write" and "Value that only looks
// sealed": no value of the flash's cookie but one sealed by this process
// for this name, and not expired, is shown, makes a prefetch declined, or
// survives the render, which deletes it.
func TestFlashForgedCookieNotShown(t *testing.T) {
	setDev(t, true)
	const encoded = "success%3Ahello"
	until := time.Now().Add(flashLife).Unix()
	exp := strconv.FormatInt(until, 10)
	body := encoded + flashTagSep + exp
	tag := flashTag("flash", body)
	other := make([]byte, 32)
	for name, value := range map[string]string{
		"no tag":              encoded,
		"no tag, expiry kept": body,
		"empty tag":           body + flashTagSep,
		"tag of another key":  body + flashTagSep + tagUnder(other, "flash", body),
		"tag of __Host-flash": body + flashTagSep + flashTag("__Host-flash", body),
		"truncated tag":       body + flashTagSep + tag[:len(tag)-1],
		"altered tag":         body + flashTagSep + tag[:len(tag)-1] + string(tag[len(tag)-1]^1),
		"altered flash":       "success%3Ahellp" + flashTagSep + exp + flashTagSep + tag,
		"trailing garbage":    body + flashTagSep + tag + "x",
		"two tags":            body + flashTagSep + tag + flashTagSep + tag,
		"tag only":            flashTagSep + tag,
		"expiry altered":      encoded + flashTagSep + strconv.FormatInt(until+1, 10) + flashTagSep + tag,
		"expiry removed":      encoded + flashTagSep + tag,
		"two-part seal":       encoded + flashTagSep + flashTag("flash", encoded),
		"expiry empty":        sealedUntil("flash", encoded, ""),
		"expiry not a number": sealedUntil("flash", encoded, "soon"),
		"expiry negative":     sealedUntil("flash", encoded, "-"+exp),
		"expiry with a +":     sealedUntil("flash", encoded, "+"+exp),
		"expiry with a space": sealedUntil("flash", encoded, " "+exp),
		"expiry with _":       sealedUntil("flash", encoded, "9_999_999_999"),
		"expiry of 13 digits": sealedUntil("flash", encoded, "9999999999999"),
		"expiry of 30 digits": sealedUntil("flash", encoded, strings.Repeat("9", 30)),
		"expiry past":         sealedUntil("flash", encoded, strconv.FormatInt(time.Now().Unix()-1, 10)),
		"expiry first":        exp + flashTagSep + encoded + flashTagSep + flashTag("flash", exp+flashTagSep+encoded),
	} {
		notShown(t, name, value)
	}
	// The sealed value is shown, once.
	rw := getWith(flashPage(nil), sealed("flash", encoded))
	if !strings.Contains(rw.Body.String(), "<p>success:hello|success:hello</p>") || flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" {
		t.Errorf("sealed: %q %q", rw.Body, setCookies(rw))
	}
}

// Scenario "Expired flash": a sealed value is shown up to the end of the
// flash's life, 60 seconds after it was written; a redirect that carries
// it on does not seal it again; read after, the same value is no flash, is
// deleted and makes no prefetch declined.
func TestFlashExpired(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setDev(t, true)
		cookie := sealed("flash", "success%3ASaved")
		time.Sleep(flashLife / 2)
		redirect := flashPage(func(context.Context) templ.Component { return Redirect("/next") })
		if rw := getWith(redirect, cookie); rw.Code != 303 || len(setCookies(rw)) != 0 {
			t.Errorf("redirect: %d %q", rw.Code, setCookies(rw))
		}
		time.Sleep(flashLife / 2)
		if rw := getWith(flashPage(nil), cookie); !strings.Contains(rw.Body.String(), "<p>success:Saved|success:Saved</p>") {
			t.Errorf("after 60 s: %q", rw.Body)
		}
		time.Sleep(time.Second)
		_, value, _ := strings.Cut(cookie, "=")
		notShown(t, "after 61 s", value)
	})
}

// Scenario "Flash before a redirect", sealed: the cookie's value is the
// encoded flash, its expiry, and the tag of this process for its name, each
// after a separator; the next render shows it once, the one after shows
// none.
func TestFlashSealedAcrossARedirect(t *testing.T) { synctest.Test(t, testFlashSealedAcrossARedirect) }

func testFlashSealedAcrossARedirect(t *testing.T) {
	setDev(t, true)
	rw := submitFlash("redirect", false)
	want := sealed("flash", "success%3ASaved")
	if set := flashOf(rw); rw.Code != 303 || set != want+"; Path=/; Max-Age=60; HttpOnly; SameSite=Lax" {
		t.Fatalf("redirect: %d %q", rw.Code, set)
	}
	rw = getWith(flashPage(nil), want)
	if !strings.Contains(rw.Body.String(), "<p>success:Saved|success:Saved</p>") || flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" {
		t.Errorf("next page: %q %q", rw.Body, setCookies(rw))
	}
	if rw := getWith(flashPage(nil), ""); !strings.Contains(rw.Body.String(), "<p>:|:</p>") {
		t.Errorf("the page after: %q", rw.Body)
	}
}

// The longest flash, every byte of its text percent-encoded, sealed under
// the longer name, stays within maxCookieSize.
func TestFlashSealedWorstCaseSize(t *testing.T) {
	f := &render.Flash{Kind: strings.Repeat("k", maxFlashKind), Text: strings.Repeat("é", maxFlashText/2)}
	wire := hostPrefix + flashCookie
	value := sealFlash(wire, encodeFlash(f))
	if size := len(wire) + len(value); size != 3174 || size > maxCookieSize {
		t.Errorf("worst case: %d bytes, want 3174, at most %d", size, maxCookieSize)
	}
	if got := openFlash(wire, value); got == nil || *got != *f {
		t.Errorf("worst case read back: %+v", got)
	}
}

// A value longer than maxCookieSize, which no sealed flash reaches, is
// refused before its tag is computed: reading it allocates nothing.
func TestFlashOverTheBoundNotHashed(t *testing.T) {
	raw := strings.Repeat("a", maxCookieSize) + flashTagSep + "x"
	if n := testing.AllocsPerRun(100, func() { openFlash("flash", raw) }); n != 0 {
		t.Errorf("%v allocations", n)
	}
	if got := openFlash("flash", raw); got != nil {
		t.Errorf("read: %+v", got)
	}
}

// Behind ui.PlainHTTP the plain name, behind ui.Hosts the secure one: each
// reads only a value sealed for its own name.
func TestFlashSealedPerWireName(t *testing.T) { synctest.Test(t, testFlashSealedPerWireName) }

func testFlashSealedPerWireName(t *testing.T) {
	setDev(t, false)
	for _, c := range []struct {
		what   string
		wrap   wrapper
		secure bool
		wire   string
	}{
		{"ui.PlainHTTP over plain HTTP", PlainHTTP, false, "flash"},
		{"ui.Hosts over HTTPS", Hosts, true, "__Host-flash"},
		{"ui.PlainHTTP over HTTPS", PlainHTTP, true, "__Host-flash"},
	} {
		rw := serveWrapped(c.wrap, c.secure, httptest.NewRequest("POST", "/save", nil), func(w http.ResponseWriter, r *http.Request) {
			Flash(r.Context(), "success", "Saved")
			w.Header().Set("Location", "/items")
			w.WriteHeader(http.StatusSeeOther)
		})
		set := setCookies(rw)
		if len(set) != 1 || cookieOf(set[0]) != sealed(c.wire, "success%3ASaved") {
			t.Errorf("%s: Set-Cookie %q", c.what, set)
			continue
		}
		other := "__Host-flash"
		if c.wire == other {
			other = "flash"
		}
		// The value sealed for the other name, under this name, is no flash.
		_, swapped, _ := strings.Cut(sealed(other, "success%3ASaved"), "=")
		for cookie, want := range map[string]string{cookieOf(set[0]): "success:Saved", c.wire + "=" + swapped: ":", c.wire + "=success%3ASaved": ":"} {
			r := httptest.NewRequest("GET", "/items", nil)
			r.Header.Set("Cookie", cookie)
			var kind, text string
			serveWrapped(c.wrap, c.secure, r, func(w http.ResponseWriter, r *http.Request) {
				kind, text = Flashed(r.Context())
				w.WriteHeader(http.StatusOK)
			})
			if kind+":"+text != want {
				t.Errorf("%s, %s: %q %q, want %s", c.what, cookie, kind, text, want)
			}
		}
	}
}

// The readers of the test helpers: a redirect's sealed cookie reads as
// its flash, a forged one as none; a planted flash is sealed, so the
// server shows it and the client's Cookie reads it back.
func TestFlashTestReaders(t *testing.T) {
	setDev(t, true)
	rw := submitFlash("redirect", false)
	if kind, text := readFlash(rw.Code, rw.Header(), false); kind != "success" || text != "Saved" {
		t.Errorf("redirect: %q %q", kind, text)
	}
	h := http.Header{"Location": {"/"}, "Set-Cookie": {"flash=success%3ASaved; Path=/"}}
	if kind, text := readFlash(http.StatusSeeOther, h, false); kind != "" || text != "" {
		t.Errorf("forged: %q %q", kind, text)
	}
	for _, dev := range []bool{false, true} {
		setDev(t, dev)
		c, err := testCookie("flash", "success:Saved", false)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := decodeTestCookie(c.Name, c.Value); !ok || got != "success:Saved" {
			t.Errorf("dev %v: client reads %q %v", dev, got, ok)
		}
		rw := httptest.NewRecorder()
		r := localRequest(http.MethodGet, "/items")
		r.AddCookie(c)
		flashPage(nil).ServeHTTP(rw, r)
		if !strings.Contains(rw.Body.String(), "<p>success:Saved|success:Saved</p>") {
			t.Errorf("dev %v: planted %s: %q", dev, c.Name, rw.Body)
		}
	}
	if got, ok := decodeTestCookie("theme", "success%3ASaved"); !ok || got != "success:Saved" {
		t.Errorf("another cookie's value: %q %v", got, ok)
	}
	for _, wire := range []string{"flash", "__Host-flash"} {
		if got, ok := decodeTestCookie(wire, "success%3ASaved"); ok {
			t.Errorf("an unsealed %s: %q", wire, got)
		}
	}
	if got, ok := decodeTestCookie("flash", "success%3ASaved"+flashTagSep+"x"); ok {
		t.Errorf("a forged flash: %q", got)
	}
	_, other, _ := strings.Cut(sealed("__Host-flash", "success%3ASaved"), "=")
	if got, ok := decodeTestCookie("flash", other); ok {
		t.Errorf("a seal for __Host-flash under flash: %q", got)
	}
}
