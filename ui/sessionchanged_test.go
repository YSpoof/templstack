package ui

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// The news mark as the browser gets it.
const (
	secureNews = "__Host-templstack-news=1; Path=/; Max-Age=600; Secure; SameSite=Lax"
	plainNews  = "templstack-news=1; Path=/; Max-Age=600; SameSite=Lax"
)

var (
	_ = NewProc1("uiNewsTest.proc", func(cx *Cx, end string) int {
		cx.SessionChanged()
		cx.SessionChanged()
		return newsEnd(cx, end)
	})
	_ = NewForm("uiNewsTest.form", func(cx *Cx, in struct{ End string }) error {
		cx.SessionChanged()
		if in.End == "error" {
			return errors.New("after the news")
		}
		newsEnd(cx, in.End)
		return nil
	})
	newsResource = NewResource0("uiNewsTest.resource", func(cx *Cx) (int, error) {
		cx.SessionChanged()
		return 1, nil
	})
	_ = NewStream0("uiNewsTest.early", func(cx *Cx, send func(int) error) error {
		cx.SessionChanged()
		return send(1)
	})
	_ = NewStream0("uiNewsTest.stream", func(cx *Cx, send func(int) error) error {
		if err := send(1); err != nil {
			return err
		}
		cx.SessionChanged()
		return send(2)
	})
)

// newsEnd ends a call after its news as end says.
func newsEnd(cx *Cx, end string) int {
	switch end {
	case "redirect":
		cx.Redirect("/in")
	case "refused":
		cx.Fail(http.StatusForbidden)
	case "panic":
		panic("after the news")
	}
	return 1
}

// logout is a handler of an application's own mux, outside every entry of
// the framework: it ends its own session and says so, times times.
func logout(times int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "sid", Path: "/", MaxAge: -1})
		for range times {
			SessionChanged(w, r)
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})
	return mux
}

// answerOf sends a request of method to url with header, follows no
// redirect, and returns the answer as the client sees it.
func answerOf(t *testing.T, client *http.Client, method, url string, header ...string) *http.Response {
	t.Helper()
	r, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

// wantNews fails the test unless h tells of a session change with the header
// (header) or with the one mark, "" for none.
func wantNews(t *testing.T, what string, h http.Header, header bool, mark string) {
	t.Helper()
	var marks []string
	for _, c := range h.Values("Set-Cookie") {
		if strings.Contains(c, newsCookie) {
			marks = append(marks, c)
		}
	}
	var want []string
	if mark != "" {
		want = []string{mark}
	}
	if !slices.Equal(marks, want) {
		t.Errorf("%s: marks %q, want %q", what, marks, want)
	}
	if got := h.Get(liveSessionHeader) == "reconnect"; got != header {
		t.Errorf("%s: %s %q, want it %v", what, liveSessionHeader, h.Get(liveSessionHeader), header)
	}
}

// A handler outside the framework tells the browser: a request of the
// runtime by the header, any other by the mark, once however often it says
// so, beside the application's own cookie.
func TestSessionChangedOutsideTheFramework(t *testing.T) {
	setDev(t, false)
	for _, times := range []int{1, 2} {
		plain, secure := httptest.NewServer(logout(times)), httptest.NewTLSServer(logout(times))
		t.Cleanup(plain.Close)
		t.Cleanup(secure.Close)
		for _, test := range []struct {
			name, method string
			header       []string
			told, marked bool
		}{
			{"a form's POST", "POST", nil, false, true},
			{"a link's GET", "GET", nil, false, true},
			{"a call of the runtime", "POST", []string{"X-Templstack-Request", "1"}, true, false},
			// The runtime reads no answer to a navigation but a page of the
			// framework: the browser then loads the address as a document.
			{"a navigation in place", "GET", []string{"X-Templstack-Navigate", "1"}, true, true},
			{"headers of another value", "POST", []string{"X-Templstack-Request", "0", "X-Templstack-Navigate", "yes"}, false, true},
			// Any client can send it, and no proxy is known to be trusted.
			{"a forwarded scheme", "POST", []string{"X-Forwarded-Proto", "https"}, false, true},
		} {
			for server, mark := range map[*httptest.Server]string{plain: plainNews, secure: secureNews} {
				if !test.marked {
					mark = ""
				}
				res := answerOf(t, server.Client(), test.method, server.URL+"/logout", test.header...)
				what := test.name + " " + server.URL
				if res.StatusCode != http.StatusSeeOther || !strings.HasPrefix(res.Header.Values("Set-Cookie")[0], "sid=;") {
					t.Errorf("%s: %d, Set-Cookie %q", what, res.StatusCode, res.Header.Values("Set-Cookie"))
				}
				wantNews(t, what, res.Header, test.told, mark)
			}
		}
	}
}

// Development mode's cookies are plain, over TLS too.
func TestSessionChangedInDevelopment(t *testing.T) {
	setDev(t, true)
	server := httptest.NewTLSServer(logout(1))
	defer server.Close()
	wantNews(t, "development", answerOf(t, server.Client(), "POST", server.URL+"/logout").Header, false, plainNews)
}

// A procedure's change is told by the header, whatever its answer but a
// failure of the server, which sends no change of the visitor's state.
func TestSessionChangedInAProcedure(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	for end, status := range map[string]int{"": 200, "redirect": 204, "refused": 403, "panic": 500} {
		rw := postCallTo(Assets(), "uiNewsTest.proc", `["`+end+`"]`, nil)
		if rw.Code != status {
			t.Errorf("%q: status %d, want %d: %s", end, rw.Code, status, rw.Body)
		}
		wantNews(t, "procedure "+end, rw.Result().Header, status < 500, "")
	}
}

// A form's change is told by the header to a submission in place, by the
// mark on the 303 of a document submission.
func TestSessionChangedInAForm(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	page := Page(func(*http.Request) templ.Component { return text("page") })
	for _, test := range []struct {
		end     string
		runtime bool
		status  int
		mark    string
	}{
		{"redirect", true, 204, ""},
		{"redirect", false, 303, plainNews},
		{"error", true, 500, ""},
		{"error", false, 500, ""},
	} {
		rw := submit(page, "/x?_form=uiNewsTest.form", "End="+test.end, test.runtime, nil)
		if rw.Code != test.status {
			t.Errorf("%+v: status %d: %s", test, rw.Code, rw.Body)
		}
		wantNews(t, "form "+test.end, rw.Result().Header, test.runtime && test.status < 500, test.mark)
	}
	rw := submit(page, "https://example.com/x?_form=uiNewsTest.form", "End=redirect", false, nil)
	wantNews(t, "form over TLS", rw.Result().Header, false, secureNews)
}

// The two ways to say it in one request make one mark.
func TestSessionChangedBothWays(t *testing.T) {
	setDev(t, false)
	rw := serveRecorded(httptest.NewRequest("POST", "/", nil), func(w http.ResponseWriter, r *http.Request) {
		(&Cx{ctx: r.Context(), request: r}).SessionChanged()
		SessionChanged(w, r)
		w.WriteHeader(http.StatusNoContent)
	})
	wantNews(t, "both", rw.Result().Header, false, plainNews)
}

// A resource read by a page tells with the page's answer.
func TestSessionChangedInAResource(t *testing.T) {
	setDev(t, false)
	page := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			newsResource.Get(ctx)
			_, err := io.WriteString(w, "<p>page</p>")
			return err
		})
	})
	wantNews(t, "document", getPage(page, "/", nil).Result().Header, false, plainNews)
	navigate := func(r *http.Request) { r.Header.Set(navigateHeader, "1") }
	wantNews(t, "navigation", getPage(page, "/", navigate).Result().Header, true, "")
}

// Where no answer is left to tell it, cx.SessionChanged does nothing: after
// a stream's first frame, and outside a request.
func TestSessionChangedTooLate(t *testing.T) {
	setDev(t, false)
	rw := postRuntime(Assets(), streamPath+"uiNewsTest.stream", "[]", nil)
	if rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "2") {
		t.Errorf("stream: %d %s", rw.Code, rw.Body)
	}
	wantNews(t, "stream", rw.Result().Header, false, "")
	// Before its first frame a stream tells as a procedure does.
	wantNews(t, "early", postRuntime(Assets(), streamPath+"uiNewsTest.early", "[]", nil).Result().Header, true, "")
	(&Cx{ctx: context.Background()}).SessionChanged()
}

// The mark's name is the framework's: neither set nor read through the
// application's cookies.
func TestSessionNewsNameReserved(t *testing.T) {
	for _, dev := range []bool{false, true} {
		setDev(t, dev)
		serveRecorded(localRequest("GET", "/"), func(_ http.ResponseWriter, r *http.Request) {
			const want = `"templstack-news" is reserved for the news of a session change: use ui.SessionChanged`
			mustPanic(t, "SetCookie", func() { SetCookie(r.Context(), "templstack-news", "1", 0) }, "ui.SetCookie: ", want)
			mustPanic(t, "Cookie", func() { Cookie(r.Context(), "templstack-news") }, "ui.Cookie: ", want)
		})
	}
}

// The script reads the mark under the names it is sent with: nothing else
// ties the two sides.
func TestSessionNewsNamesInTheScript(t *testing.T) {
	rec := httptest.NewRecorder()
	Assets().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, AssetsPath+runtimeDir()+"/sessionMark.js", nil))
	for _, name := range []string{newsCookie, hostPrefix + newsCookie} {
		if !strings.Contains(rec.Body.String(), `["`+name+`", `) {
			t.Errorf("sessionMark.js does not take the mark named %q", name)
		}
	}
}
