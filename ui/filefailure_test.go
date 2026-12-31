package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// What http.ServeContent refuses of a file, a precondition (412) or a range
// (416), is never stored, whatever cache fields the file or a handler around
// set; the file whole, in part or unchanged (304) keeps them all.
func TestFileFailureNeverStored(t *testing.T) {
	setDev(t, false)
	files := Files("/static/", fstest.MapFS{
		"app.js":   {Data: []byte("export const held = 1;\n")},
		"logo.png": {Data: []byte("streamed from the set")},
	})
	const immutable = "public, max-age=31536000, immutable"
	for _, file := range []struct {
		name, path, cache string
		h                 http.Handler
	}{
		{"a runtime module", AssetsPath + runtimeDir() + "/runtime.js", immutable, Assets()},
		{"a file held in memory", files.URL("app.js"), immutable, files},
		{"a streamed file", files.URL("logo.png"), immutable, files},
		{"the service worker", AssetsPath + workerFile, "no-cache", ServiceWorker(http.NotFoundHandler(), Worker{Source: "// a worker of the application\n"})},
	} {
		h := publicChain(nil)(file.h)
		for _, encoding := range []string{"", "gzip"} {
			send := func(field, value string) *httptest.ResponseRecorder {
				return getPage(h, file.path, func(r *http.Request) {
					r.Header.Set("Accept-Encoding", encoding)
					r.Header.Set(field, value)
				})
			}
			for _, c := range []struct {
				field, value string
				status       int
			}{
				{"If-Match", `"x"`, 412},
				{"Range", "bytes=99999999-", 416},
				{"If-None-Match", send("X-None", "").Header().Get("ETag"), 304},
				{"Range", "bytes=0-3", 206},
				{"X-None", "", 200},
			} {
				rw := send(c.field, c.value)
				cache, cdn := file.cache, publicCache
				if c.status >= 400 {
					cache, cdn = "no-store", ""
				}
				if got := rw.Header().Values("Cache-Control"); rw.Code != c.status || len(got) != 1 || got[0] != cache || rw.Header().Get(cdnField) != cdn {
					t.Errorf("%s, %s: %s, encoding %q: %d %v, want %d %q, %s %q", file.name, c.field, c.value, encoding, rw.Code, rw.Header(), c.status, cache, cdnField, cdn)
				}
			}
		}
	}
}

// A guarded module's refused precondition is never stored either when the
// chain's writer sets a Cache-Control as the header leaves.
func TestGuardedFileFailureNeverStored(t *testing.T) {
	setDev(t, true)
	withViewGuard(t, viewIndex, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { next.ServeHTTP(lateCache{rw, 0}, r) })
	})
	rw := getView(http.MethodGet, viewName(viewIndex), func(r *http.Request) {
		r.Host = "localhost"
		r.Header.Set("If-Match", `"x"`)
	})
	if got := rw.Header().Values("Cache-Control"); rw.Code != 412 || len(got) != 1 || got[0] != "no-store" {
		t.Errorf("%d %v, want 412 no-store", rw.Code, rw.Header())
	}
}

// readsFrom is a writer that takes a file whole, as net/http's does to send
// it without a copy (sendfile).
type readsFrom struct {
	*httptest.ResponseRecorder
	reads int
}

func (w *readsFrom) ReadFrom(src io.Reader) (int64, error) {
	w.reads++
	return io.Copy(w.ResponseRecorder, src)
}

// A streamed file reaches the ReadFrom of the server's writer.
func TestStreamedFileKeepsReadFrom(t *testing.T) {
	setDev(t, false)
	files := Files("/static/", fstest.MapFS{"logo.png": {Data: []byte("streamed from the set")}})
	rw := &readsFrom{ResponseRecorder: httptest.NewRecorder()}
	files.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/static/logo.png", nil))
	if rw.reads != 1 || !strings.Contains(rw.Body.String(), "streamed") {
		t.Errorf("%d reads, %d %q", rw.reads, rw.Code, rw.Body)
	}
}
