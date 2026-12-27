package templgen

import (
	"slices"
	"testing"
)

// TestAttachPaths: the generator finds the //templstack:attach directives
// of a Go file or a template where the route tree does (internal/routes
// attachDirective): line comments above the package clause, spelled as the
// tree reads a directive. A line of a block comment that starts with the
// word package is not the clause: a directive after it still attaches, and
// the tree that guards the attached package is still asked for its
// middleware (treesOf). A file that does not parse is read line by line.
func TestAttachPaths(t *testing.T) {
	for name, c := range map[string]struct {
		content string
		want    []string
	}{
		"above the clause":                    {"//templstack:attach a.example/x\npackage p\n", []string{"a.example/x"}},
		"two paths, two lines":                {"//templstack:attach a.example/x a.example/y\n\n//templstack:attach a.example/z\n\npackage p\n", []string{"a.example/x", "a.example/y", "a.example/z"}},
		"a space after colon":                 {"//templstack: attach a.example/x\npackage p\n", []string{"a.example/x"}},
		"a longer word":                       {"//templstack:attached a.example/x\npackage p\n", nil},
		"after a block comment":               {"/*\nThis\npackage is free software.\n*/\n\n//templstack:attach a.example/x\npackage p\n", []string{"a.example/x"}},
		"inside a block comment":              {"/*\n//templstack:attach a.example/x\n*/\npackage p\n", nil},
		"after the clause":                    {"package p\n\n//templstack:attach a.example/x\n", nil},
		"in a string":                         {"package p\n\nconst note = `\n//templstack:attach a.example/x\n`\n", nil},
		"a template":                          {"/*\npackage notes\n*/\n//templstack:attach a.example/x\npackage p\n\ntempl T() {\n\t<p>x</p>\n}\n", []string{"a.example/x"}},
		"a blank name, after a block comment": {"/*\npackage is free\n*/\n//templstack:attach a.example/x\npackage _\n", []string{"a.example/x"}},
		"no clause, after a block comment":    {"/*\npackage is free\n*/\n//templstack:attach a.example/x\nfunc (\n", []string{"a.example/x"}},
		"no clause":                           {"//templstack:attach a.example/x\nfunc (\n", []string{"a.example/x"}},
		"mid-edit":                            {"//templstack:attach a.example/x\npackage p\n\nfunc (\n", []string{"a.example/x"}},
		"none":                                {"package p\n", nil},
	} {
		paths, ok := attachPaths([]byte(c.content))
		if !slices.Equal(paths, c.want) || ok != (c.want != nil) {
			t.Errorf("%s: attachPaths = %q, %v; want %q", name, paths, ok, c.want)
		}
	}
}
