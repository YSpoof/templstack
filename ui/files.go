package ui

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/render"
)

// FileSet is a set of an application's own public files, served below one
// path: see Files.
type FileSet struct {
	path string
	fsys fs.FS
	// table is the hash pass, run once at the first URL or request outside
	// development mode.
	table func() (fileTable, error)
	// outside logs, once, a request that reached the set outside its path;
	// broken, once, the error of a hash pass that failed.
	outside, broken sync.Once
}

// fileTable is what the hash pass found: the set's hash and its files.
type fileTable struct {
	hash  string
	files map[string]setFile
}

// setFile is one file of a set: its ETag, and, for a text type, the file
// held in memory.
type setFile struct {
	etag string
	held *asset
}

// Files returns the set of the public files of fsys (an application's
// JavaScript modules, stylesheets, images, fonts, audio), which the
// application mounts at path on its mux, beside the generated Handler():
//
//	mux.Handle("/static/", assets.Static) // Static = ui.Files("/static/", fsys)
//
// path has the form /x/ or /x/y/: canonical, without characters that need
// a percent-escape, outside AssetsPath. Files panics on another path.
//
// URL gives a file's address, PATH + HASH + "/" + name, where HASH, 24
// hexadecimal digits, names the content of the whole set: relative imports
// between the set's modules and url(...) in its stylesheets resolve inside
// the same directory, without rewriting a file. That address is cached for
// a year; the plain address PATH + name is revalidated on every use; an
// address with another HASH answers 404 (see ServeHTTP).
//
// The files are read once, at the first URL call or request: scripts,
// stylesheets and other text types up to 4 MiB are kept in memory, other
// files are streamed from fsys on every request, so fsys must not change
// while the program runs, and its files must seek (io.Seeker): those of
// embed.FS and os.DirFS do. In development mode (TEMPLSTACK_DEV=1) nothing
// is kept: URL gives the plain address and every request reads the file,
// found as production finds it, by the exact names of its directory's
// listing, not below a symbolic link to a directory.
//
// Files whose name has a segment that starts with a dot are not served. A
// hash pass that fails (a file it cannot read, a first-level entry named by
// 24 lowercase hexadecimal digits, the form of HASH) makes every URL call
// panic with its error and every request answer 500, the error logged
// once: call URL once at start, or the first request finds a broken set.
func Files(path string, fsys fs.FS) *FileSet {
	if fsys == nil {
		panic(fmt.Sprintf("ui.Files(%q): fsys is nil", path))
	}
	if !strings.HasPrefix(path, "/") || !strings.HasSuffix(path, "/") || path == "/" ||
		spelling(path) != path || canonicalPath(path) != path || underAssets(path) {
		panic(fmt.Sprintf("ui.Files(%q): the path must be of the form /x/ or /x/y/, canonical, without characters that need a percent-escape, outside %s", path, AssetsPath))
	}
	s := &FileSet{path: path, fsys: fsys}
	s.table = sync.OnceValues(s.load)
	return s
}

// URL returns the address of the file name, a slash-separated path inside
// the set: PATH + HASH + "/" + name, or PATH + name in development mode.
// Each byte of name is percent-escaped, in upper case, but ASCII letters,
// digits and -._~!$&'()*+,;=:@[], which is how browsers write a relative
// reference: url("image (1).png") in a stylesheet of the set reaches
// image%20(1).png, as URL writes it, and the set answers that spelling only.
// It panics when name is no regular file of the set or a name the set does
// not serve (a segment that starts with a dot; % \ ^ ` { | }, a control
// character): inside a page's render, the page then fails with 500 and the
// message is logged.
func (s *FileSet) URL(name string) string {
	if reason := badName(name); reason != "" {
		panic(fmt.Sprintf("ui.Files(%q).URL(%q): %s", s.path, name, reason))
	}
	if render.Dev {
		if _, ok := s.devFile(name); !ok {
			panic(fmt.Sprintf("ui.Files(%q).URL(%q): no such file in the set", s.path, name))
		}
		return s.path + spelling(name)
	}
	t, err := s.table()
	if err != nil {
		panic(err)
	}
	if _, ok := t.files[name]; !ok {
		panic(fmt.Sprintf("ui.Files(%q).URL(%q): no such file in the set", s.path, name))
	}
	return s.path + t.hash + "/" + spelling(name)
}

// ServeHTTP answers GET and HEAD of the set's files. The address URL gives
// answers 200 with Cache-Control: public, max-age=31536000, immutable; the
// plain address with no-cache, and 304 to a matching If-None-Match. Both
// carry an ETag and X-Content-Type-Options: nosniff. Another HASH, a name
// that is no file of the set, a path in another spelling than URL writes
// and a request outside the set's path answer 404 with Cache-Control:
// no-store; other methods 405, also no-store. An unsafe request from
// another site or origin gets the framework's one 403 before any of these
// (TrustOrigin).
//
// Content-Type comes from the extension, by a fixed table (.html is sent
// as text/plain), else application/octet-stream; the content is never
// sniffed. An SVG or XML file also gets Content-Security-Policy:
// script-src 'none', added beside a policy already on rw. Text types up to 4 MiB go gzip-compressed to a browser that
// accepts it; other files answer range requests. A set whose hash pass
// failed answers 500 to every request. In development mode every answer is
// revalidated, a hashed address answers 404, and a request for a host
// name other than a local one gets 403 (see TEMPLSTACK_DEV_HOSTS).
func (s *FileSet) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if refuseDevHost(rw, r) || refuseCrossSite(rw, r, crossOrigin, false, routeEndpoint, r.URL.Path) {
		return
	}
	name, inside := strings.CutPrefix(r.URL.Path, s.path)
	if !inside {
		if render.Dev {
			s.outside.Do(func() {
				slog.Warn(fmt.Sprintf("ui.Files(%q): a request for %q reached the set outside its path; mount the set at %q", s.path, r.URL.Path, s.path))
			})
		}
		notFound(rw, r)
		return
	}
	if !getOrHead(rw, r) {
		return
	}
	var t fileTable
	if !render.Dev {
		var err error
		if t, err = s.table(); err != nil {
			s.broken.Do(func() { slog.Error(err.Error() + "; every request to the set answers 500") })
			internalError(rw)
			return
		}
	}
	// One spelling per file: the one URL writes.
	if sentPath(r) != spelling(r.URL.Path) {
		notFound(rw, r)
		return
	}
	cache := "no-cache"
	if dir, inner, ok := strings.Cut(name, "/"); ok && isHash(dir) {
		if render.Dev || dir != t.hash {
			notFound(rw, r)
			return
		}
		name, cache = inner, immutableCache
	}
	file, ok := t.files[name]
	if render.Dev {
		file, ok = s.devFile(name)
	}
	if !ok {
		notFound(rw, r)
		return
	}
	kind := typeOf(name)
	rw.Header().Set("X-Content-Type-Options", "nosniff")
	if slices.Contains(documentTypes, kind.contentType) {
		rw.Header().Add("Content-Security-Policy", "script-src 'none'")
	}
	if file.held != nil {
		serveFile(rw, r, name, file.held, kind.contentType, cache)
		return
	}
	f, _, err := openFile(s.fsys, name)
	if err != nil {
		notFound(rw, r)
		return
	}
	defer f.Close()
	content, seeks := f.(io.ReadSeeker)
	if !seeks { // the hash pass checked it outside development mode
		slog.Error(fmt.Sprintf("ui.Files(%q): %v", s.path, errNoSeek(name)))
		internalError(rw)
		return
	}
	header := rw.Header()
	header.Set("Content-Type", kind.contentType)
	header.Set("Cache-Control", cache)
	if file.etag != "" {
		header.Set("ETag", file.etag)
	}
	http.ServeContent(rw, r, name, time.Time{}, content)
}

// devFile returns the file name of the set in development mode, and false
// when there is none: a text file read now, another one left to open.
func (s *FileSet) devFile(name string) (setFile, bool) {
	if badName(name) != "" || !inListing(s.fsys, name) {
		return setFile{}, false
	}
	f, info, err := openFile(s.fsys, name)
	if err != nil {
		return setFile{}, false
	}
	if !held(name, info) {
		return setFile{}, f.Close() == nil
	}
	defer f.Close()
	body, err := io.ReadAll(f)
	return setFile{held: newAsset(body)}, err == nil
}

// load is the hash pass: it reads every file of the set the set serves,
// held files kept in memory and other files streamed through SHA-256, and
// names the set by the first 12 bytes in hex of a SHA-256 over the name and
// ETag of each, in name order. It fails on a file it cannot read and on a
// first-level entry named like a hash.
func (s *FileSet) load() (fileTable, error) {
	files := map[string]setFile{}
	err := fs.WalkDir(s.fsys, ".", func(name string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case name == ".":
			return nil
		case isHash(name):
			return fmt.Errorf("%q has the form of the set's hash, 24 hexadecimal digits; rename it", name)
		case badName(name) != "" && d.IsDir():
			return fs.SkipDir
		case badName(name) != "" || d.IsDir():
			return nil
		}
		file, err := readFile(s.fsys, name)
		if errors.Is(err, fs.ErrNotExist) { // not a regular file
			return nil
		}
		if err == nil {
			files[name] = file
		}
		return err
	})
	if err != nil {
		return fileTable{}, fmt.Errorf("ui.Files(%q): %w", s.path, err)
	}
	return fileTable{hash: contentHash(files, func(f setFile) string { return f.etag }), files: files}, nil
}

// readFile reads the file name of fsys for the hash pass.
func readFile(fsys fs.FS, name string) (setFile, error) {
	f, info, err := openFile(fsys, name)
	if err != nil {
		return setFile{}, err
	}
	defer f.Close()
	if _, seeks := f.(io.ReadSeeker); !seeks {
		return setFile{}, errNoSeek(name)
	}
	if held(name, info) {
		body, err := io.ReadAll(f)
		held := newAsset(body)
		return setFile{etag: held.etag, held: held}, err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	return setFile{etag: quoteSum(h.Sum(nil))}, err
}

// errNoSeek is the error of a file name that does not seek.
func errNoSeek(name string) error {
	return fmt.Errorf("%s: the file does not seek (io.Seeker); files of embed.FS and os.DirFS do", name)
}

// internalError answers 500, which no cache keeps.
func internalError(rw http.ResponseWriter) {
	rw.Header().Set("Cache-Control", "no-store")
	http.Error(rw, "500 internal server error", http.StatusInternalServerError)
}

// openFile opens the file name of fsys; a directory or another file that
// is not regular is fs.ErrNotExist. It stats before it opens: opening a
// named pipe would block.
func openFile(fsys fs.FS, name string) (fs.File, fs.FileInfo, error) {
	info, err := fs.Stat(fsys, name)
	if err == nil && !info.Mode().IsRegular() {
		err = &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	if err != nil {
		return nil, nil, err
	}
	f, err := fsys.Open(name)
	return f, info, err
}

// maxHeld is the size of the largest file a set keeps in memory.
const maxHeld = 4 << 20

// held reports whether the file name, of info, is kept in memory and sent
// gzip-compressed: a text type, at most maxHeld bytes.
func held(name string, info fs.FileInfo) bool {
	return typeOf(name).text && info.Size() <= maxHeld
}

// inListing reports whether name is in fsys as the hash pass finds it: each
// segment an entry of its directory's listing, spelled exactly, and each
// directory on the way a directory, not a link to one. Another letter case
// on a case-insensitive file system, a Windows short name or trailing dot,
// and a file below a link to a directory reach nothing then.
func inListing(fsys fs.FS, name string) bool {
	dir := "."
	segments := strings.Split(name, "/")
	for i, segment := range segments {
		entries, err := fs.ReadDir(fsys, dir)
		j := slices.IndexFunc(entries, func(e fs.DirEntry) bool { return e.Name() == segment })
		if err != nil || j < 0 || i < len(segments)-1 && !entries[j].IsDir() {
			return false
		}
		dir = path.Join(dir, segment)
	}
	return true
}

// badName returns why name cannot name a file a set serves, or "".
func badName(name string) string {
	first, _, _ := strings.Cut(name, "/")
	switch {
	case !fs.ValidPath(name):
		return "not a slash-separated path inside the set, without empty, . or .. segments"
	case strings.HasPrefix(name, ".") || strings.Contains(name, "/."):
		return "a segment starts with a dot"
	case !utf8.ValidString(name) || strings.ContainsFunc(name, unclearRune):
		return "holds a character whose spelling in an address browsers do not agree on: % \\ ^ ` { | }, a control character or invalid UTF-8"
	case isHash(first):
		return "starts with 24 hexadecimal digits, the form of the set's hash"
	}
	return ""
}

// isHash reports whether s has the form of a set's hash: 24 lowercase
// hexadecimal digits.
func isHash(s string) bool {
	return len(s) == 24 && strings.Trim(s, "0123456789abcdef") == ""
}

// unclearRune reports whether a name holding r has no address browsers
// agree on: % starts an escape in a relative reference, browsers turn \
// into / and differ on ^ ` { | }, and control characters are no part of
// one.
func unclearRune(r rune) bool {
	return r < 0x20 || r == 0x7f || strings.ContainsRune("%\\^`{|}", r)
}

// spelling returns p with every byte percent-escaped, in upper case, but
// ASCII letters, digits, / and -._~!$&'()*+,;=:@[]: the one spelling of a
// set's addresses, which is how browsers write a relative reference to a
// file, so that URL, an import in a module and url(...) in a stylesheet
// name the same address.
func spelling(p string) string {
	const kept = "-._~!$&'()*+,;=:@[]/"
	var b strings.Builder
	for i := range len(p) {
		c := p[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte(kept, c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// sentPath returns r's path as the client spelled it: net/http keeps the
// spelling in RawPath when it is not the default escaping of Path.
func sentPath(r *http.Request) string {
	return cmp.Or(r.URL.RawPath, r.URL.EscapedPath())
}

// fileType is how a set sends files of one extension: their Content-Type,
// and whether they are text, kept in memory and sent gzip-compressed up to
// maxHeld bytes.
type fileType struct {
	contentType string
	text        bool
}

// fileTypes holds the types of the extensions a set knows, fixed rather
// than read from the host (mime.TypeByExtension). HTML goes as plain text,
// and SVG and XML, the documentTypes, with a policy that runs no script:
// a set is for files the application ships, never for uploads. WebAssembly
// is binary but compresses well.
var fileTypes = map[string]fileType{
	".js":          {"text/javascript; charset=utf-8", true},
	".mjs":         {"text/javascript; charset=utf-8", true},
	".css":         {"text/css; charset=utf-8", true},
	".json":        {"application/json", true},
	".map":         {"application/json", true},
	".webmanifest": {"application/manifest+json", true},
	".svg":         {"image/svg+xml", true},
	".txt":         {"text/plain; charset=utf-8", true},
	".md":          {"text/markdown; charset=utf-8", true},
	".csv":         {"text/csv; charset=utf-8", true},
	".html":        {"text/plain; charset=utf-8", true},
	".htm":         {"text/plain; charset=utf-8", true},
	".xml":         {"application/xml", true},
	".wasm":        {"application/wasm", true},
	".png":         {"image/png", false},
	".jpg":         {"image/jpeg", false},
	".jpeg":        {"image/jpeg", false},
	".gif":         {"image/gif", false},
	".webp":        {"image/webp", false},
	".avif":        {"image/avif", false},
	".ico":         {"image/x-icon", false},
	".woff":        {"font/woff", false},
	".woff2":       {"font/woff2", false},
	".ttf":         {"font/ttf", false},
	".otf":         {"font/otf", false},
	".mp3":         {"audio/mpeg", false},
	".ogg":         {"audio/ogg", false},
	".wav":         {"audio/wav", false},
	".mp4":         {"video/mp4", false},
	".webm":        {"video/webm", false},
	".pdf":         {"application/pdf", false},
	".ics":         {"text/calendar; charset=utf-8", true},
	".yaml":        {"application/yaml", true},
	".flac":        {"audio/flac", false},
	".m4a":         {"audio/mp4", false},
	".yml":         {"application/yaml", true},
	".vtt":         {"text/vtt; charset=utf-8", true},
	".opus":        {"audio/ogg", false},
	".aac":         {"audio/aac", false},
	".mov":         {"video/quicktime", false},
	".zip":         {"application/zip", false},
}

// documentTypes are the types of fileTypes a browser opens as a document
// that can run script with the site's origin, by a link, a navigation, an
// iframe, an object or an embed. Their answers carry
// Content-Security-Policy: script-src 'none': no script, event handler or
// javascript: address runs there, while images and CSS url(...) never run
// script and <use href> takes a sprite's elements, not its scripts. sandbox
// is left out: a browser that applies it to the document <use> loads may
// give that document an opaque origin and refuse the sprite.
var documentTypes = []string{"image/svg+xml", "application/xml"}

// typeOf returns the type of the file name by its extension, in any case.
func typeOf(name string) fileType {
	if t, ok := fileTypes[strings.ToLower(path.Ext(name))]; ok {
		return t
	}
	return fileType{"application/octet-stream", false}
}
