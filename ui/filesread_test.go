package ui_test

import (
	"bytes"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	internalrender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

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
