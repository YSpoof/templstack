package ui

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// immutableCache is the Cache-Control of a file whose URL names its content.
const immutableCache = "public, max-age=31536000, immutable"

// compress returns body gzip-compressed at the best level as an asset, or
// nil when that is not shorter than body.
func compress(body []byte) *asset {
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression) // a valid level never fails
	_, _ = w.Write(body)                                    // a bytes.Buffer never fails
	_ = w.Close()
	if buf.Len() >= len(body) {
		return nil
	}
	return &asset{body: buf.Bytes(), etag: etagOf(buf.Bytes())}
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
	http.ServeContent(rw, r, name, time.Time{}, bytes.NewReader(sent.body))
}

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
