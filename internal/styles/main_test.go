package styles

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/internal/styles/fake"
)

// ensureEnv makes the test binary, run again, call ensureFile with the URL,
// path and sum in its value, separated by tabs, and exit.
const ensureEnv = "TEMPLSTACK_TEST_ENSURE"

func TestMain(m *testing.M) {
	fake.Main()
	if args := os.Getenv(ensureEnv); args != "" {
		f := strings.Split(args, "\t")
		if _, err := ensureFile(context.Background(), f[1], f[0], f[2], 1<<20, func() {}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	// No test reaches the network or the user cache: downloads go to a
	// closed port and the cache directory is an error, unless a test sets
	// its own; an installed compiler is never taken from the environment.
	for _, name := range []string{"TEMPLSTACK_TAILWIND", "TEMPLSTACK_TAILWIND_SHA256"} {
		os.Unsetenv(name)
	}
	TailwindRelease.BaseURL = closedURL
	DaisyuiRelease.BaseURL = closedURL
	CacheDir = func() (string, error) { return "", errors.New("tests use no user cache") }
	os.Exit(m.Run())
}

// closedURL is where downloads go unless a test serves them.
const closedURL = "http://127.0.0.1:1/"

func TestGuard(t *testing.T) {
	if _, err := CacheDir(); err == nil {
		t.Error("the tests may reach the user cache")
	}
	if TailwindRelease.BaseURL != closedURL || DaisyuiRelease.BaseURL != closedURL {
		t.Errorf("downloads go to %s and %s", TailwindRelease.BaseURL, DaisyuiRelease.BaseURL)
	}
	if os.Getenv("TEMPLSTACK_TAILWIND") != "" {
		t.Error("TEMPLSTACK_TAILWIND is set")
	}
}

func sumOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// server serves files by path and counts the requests.
type server struct {
	*httptest.Server
	requests atomic.Int32
}

func newServer(t *testing.T, files map[string][]byte, before func()) *server {
	t.Helper()
	s := &server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		if before != nil {
			before()
		}
		body, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(rw, r)
			return
		}
		rw.Write(body)
	}))
	t.Cleanup(s.Close)
	return s
}

// setRelease replaces a pinned release for one test.
func setRelease(t *testing.T, r *Release, v Release) {
	t.Helper()
	old := *r
	*r = v
	t.Cleanup(func() { *r = old })
}
