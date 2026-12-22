package integration

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
)

// The helpers of the server tests and the browser tests. The browser tests
// build on them, so a change here is a change to both.

// T is the placeholder that rendertest.MaskTokens writes for the page's
// token.
const T = rendertest.Placeholder

// markers finds every marker comment and marker attribute value, with what
// follows the kind or the opening quote.
var markers = regexp.MustCompile(`<!--/?ts[$!#]([^-]*)-->|data-ts-[^=\s]+="([^"]*)"`)

// checkTokens requires every marker of a masked page to carry the page's
// token, which the announcement names.
func checkTokens(t *testing.T, path, masked string) {
	t.Helper()
	if !strings.Contains(masked, ` data-templstack-token="`+T+`"`) {
		t.Errorf("%s: no token announced", path)
	}
	for _, m := range markers.FindAllStringSubmatch(masked, -1) {
		if !strings.HasPrefix(m[1]+m[2], " "+T) && !strings.HasPrefix(m[2], T+" ") {
			t.Errorf("%s: marker %s does not carry the page's token", path, m[0])
		}
	}
}

// request sends a request without a body and returns the status and the
// body; redirects are followed.
func request(t *testing.T, server *httptest.Server, method, path string) (int, string) {
	t.Helper()
	response, body := fetch(t, server, method, path)
	return response.StatusCode, body
}

// fetch is request with the whole response. It asks for HTML as a
// browser does (Accept: text/html).
func fetch(t *testing.T, server *httptest.Server, method, path string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "text/html")
	response, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		t.Fatal(err)
	}
	return response, string(body)
}

// scriptBuild finds the build the page's script element announces.
var scriptBuild = regexp.MustCompile(`data-templstack-build="([0-9a-f]{24})"`)

// checkBuild requests path with GET and HEAD and requires the header
// X-Templstack-Page to name the build that the page's script element
// announces; it returns that build.
func checkBuild(t *testing.T, server *httptest.Server, path string) string {
	t.Helper()
	var build string
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		response, body := fetch(t, server, method, path)
		header := response.Header.Get("X-Templstack-Page")
		if method == http.MethodGet {
			m := scriptBuild.FindStringSubmatch(body)
			if m == nil || m[1] != header {
				t.Errorf("%s: header X-Templstack-Page %q, script element %q", path, header, m)
			}
			build = header
		} else if header != build {
			t.Errorf("HEAD %s: header X-Templstack-Page %q, want %q", path, header, build)
		}
	}
	return build
}

// serve sends one request to the generated handler and returns the
// recorded answer: redirects are not followed. It asks for HTML as a
// browser does (Accept: text/html), unless headers name another Accept.
func serve(t *testing.T, method, target, body string, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Header.Set("Accept", "text/html")
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, r)
	return rec
}

// fromRuntime are the headers the runtime sends with a procedure call or a
// shard request.
var fromRuntime = []string{"Content-Type", "application/json", "X-Templstack-Request", "1", "Sec-Fetch-Site", "same-origin"}

// sessionCookie matches the session cookie a sign-in sets: outside
// development mode, with the __Host- prefix and Secure.
var sessionCookie = regexp.MustCompile(`^__Host-session=([A-Za-z0-9_-]{43}); Path=/; Max-Age=604800; HttpOnly; Secure; SameSite=Lax$`)

// fromForm are the headers of a form the runtime submits in place; a
// document submission, without JavaScript, has no X-Templstack-Request.
var (
	fromForm     = []string{"Content-Type", "application/x-www-form-urlencoded", "X-Templstack-Request", "1", "Sec-Fetch-Site", "same-origin"}
	fromDocument = []string{"Content-Type", "application/x-www-form-urlencoded", "Sec-Fetch-Site", "same-origin"}
)

// signInBody is the sign-in form's body for name, password and next.
func signInBody(name, password, next string) string {
	return url.Values{"Name": {name}, "Password": {password}, "Next": {next}}.Encode()
}

// signInAs signs name in through the sign-in form and returns the Cookie
// header that carries the session.
func signInAs(t *testing.T, name string) []string {
	t.Helper()
	rec := serve(t, http.MethodPost, "/signin?_form=integration.signIn", signInBody(name, "secret", "/account"), fromForm...)
	set := rec.Result().Header.Values("Set-Cookie")
	if rec.Code != http.StatusNoContent || len(set) != 1 || !sessionCookie.MatchString(set[0]) {
		t.Fatalf("sign in: %d, Set-Cookie %q", rec.Code, set)
	}
	return []string{"Cookie", strings.SplitN(set[0], ";", 2)[0]}
}

// signedIn gives every request the session cookie, so the browser is
// signed in from its first request.
func signedIn(app http.Handler, cookie string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Cookie", cookie)
		app.ServeHTTP(w, r)
	})
}

// emptyTasks empties the global todo list for one test and puts it back
// afterwards: the browser test runs in the same program and counts on it.
func emptyTasks(t *testing.T) {
	t.Helper()
	tasks.Lock()
	items, next := tasks.items, tasks.next
	tasks.items, tasks.next = nil, 0
	tasks.Unlock()
	t.Cleanup(func() {
		tasks.Lock()
		tasks.items, tasks.next = items, next
		tasks.Unlock()
	})
}

// everyPage lists a path of every page and error page of the application,
// signed out and signed in: the pages behind the account's guard and the
// admin's middleware need a session.
var everyPage = struct{ signedOut, signedIn []string }{
	signedOut: []string{"/", "/counter", "/posts", "/posts/1", "/posts/missing", "/search", "/todos", "/print", "/loading",
		"/loading/slow", "/searching", "/signin", "/staff", "/staff/admin", "/stream", "/styled", "/notes", "/notes/edit", "/signup", "/theme", "/upload", "/nothing"},
	signedIn: []string{"/account", "/account/settings", "/admin"},
}
