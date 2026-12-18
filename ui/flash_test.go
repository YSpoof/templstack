package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/a-h/templ"
)

// longFlash is a text one byte over the limit, which no log may hold.
var longFlash = "secret" + strings.Repeat("t", maxFlashText-5)

// The form and the procedure of these tests: Case picks what they do.
var (
	_ = NewForm("uiFlashTest.save", func(cx *Cx, in struct{ Case, Name string }) error {
		switch in.Case {
		case "redirect":
			Flash(cx, "success", "Saved")
			cx.Redirect("/items")
		case "two":
			Flash(cx, "info", "a")
			Flash(cx, "success", "b")
			cx.Redirect("/items")
		case "stay":
			Flash(cx, "success", "Saved")
			cx.Stay()
		case "invalid":
			SetCookie(cx, "theme", "dark", 0)
			Flash(cx, "info", "x")
			return Invalid("Name", "is taken")
		case "long":
			Flash(cx, "info", longFlash)
		case "panicAfter":
			Flash(cx, "info", "x")
			panic("after the flash")
		case "errorAfter":
			Flash(cx, "info", "x")
			return errors.New("after the flash")
		}
		return nil
	})
	_ = NewProc0("uiFlashTest.proc", func(cx *Cx) int {
		SetCookie(cx, "theme", "dark", 0)
		Flash(cx, "info", "olá ✓ a+b:c")
		return 1
	})
	_ = NewProc0("uiFlashTest.fail", func(cx *Cx) int {
		Flash(cx, "error", "no")
		cx.Fail(http.StatusForbidden)
		return 0
	})
	_ = NewStream0("uiFlashTest.stream", func(cx *Cx, send func(int) error) error {
		Flash(cx, "info", "x")
		return nil
	})
	flashShard = NewShard0("uiFlashTest.shard", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
			Flash(ctx, "info", "x")
			return nil
		})
	})
)

// flashPage renders what Flashed returns, twice (a layout and its page),
// then what then does; then may set a flash or redirect.
func flashPage(then func(ctx context.Context) templ.Component) http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			k1, t1 := Flashed(ctx)
			k2, t2 := Flashed(ctx)
			if _, err := fmt.Fprintf(w, "<p>%s:%s|%s:%s</p>", k1, t1, k2, t2); err != nil {
				return err
			}
			if then != nil {
				return then(ctx).Render(ctx, w)
			}
			return nil
		})
	})
}

// getWith gets /items from h with the cookie header cookie, in development
// mode over localhost unless the test switched it off.
func getWith(h http.Handler, cookie string) *httptest.ResponseRecorder {
	r := localRequest(http.MethodGet, "/items")
	if cookie != "" {
		r.Header.Set("Cookie", cookie)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

// flashOf returns the Set-Cookie of the flash an answer carries, "" for
// none.
func flashOf(rw *httptest.ResponseRecorder) string {
	for _, c := range setCookies(rw) {
		if strings.HasPrefix(c, "flash=") || strings.HasPrefix(c, "__Host-flash=") {
			return c
		}
	}
	return ""
}

// cookieOf turns the Set-Cookie of a flash into the request cookie the
// browser sends back.
func cookieOf(setCookie string) string {
	pair, _, _ := strings.Cut(setCookie, ";")
	return pair
}

// submitFlash submits Case=c to the flash form, on localhost.
func submitFlash(c string, runtime bool) *httptest.ResponseRecorder {
	return submit(editPage(false), "/items?_form=uiFlashTest.save", "Case="+c, runtime, func(r *http.Request) { r.Host = "localhost" })
}

// Scenarios "Flash before a redirect", "Two calls", "Redirect in place" and
// "Stay without JavaScript": the redirect answer carries the flash in its
// cookie, the next render reads it; the 60-second life of "Flash never
// read".
func TestFlashWithARedirect(t *testing.T) { synctest.Test(t, testFlashWithARedirect) }

func testFlashWithARedirect(t *testing.T) {
	setDev(t, true)
	reader := flashPage(nil)
	for _, test := range []struct {
		name, c   string
		runtime   bool
		status    int
		kind, txt string
	}{
		{"document redirect", "redirect", false, 303, "success", "Saved"},
		{"two calls", "two", false, 303, "success", "b"},
		{"redirect in place", "redirect", true, 204, "success", "Saved"},
		{"stay without JavaScript", "stay", false, 303, "success", "Saved"},
	} {
		rw := submitFlash(test.c, test.runtime)
		set := flashOf(rw)
		if rw.Code != test.status || set != sealed("flash", strings.ReplaceAll(test.kind+"%3A"+test.txt, " ", "+"))+"; Path=/; Max-Age=60; HttpOnly; SameSite=Lax" {
			t.Errorf("%s: %d, flash %q", test.name, rw.Code, set)
			continue
		}
		if got := getWith(reader, cookieOf(set)); !strings.Contains(got.Body.String(), "<p>"+test.kind+":"+test.txt+"|"+test.kind+":"+test.txt+"</p>") {
			t.Errorf("%s: next page %q", test.name, got.Body)
		}
	}
}

// Scenarios "Stay in place", "Failure in place", "Flash before a
// refusal" and "Procedure result": an answer of the runtime that does not
// navigate carries the flash in a header, no cookie; the other cookies are
// sent as before. A chosen failure of a procedure hands it to the next
// render.
func TestFlashInPlace(t *testing.T) { synctest.Test(t, testFlashInPlace) }

func testFlashInPlace(t *testing.T) {
	setDev(t, true)
	if rw := submitFlash("stay", true); rw.Code != 204 || rw.Header().Get(stayHeader) != "1" ||
		rw.Header().Get(flashHeader) != "success%3ASaved" || len(setCookies(rw)) != 0 {
		t.Errorf("stay in place: %d %v", rw.Code, rw.Header())
	}
	rw := submitFlash("invalid", true)
	if rw.Code != 422 || rw.Header().Get(flashHeader) != "info%3Ax" || !slices.Equal(setCookies(rw), []string{"theme=dark; Path=/; HttpOnly; SameSite=Lax"}) {
		t.Errorf("failure in place: %d %v", rw.Code, rw.Header())
	}
	if rw := submitFlash("redirect", true); rw.Header().Values(flashHeader) != nil {
		t.Errorf("redirect in place: %v", rw.Header())
	}
	setDev(t, false) // the procedure's endpoint checks the host of development mode
	rw = postAssets(callPath+"uiFlashTest.proc", "[]", "")
	if rw.Code != 200 || rw.Header().Get(flashHeader) != "info%3Aol%C3%A1+%E2%9C%93+a%2Bb%3Ac" ||
		!slices.Equal(setCookies(rw), []string{"__Host-theme=dark; Path=/; HttpOnly; Secure; SameSite=Lax"}) {
		t.Errorf("procedure: %d %v", rw.Code, rw.Header())
	}
	rw = postAssets(callPath+"uiFlashTest.fail", "[]", "")
	if rw.Code != 403 || rw.Header().Values(flashHeader) != nil || flashOf(rw) != sealed("__Host-flash", "error%3Ano")+"; Path=/; Max-Age=60; HttpOnly; Secure; SameSite=Lax" {
		t.Errorf("procedure's chosen failure: %d %v", rw.Code, rw.Header())
	}
}

// Scenarios "Failure without JavaScript" and "Flash set after the render
// read it": a render shows the flash its request set; one set after the
// render read the flash goes to the next render by cookie.
func TestFlashOfARender(t *testing.T) { synctest.Test(t, testFlashOfARender) }

func testFlashOfARender(t *testing.T) {
	setDev(t, true)
	rw := submit(flashPage(nil), "/items?_form=uiFlashTest.save", "Case=invalid", false, func(r *http.Request) { r.Host = "localhost" })
	if rw.Code != 422 || !strings.Contains(rw.Body.String(), "<p>info:x|info:x</p>") || flashOf(rw) != "" ||
		rw.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("422 page: %d %q %v", rw.Code, rw.Body, rw.Header())
	}
	late := flashPage(func(ctx context.Context) templ.Component {
		Flash(ctx, "info", "b")
		k, txt := Flashed(ctx)
		return text("<p>" + k + ":" + txt + "</p>")
	})
	rw = getWith(late, "")
	if rw.Code != 200 || !strings.Contains(rw.Body.String(), "<p>:|:</p><p>:</p>") || flashOf(rw) != sealed("flash", "info%3Ab")+"; Path=/; Max-Age=60; HttpOnly; SameSite=Lax" {
		t.Errorf("set after the read: %d %q %q", rw.Code, rw.Body, setCookies(rw))
	}
	if got := getWith(flashPage(nil), cookieOf(flashOf(rw))); !strings.Contains(got.Body.String(), "<p>info:b|info:b</p>") {
		t.Errorf("next render: %q", got.Body)
	}
	// Set before the first read: this render shows it and deletes the
	// carried one it replaced.
	early := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			Flash(ctx, "info", "b")
			k, txt := Flashed(ctx)
			_, err := io.WriteString(w, "<p>"+k+":"+txt+"</p>")
			return err
		})
	})
	rw = getWith(early, sealed("flash", "success%3Aa"))
	if !strings.Contains(rw.Body.String(), "<p>info:b</p>") || flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" {
		t.Errorf("set before the read: %q %q", rw.Body, setCookies(rw))
	}
}

// A 5xx after a valid flash, a panic or a returned error, sends neither its
// cookie nor its header.
func TestFlashNotSentWithA5xx(t *testing.T) {
	setDev(t, true)
	captureCallLog(t)
	for _, c := range []string{"panicAfter", "errorAfter"} {
		for _, runtime := range []bool{true, false} {
			rw := submitFlash(c, runtime)
			if rw.Code != 500 || rw.Header().Values(flashHeader) != nil || len(setCookies(rw)) != 0 {
				t.Errorf("%s, runtime %v: %d %v", c, runtime, rw.Code, rw.Header())
			}
		}
	}
}

// A shard rendered inside a page is the page's render: its flash reaches
// that page's Flashed when read after it, else the cookie for the next
// render.
func TestFlashInAShardOfAPage(t *testing.T) { synctest.Test(t, testFlashInAShardOfAPage) }

func testFlashInAShardOfAPage(t *testing.T) {
	setDev(t, true)
	reader := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		k, txt := Flashed(ctx)
		_, err := io.WriteString(w, "<p>"+k+":"+txt+"</p>")
		return err
	})
	after := Page(func(*http.Request) templ.Component { return then(flashShard.Component(), reader) })
	if rw := getWith(after, ""); rw.Code != 200 || !strings.Contains(rw.Body.String(), "<p>info:x</p>") || flashOf(rw) != "" {
		t.Errorf("read after the shard: %d %q %v", rw.Code, rw.Body, rw.Header())
	}
	before := Page(func(*http.Request) templ.Component { return then(reader, flashShard.Component()) })
	if rw := getWith(before, ""); rw.Code != 200 || !strings.Contains(rw.Body.String(), "<p>:</p>") || !strings.HasPrefix(flashOf(rw), sealed("flash", "info%3Ax")+";") {
		t.Errorf("read before the shard: %d %q %v", rw.Code, rw.Body, rw.Header())
	}
}

// Scenarios "Flash in a stream" and "Flash in a shard rendered again".
func TestFlashRefusedInStreamsAndShards(t *testing.T) {
	setDev(t, false) // the endpoints check the host of development mode
	log := captureCallLog(t)
	rw := postAssets(streamPath+"uiFlashTest.stream", `[]`, "")
	if rw.Code != 500 || !strings.Contains(log.String(), "ui.Flash: a stream cannot show a flash") {
		t.Errorf("stream: %d %q, log %s", rw.Code, rw.Body, log)
	}
	log.Reset()
	rw = postAssets(shardPath+"uiFlashTest.shard", `{"instance":"1","args":[],"signals":{}}`, "")
	if rw.Code != 500 || !strings.Contains(log.String(), "ui.Flash: a shard rendered again cannot show a flash") {
		t.Errorf("shard: %d %q, log %s", rw.Code, rw.Body, log)
	}
}

// Scenarios "Text too long" and "Kind with a space".
func TestFlashRefused(t *testing.T) {
	setDev(t, true)
	log := captureCallLog(t)
	if rw := submitFlash("long", false); rw.Code != 500 || !strings.Contains(log.String(), "ui.Flash") || strings.Contains(log.String(), "secret") {
		t.Errorf("long text: %d, log %s", rw.Code, log)
	}
	serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
		for _, kind := range []string{"big news", "", "Info", strings.Repeat("a", 33), "a:b"} {
			mustPanic(t, "kind "+kind, func() { Flash(r.Context(), kind, "x") }, "ui.Flash: the kind")
		}
		for _, text := range []string{"", "\xff", longFlash} {
			msg := mustPanic(t, "text", func() { Flash(r.Context(), "info", text) })
			if !strings.HasPrefix(msg, "ui.Flash: the text") || strings.Contains(msg, "secret") || strings.Contains(msg, "\xff") {
				t.Errorf("text panic %q", msg)
			}
		}
		Flash(r.Context(), strings.Repeat("a", 32), strings.Repeat("é", maxFlashText/2)) // the limits fit
	})
	serveRecorded(localRequest("GET", "/"), func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		mustPanic(t, "late Flash", func() { Flash(r.Context(), "info", "x") }, "ui.Flash: the answer's header is already written")
	})
	for name, f := range map[string]func(ctx context.Context){
		"ui.Flash":   func(ctx context.Context) { Flash(ctx, "info", "x") },
		"ui.Flashed": func(ctx context.Context) { Flashed(ctx) },
	} {
		mustPanic(t, name, func() { f(context.Background()) }, name+": the context belongs to no request")
	}
}

// Scenarios "Layout and page", "Next page", "No flash waiting", "Forged
// cookie" and "Kind that breaks the rule".
func TestFlashedOnce(t *testing.T) {
	setDev(t, true)
	reader := flashPage(nil)
	rw := getWith(reader, sealed("flash", "success%3ASaved"))
	if !strings.Contains(rw.Body.String(), "<p>success:Saved|success:Saved</p>") ||
		flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" || rw.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("read: %q %q %v", rw.Body, setCookies(rw), rw.Header())
	}
	// The browser deleted the cookie: the next page reads none.
	rw = getWith(reader, "")
	if !strings.Contains(rw.Body.String(), "<p>:|:</p>") || len(setCookies(rw)) != 0 || rw.Header().Get("Cache-Control") != "private, no-cache" {
		t.Errorf("next page: %q %q %v", rw.Body, setCookies(rw), rw.Header())
	}
	for _, raw := range []string{"%zz", "a+b%22%3E%3Cx%3Ahi", "info", "info%3A", "%3Ahi", "info%3A%FF"} {
		rw := getWith(reader, sealed("flash", raw))
		if !strings.Contains(rw.Body.String(), "<p>:|:</p>") || flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" ||
			rw.Header().Get("Cache-Control") != "private, no-store" {
			t.Errorf("%s: %q %q %v", raw, rw.Body, setCookies(rw), rw.Header())
		}
	}
}

// Scenarios "Redirect before the flash is shown" and "Flash shown and a new
// one set in one request", both orders.
func TestFlashCarriedByARedirect(t *testing.T) { synctest.Test(t, testFlashCarriedByARedirect) }

func testFlashCarriedByARedirect(t *testing.T) {
	setDev(t, true)
	redirect := flashPage(func(context.Context) templ.Component { return Redirect("/signin") })
	rw := getWith(redirect, sealed("flash", "success%3ASaved"))
	if rw.Code != 303 || len(setCookies(rw)) != 0 {
		t.Errorf("redirect before shown: %d %q", rw.Code, setCookies(rw))
	}
	for _, setFirst := range []bool{false, true} {
		h := Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				if setFirst {
					Flash(ctx, "info", "b")
				}
				// Flashed returns the flash set in the request, else the
				// carried one.
				want := "success:a"
				if setFirst {
					want = "info:b"
				}
				if kind, text := Flashed(ctx); kind+":"+text != want {
					t.Errorf("set first %v: Flashed %q %q, want %s", setFirst, kind, text, want)
				}
				if !setFirst {
					Flash(ctx, "info", "b")
				}
				return Redirect("/next").Render(ctx, w)
			})
		})
		rw := getWith(h, sealed("flash", "success%3Aa"))
		if rw.Code != 303 || !slices.Equal(setCookies(rw), []string{sealed("flash", "info%3Ab") + "; Path=/; Max-Age=60; HttpOnly; SameSite=Lax"}) {
			t.Errorf("set first %v: %d %q", setFirst, rw.Code, setCookies(rw))
		}
	}
}

// Scenario "Failed render": the 500 carries no Set-Cookie, so the next
// render reads the flash; a render that fails with a 4xx keeps it too.
func TestFlashFailedRender(t *testing.T) {
	setDev(t, true)
	captureCallLog(t)
	failing := flashPage(func(context.Context) templ.Component {
		return templ.ComponentFunc(func(context.Context, io.Writer) error { return errors.New("later component") })
	})
	if rw := getWith(failing, sealed("flash", "success%3ASaved")); rw.Code != 500 || len(setCookies(rw)) != 0 {
		t.Errorf("failed render: %d %q", rw.Code, setCookies(rw))
	}
	notFound := flashPage(func(context.Context) templ.Component { return Fail(http.StatusNotFound) })
	if rw := getWith(notFound, sealed("flash", "success%3ASaved")); rw.Code != 404 || len(setCookies(rw)) != 0 {
		t.Errorf("failed render 404: %d %q", rw.Code, setCookies(rw))
	}
	if rw := getWith(flashPage(nil), sealed("flash", "success%3ASaved")); !strings.Contains(rw.Body.String(), "success:Saved") {
		t.Errorf("next render: %q", rw.Body)
	}
}

// public serves h under a rule that lets shared caches store the answer.
func public(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=600")
		h.ServeHTTP(w, r)
	})
}

// Scenario "Public cache rule".
func TestFlashPageNotStored(t *testing.T) {
	setDev(t, true)
	if rw := getWith(public(flashPage(nil)), sealed("flash", "success%3ASaved")); !slices.Equal(rw.Header().Values("Cache-Control"), []string{"private, no-store"}) {
		t.Errorf("with a flash: %q", rw.Header().Values("Cache-Control"))
	}
	if rw := getWith(public(flashPage(nil)), ""); !slices.Equal(rw.Header().Values("Cache-Control"), []string{"public, max-age=600"}) {
		t.Errorf("without: %q", rw.Header().Values("Cache-Control"))
	}
}

// Scenarios "Flash cookie under a public rule" and "Flash header under a
// public rule": an answer that carries a flash, in its cookie or its
// header, is private, no-store, whatever was set before.
func TestFlashAnswersNotStored(t *testing.T) {
	setDev(t, true)
	setter := func(redirect bool) http.Handler {
		return Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				Flash(ctx, "info", "x")
				if redirect {
					return Redirect("/next").Render(ctx, w)
				}
				return nil
			})
		})
	}
	for _, redirect := range []bool{true, false} {
		rw := getWith(public(setter(redirect)), "")
		if flashOf(rw) == "" || !slices.Equal(rw.Header().Values("Cache-Control"), []string{"private, no-store"}) {
			t.Errorf("redirect %v: %d %v", redirect, rw.Code, rw.Header())
		}
	}
	setDev(t, false) // the procedure's endpoint checks the host of development mode
	rw := postAssets(callPath+"uiFlashTest.proc", "[]", "")
	if rw.Header().Get(flashHeader) == "" || !slices.Equal(rw.Header().Values("Cache-Control"), []string{"private, no-store"}) {
		t.Errorf("procedure: %v", rw.Header())
	}
	if rw := postAssets(callPath+"uiSessionTest.set", "[]", ""); rw.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("procedure without a flash: %v", rw.Header())
	}
}

// Scenario "Plain HTTP in production": the cookie is __Host-flash and
// Secure, which a browser takes from a secure page only; a plain flash
// cookie, as development mode writes, is not read.
func TestFlashProduction(t *testing.T) { synctest.Test(t, testFlashProduction) }

func testFlashProduction(t *testing.T) {
	setDev(t, false)
	h := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			Flash(ctx, "success", "Saved")
			return Redirect("/items").Render(ctx, w)
		})
	})
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := flashOf(rw); got != sealed("__Host-flash", "success%3ASaved")+"; Path=/; Max-Age=60; HttpOnly; Secure; SameSite=Lax" {
		t.Errorf("Set-Cookie %q", got)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Cookie", sealed("flash", "success%3ASaved"))
	rw = httptest.NewRecorder()
	flashPage(nil).ServeHTTP(rw, r)
	if !strings.Contains(rw.Body.String(), "<p>:|:</p>") || len(setCookies(rw)) != 0 {
		t.Errorf("plain cookie read: %q %q", rw.Body, setCookies(rw))
	}
	// Scenario "Event over plain HTTP in production": the header needs no
	// cookie.
	rw = submit(editPage(false), "/items?_form=uiFlashTest.save", "Case=stay", true, nil)
	if rw.Code != 204 || rw.Header().Get(flashHeader) != "success%3ASaved" || len(setCookies(rw)) != 0 {
		t.Errorf("stay in production: %d %v", rw.Code, rw.Header())
	}
}
