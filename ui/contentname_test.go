package ui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// nameKeys makes script keys unique per run, so the tests can register new
// tables again under -count=2.
var nameKeys atomic.Int64

// servedName returns the content name the bytes of an answer have: the
// first 24 hexadecimal digits of the SHA-256 of its decoded body.
func servedName(t *testing.T, stem string, header http.Header, body []byte) string {
	t.Helper()
	if header.Get("Content-Encoding") == "gzip" {
		body = gunzip(t, body)
	}
	sum := sha256.Sum256(body)
	return stem + "-" + hex.EncodeToString(sum[:])[:24] + ".js"
}

// Scenarios of "Code files named by their content": exprs-X.js and
// pages-X.js in the runtime directory answer the current file, cached for
// a year, compressed as every framework file.
func TestContentNameServed(t *testing.T) {
	// A table long enough to compress.
	registerScript(fmt.Sprintf("uiContentName%d", nameKeys.Add(1)), "["+strings.Repeat(`[(a) => a.get(), "s"], `, 20)+"]")
	dir := AssetsPath + runtimeDir() + "/"
	exprs := exprsAsset()
	t.Run("exprs", func(t *testing.T) { checkEncoding(t, dir+contentName("exprs", exprs), exprs, immutableCache) })
	for stem, file := range map[string]*asset{"exprs": exprs, "pages": pagesAsset()} {
		name := contentName(stem, file)
		if len(name) != len(stem)+len("-")+24+len(".js") || name != stem+"-"+strings.Trim(file.etag, `"`)[:24]+".js" {
			t.Fatalf("content name %q of ETag %s", name, file.etag)
		}
		for _, encoding := range []string{"", "gzip"} {
			rec := encodingGet(http.MethodGet, dir+name, "Accept-Encoding", encoding)
			h := rec.Header()
			if rec.Code != 200 || h.Get("Cache-Control") != immutableCache || h.Get("Vary") != "Accept-Encoding" || h.Get("ETag") == "" {
				t.Errorf("%s, Accept-Encoding %q: %d %v", name, encoding, rec.Code, h)
			}
			if got := servedName(t, stem, h, rec.Body.Bytes()); got != name {
				t.Errorf("%s, Accept-Encoding %q: the bytes sent are named %s", name, encoding, got)
			}
		}
		if rec := encodingGet(http.MethodGet, dir+name); !bytes.Equal(rec.Body.Bytes(), file.body) {
			t.Errorf("%s: body %q, want %q", name, rec.Body, file.body)
		}
		if rec := encodingGet(http.MethodHead, dir+name); rec.Code != 200 || rec.Body.Len() != 0 || rec.Header().Get("Cache-Control") != immutableCache {
			t.Errorf("HEAD %s: %d %v", name, rec.Code, rec.Header())
		}
		if rec := encodingGet(http.MethodGet, dir+name, "If-None-Match", file.etag); rec.Code != http.StatusNotModified {
			t.Errorf("%s, If-None-Match: %d", name, rec.Code)
		}
		// The plain names stay as they are: the current file, revalidated.
		for _, plain := range []string{AssetsPath + stem + ".js", dir + stem + ".js"} {
			if rec := encodingGet(http.MethodGet, plain); rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-cache" || !bytes.Equal(rec.Body.Bytes(), file.body) {
				t.Errorf("%s: %d %v", plain, rec.Code, rec.Header())
			}
		}
	}
}

// Every name of exprs.js or pages.js that is not the current file's
// content name answers 404, not cached, without a validator.
func TestContentNameRefused(t *testing.T) {
	dir := AssetsPath + runtimeDir() + "/"
	exprs, pages := contentName("exprs", exprsAsset()), contentName("pages", pagesAsset())
	hash := strings.TrimSuffix(strings.TrimPrefix(exprs, "exprs-"), ".js")
	for _, path := range []string{
		dir + "exprs-" + strings.Repeat("0", 24) + ".js",
		dir + "pages-" + strings.Repeat("0", 24) + ".js",
		dir + "exprs-" + strings.ToUpper(hash) + ".js",
		dir + "exprs-" + hash[:23] + ".js",
		dir + "exprs-" + hash + "0.js",
		dir + "pages-" + hash + ".js",
		dir + "exprs-" + strings.TrimSuffix(strings.TrimPrefix(pages, "pages-"), ".js") + ".js",
		dir + "exprs-" + hash + ".js.map",
		dir + "exprs-" + hash,
		dir + "x/" + exprs,
		AssetsPath + exprs,
		AssetsPath + pages,
		AssetsPath + "runtime-" + strings.Repeat("0", 24) + "/" + exprs,
		dir + "exprs-%" + fmt.Sprintf("%X", hash[0]) + hash[1:] + ".js",
		dir + "%65xprs-" + hash + ".js",
	} {
		rec := encodingGet(http.MethodGet, path, "If-None-Match", exprsAsset().etag)
		if rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("ETag") != "" {
			t.Errorf("%s: %d %v, want 404 no-store", path, rec.Code, rec.Header())
		}
	}
}

// A table registered after the first page changes exprs.js and its name:
// the old name answers 404, the new one the new bytes.
func TestContentNameFollowsRegistration(t *testing.T) {
	dir := AssetsPath + runtimeDir() + "/"
	before, build := contentName("exprs", exprsAsset()), currentBuild()
	if rec := encodingGet(http.MethodGet, dir+before); rec.Code != 200 {
		t.Fatalf("%s before the registration: %d", before, rec.Code)
	}
	registerScript(fmt.Sprintf("uiContentName%d", nameKeys.Add(1)), `[]`)
	after := contentName("exprs", exprsAsset())
	if after == before || currentBuild() == build {
		t.Fatalf("name %s and BUILD stayed after a registration", after)
	}
	if rec := encodingGet(http.MethodGet, dir+before); rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("old name %s: %d %v, want 404 no-store", before, rec.Code, rec.Header())
	}
	rec := encodingGet(http.MethodGet, dir+after)
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), exprsAsset().body) || servedName(t, "exprs", rec.Header(), rec.Body.Bytes()) != after {
		t.Errorf("new name %s: %d %q", after, rec.Code, rec.Body)
	}
	pagesBefore := contentName("pages", pagesAsset())
	RegisterPages(fmt.Sprintf("/uiContentName%d", nameKeys.Add(1)))
	if rec := encodingGet(http.MethodGet, dir+pagesBefore); rec.Code != http.StatusNotFound {
		t.Errorf("old name %s after a page registration: %d", pagesBefore, rec.Code)
	}
	if name := contentName("pages", pagesAsset()); encodingGet(http.MethodGet, dir+name).Code != 200 || name == pagesBefore {
		t.Errorf("new pages name %s", name)
	}
}

// localFetch serves a GET of path from localhost, which development mode
// serves, to h, with header pairs.
func localFetch(h http.Handler, path string, pairs ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "http://localhost"+path, nil)
	for i := 0; i+1 < len(pairs); i += 2 {
		r.Header.Set(pairs[i], pairs[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

// contentAttributes returns the attributes a page writes on the runtime's
// script element for the current exprs.js and pages.js of a program
// without trees.
func contentAttributes() string {
	return ` data-templstack-exprs="` + contentName("exprs", exprsAsset()) + `" data-templstack-pages="` + contentName("pages", pagesAsset()) + `"`
}

// Scenarios of "Pages name the code files by their content", in both
// modes: a page's script element names the current files by their content,
// last, and its links preload those addresses, not the plain ones; a
// navigation in place keeps the attributes and the head digest and leaves
// out the links; a render without a request names the plain files.
func TestContentNameHead(t *testing.T) {
	for _, dev := range []bool{false, true} {
		t.Cleanup(render.SwitchDev(dev))
		dir := AssetsPath + runtimeDir() + "/"
		exprs, pages := contentName("exprs", exprsAsset()), contentName("pages", pagesAsset())
		doc := localFetch(headPage, "/").Body.String()
		if !strings.Contains(doc, contentAttributes()+`></script>`) {
			t.Errorf("development %v: no content names on the script element: %s", dev, doc)
		}
		for _, name := range []string{exprs, pages} {
			if !strings.Contains(doc, `<link rel="modulepreload" href="`+dir+name+`">`) {
				t.Errorf("development %v: no link to %s: %s", dev, name, doc)
			}
			if rec := localFetch(Assets(), dir+name); rec.Code != 200 || rec.Header().Get("Cache-Control") != immutableCache {
				t.Errorf("development %v: %s: %d %v", dev, name, rec.Code, rec.Header())
			}
		}
		for _, plain := range []string{"exprs.js", "pages.js"} {
			if strings.Contains(doc, `href="`+dir+plain+`"`) {
				t.Errorf("development %v: a link to the plain %s", dev, plain)
			}
		}
		nav := localFetch(headPage, "/", navigateHeader, "1").Body.String()
		if !strings.Contains(nav, contentAttributes()+`></script>`) || strings.Contains(nav, "modulepreload") {
			t.Errorf("development %v: navigation answer %s", dev, nav)
		}
		if a, b := headAttr.FindStringSubmatch(nav), headAttr.FindStringSubmatch(doc); a == nil || b == nil || a[1] != b[1] {
			t.Errorf("development %v: head digest %v, document's %v", dev, a, b)
		}
		var buf bytes.Buffer
		if err := Scripts().Render(NewContext(context.Background()), &buf); err != nil {
			t.Fatal(err)
		}
		if out := buf.String(); strings.Contains(out, "data-templstack-exprs") || strings.Contains(out, "data-templstack-pages") ||
			!strings.Contains(out, `<link rel="modulepreload" href="`+dir+`exprs.js"><link rel="modulepreload" href="`+dir+`pages.js">`) {
			t.Errorf("development %v: render without a request: %s", dev, out)
		}
	}
}

// While tables are registered, every 200 for a content name carries the
// bytes of that name, whichever build of the table the name was read from.
func TestContentNameUnderRegistration(t *testing.T) {
	dir := AssetsPath + runtimeDir() + "/"
	var names sync.Map // every name read, old ones included
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 25 {
				registerScript(fmt.Sprintf("uiContentName%d", nameKeys.Add(1)), `[]`)
			}
		})
	}
	var served atomic.Int64
	for range 8 {
		wg.Go(func() {
			for i := range 50 {
				name := contentName("exprs", exprsAsset())
				names.Store(name, true)
				if i%2 == 1 {
					names.Range(func(key, _ any) bool { name = key.(string); return i%3 != 0 })
				}
				encoding := ""
				if i%4 < 2 {
					encoding = "gzip"
				}
				rec := encodingGet(http.MethodGet, dir+name, "Accept-Encoding", encoding)
				switch rec.Code {
				case 200:
					served.Add(1)
					if got := servedName(t, "exprs", rec.Header(), rec.Body.Bytes()); got != name {
						t.Errorf("%s answered the bytes of %s", name, got)
					}
				case http.StatusNotFound:
				default:
					t.Errorf("%s: %d", name, rec.Code)
				}
			}
		})
	}
	wg.Wait()
	if served.Load() == 0 {
		t.Error("no request was answered with a file")
	}
}

// A named address answers as every framework file to a range, to the
// validator of its compressed copy, and to a query string, which the name
// alone decides: exprs-X.js?v=1 is exprs-X.js, the current file cached for
// a year, and a stale name with a query is still 404.
func TestContentNameRequests(t *testing.T) {
	// Files long enough to compress.
	registerScript(fmt.Sprintf("uiContentName%d", nameKeys.Add(1)), "["+strings.Repeat(`[(a) => a.get(), "s"], `, 20)+"]")
	for i := range 20 {
		RegisterPages(fmt.Sprintf("/uiContentNameRequests%d/%s%d", nameKeys.Add(1), strings.Repeat("segment/", 4), i))
	}
	dir := AssetsPath + runtimeDir() + "/"
	for stem, file := range map[string]*asset{"exprs": exprsAsset(), "pages": pagesAsset()} {
		path := dir + contentName(stem, file)
		gz := file.gzipped()
		if gz == nil {
			t.Fatalf("%s has no compressed copy", path)
		}
		for _, tc := range []struct {
			accept string
			want   []byte
			etag   string
		}{{"gzip", gz.body[:10], gz.etag}, {"", file.body[:10], file.etag}} {
			rec := encodingGet(http.MethodGet, path, "Accept-Encoding", tc.accept, "Range", "bytes=0-9")
			h := rec.Header()
			if rec.Code != http.StatusPartialContent || !bytes.Equal(rec.Body.Bytes(), tc.want) || h.Get("Content-Range") == "" || h.Get("ETag") != tc.etag || h.Get("Cache-Control") != immutableCache {
				t.Errorf("%s, range, Accept-Encoding %q: %d %q %v", path, tc.accept, rec.Code, rec.Body.Bytes(), h)
			}
		}
		rec := encodingGet(http.MethodGet, path, "Accept-Encoding", "gzip", "If-None-Match", gz.etag)
		if h := rec.Header(); rec.Code != http.StatusNotModified || rec.Body.Len() != 0 || h.Get("ETag") != gz.etag || h.Get("Content-Encoding") != "" || h.Get("Cache-Control") != immutableCache {
			t.Errorf("%s, If-None-Match of the compressed copy: %d %v", path, rec.Code, h)
		}
		if rec := encodingGet(http.MethodGet, path, "If-None-Match", gz.etag); rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), file.body) {
			t.Errorf("%s, the compressed copy's ETag without gzip: %d", path, rec.Code)
		}
		rec = encodingGet(http.MethodGet, path+"?v=1")
		if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), file.body) || rec.Header().Get("Cache-Control") != immutableCache || rec.Header().Get("ETag") != file.etag {
			t.Errorf("%s?v=1: %d %v", path, rec.Code, rec.Header())
		}
		stale := dir + stem + "-" + strings.Repeat("0", 24) + ".js?v=1"
		if rec := encodingGet(http.MethodGet, stale); rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v, want 404 no-store", stale, rec.Code, rec.Header())
		}
	}
}
