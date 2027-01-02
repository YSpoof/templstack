package main

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/yspoof/templstack/internal/templgen"
)

// A fill makes each root once, whether the list names it twice or an
// earlier fill made it, and gives each what a run alone gives.
func TestRunCacheFill(t *testing.T) {
	roots := []string{"cmd/templstack/testdata/renderkeys", "cmd/templstack/testdata/routetree", "cmd/templstack/testdata/setcallers"}
	var mu sync.Mutex
	made := map[string]int{}
	run := func(root string) rootRun {
		mu.Lock()
		made[root]++
		mu.Unlock()
		return runOver(templgen.NewRun(), root)
	}
	var cache runCache
	cache.fill(append(roots[:2:2], roots...), run)
	cache.fill(roots, run)
	files := 0
	for _, root := range roots {
		if made[root] != 1 {
			t.Errorf("%s: %d runs, want 1", root, made[root])
		}
		c, _, results, failure := inMemory(root)
		want := rootRun{results: results, failure: failure}
		if c != nil {
			want.violations, want.renderKeys = violationLines(c), c.gen.RenderKeys()
		}
		got := cache.runs[root]
		sameResults(t, root, got.results, want.results)
		got.results, want.results = nil, nil // compared, and too long to print
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the fill gives\n%+v\na run alone\n%+v", root, got, want)
		}
		files += len(results)
	}
	if files == 0 {
		t.Error("no root was generated")
	}
}

// A run that panics is its root's failure, with the root's name, and the
// other roots are made.
func TestRunCachePanic(t *testing.T) {
	var cache runCache
	cache.fill([]string{"a", "b", "c", "d"}, func(root string) rootRun {
		if root == "b" {
			panic("broken")
		}
		return rootRun{failure: "made " + root}
	})
	for _, root := range []string{"a", "c", "d"} {
		if got := cache.runs[root]; got.panicked || got.failure != "made "+root {
			t.Errorf("%s: %+v", root, got)
		}
	}
	if got := cache.runs["b"]; !got.panicked || !strings.HasPrefix(got.failure, "b: panic: broken\n") {
		t.Errorf("b: %+v", got)
	}
}

// errorsOf is a test whose errors are kept and do not fail it.
type errorsOf struct {
	testing.TB
	errors []string
}

func (e *errorsOf) Error(args ...any) { e.errors = append(e.errors, fmt.Sprint(args...)) }

// A run that panicked fails the test that asks for it, once, also when an
// earlier test's fill made it; a run that failed is the caller's to judge.
func TestRunCachePanicFailsTest(t *testing.T) {
	var cache runCache
	for range 2 {
		asks := &errorsOf{TB: t}
		runs := cache.of(asks, []string{"a", "b"}, func(root string) rootRun {
			if root == "b" {
				panic("broken")
			}
			return rootRun{failure: "made " + root}
		})
		if len(asks.errors) != 1 || !strings.HasPrefix(asks.errors[0], "b: panic: broken\n") {
			t.Errorf("the test's errors: %q, want the panic of b", asks.errors)
		}
		if len(runs) != 2 || runs[0].failure != "made a" || !runs[1].panicked {
			t.Errorf("the runs: %+v", runs)
		}
	}
}

// A fill makes two runs at once: each run here ends only when the other has
// started. With one at a time, every goroutine of the bubble would wait,
// which synctest reports at once.
func TestRunCacheTwoAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var started sync.WaitGroup
		started.Add(2)
		var cache runCache
		cache.fill([]string{"a", "b"}, func(string) rootRun {
			started.Done()
			started.Wait()
			return rootRun{}
		})
		if len(cache.runs) != 2 {
			t.Errorf("%d runs, want 2", len(cache.runs))
		}
	})
}
