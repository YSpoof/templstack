package ui

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

func TestEncodingAccepts(t *testing.T) {
	for _, tc := range []struct {
		values []string
		want   bool
	}{
		{[]string{"gzip"}, true},
		{[]string{"GZIP"}, true},
		{[]string{"gzip, deflate, br"}, true},
		{[]string{" deflate ,\tgzip ; q=0.5 "}, true},
		{[]string{"gzip;q=0"}, false},
		{[]string{"gzip; q=0.0"}, false},
		{[]string{"gzip;Q=0.000"}, false},
		{[]string{"gzip;q=x"}, false},
		{[]string{"*"}, true},
		{[]string{"*;q=0"}, false},
		{[]string{"gzip;q=0, *"}, false},
		{[]string{"*;q=0, gzip"}, true},
		{[]string{"br"}, false},
		{[]string{""}, false},
		{nil, false},
		{[]string{"identity"}, false},
		{[]string{"identity, gzip;q=0.5"}, true},
		{[]string{"br", "gzip"}, true},
	} {
		if got := acceptsGzip(tc.values); got != tc.want {
			t.Errorf("acceptsGzip(%q) = %v, want %v", tc.values, got, tc.want)
		}
	}
}

func gunzip(t *testing.T, body []byte) []byte {
	t.Helper()
	r, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}

func TestEncodingRoundTrip(t *testing.T) {
	file := staticAssets()["runtime.js"]
	gz := file.gzipped()
	if gz == nil || len(gz.body) >= len(file.body) {
		t.Fatal("runtime.js has no shorter compressed copy")
	}
	if !bytes.Equal(gunzip(t, gz.body), file.body) {
		t.Error("the compressed copy does not decompress to runtime.js")
	}
	if gz.etag != etagOf(gz.body) || gz.etag == file.etag {
		t.Errorf("ETag %s, plain %s", gz.etag, file.etag)
	}
	if file.gzipped() != gz {
		t.Error("compressed again")
	}
}

// encodingGet asks the framework's files for path with header pairs.
func encodingGet(method, path string, pairs ...string) *httptest.ResponseRecorder {
	header := http.Header{}
	for i := 0; i+1 < len(pairs); i += 2 {
		header.Set(pairs[i], pairs[i+1])
	}
	return serveAsset(method, path, header)
}

// Scenarios of "Compressed framework files" at the plain path, on a module
// in the runtime directory and on exprs.js there.
func TestEncodingServed(t *testing.T) {
	// A table long enough to compress, under a key no other test uses.
	registerScript("uiEncodingTest", "["+strings.Repeat(`[(a) => a.get(), "s"], `, 20)+"]")
	dir := AssetsPath + runtimeDir() + "/"
	for _, tc := range []struct {
		path  string
		file  *asset
		cache string
	}{
		{AssetsPath + "runtime.js", staticAssets()["runtime.js"], "no-cache"},
		{dir + "dom.js", staticAssets()["dom.js"], immutableCache},
		{dir + "exprs.js", exprsAsset(), "no-cache"},
	} {
		t.Run(tc.path, func(t *testing.T) { checkEncoding(t, tc.path, tc.file, tc.cache) })
	}
	if rec := encodingGet(http.MethodPost, dir+"dom.js"); rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("POST in the runtime directory: %d %v", rec.Code, rec.Header())
	}
}

// checkEncoding checks the answers of path, which serves file with the
// Cache-Control cache, with and without gzip.
func checkEncoding(t *testing.T, path string, file *asset, cache string) {
	gz := file.gzipped()
	if gz == nil {
		t.Fatalf("%s has no compressed copy", path)
	}
	accepted := encodingGet(http.MethodGet, path, "Accept-Encoding", "gzip, deflate, br")
	h := accepted.Header()
	if accepted.Code != 200 || !bytes.Equal(accepted.Body.Bytes(), gz.body) {
		t.Fatalf("gzip accepted: %d, body is the compressed copy: %v", accepted.Code, bytes.Equal(accepted.Body.Bytes(), gz.body))
	}
	if h.Get("Content-Encoding") != "gzip" || h.Get("Vary") != "Accept-Encoding" || h.Get("Content-Length") != strconv.Itoa(len(gz.body)) || h.Get("ETag") != etagOf(accepted.Body.Bytes()) {
		t.Errorf("gzip accepted: headers %v", h)
	}
	if h.Get("Content-Type") != "text/javascript; charset=utf-8" || h.Get("Cache-Control") != cache {
		t.Errorf("gzip accepted: headers %v", h)
	}
	for _, refused := range [][]string{nil, {"Accept-Encoding", "gzip;q=0"}, {"Accept-Encoding", "identity"}} {
		rec := encodingGet(http.MethodGet, path, refused...)
		if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), file.body) || rec.Header().Get("Content-Encoding") != "" ||
			rec.Header().Get("Vary") != "Accept-Encoding" || rec.Header().Get("ETag") != file.etag || rec.Header().Get("Content-Length") != strconv.Itoa(len(file.body)) {
			t.Errorf("%q: %d, headers %v", refused, rec.Code, rec.Header())
		}
	}
	if rec := encodingGet(http.MethodGet, path, "Accept-Encoding", "*"); rec.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("*: headers %v", rec.Header())
	}

	// Validators, per representation. A 304 keeps Vary and the ETag of the
	// representation chosen, and names no encoding.
	both := file.etag + ", " + gz.etag
	for _, tc := range []struct {
		name   string
		accept string
		match  string
		want   int
		etag   string
	}{
		{"compressed ETag", "gzip", gz.etag, http.StatusNotModified, gz.etag},
		{"both, gzip", "gzip", both, http.StatusNotModified, gz.etag},
		{"both, without gzip", "", both, http.StatusNotModified, file.etag},
		{"compressed ETag without gzip", "", gz.etag, http.StatusOK, file.etag},
		{"plain ETag with gzip", "gzip", file.etag, http.StatusOK, gz.etag},
	} {
		rec := encodingGet(http.MethodGet, path, "Accept-Encoding", tc.accept, "If-None-Match", tc.match)
		if rec.Code != tc.want || rec.Header().Get("ETag") != tc.etag || rec.Header().Get("Vary") != "Accept-Encoding" {
			t.Errorf("%s: %d, want %d; headers %v", tc.name, rec.Code, tc.want, rec.Header())
		}
		if tc.want == http.StatusNotModified && (rec.Header().Get("Content-Encoding") != "" || rec.Body.Len() != 0) {
			t.Errorf("%s: 304 with %v and %d body bytes", tc.name, rec.Header(), rec.Body.Len())
		}
		if tc.want == http.StatusOK && tc.accept == "" && !bytes.Equal(rec.Body.Bytes(), file.body) {
			t.Errorf("%s: the body is not the file as is", tc.name)
		}
	}

	head := encodingGet(http.MethodHead, path, "Accept-Encoding", "gzip")
	if head.Code != 200 || head.Body.Len() != 0 {
		t.Errorf("HEAD: %d, %d bytes", head.Code, head.Body.Len())
	}
	for _, name := range []string{"Content-Encoding", "Content-Length", "ETag", "Vary", "Cache-Control", "Content-Type"} {
		if head.Header().Get(name) != h.Get(name) {
			t.Errorf("HEAD %s: %q, GET %q", name, head.Header().Get(name), h.Get(name))
		}
	}

	for _, tc := range []struct {
		accept string
		want   []byte
	}{{"gzip", gz.body[:10]}, {"", file.body[:10]}} {
		rec := encodingGet(http.MethodGet, path, "Accept-Encoding", tc.accept, "Range", "bytes=0-9")
		if rec.Code != http.StatusPartialContent || !bytes.Equal(rec.Body.Bytes(), tc.want) || rec.Header().Get("Content-Length") != "10" {
			t.Errorf("range, Accept-Encoding %q: %d %q %v", tc.accept, rec.Code, rec.Body.Bytes(), rec.Header())
		}
	}
	// Several ranges: a multipart/byteranges body of the file as it is,
	// never under Content-Encoding: gzip.
	multi := encodingGet(http.MethodGet, path, "Accept-Encoding", "gzip", "Range", "bytes=0-9,20-29")
	if multi.Code != http.StatusPartialContent || multi.Header().Get("Content-Encoding") != "" || multi.Header().Get("ETag") != file.etag ||
		!strings.HasPrefix(multi.Header().Get("Content-Type"), "multipart/byteranges") || !bytes.Contains(multi.Body.Bytes(), file.body[20:30]) {
		t.Errorf("several ranges with gzip: %d %v", multi.Code, multi.Header())
	}
	// 412 and 416 with gzip: no encoding on an answer without the file.
	if rec := encodingGet(http.MethodGet, path, "Accept-Encoding", "gzip", "If-Match", `"other"`); rec.Code != http.StatusPreconditionFailed || rec.Header().Get("Content-Encoding") != "" {
		t.Errorf("If-Match of another ETag: %d %v", rec.Code, rec.Header())
	}
	rec := encodingGet(http.MethodGet, path, "Accept-Encoding", "gzip", "Range", "bytes=999999-")
	if rec.Code != http.StatusRequestedRangeNotSatisfiable || rec.Header().Get("Content-Encoding") != "" || rec.Header().Get("Content-Range") != "bytes */"+strconv.Itoa(len(gz.body)) {
		t.Errorf("range past the end: %d %v", rec.Code, rec.Header())
	}
}

// Scenario "Tiny file".
func TestEncodingTinyFile(t *testing.T) {
	pages := nullPages()
	if pages.gzipped() != nil {
		t.Fatalf("%q has a compressed copy", pages.body)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, AssetsPath+"pages.js", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	serveFile(rec, req, "pages.js", pages, "text/javascript; charset=utf-8", "no-cache")
	if rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != string(pages.body) || rec.Header().Get("Vary") != "Accept-Encoding" {
		t.Errorf("%q: headers %v", rec.Body, rec.Header())
	}
}

// Scenario "Stylesheet".
func TestEncodingStylesheet(t *testing.T) {
	css := strings.Repeat(".a{color:red}\n", 40)
	setStyles(t, css)
	stylesheet.Lock()
	name := stylesheet.name
	stylesheet.Unlock()
	rec := encodingGet(http.MethodGet, AssetsPath+name, "Accept-Encoding", "gzip")
	h := rec.Header()
	if rec.Code != 200 || h.Get("Content-Encoding") != "gzip" || h.Get("Cache-Control") != immutableCache || h.Get("Vary") != "Accept-Encoding" || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("%d %v", rec.Code, h)
	}
	if string(gunzip(t, rec.Body.Bytes())) != css {
		t.Error("the body does not decompress to the stylesheet")
	}
}

// Scenario "Worker files".
func TestEncodingWorkerFiles(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	h := ServiceWorker(workerApp(), Worker{})
	for _, handler := range []http.Handler{h, workerApp()} {
		for _, path := range []string{AssetsPath + workerFile, AssetsPath + workerBuildFile} {
			rec := workerGet(t, handler, http.MethodGet, path, http.Header{"Accept-Encoding": {"gzip"}})
			if rec.Code == 404 {
				continue // the build module without the wrapper
			}
			if rec.Code != 200 || rec.Header().Get("Content-Encoding") != "" || bytes.HasPrefix(rec.Body.Bytes(), []byte{0x1f, 0x8b}) {
				t.Errorf("%s: %d %v", path, rec.Code, rec.Header())
			}
		}
	}
}
