//go:build !race

// The race detector's own memory hides what the assets hold.

package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
)

// unread is an answer nobody reads.
type unread struct{ header http.Header }

func (w unread) Header() http.Header         { return w.header }
func (w unread) Write(b []byte) (int, error) { return len(b), nil }
func (w unread) WriteHeader(int)             {}

// liveHeap returns the bytes of the heap in use after a collection.
func liveHeap() int64 {
	runtime.GC()
	runtime.GC() // what the first one's cleanup and the pools let go
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return int64(stats.HeapAlloc)
}

// heapChild is set in the process that measures the heap.
const heapChild = "TEMPLSTACK_TEST_HEAP_CHILD"

// Once every module was sent, as it is and gzip-compressed, and the
// start-up graph read, only the compressed copies stay on the heap: the
// modules themselves are in the program's data already. A process of its own
// measures it, where no other test allocates or frees meanwhile, and every
// round has to hold.
func TestAssetsKeepNoCopyOfTheModules(t *testing.T) {
	if os.Getenv(heapChild) == "" {
		child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestAssetsKeepNoCopyOfTheModules$", "-test.v")
		child.Env = append(os.Environ(), heapChild+"=1")
		out, err := child.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "round 3:") {
			t.Fatalf("%v\n%s", err, out)
		}
		t.Logf("%s", out)
		return
	}
	programDigest()         // hashed in the background from the start
	const small = 128 << 10 // the assets, their names and ETags, and noise
	load := func() (files map[string]*asset, preloaded []string, plain, compressed int64) {
		files = newModules()
		for name, file := range files {
			for _, accept := range []string{"", "gzip"} {
				r := httptest.NewRequest(http.MethodGet, AssetsPath+name, nil)
				r.Header.Set("Accept-Encoding", accept)
				serveFile(unread{http.Header{}}, r, name, file, "text/javascript; charset=utf-8", "no-cache")
			}
			plain += int64(len(file.text()))
			if gz := file.gzipped(); gz != nil {
				compressed += int64(len(gz.body))
			}
		}
		return files, startupModules(files), plain, compressed
	}
	load() // what is made once, for any set
	for round := 1; round <= 3; round++ {
		before := liveHeap()
		files, preloaded, plain, compressed := load()
		held := liveHeap() - before
		runtime.KeepAlive(files)
		runtime.KeepAlive(preloaded)
		t.Logf("round %d: held %d, modules %d, compressed %d", round, held, plain, compressed)
		if plain < 4*small {
			t.Fatalf("the modules are %d bytes: too few to tell a copy from noise", plain)
		}
		// Less than the compressed copies would be memory freed elsewhere,
		// which could hide a copy.
		if held < compressed || held > compressed+small {
			t.Errorf("round %d: %d bytes stay on the heap, want the %d compressed and at most %d more", round, held, compressed, small)
		}
	}
}

// The compressions share one writer: a fresh one for each module would
// allocate far more than all of them hold.
func TestCompressionsShareAWriter(t *testing.T) {
	files := newModules()
	defer debug.SetGCPercent(debug.SetGCPercent(-1)) // an idle writer goes with a collection
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for _, file := range files {
		file.gzipped()
	}
	runtime.ReadMemStats(&after)
	if grown := after.TotalAlloc - before.TotalAlloc; grown > 8<<20 {
		t.Errorf("%d modules compressed with %d bytes allocated, want at most %d", len(files), grown, 8<<20)
	}
}
