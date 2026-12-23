package ui_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/a-h/templ"

	internalrender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// staticFiles returns a set's files: two modules, one importing the other,
// a stylesheet, an image in a directory, a dot file and names that need
// escaping.
func staticFiles() fstest.MapFS {
	return fstest.MapFS{
		"app.js":       {Data: []byte(`import { hello } from "./util.js"; hello();`)},
		"util.js":      {Data: []byte(`export const hello = () => {};`)},
		"app.css":      {Data: []byte(`body { background: url(img/logo.png); }`)},
		"img/logo.png": {Data: []byte("\x89PNG not really")},
		"a b.js":       {Data: []byte(`// spaced`)},
		"é.css":        {Data: []byte(`/* accent */`)},
		".env":         {Data: []byte("SECRET=1")},
		".git/config":  {Data: []byte("[core]")},
		"page.html":    {Data: []byte("<script>alert(1)</script>")},
		"data.bin":     {Data: []byte{0, 1, 2}},
		"song.mp3":     {Data: []byte("0123456789abcdefghij")},
		"UPPER.PNG":    {Data: []byte("png")},
	}
}

// fileRequest sends a request for target to h from a local host, with
// header names and values in pairs.
func fileRequest(h http.Handler, method, target string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	req.Host = "127.0.0.1"
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func sha(body string) string {
	sum := sha256.Sum256([]byte(body))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

var hashedURL = regexp.MustCompile(`^/static/[0-9a-f]{24}/`)

func TestFilesPath(t *testing.T) {
	ui.Files("/static/", staticFiles())
	ui.Files("/a/b/", staticFiles())
	for _, p := range []string{"/", "static/", "/static", "/a//b/", "/a/../b/", "/my files/", "/a%2Fb/", "/_templstack/x/", "/_templstack/", ""} {
		if msg := mustPanic(t, func() { ui.Files(p, staticFiles()) }); !strings.Contains(msg, `"`+p+`"`) {
			t.Errorf("%q: panic %q does not name the path", p, msg)
		}
	}
	if msg := mustPanic(t, func() { ui.Files("/static/", nil) }); !strings.Contains(msg, "nil") {
		t.Errorf("nil fsys: %q", msg)
	}
}

// The addresses: one hash for the set, so a relative import resolves to
// the other module's fingerprinted address; each segment escaped once.
func TestFilesAddresses(t *testing.T) {
	set := ui.Files("/static/", staticFiles())
	app := set.URL("app.js")
	if !hashedURL.MatchString(app) || !strings.HasSuffix(app, "/app.js") {
		t.Fatalf("URL(app.js) = %q", app)
	}
	hash := strings.TrimSuffix(strings.TrimPrefix(app, "/static/"), "/app.js")
	base, _ := url.Parse(app)
	util := base.ResolveReference(&url.URL{Path: "./util.js"}).String()
	logo := (&url.URL{Path: "/static/" + hash + "/app.css"}).ResolveReference(&url.URL{Path: "img/logo.png"}).String()
	for _, c := range []struct{ got, want string }{
		{util, set.URL("util.js")},
		{logo, set.URL("img/logo.png")},
		{set.URL("a b.js"), "/static/" + hash + "/a%20b.js"},
		{set.URL("é.css"), "/static/" + hash + "/%C3%A9.css"},
	} {
		if c.got != c.want {
			t.Errorf("address %q, want %q", c.got, c.want)
		}
		if rec := fileRequest(set, http.MethodGet, c.want); rec.Code != http.StatusOK {
			t.Errorf("%s: status %d", c.want, rec.Code)
		}
	}
}

// One spelling per name, the one a browser sends for a relative reference:
// sub-delimiters, : @ [ ] as they are, other bytes escaped in upper case.
func TestFilesSpelling(t *testing.T) {
	set := ui.Files("/static/", fstest.MapFS{
		"image (1).png": {Data: []byte("png")},
		"a!b'c*d.js":    {Data: []byte("js")},
		"x[1].js":       {Data: []byte("js")},
		"é.css":         {Data: []byte("css")},
	})
	css := set.URL("é.css")
	dir := css[:strings.LastIndex(css, "/")+1]
	for name, want := range map[string]string{
		"image (1).png": "image%20(1).png", "a!b'c*d.js": "a!b'c*d.js", "x[1].js": "x[1].js", "é.css": "%C3%A9.css",
	} {
		if got := set.URL(name); got != dir+want {
			t.Errorf("URL(%q) = %q, want %q", name, got, dir+want)
		}
		// What a browser sends for url("image (1).png") in a stylesheet of
		// the set, or for import "./x[1].js" in one of its modules.
		if rec := fileRequest(set, http.MethodGet, dir+want); rec.Code != http.StatusOK {
			t.Errorf("%s: %d", dir+want, rec.Code)
		}
	}
	for _, other := range []string{"image%20%281%29.png", "a%21b%27c%2Ad.js", "x%5B1%5D.js", "é.css", "%c3%a9.css"} {
		if rec := fileRequest(set, http.MethodGet, dir+other); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", dir+other, rec.Code)
		}
	}
	// Browsers differ on these, or take % for an escape: no such name.
	unclear := fstest.MapFS{}
	for _, name := range []string{"a%b.js", "a|b.js", "a^b.js", "a`b.js", "a{b}.js", "a\x01.js", "a\x7f.js"} {
		unclear[name] = &fstest.MapFile{Data: []byte("js")}
	}
	set = ui.Files("/static/", unclear)
	for name := range unclear {
		if msg := mustPanic(t, func() { set.URL(name) }); !strings.Contains(msg, "character") {
			t.Errorf("%q: panic %q", name, msg)
		}
	}
}

func TestFilesAnswers(t *testing.T) {
	files := staticFiles()
	set := ui.Files("/static/", files)
	hashed := set.URL("app.js")
	body := string(files["app.js"].Data)
	rec := fileRequest(set, http.MethodGet, hashed)
	h := rec.Header()
	if rec.Code != 200 || rec.Body.String() != body || h.Get("Cache-Control") != "public, max-age=31536000, immutable" ||
		h.Get("ETag") != sha(body) || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Errorf("hashed: %d %v %q", rec.Code, h, rec.Body.String())
	}
	rec = fileRequest(set, http.MethodGet, "/static/app.js")
	if rec.Code != 200 || rec.Body.String() != body || rec.Header().Get("Cache-Control") != "no-cache" || rec.Header().Get("ETag") != sha(body) {
		t.Errorf("plain: %d %v", rec.Code, rec.Header())
	}
	logoTag := sha(string(files["img/logo.png"].Data))
	for target, etag := range map[string]string{"/static/app.js": sha(body), hashed: sha(body), "/static/img/logo.png": logoTag, set.URL("img/logo.png"): logoTag} {
		rec := fileRequest(set, http.MethodGet, target, "If-None-Match", etag)
		if rec.Code != http.StatusNotModified || rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Body.Len() != 0 {
			t.Errorf("If-None-Match %s: %d %v", target, rec.Code, rec.Header())
		}
	}
	if rec := fileRequest(set, http.MethodHead, hashed); rec.Code != 200 || rec.Body.Len() != 0 || rec.Header().Get("ETag") != sha(body) {
		t.Errorf("HEAD: %d %v %q", rec.Code, rec.Header(), rec.Body.String())
	}
	for _, method := range []string{http.MethodPost, http.MethodOptions, http.MethodDelete} {
		rec = fileRequest(set, method, "/static/app.js")
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
			t.Errorf("%s: %d %v", method, rec.Code, rec.Header())
		}
	}
	png := set.URL("img/logo.png")
	rec = fileRequest(set, http.MethodGet, png)
	if rec.Code != 200 || rec.Header().Get("ETag") != sha(string(files["img/logo.png"].Data)) || rec.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" ||
		rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Last-Modified") != "" || rec.Header().Get("Vary") != "" {
		t.Errorf("binary: %d %v", rec.Code, rec.Header())
	}
	expectNotFound(t, set, hashed+"/", strings.Replace(hashed, "/app.js", "/.env", 1))
	expectNotFound(t, set, fileAttacks...)
}

// fileAttacks are requests every set answers with 404 in both modes, for
// the files of staticFiles.
var fileAttacks = []string{
	"/static/" + strings.Repeat("0", 24) + "/app.js", "/static/../go.mod", "/static/a%2Fb.js", "/static/img%2Flogo.png",
	"/static/a%5Cb.js", "/static/a%00.js", "/static/.env", "/static/.git/config", "/static//app.js", "/static/app.js/",
	"/static/img/", "/static/img", "/static/", "/static", "/other/app.js", "/static/missing.js", "/static/%61pp.js",
	"/static/%c3%a9.css", "/static/é.css", "/static/./app.js", "/static/APP.js",
}

// expectNotFound checks that each of targets answers 404 with no-store and
// nosniff.
func expectNotFound(t *testing.T, set http.Handler, targets ...string) {
	t.Helper()
	for _, target := range targets {
		rec := fileRequest(set, http.MethodGet, target)
		if h := rec.Header(); rec.Code != http.StatusNotFound || h.Get("Cache-Control") != "no-store" || h.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: %d %v, want 404 no-store nosniff", target, rec.Code, rec.Header())
		}
	}
}

// caseFS is a file system that, like those of Windows and macOS, finds a
// name in any letter case, and lists names as they were written.
type caseFS struct{ fstest.MapFS }

func (c caseFS) find(name string) string {
	for key := range c.MapFS {
		if strings.EqualFold(key, name) {
			return key
		}
	}
	return name
}

func (c caseFS) Open(name string) (fs.File, error)     { return c.MapFS.Open(c.find(name)) }
func (c caseFS) Stat(name string) (fs.FileInfo, error) { return c.MapFS.Stat(c.find(name)) }
func (c caseFS) ReadFile(name string) ([]byte, error)  { return c.MapFS.ReadFile(c.find(name)) }

// Development mode serves what production serves, and nothing else: a
// name in another letter case, a file below a link to a directory.
func TestFilesDevelopmentAsStrict(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"real/x.js": "x", "App.js": "app"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	linked := os.Symlink("real", filepath.Join(dir, "link")) == nil
	_, err := os.Stat(filepath.Join(dir, "app.js"))
	caseInsensitive := err == nil
	for _, dev := range []bool{false, true} {
		t.Cleanup(internalrender.SwitchDev(dev))
		expectNotFound(t, ui.Files("/static/", caseFS{staticFiles()}), "/static/APP.JS", "/static/Img/logo.png")
		set := ui.Files("/static/", os.DirFS(dir))
		if rec := fileRequest(set, http.MethodGet, "/static/real/x.js"); rec.Code != http.StatusOK {
			t.Errorf("development %v: real/x.js: %d", dev, rec.Code)
		}
		if linked {
			expectNotFound(t, set, "/static/link/x.js")
			mustPanic(t, func() { set.URL("link/x.js") })
		}
		if caseInsensitive {
			expectNotFound(t, set, "/static/app.js")
			mustPanic(t, func() { set.URL("app.js") })
		}
	}
}

func TestFilesContentTypes(t *testing.T) {
	set := ui.Files("/static/", staticFiles())
	for name, want := range map[string]string{
		"app.js": "text/javascript; charset=utf-8", "app.css": "text/css; charset=utf-8", "img/logo.png": "image/png",
		"page.html": "text/plain; charset=utf-8", "data.bin": "application/octet-stream", "UPPER.PNG": "image/png", "song.mp3": "audio/mpeg",
	} {
		if got := fileRequest(set, http.MethodGet, set.URL(name)).Header().Get("Content-Type"); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

// A query names no version: the plain address with ?v= stays no-cache, so
// a wrong or stale value never pins a file for a year; the hashed address
// keeps its answer with any query.
func TestFilesQueryNoVersion(t *testing.T) {
	set := ui.Files("/static/", staticFiles())
	for target, cache := range map[string]string{
		"/static/app.js?v=1": "no-cache",
		"/static/img/logo.png?v=" + strings.Repeat("a", 24): "no-cache",
		set.URL("app.js") + "?v=1":                          "public, max-age=31536000, immutable",
	} {
		if rec := fileRequest(set, http.MethodGet, target); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != cache {
			t.Errorf("%s: %d %q, want 200 %q", target, rec.Code, rec.Header().Get("Cache-Control"), cache)
		}
	}
}

// A set is an http.Handler: the application's own host rule goes around
// it, as around the mux that holds it (docs/files.md, "Hosts").
func TestFilesBehindHostRule(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/static/", ui.Files("/static/", staticFiles()))
	h := ui.HostsFunc(mux, func(host string) bool { return host == "console.lan:8081" })
	for host, code := range map[string]int{"console.lan:8081": http.StatusOK, "evil.example:8081": http.StatusForbidden, "": http.StatusForbidden} {
		req := httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != code {
			t.Errorf("host %q: %d, want %d", host, rec.Code, code)
		}
	}
}

// The types come from the framework's table, never from the host's
// database: an extension the host knows and the table does not stays
// application/octet-stream, so every machine answers alike.
func TestFilesContentTypesFixed(t *testing.T) {
	if err := mime.AddExtensionType(".zzhost", "text/x-zzhost"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"notes.md": "text/markdown; charset=utf-8", "rows.csv": "text/csv; charset=utf-8", "a.txt": "text/plain; charset=utf-8",
		"a.json": "application/json", "app.webmanifest": "application/manifest+json", "a.wasm": "application/wasm",
		"a.js.map": "application/json", "a.svg": "image/svg+xml", "a.avif": "image/avif", "a.webp": "image/webp",
		"a.woff2": "font/woff2", "favicon.ico": "image/x-icon", "a.xml": "application/xml", "a.pdf": "application/pdf",
		"LICENSE": "application/octet-stream", "a.zzhost": "application/octet-stream",
	}
	files := fstest.MapFS{}
	for name := range want {
		files[name] = &fstest.MapFile{Data: []byte("x")}
	}
	set := ui.Files("/static/", files)
	for name, contentType := range want {
		h := fileRequest(set, http.MethodGet, set.URL(name)).Header()
		if h.Get("Content-Type") != contentType || h.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: %q %q, want %q nosniff", name, h.Get("Content-Type"), h.Get("X-Content-Type-Options"), contentType)
		}
	}
}

// Every extension of the table answers with its type, nosniff and no
// document policy; a text type goes gzip-compressed, a binary one is never
// compressed and takes a range; the extension counts in any case.
func TestFilesExtraTypes(t *testing.T) {
	body := strings.Repeat("0123456789", 100)
	for _, row := range []struct {
		name, contentType string
		text              bool
	}{
		{"cal.ics", "text/calendar; charset=utf-8", true},
		{"conf.yaml", "application/yaml", true},
		{"song.flac", "audio/flac", false},
		{"song.m4a", "audio/mp4", false},
		{"conf.yml", "application/yaml", true},
		{"subs.vtt", "text/vtt; charset=utf-8", true},
		{"voice.opus", "audio/ogg", false},
		{"song.aac", "audio/aac", false},
		{"clip.mov", "video/quicktime", false},
		{"pack.zip", "application/zip", false},
		{"SONG.FLAC", "audio/flac", false},
		{"CAL.ICS", "text/calendar; charset=utf-8", true},
	} {
		set := ui.Files("/static/", fstest.MapFS{row.name: {Data: []byte(body)}})
		rec := fileRequest(set, http.MethodGet, set.URL(row.name), "Accept-Encoding", "gzip")
		h := rec.Header()
		if rec.Code != http.StatusOK || h.Get("Content-Type") != row.contentType || h.Get("X-Content-Type-Options") != "nosniff" || len(h.Values("Content-Security-Policy")) != 0 {
			t.Errorf("%s: %d %q nosniff %q policy %q, want %q, no policy", row.name, rec.Code, h.Get("Content-Type"), h.Get("X-Content-Type-Options"), h.Values("Content-Security-Policy"), row.contentType)
		}
		if gzipped := h.Get("Content-Encoding") == "gzip"; gzipped != row.text {
			t.Errorf("%s: gzip %v, want %v", row.name, gzipped, row.text)
		}
		if row.text {
			continue
		}
		rec = fileRequest(set, http.MethodGet, set.URL(row.name), "Range", "bytes=0-9", "Accept-Encoding", "gzip")
		if rec.Code != http.StatusPartialContent || rec.Body.String() != body[:10] || rec.Header().Get("Content-Range") != "bytes 0-9/1000" {
			t.Errorf("%s: range %d %q %q", row.name, rec.Code, rec.Body.String(), rec.Header().Get("Content-Range"))
		}
	}
}

// Text files go gzip-compressed, with the ETag of the bytes sent.
func TestFilesGzip(t *testing.T) {
	css := strings.Repeat("body { color: red; }\n", 200)
	set := ui.Files("/static/", fstest.MapFS{"big.css": {Data: []byte(css)}})
	plain := fileRequest(set, http.MethodGet, set.URL("big.css"))
	rec := fileRequest(set, http.MethodGet, set.URL("big.css"), "Accept-Encoding", "gzip")
	h := rec.Header()
	if h.Get("Content-Encoding") != "gzip" || h.Get("Vary") != "Accept-Encoding" || h.Get("ETag") == plain.Header().Get("ETag") || h.Get("ETag") != sha(rec.Body.String()) {
		t.Fatalf("gzip: %v", h)
	}
	r, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := io.ReadAll(r); string(got) != css {
		t.Error("the gzip body does not decode to the file")
	}
}

func TestFilesRange(t *testing.T) {
	set := ui.Files("/static/", staticFiles())
	rec := fileRequest(set, http.MethodGet, set.URL("song.mp3"), "Range", "bytes=0-9")
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "0123456789" || rec.Header().Get("Content-Range") != "bytes 0-9/20" {
		t.Errorf("range: %d %v %q", rec.Code, rec.Header(), rec.Body.String())
	}
}

func TestFilesHash(t *testing.T) {
	hashOf := func(files fstest.MapFS) string {
		return strings.TrimSuffix(ui.Files("/static/", files).URL("app.js"), "app.js")
	}
	base := hashOf(staticFiles())
	if hashOf(staticFiles()) != base {
		t.Error("two sets with equal content have different hashes")
	}
	content := staticFiles()
	content["song.mp3"] = &fstest.MapFile{Data: []byte("other")}
	renamed := staticFiles()
	renamed["song2.mp3"] = renamed["song.mp3"]
	delete(renamed, "song.mp3")
	dotted := staticFiles()
	dotted[".env"] = &fstest.MapFile{Data: []byte("SECRET=2")}
	if hashOf(content) == base || hashOf(renamed) == base {
		t.Error("a changed content or name keeps the hash")
	}
	if hashOf(dotted) != base {
		t.Error("a file the set does not serve changes the hash")
	}
}

func TestFilesURLRefuses(t *testing.T) {
	set := ui.Files("/static/", staticFiles())
	for _, name := range []string{"missing.js", "img", "img/", ".env", ".git/config", "/app.js", "", ".", "../app.js", "a//b.js", "a\\b.js", "a\x00.js", strings.Repeat("a", 24) + "/x.js"} {
		if msg := mustPanic(t, func() { set.URL(name) }); !strings.Contains(msg, `ui.Files("/static/").URL(`) {
			t.Errorf("%q: panic %q", name, msg)
		}
	}
}

// failingFS is a file system whose listing fails.
type failingFS struct{ fstest.MapFS }

func (failingFS) ReadDir(string) ([]fs.DirEntry, error) { return nil, errors.New("disk on fire") }

// A set whose hash pass fails answers 500 to every request, logs the error
// once, and URL panics with it.
func TestFilesBrokenSet(t *testing.T) {
	hexDir := staticFiles()
	hexDir[strings.Repeat("ab", 12)+"/x.js"] = &fstest.MapFile{Data: []byte("x")}
	for want, files := range map[string]fs.FS{"disk on fire": failingFS{staticFiles()}, strings.Repeat("ab", 12): hexDir} {
		set := ui.Files("/static/", files)
		log := captureLog(t)
		for range 2 {
			func() {
				defer func() {
					if v := recover(); v != nil {
						t.Errorf("%s: the request panicked: %v", want, v)
					}
				}()
				rec := fileRequest(set, http.MethodGet, "/static/app.js")
				if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), want) {
					t.Errorf("%s: %d %q", want, rec.Code, rec.Body.String())
				}
			}()
		}
		if got := log.String(); strings.Count(got, want) != 1 {
			t.Errorf("%s: log %q, want the error once", want, got)
		}
		if msg := mustPanic(t, func() { set.URL("app.js") }); !strings.Contains(msg, want) || !strings.Contains(msg, `ui.Files("/static/")`) {
			t.Errorf("%s: panic %q", want, msg)
		}
	}
}

// A page that asks for a missing file fails as a render failure: 500, the
// set's path and the name in the log.
func TestFilesURLInPage(t *testing.T) {
	set := ui.Files("/static/", staticFiles())
	log := captureLog(t)
	rec := serve(ui.Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(w, `<script src="`+set.URL("missing.js")+`"></script>`)
			return err
		})
	}))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "<script") || strings.Contains(rec.Body.String(), "missing.js") {
		t.Errorf("%d %q", rec.Code, rec.Body.String())
	}
	if got := log.String(); !strings.Contains(got, `/static/`) || !strings.Contains(got, "missing.js") {
		t.Errorf("log %q", got)
	}
}

func TestFilesDevelopment(t *testing.T) {
	t.Cleanup(internalrender.SwitchDev(true))
	files := staticFiles()
	set := ui.Files("/static/", files)
	if got := set.URL("app.js"); got != "/static/app.js" {
		t.Errorf("URL %q", got)
	}
	if got := set.URL("a b.js"); got != "/static/a%20b.js" {
		t.Errorf("URL %q", got)
	}
	mustPanic(t, func() { set.URL("missing.js") })
	mustPanic(t, func() { set.URL("img") })
	for _, name := range []string{"app.js", "img/logo.png"} {
		rec := fileRequest(set, http.MethodGet, "/static/"+name)
		if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-cache" || rec.Body.String() != string(files[name].Data) {
			t.Errorf("%s: %d %v", name, rec.Code, rec.Header())
		}
	}
	files["app.js"] = &fstest.MapFile{Data: []byte("edited")}
	if rec := fileRequest(set, http.MethodGet, "/static/app.js"); rec.Body.String() != "edited" {
		t.Errorf("after an edit: %q", rec.Body.String())
	}
	req := httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
	req.Host = "evil.example"
	rec := httptest.NewRecorder()
	set.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("other host: %d", rec.Code)
	}
	log := captureLog(t)
	fileRequest(set, http.MethodGet, "/assets/app.js")
	fileRequest(set, http.MethodGet, "/assets/util.js")
	if got := log.String(); strings.Count(got, "outside its path") != 1 || !strings.Contains(got, "/assets/app.js") {
		t.Errorf("log %q, want one line", got)
	}
	expectNotFound(t, set, fileAttacks...)
}

// Without development mode, a request outside the path logs nothing.
func TestFilesOutsideSilent(t *testing.T) {
	log := captureLog(t)
	if rec := fileRequest(ui.Files("/static/", staticFiles()), http.MethodGet, "/assets/app.js"); rec.Code != http.StatusNotFound || log.Len() != 0 {
		t.Errorf("%d, log %q", rec.Code, log.String())
	}
}

// The first use from many goroutines runs the hash pass once and gives
// every one the same address.
func TestFilesConcurrentFirstUse(t *testing.T) {
	set := ui.Files("/static/", staticFiles())
	var wg sync.WaitGroup
	urls := make([]string, 16)
	for i := range urls {
		wg.Go(func() {
			if i%2 == 0 {
				fileRequest(set, http.MethodGet, "/static/app.js")
			}
			urls[i] = set.URL("app.js")
		})
	}
	wg.Wait()
	for _, u := range urls {
		if u != urls[0] {
			t.Fatalf("addresses differ: %v", urls)
		}
	}
}

// countingFS wraps a MapFS: its files record the largest read, and when
// noSeek is set they do not seek.
type countingFS struct {
	fstest.MapFS
	noSeek  bool
	mu      sync.Mutex
	largest int
}

func (c *countingFS) Open(name string) (fs.File, error) {
	f, err := c.MapFS.Open(name)
	if err != nil {
		return nil, err
	}
	if _, dir := f.(fs.ReadDirFile); dir {
		return f, nil
	}
	if c.noSeek {
		return &countingFile{File: f, fs: c}, nil
	}
	return &seekingFile{countingFile{File: f, fs: c}}, nil
}

type countingFile struct {
	fs.File
	fs *countingFS
}

func (f *countingFile) Read(p []byte) (int, error) {
	f.fs.mu.Lock()
	f.fs.largest = max(f.fs.largest, len(p))
	f.fs.mu.Unlock()
	return f.File.Read(p)
}

type seekingFile struct{ countingFile }

func (f *seekingFile) Seek(offset int64, whence int) (int64, error) {
	return f.File.(io.Seeker).Seek(offset, whence)
}

// A text file above 4 MiB is streamed as a binary one is, without gzip, in
// both modes.
func TestFilesLargeTextStreamed(t *testing.T) {
	big := bytes.Repeat([]byte(`{"a": 1}`+"\n"), 5<<20/9)
	for _, dev := range []bool{false, true} {
		t.Cleanup(internalrender.SwitchDev(dev))
		files := &countingFS{MapFS: fstest.MapFS{"data.json": {Data: big}}}
		set := ui.Files("/static/", files)
		rec := fileRequest(set, http.MethodGet, set.URL("data.json"), "Accept-Encoding", "gzip")
		h := rec.Header()
		if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), big) || h.Get("Content-Encoding") != "" || h.Get("Content-Type") != "application/json" {
			t.Errorf("development %v: status %d, %d bytes, %v", dev, rec.Code, rec.Body.Len(), h)
		}
		if !dev && h.Get("ETag") != sha(string(big)) {
			t.Errorf("ETag %q", h.Get("ETag"))
		}
		if files.largest > 1<<20 {
			t.Errorf("development %v: a read of %d bytes: the file was read whole", dev, files.largest)
		}
	}
}

// A large binary file is streamed, by the hash pass and by the answer; a
// file that does not seek is read whole and still answers ranges.
func TestFilesLargeFileStreamed(t *testing.T) {
	big := bytes.Repeat([]byte("0123456789abcdef"), 1<<18) // 4 MiB
	files := &countingFS{MapFS: fstest.MapFS{"song.mp3": {Data: big}}}
	set := ui.Files("/static/", files)
	rec := fileRequest(set, http.MethodGet, set.URL("song.mp3"))
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), big) || rec.Header().Get("ETag") != sha(string(big)) {
		t.Fatalf("status %d, %d bytes, %v", rec.Code, rec.Body.Len(), rec.Header())
	}
	if files.largest > 1<<20 {
		t.Errorf("a read of %d bytes: the file was read whole", files.largest)
	}
}

// Files must seek: a set over a file system whose files do not fails, with
// an error that names the file; in development mode the request does.
func TestFilesMustSeek(t *testing.T) {
	noSeek := &countingFS{MapFS: fstest.MapFS{"song.mp3": {Data: []byte("0123456789")}}, noSeek: true}
	log := captureLog(t)
	set := ui.Files("/static/", noSeek)
	if rec := fileRequest(set, http.MethodGet, "/static/song.mp3"); rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d", rec.Code)
	}
	if msg := mustPanic(t, func() { set.URL("song.mp3") }); !strings.Contains(msg, "song.mp3") || !strings.Contains(msg, "seek") {
		t.Errorf("panic %q", msg)
	}
	t.Cleanup(internalrender.SwitchDev(true))
	if rec := fileRequest(ui.Files("/static/", noSeek), http.MethodGet, "/static/song.mp3"); rec.Code != http.StatusInternalServerError {
		t.Errorf("development: status %d", rec.Code)
	}
	if got := log.String(); strings.Count(got, "seek") != 2 {
		t.Errorf("log %q", got)
	}
}
