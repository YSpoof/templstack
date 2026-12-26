package ui

import (
	"bytes"
	"compress/gzip"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// watchCompressions has watch called around the work of every compression
// until the test ends.
func watchCompressions(t *testing.T, watch func(delta int32)) {
	set := func(watch func(delta int32)) {
		compressing.Lock()
		defer compressing.Unlock()
		compressing.watch = watch
	}
	set(watch)
	t.Cleanup(func() { set(nil) })
}

// A browser asks for every module at once right after a start: each is
// compressed once, one at a time, and answered as a serial run answers it.
func TestCompressionsRunOneAtATime(t *testing.T) {
	serial, watched := newModules(), newModules()
	for name := range watched {
		if serial[name].gzipped() == nil { // sent as it is
			delete(watched, name)
		}
	}
	if len(watched) < 100 {
		t.Fatalf("%d modules with a compressed copy, want what a browser asks for at once", len(watched))
	}
	runtimeDir() // of the modules themselves
	before := embeddedModules
	embeddedModules = func() map[string]*asset { return watched }
	t.Cleanup(func() { embeddedModules = before })
	// The whole work of a compression counts, drawn out at its end, so two
	// at a time are seen even when only the last step of one overlaps.
	var running, most, compressed atomic.Int32
	watchCompressions(t, func(delta int32) {
		if delta < 0 {
			time.Sleep(time.Millisecond)
			running.Add(delta)
			return
		}
		compressed.Add(1)
		now := running.Add(delta)
		for seen := most.Load(); now > seen && !most.CompareAndSwap(seen, now); seen = most.Load() {
		}
	})

	h, start := Assets(), make(chan struct{})
	var answers sync.Map
	var wg sync.WaitGroup
	for name := range watched {
		for range 2 { // two requests for one module share its compression
			wg.Go(func() {
				r := httptest.NewRequest(http.MethodGet, AssetsPath+name, nil)
				r.Header.Set("Accept-Encoding", "gzip")
				rec := httptest.NewRecorder()
				<-start
				h.ServeHTTP(rec, r)
				if other, twice := answers.LoadOrStore(name, rec); twice && !bytes.Equal(other.(*httptest.ResponseRecorder).Body.Bytes(), rec.Body.Bytes()) {
					t.Errorf("%s: two answers differ", name)
				}
			})
		}
	}
	close(start)
	wg.Wait()

	if most.Load() != 1 {
		t.Errorf("%d compressions ran at a time, want 1", most.Load())
	}
	if int(compressed.Load()) != len(watched) {
		t.Errorf("%d compressions of %d modules", compressed.Load(), len(watched))
	}
	for name := range watched {
		answer, _ := answers.Load(name)
		rec := answer.(*httptest.ResponseRecorder)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "gzip" || rec.Header().Get("ETag") != serial[name].gzipped().etag {
			t.Errorf("%s: %d %v, want ETag %s", name, rec.Code, rec.Header(), serial[name].gzipped().etag)
			continue
		}
		if string(gunzip(t, rec.Body.Bytes())) != serial[name].text() {
			t.Errorf("%s: the answer does not decompress to the module", name)
		}
	}
}

// freshGzip is body compressed by a writer of its own.
func freshGzip(t *testing.T, body []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	w, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// The reused writer writes what a fresh one does, whatever it compressed
// before, and nothing beyond the bytes is kept.
func TestCompressedAsAFreshWriterDoes(t *testing.T) {
	random := rand.NewChaCha8([32]byte{27})
	noise := make([]byte, 100<<10)
	_, _ = random.Read(noise) // never fails
	check := func(name string, file *asset) {
		t.Helper()
		body := []byte(file.text())
		want, got := freshGzip(t, body), file.gzipped()
		switch {
		case len(want) >= len(body):
			if got != nil {
				t.Errorf("%s: a compressed copy that is not shorter", name)
			}
		case got == nil || !bytes.Equal(got.body, want):
			t.Errorf("%s: not the bytes a fresh writer writes", name)
		case got.etag != etagOf(want):
			t.Errorf("%s: ETag %s, want %s", name, got.etag, etagOf(want))
		case cap(got.body) != len(got.body):
			t.Errorf("%s: %d bytes kept for %d", name, cap(got.body), len(got.body))
		}
	}
	for name, file := range newModules() {
		check(name, file)
	}
	check("empty", newAsset(nil))
	check("one byte", newAsset([]byte("a")))
	check("noise", newAsset(noise))
	var long strings.Builder
	for i := 0; long.Len() < 1<<20; i++ {
		long.WriteString(codeWords[i%len(codeWords)])
		long.Write(noise[i%1000 : i%1000+40])
	}
	check("long", newAsset([]byte(long.String())))
	check("short after long", newAsset([]byte(strings.Repeat("short ", 50))))
}

var codeWords = []string{"export function ", "const value = ", "return signal.get();\n", "// a comment\n"}
