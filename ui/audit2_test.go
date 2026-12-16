package ui

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

// A visitor the shard's middleware refuses learns nothing from the digest:
// the request that carries the digest of the content now is answered as
// one that carries another, before any render, so the unchanged answer is
// no oracle of content the visitor may not see.
func TestUnchangedBehindRefusingChain(t *testing.T) {
	withChain(t, "uiDigestTest.list", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-User") == "" {
				http.Error(rw, "sign in", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(rw, r)
		})
	})
	withRows(t, "<li>secret</li>")
	signedIn := func(r *http.Request) { r.Header.Set("X-User", "ann") }
	digest := postShard("uiDigestTest.list", emptyShardBody, signedIn).Header().Get(digestHeader)
	if !digestForm.MatchString(digest) {
		t.Fatalf("digest %q", digest)
	}
	runs := digestRuns.Load()
	answer := func(sent string) string {
		rw := postShard("uiDigestTest.list", emptyShardBody, withDigest(sent))
		return fmt.Sprintf("%d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	same, other := answer(digest), answer("AAAAAAAAAAAAAAAAAAAAAA")
	if same != other || rwCode(same) != http.StatusUnauthorized {
		t.Errorf("the digest now: %s\nanother digest: %s", same, other)
	}
	if digestRuns.Load() != runs {
		t.Errorf("the shard rendered %d times for a refused visitor", digestRuns.Load()-runs)
	}
}

// rwCode returns the status an answer text of the test starts with.
func rwCode(answer string) int {
	var code int
	fmt.Sscanf(answer, "%d", &code)
	return code
}

// What docs/liveshards.md tells a middleware about the checks of a live
// connection: a chain runs once per listed name it guards, on a request
// with the shard's path and an empty body (ContentLength 0), which is how
// it tells a check from a shard request.
func TestLiveChecksSeenByAChain(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	chain := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			mu.Lock()
			seen = append(seen, fmt.Sprintf("%s %s %d", r.Method, r.URL.Path, r.ContentLength))
			mu.Unlock()
			next.ServeHTTP(rw, r)
		})
	}
	withChain(t, "uiLiveTest.guarded", chain)
	withChain(t, "uiLiveTest.panics", chain)
	server := liveServer(t)
	c := connect(t, server, liveBody("uiLiveTest.guarded", "uiLiveTest.panics"), nil)
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.guarded","uiLiveTest.panics"],[],30000,"ID"]` {
		t.Fatalf("open frame %s", line)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"POST " + shardPath + "uiLiveTest.guarded 0", "POST " + shardPath + "uiLiveTest.panics 0"}
	if fmt.Sprint(seen) != fmt.Sprint(want) {
		t.Errorf("the chain saw %q, want %q", seen, want)
	}
}
