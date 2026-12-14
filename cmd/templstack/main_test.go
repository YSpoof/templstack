package main

import (
	"errors"
	"os"
	"testing"

	"github.com/yspoof/templstack/internal/styles"
	"github.com/yspoof/templstack/internal/styles/fake"
)

// TestMain makes the test binary the fake Tailwind compiler when a test
// starts it as one, and keeps every test away from the network and the
// user cache: downloads go to a closed port unless a test sets a release,
// and the cache directory is an error unless a test sets one.
func TestMain(m *testing.M) {
	fake.Main()
	for _, name := range []string{"TEMPLSTACK_TAILWIND", "TEMPLSTACK_TAILWIND_SHA256"} {
		os.Unsetenv(name)
	}
	styles.TailwindRelease.BaseURL = "http://127.0.0.1:1/"
	styles.DaisyuiRelease.BaseURL = "http://127.0.0.1:1/"
	styles.CacheDir = func() (string, error) { return "", errors.New("tests use no user cache") }
	os.Exit(m.Run())
}
