package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/yspoof/templstack/internal/styles"
	"github.com/yspoof/templstack/internal/styles/fake"
)

// commandEnv, set to anything, makes the test binary the command itself.
const commandEnv = "TEMPLSTACK_TEST_COMMAND"

// TestMain makes the test binary the command when a test starts it as one,
// before it changes anything: main sees the arguments and the environment it
// was started with, the real releases and the real user cache, as a built
// command does. The variable is removed first, so what the command starts
// does not inherit it.
//
// TestMain also makes the test binary the fake Tailwind compiler when a test
// starts it as one, and keeps every test away from the network and the
// user cache: downloads go to a closed port unless a test sets a release,
// and the cache directory is an error unless a test sets one. Git does not
// look for a repository above the copies under tmpRoot, which the checkout's
// own .gitignore ignores: only a copy a test made a repository of is one.
func TestMain(m *testing.M) {
	if os.Getenv(commandEnv) != "" {
		os.Unsetenv(commandEnv)
		main()
		os.Exit(0) // main exits itself; no test may run in the command
	}
	fake.Main()
	for _, name := range []string{"TEMPLSTACK_TAILWIND", "TEMPLSTACK_TAILWIND_SHA256"} {
		os.Unsetenv(name)
	}
	styles.TailwindRelease.BaseURL = "http://127.0.0.1:1/"
	styles.DaisyuiRelease.BaseURL = "http://127.0.0.1:1/"
	styles.CacheDir = func() (string, error) { return "", errors.New("tests use no user cache") }
	ceiling, err := filepath.Abs(tmpRoot)
	if err != nil {
		panic(err)
	}
	os.Setenv("GIT_CEILING_DIRECTORIES", ceiling)
	os.Exit(m.Run())
}
