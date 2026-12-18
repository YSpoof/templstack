package routes_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Each page carries its server mark, on itself or above its package
// clause, with the words after the mark as its reason, and the place of its
// function's name, which templstack generate reports a page written in Go
// at and -mark writes the mark above.
func TestPagesServerMarks(t *testing.T) {
	out := generateOutput(t, "testdata/servermarks")
	var got []string
	for _, p := range out.Pages() {
		got = append(got, fmt.Sprintf("%s server=%v reason=%q %s:%d:%d", p.Pattern, p.Server, p.Reason, filepath.ToSlash(p.File), p.Line, p.Col))
	}
	const dir = "testdata/servermarks" // the file names as the tree was parsed
	want := []string{
		`/a/a server=true reason="reads the session" ` + dir + `/a/a.go:9:6`,
		`/b/b server=true reason="todo: goPage" ` + dir + `/b/b.go:6:6`,
		`/c/c server=true reason="" ` + dir + `/c/c.go:9:6`,
		`/{$} server=false reason="" ` + dir + `/app.go:10:6`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
