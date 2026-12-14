//go:build e2e

package integration

import (
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// TestFormsInTheBrowser submits the sign-up form in place, then the theme
// form, with the Navigation API driver and with the History driver.
func TestFormsInTheBrowser(t *testing.T) {
	bothDrivers(t, func(t *testing.T, d string) {
		compareSeen(t, inBrowser(t, app(), d, "/", "signup"), map[string]any{
			"page":             true,
			"pendingDuringHop": true,
			"errorsInPlace":    true,
			"focus":            "Address.City",
			"kept":             "ada",
			"sentOnce":         true,
			"formError":        true,
			"redirected":       true,
			"welcome":          "Welcome, linus!",
			"entries":          1.0,
			"posts":            3.0,
			"themeDark":        true,
		}, true)
	})
}

// runtimeElement finds the framework's script element.
var runtimeElement = regexp.MustCompile(render.RuntimeScriptPattern + `[^>]*></script>`)

// withoutRuntime serves app with the framework's script element removed
// from every page, so the runtime never starts and the forms are the
// browser's own, as with JavaScript off; drivers/nojs.js, which plays the
// visitor, is added to every page with the page's nonce. Chrome cannot
// print the document with scripts disabled, nor submit a form by itself.
func withoutRuntime(app http.Handler) http.Handler {
	files, err := fs.Sub(driverFiles, "drivers")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/e2e/", http.StripPrefix("/e2e/", http.FileServerFS(files)))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		page := httptest.NewRecorder()
		app.ServeHTTP(page, r)
		body := page.Body.String()
		if strings.HasPrefix(page.Header().Get("Content-Type"), "text/html") {
			nonce := ""
			if m := pageNonce.FindStringSubmatch(page.Header().Get("Content-Security-Policy")); m != nil {
				nonce = ` nonce="` + m[1] + `"`
			}
			body = runtimeElement.ReplaceAllString(body, "")
			body = strings.Replace(body, "</body>", `<script type="module"`+nonce+` src="/e2e/nojs.js"></script></body>`, 1)
		}
		maps.Copy(w.Header(), page.Header())
		w.WriteHeader(page.Code)
		w.Write([]byte(body))
	})
	return mux
}

// TestFormsWithoutTheRuntime signs in and out in Chrome with the forms the
// browser submits by itself, through the guard, the session and the
// policy: a wrong password gets the page again with 422, the name kept and
// the password not; the right one the 303 to the page to return to; the
// sign-out form the 303 to the sign-in page. Then a multipart form: without
// a title, the page again with 422 and its file input empty; with one, the
// 303 to the page, which shows the file that arrived.
func TestFormsWithoutTheRuntime(t *testing.T) {
	server := httptest.NewServer(withoutRuntime(app()))
	defer server.Close()
	compareSeen(t, runChrome(t, server.URL+"/account"), map[string]any{
		"runtime":      "absent",
		"guard":        "/signin?next=%2Faccount",
		"wrong":        []any{422.0, "Wrong password.", "ada", ""},
		"signedIn":     []any{200.0, "/account", "ada"},
		"signedOut":    []any{200.0, "/signin"},
		"uploadFailed": []any{422.0, "is required", 0.0},
		"uploaded":     []any{200.0, "/upload?got=Holiday+photo.txt+5", "Holiday photo.txt 5"},
	}, true)
}
