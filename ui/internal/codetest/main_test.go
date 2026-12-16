package codetest_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui/internal/codetest/site"
)

// handler is the tree's handler with its service worker, as a program
// serves it.
var handler = site.ServiceWorker(site.Handler())

// logs holds everything the program logs.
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

// as returns an edit that sends the request as the visitor user, "" for
// one who named no one.
func as(user string) func(r *http.Request) {
	return func(r *http.Request) {
		if user != "" {
			r.Header.Set("X-User", user)
		}
	}
}

// fetch serves method target to the program; each edit changes the
// request first.
func fetch(method, target string, edits ...func(r *http.Request)) *httptest.ResponseRecorder {
	return serve(handler, method, target, edits...)
}

// serve serves method target to h; each edit changes the request first.
func serve(h http.Handler, method, target string, edits ...func(r *http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	for _, edit := range edits {
		edit(r)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

// withBody returns an edit that gives the request body.
func withBody(body string) func(r *http.Request) {
	return func(r *http.Request) {
		r.Body, r.ContentLength = io.NopCloser(strings.NewReader(body)), int64(len(body))
	}
}

// get fetches target with GET.
func get(target string, edits ...func(r *http.Request)) *httptest.ResponseRecorder {
	return fetch(http.MethodGet, target, edits...)
}

// moduleOf returns the code module name of the group whose directory is
// below the root at dir: code-, 24 hexadecimal digits of the SHA-256 of
// its package path, .js.
func moduleOf(dir string) string {
	sum := sha256.Sum256([]byte(site.Path + "/" + dir))
	return "code-" + hex.EncodeToString(sum[:])[:24] + ".js"
}

// runtimeDir is the runtime directory's address with its final slash, read
// from the script element of a page.
var runtimeDir = sync.OnceValue(func() string {
	_, rest, _ := strings.Cut(get("/").Body.String(), `<script type="module" src="`)
	dir, _, _ := strings.Cut(rest, "runtime.js")
	return dir
})

// moduleURL returns the address of the module of dir.
func moduleURL(dir string) string { return runtimeDir() + moduleOf(dir) }
