// Package testscale is the scale of the wall-clock limits of the repository's
// tests: TEMPLSTACK_TEST_SCALE, an integer factor from 1 to 1000, 1 when unset,
// multiplies them, so that a saturated machine can be given more time without
// editing constants (GO_TEST_TIMEOUT_SCALE does the same for the Go
// project's own tests).
//
// It is for a limit that bounds how long something outside a test may take: a
// browser, a child process, a build, a server's start, a page becoming ready.
// It only lengthens such a limit: a passing test waits no longer than before.
// A polling interval, and a sleep that a test needs for its own logic, are no
// limits and must not be scaled, nor is a wait that asserts that something
// does not happen.
package testscale

import (
	"os"
	"strconv"
	"sync"
	"time"
)

// Variable is the environment variable that holds the factor.
const Variable = "TEMPLSTACK_TEST_SCALE"

// largest is the largest factor: it keeps every limit of the tests, hours
// included, within a time.Duration.
const largest = 1000

// factor is read at the first use.
var factor = sync.OnceValue(func() time.Duration { return factorOf(os.Getenv(Variable)) })

// Limit returns the time limit d times the factor. It panics when the
// variable holds something else than a factor.
func Limit(d time.Duration) time.Duration { return d * factor() }

// factorOf is the factor text names. Anything else than nothing and an
// integer from 1 to largest panics: a typo must not silently mean 1.
func factorOf(text string) time.Duration {
	if text == "" {
		return 1
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < 1 || n > largest {
		panic(Variable + " must be an integer from 1 to " + strconv.Itoa(largest) + ", not " + strconv.Quote(text))
	}
	return time.Duration(n)
}
