package ui

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"weak"
)

// immutableCache is the Cache-Control of a file whose URL names its content.
const immutableCache = "public, max-age=31536000, immutable"

// compressor is what a compression works with, about 1 MB.
type compressor struct {
	gzip *gzip.Writer
	out  bytes.Buffer
	in   [32 << 10]byte
}

// compressing lets one compression run at a time in the whole program, with
// one compressor: a browser asks for every module at once right after a
// start, and a compressor for each would raise the program's resident memory
// far above what it needs later. The garbage collector takes the idle one.
var compressing struct {
	sync.Mutex
	idle weak.Pointer[compressor]
	// watch, set by a test only, is called with 1 before the work of a
	// compression and with -1 after it.
	watch func(delta int32)
}

// compress returns content gzip-compressed at the best level as an asset,
// or nil when that is not shorter than content. It waits for its turn.
func compress(content io.Reader) *asset {
	compressing.Lock()
	defer compressing.Unlock()
	c := compressing.idle.Value()
	if c == nil {
		c = &compressor{}
		c.gzip, _ = gzip.NewWriterLevel(&c.out, gzip.BestCompression) // a valid level never fails
		compressing.idle = weak.Make(c)
	}
	watch := compressing.watch
	if watch != nil {
		watch(1)
	}
	c.out.Reset()
	c.gzip.Reset(&c.out)
	size, _ := io.CopyBuffer(c.gzip, content, c.in[:]) // neither fails: both are in memory
	_ = c.gzip.Close()                                 // compresses all of a short content
	if watch != nil {
		watch(-1)
	}
	if int64(c.out.Len()) >= size {
		return nil
	}
	body := make([]byte, c.out.Len()) // no longer than the content needs
	copy(body, c.out.Bytes())
	return &asset{body: body, etag: etagOf(body)}
}

// acceptsGzip reports whether the Accept-Encoding values accept gzip: a
// gzip entry, or else a * entry, with a weight other than 0. Names and
// parameters are read in any case, with white space around them.
func acceptsGzip(values []string) bool {
	gzipWeight, anyWeight := -1.0, -1.0
	for _, value := range values {
		for entry := range strings.SplitSeq(value, ",") {
			name, params, _ := strings.Cut(entry, ";")
			weight := 1.0
			for param := range strings.SplitSeq(params, ";") {
				key, v, _ := strings.Cut(param, "=")
				if strings.EqualFold(strings.TrimSpace(key), "q") {
					var err error
					if weight, err = strconv.ParseFloat(strings.TrimSpace(v), 64); err != nil {
						weight = 0 // a malformed weight accepts nothing
					}
				}
			}
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "gzip":
				gzipWeight = weight
			case "*":
				anyWeight = weight
			}
		}
	}
	if gzipWeight >= 0 {
		return gzipWeight > 0
	}
	return anyWeight > 0
}

// serveFile answers r with file, a framework file named name: gzip-compressed
// when r accepts gzip, asks for at most one range and that is shorter, as is
// otherwise. The ETag is that of the bytes sent, so If-None-Match matches
// only the representation being sent; http.ServeContent answers it with 304,
// HEAD without a body and a range with the bytes sent. An answer whose
// cacheControl holds no-store, which no cache keeps, carries no ETag and is
// sent whole whatever If-None-Match asks.
func serveFile(rw http.ResponseWriter, r *http.Request, name string, file *asset, contentType, cacheControl string) {
	header := rw.Header()
	header.Set("Content-Type", contentType)
	header.Set("Cache-Control", cacheControl)
	header.Add("Vary", "Accept-Encoding")
	sent := file
	// Several ranges get a multipart/byteranges body, which ServeContent
	// writes as it is: the file as it is, then.
	if acceptsGzip(r.Header.Values("Accept-Encoding")) && !strings.Contains(r.Header.Get("Range"), ",") {
		if gz := file.gzipped(); gz != nil {
			sent, rw = gz, gzipWriter{rw}
		}
	}
	if strings.Contains(strings.ToLower(cacheControl), "no-store") {
		r = r.Clone(r.Context())
		r.Header.Del("If-None-Match")
	} else {
		header.Set("ETag", sent.etag)
	}
	serveContent(rw, r, name, sent.open())
}

// serveContent is http.ServeContent without a time: every file of the
// framework or of a set is answered through it, and what it refuses, a
// precondition or a range, is never stored (fileWriter).
func serveContent(rw http.ResponseWriter, r *http.Request, name string, content io.ReadSeeker) {
	http.ServeContent(fileWriter{rw, r}, r, name, time.Time{}, content)
}

// fileWriter marks a failure http.ServeContent answers r with as its header
// is written (markFailure): only the status tells one from the file.
type fileWriter struct {
	http.ResponseWriter
	r *http.Request
}

func (w fileWriter) WriteHeader(status int) {
	if status >= 400 {
		markFailure(w.ResponseWriter, w.r)
	}
	w.ResponseWriter.WriteHeader(status)
}

// ReadFrom hands a streamed file to the writer underneath, which may send
// it without a copy.
func (w fileWriter) ReadFrom(src io.Reader) (int64, error) { return io.Copy(w.ResponseWriter, src) }

func (w fileWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// gzipWriter adds Content-Encoding: gzip to a 200 or 206 answer as its
// header is written: http.ServeContent sends no Content-Length when it sees
// a Content-Encoding before.
type gzipWriter struct{ http.ResponseWriter }

func (w gzipWriter) WriteHeader(code int) {
	if code == http.StatusOK || code == http.StatusPartialContent {
		w.Header().Set("Content-Encoding", "gzip")
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w gzipWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
