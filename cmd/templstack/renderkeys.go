package main

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/templgen"
)

// Render keys (docs/urlstate.md) as templstack generate tells of them: a
// note after each package that has any, and under each page with -explain.

// renderKeysNote is the note after a package with render keys: %[1]s is
// the package's directory, %[2]s how many keys, in %[3]s how many
// templates, %[4]s the verb.
const renderKeysNote = "%[1]s: note: %[2]s of URL state in %[3]s %[4]s: a link, a GET form or a history move that changes one renders the whole page again; templstack generate -explain lists each with the use that makes it one"

// noteRenderKeys prints renderKeysNote for the package generated in dir,
// when it has render keys. It is a note: the exit status stays. With
// c.notes (templstack dev) it prints only when the package's render keys,
// its sorted COMPONENT/KEY pairs, differ from those the last generation
// recorded there: a fact, not a request for a change, is not repeated.
func (c *command) noteRenderKeys(dir string) {
	var pairs []string
	templates := map[string]bool{}
	for component, list := range c.gen.RenderKeys() {
		for _, k := range list {
			if filepath.Dir(k.File) == dir {
				pairs = append(pairs, component+"/"+k.Key)
				templates[component] = true
			}
		}
	}
	slices.Sort(pairs)
	if c.notes != nil {
		set, seen := strings.Join(pairs, "\n"), c.notes[dir]
		c.notes[dir] = set
		if set == seen {
			return
		}
	}
	keys := len(pairs)
	if keys == 0 {
		return
	}
	n, in, are := fmt.Sprintf("%d keys", keys), fmt.Sprintf("%d templates", len(templates)), "are render keys"
	if keys == 1 {
		n, are = "1 key", "is a render key"
	}
	if len(templates) == 1 {
		in = "1 template"
	}
	fmt.Fprintf(c.stderr, renderKeysNote+"\n", c.rel(dir), n, in, are)
}

// renderKeys returns the render keys of component, with files relative to
// the working directory.
func (c *command) renderKeys(component string) []templgen.RenderKey {
	keys := c.gen.RenderKeys()[component]
	for i := range keys {
		keys[i].File, keys[i].UseFile = c.rel(keys[i].File), c.rel(keys[i].UseFile)
	}
	return keys
}

// printRenderKeys prints a line per key of keys, from renderKeys:
// render key "KEY" (at FILE:L:C): USE (at FILE:L:C): and what follows.
func printRenderKeys(w io.Writer, keys []templgen.RenderKey) {
	for _, k := range keys {
		fmt.Fprintf(w, "  render key %q (at %s:%d:%d): %s (at %s:%d:%d): a link, a GET form or a history move that changes it renders the page again\n",
			k.Key, k.File, k.Line, k.Col, k.Use, k.UseFile, k.UseLine, k.UseCol)
	}
}
