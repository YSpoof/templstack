//go:build e2e

package integration

import (
	"embed"
	"encoding/json/v2"
	"html"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/chrometest"
)

// The browser tests: each loads a page of the application in headless
// Chrome with test scripts added, and the drivers it names (drivers/*.js)
// use the page as a person would and write what they saw, which the test
// compares with what it wants.

//go:embed drivers/*.js
var driverFiles embed.FS

// hideNavigationAPI runs before the runtime and shadows window.navigation,
// so the runtime takes its History driver, as in a browser without the
// Navigation API.
const hideNavigationAPI = `Object.defineProperty(window, "navigation", { value: undefined, configurable: true });
`

// recorder is a classic script, so it runs before the runtime's module and
// sees every console.error, everything the page throws, every rejection
// nothing handles and every violation of the policy from the start.
const recorder = `globalThis.e2eErrors = [];
globalThis.e2eViolations = [];
const original = console.error;
console.error = (...args) => { globalThis.e2eErrors.push(args.map(String).join(" ")); original(...args); };
addEventListener("error", (e) => globalThis.e2eErrors.push("uncaught: " + String(e.message)));
addEventListener("unhandledrejection", (e) => globalThis.e2eErrors.push("unhandled rejection: " + String(e.reason)));
document.addEventListener("securitypolicyviolation", (e) => globalThis.e2eViolations.push(e.violatedDirective + " " + e.blockedURI));
`

// pageNonce finds the nonce of a page's policy.
var pageNonce = regexp.MustCompile(`'nonce-([A-Za-z0-9]+)'`)

// withScripts serves app and adds the test scripts to its pages: the
// recorder (after hideNavigationAPI when hide is set) to the head of every
// page, since navigation in place needs the same head on both pages, and
// the runner of the drivers named to the page at start when it is loaded
// as a document. Each script carries the nonce of the page's policy.
func withScripts(app http.Handler, start string, drivers []string, hide bool) http.Handler {
	files, err := fs.Sub(driverFiles, "drivers")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
	// A request holds Chrome's virtual time for as long as it takes to
	// answer: untilFetched (drivers/lib.js) polls with this one.
	mux.HandleFunc("/e2e/beat", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(25 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	})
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
			head := `<head><script` + nonce + ` src="/e2e/recorder.js"></script>`
			if hide {
				head = `<head><script` + nonce + ` src="/e2e/hide.js"></script><script` + nonce + ` src="/e2e/recorder.js"></script>`
			}
			body = strings.Replace(body, "<head>", head, 1)
			if r.URL.Path == start && r.Header.Get("X-Templstack-Navigate") == "" {
				runner := `<script type="module"` + nonce + ` src="/e2e/run.js?drivers=` + strings.Join(drivers, ",") + `"></script></body>`
				body = strings.Replace(body, "</body>", runner, 1)
			}
		}
		maps.Copy(w.Header(), page.Header())
		w.WriteHeader(page.Code)
		w.Write([]byte(body))
	})
	return mux
}

// inBrowser serves app with the drivers named, loads start in Chrome with
// the Navigation API driver ("api") or the History driver ("history"), and
// returns what the drivers saw. It checks what every run shares first and
// leaves it out: the runtime got ready, the driver d ran, no document was
// loaded after the first, nothing was reported on the console and the
// policy refused nothing.
func inBrowser(t *testing.T, app http.Handler, d, start string, drivers ...string) map[string]any {
	t.Helper()
	server := httptest.NewServer(withScripts(app, start, drivers, d == "history"))
	defer server.Close()
	seen := runChrome(t, server.URL+start)
	compareSeen(t, seen, map[string]any{
		"ready":         true,
		"navigationApi": d == "api",
		"marker":        "kept",
		"consoleErrors": []any{},
		"violations":    []any{},
	}, false)
	for _, key := range []string{"ready", "navigationApi", "marker", "consoleErrors", "violations"} {
		delete(seen, key)
	}
	return seen
}

// compareSeen reports every key of want that seen does not hold as wanted,
// and, when exact, every key seen holds that want does not name.
func compareSeen(t *testing.T, seen, want map[string]any, exact bool) {
	t.Helper()
	for key, value := range want {
		if !reflect.DeepEqual(seen[key], value) {
			t.Errorf("%s: saw %#v, want %#v", key, seen[key], value)
		}
	}
	if !exact {
		return
	}
	for key, value := range seen {
		if _, ok := want[key]; !ok {
			t.Errorf("unexpected %s: %#v", key, value)
		}
	}
}

// merge returns the keys of every map in one.
func merge(wants ...map[string]any) map[string]any {
	all := map[string]any{}
	for _, want := range wants {
		maps.Copy(all, want)
	}
	return all
}

var result = regexp.MustCompile(`(?s)<pre id="e2e">(.*?)</pre>`)

// runChrome loads url in headless Chrome and returns what the drivers wrote
// into <pre id="e2e">. A run that wrote no result is repeated once: when the
// machine is under heavy load Chrome's virtual time budget can end before the
// drivers run. A run that wrote a result is never repeated.
func runChrome(t *testing.T, url string) map[string]any {
	t.Helper()
	dom := dumpDOM(t, url)
	found := result.FindSubmatch(dom)
	if found == nil {
		t.Logf("the first run wrote no result and was repeated")
		dom = dumpDOM(t, url)
		found = result.FindSubmatch(dom)
	}
	if found == nil {
		t.Fatalf("the drivers wrote no result after two runs; when the machine is under heavy load Chrome's virtual time budget can end before the drivers run; the page was:\n%s", dom)
	}
	var seen map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(string(found[1]))), &seen); err != nil {
		t.Fatal(err)
	}
	return seen
}

// dumpDOM loads url in headless Chrome, with flags added, and returns the
// document once it settled.
func dumpDOM(t *testing.T, url string, flags ...string) []byte {
	t.Helper()
	return chrometest.Dump(t, 90*time.Second, append(append([]string{"--virtual-time-budget=10000"}, flags...), url)...)
}

// bothDrivers runs test once with each navigation driver.
func bothDrivers(t *testing.T, test func(t *testing.T, d string)) {
	for _, d := range []string{"api", "history"} {
		t.Run(d, func(t *testing.T) { test(t, d) })
	}
}
