package main

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Store is a fake object store in memory, in the shape of S3's multipart
// uploads: Initiate starts an upload of an object, Presign signs the URL
// of one part, the browser PUTs each part there (ServeHTTP, which answers
// its ETag), Complete joins the parts in order once given every ETag, and
// Abort drops them. It answers CORS for the page's origin and exposes ETag,
// as a real bucket must be configured to. It stands in for S3, R2, MinIO
// or GCS, which an application calls through their SDK instead.
type Store struct {
	base   string // the store's own URL: a presigned URL starts with it
	origin string // the page's origin, which CORS allows
	key    []byte // signs the URLs

	mu      sync.Mutex
	uploads map[string]*multipartUpload // by upload id
	objects map[string][]byte           // by key
}

// multipartUpload is an upload under way: its object's key and its parts.
type multipartUpload struct {
	key   string
	parts map[int][]byte
}

// maxPart bounds the body of a part's PUT.
const maxPart = 16 << 20

// NewStore returns a store served at base for pages of origin.
func NewStore(base, origin string) *Store {
	key := make([]byte, 32)
	rand.Read(key)
	return &Store{base: strings.TrimSuffix(base, "/"), origin: origin, key: key, uploads: map[string]*multipartUpload{}, objects: map[string][]byte{}}
}

// Initiate starts the upload of the object key and returns its upload id.
func (s *Store) Initiate(key string) string {
	id := rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.uploads[id] = &multipartUpload{key: key, parts: map[int][]byte{}}
	return id
}

// Presign returns the URL to PUT part n of the upload id to, for an hour.
func (s *Store) Presign(id string, n int) string {
	s.mu.Lock()
	up := s.uploads[id]
	s.mu.Unlock()
	if up == nil {
		return ""
	}
	q := url.Values{"uploadId": {id}, "partNumber": {strconv.Itoa(n)}, "expires": {strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10)}}
	q.Set("signature", s.sign(up.key, q))
	return s.base + "/" + up.key + "?" + q.Encode()
}

// sign returns the signature of a part's URL for the object key with the
// query q.
func (s *Store) sign(key string, q url.Values) string {
	mac := hmac.New(sha256.New, s.key)
	fmt.Fprintf(mac, "%s\n%s\n%s\n%s", key, q.Get("uploadId"), q.Get("partNumber"), q.Get("expires"))
	return hex.EncodeToString(mac.Sum(nil))
}

// Complete joins the parts of the upload id, whose ETags are tags in part
// order, into its object, and returns its size.
func (s *Store) Complete(id string, tags []string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	up := s.uploads[id]
	if up == nil {
		return 0, errors.New("no such upload")
	}
	if len(tags) != len(up.parts) {
		return 0, fmt.Errorf("%d ETags for %d parts", len(tags), len(up.parts))
	}
	var object []byte
	for i, tag := range tags {
		part, ok := up.parts[i+1]
		if !ok || tag != etag(part) {
			return 0, fmt.Errorf("part %d: the ETag does not match", i+1)
		}
		object = append(object, part...)
	}
	delete(s.uploads, id)
	s.objects[up.key] = object
	return int64(len(object)), nil
}

// Abort drops the upload id and its parts.
func (s *Store) Abort(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.uploads, id)
}

// Delete drops the object key.
func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
}

// Object returns the object key.
func (s *Store) Object(key string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	object, ok := s.objects[key]
	return object, ok
}

// Unfinished returns the count of uploads begun and neither completed nor
// aborted.
func (s *Store) Unfinished() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.uploads)
}

// etag returns the ETag of a part: its MD5, quoted, as S3 writes it.
func etag(part []byte) string {
	sum := md5.Sum(part)
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

// ServeHTTP answers the CORS preflight of a part's PUT and the PUT itself:
// 403 for a URL whose signature does not verify or has expired, 404 for an
// upload that is no longer under way.
func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") == s.origin {
		w.Header().Set("Access-Control-Allow-Origin", s.origin)
		w.Header().Set("Access-Control-Expose-Headers", "ETag")
	}
	w.Header().Add("Vary", "Origin")
	switch r.Method {
	case http.MethodOptions:
		w.Header().Set("Access-Control-Allow-Methods", "PUT")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Max-Age", "600")
		w.WriteHeader(http.StatusNoContent)
		return
	case http.MethodPut:
	default:
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	key := strings.TrimPrefix(r.URL.Path, "/")
	expires, _ := strconv.ParseInt(q.Get("expires"), 10, 64)
	if !hmac.Equal([]byte(q.Get("signature")), []byte(s.sign(key, q))) || time.Now().Unix() > expires {
		http.Error(w, "403 forbidden", http.StatusForbidden)
		return
	}
	n, _ := strconv.Atoi(q.Get("partNumber"))
	part, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPart))
	if err != nil {
		http.Error(w, "400 bad request", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	up := s.uploads[q.Get("uploadId")]
	if up != nil && up.key == key {
		up.parts[n] = part
	}
	s.mu.Unlock()
	if up == nil || up.key != key {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("ETag", etag(part))
}
