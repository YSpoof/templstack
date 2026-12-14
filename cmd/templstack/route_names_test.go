package main

import (
	"strings"
	"testing"
)

// TestIgnoredTemplateNames: a template whose name starts with . or _ is
// refused in a route tree, with or without a page: the Go tool ignores the
// file generated from it, so the build would miss what it declares.
func TestIgnoredTemplateNames(t *testing.T) {
	for name, content := range map[string]string{
		".json.templ":  "package site\n\n//templstack:page\ntempl JSON() {\n\t<p>json</p>\n}\n",
		"_draft.templ": "package site\n\ntempl Draft() {\n\t<p>draft</p>\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := copyOf(t, "testdata/routetree")
			writeFiles(t, dir, map[string]string{name: content})
			status, stderr := runIn(t, dir, "generate")
			want := name + ":1:1: a template whose name starts with . or _ is ignored by the Go tool, and so is the Go generated from it: rename it\n"
			if status != 1 || !strings.Contains(stderr, want) {
				t.Errorf("status %d, standard error:\n%s\nwant it to hold:\n%s", status, stderr, want)
			}
		})
	}
}
