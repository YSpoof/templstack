package treetest_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui/internal/treetest/lan"
	"github.com/yspoof/templstack/ui/internal/treetest/web"
)

// The handlers of the two trees, served side by side by one program.
var (
	webH = web.Handler()
	lanH = lan.Handler()
)

// logs holds everything the program logs: the warnings are once per
// process, so TestMain captures from the start.
var logs lockedBuffer

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	os.Exit(m.Run())
}

// send serves a request of the browser runtime from the same origin to h;
// edit changes it before it is served.
func send(h http.Handler, method, target, contentType, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if edit != nil {
		edit(r)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

func runtimeRequest(r *http.Request) { r.Header.Set("X-Templstack-Request", "1") }

func signedIn(r *http.Request) {
	runtimeRequest(r)
	r.Header.Set("X-User", "admin")
}

// call, stream and shard send a request of the runtime for name.
func call(h http.Handler, name string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return send(h, http.MethodPost, "/_templstack/call/"+name, "application/json", "[]", either(edit, runtimeRequest))
}

func stream(h http.Handler, name string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return send(h, http.MethodPost, "/_templstack/stream/"+name, "application/json", "[]", either(edit, runtimeRequest))
}

func shard(h http.Handler, name string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return send(h, http.MethodPost, "/_templstack/shard/"+name, "application/json", `{"instance": "1", "args": [], "signals": {}}`, either(edit, runtimeRequest))
}

// submit sends a document form submission of name on the page path.
func submit(h http.Handler, path, name, contentType, body string) *httptest.ResponseRecorder {
	return send(h, http.MethodPost, path+"?_form="+name, contentType, body, nil)
}

func either(edit, otherwise func(r *http.Request)) func(r *http.Request) {
	if edit != nil {
		return edit
	}
	return otherwise
}

func get(h http.Handler, target string) *httptest.ResponseRecorder {
	return send(h, http.MethodGet, target, "", "", nil)
}

// sameAnswer checks that got is, byte for byte, the answer unknown: the
// same status, body and headers.
func sameAnswer(t *testing.T, what string, got, unknown *httptest.ResponseRecorder) {
	t.Helper()
	if got.Code != unknown.Code || got.Body.String() != unknown.Body.String() || !headersEqual(got.Header(), unknown.Header()) {
		t.Errorf("%s: %d %q %v; want the answer of an unknown name, %d %q %v", what, got.Code, got.Body, got.Header(), unknown.Code, unknown.Body, unknown.Header())
	}
}

func headersEqual(a, b http.Header) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if strings.Join(v, "\n") != strings.Join(b[k], "\n") {
			return false
		}
	}
	return true
}
