package templgen_test

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/templgen"
)

// A Set that runs while a component renders, on a parameter another package
// may give URL state, warns where it is written: exported components and Go
// functions that return one, directly or through what they call. A handler,
// a component only the package calls, and a package main do not.
func TestRenderSetWarnings(t *testing.T) {
	warn := func(at, name, of string, number bool, tail string) string {
		return at + ": " + name + " runs while the template renders, on a parameter of " + of +
			", which other packages may call: a caller that gives URL state, stored state, a leader signal or an argument of a shard fails the render (a panic); " +
			render.SetLocal(number) + ", " + render.SetRedirect + ", or unexport the component if only this package uses it" +
			"; not said when other packages generated in the same run call it and each of their calls is checked" + tail
	}
	for dir, want := range map[string][]string{
		"testdata/renderset": {
			warn("gopager.go:11:2", "p.Set", "GoPager", true, ""),
			warn("pager.templ:12:3", "p.Set", "Pager", true, ""),
			warn("pager.templ:20:5", "closeIt(open)", "Outer", false, " (it sets open at gopager.go:15:38)"),
			warn("pager.templ:24:5", "open.Set", "Outer", false, ""),
		},
		"testdata/renderset/app": nil,
	} {
		_, warns, err := generator.Package(dir)
		if err != nil {
			t.Fatal(err)
		}
		abs, _ := filepath.Abs(dir)
		var got []string
		for _, w := range warns {
			w.File, _ = filepath.Rel(abs, w.File)
			got = append(got, w.Error())
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n%q\nwant\n%q", dir, got, want)
		}
	}
}

// Functions that call one another many times over are each read once: a chain
// of 24 that each call the next twice, and a pair that call each other, end
// within the limit, and what they set is refused with the same words on every
// run (testdata/errors/urlstatesetdeep/errors, TestErrors). The limit only
// tells that from reading a function at each call of it, and measures no
// speed: a generate took about a tenth of a second on a loaded machine, and
// over seven minutes without the memory of what was read, the chain having 16
// million paths.
func TestRenderSetReadsAFunctionOnce(t *testing.T) {
	const dir = "testdata/errors/urlstatesetdeep"
	g := templgen.New()
	if _, _, err := g.Package("testdata/renderset"); err != nil { // loads what the packages import
		t.Fatal(err)
	}
	start, done := time.Now(), make(chan string, 1)
	generate := func() string {
		_, _, err := g.Package(dir)
		if err == nil {
			return "no error"
		}
		return err.Error()
	}
	go func() { done <- generate() }()
	limit := 30 * time.Second
	if deadline, ok := t.Deadline(); ok {
		limit = min(limit, time.Until(deadline)/2)
	}
	var first string
	select {
	case first = <-done:
		t.Logf("generated in %v", time.Since(start))
	case <-time.After(limit):
		t.Fatalf("still generating after %v", limit)
	}
	for range 20 {
		if again := generate(); again != first {
			t.Fatalf("another run says\n%s\nnot\n%s", again, first)
		}
	}
}
