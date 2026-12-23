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
const renderKeysNote = "%[1]s: note: %[2]s of URL state in %[3]s %[4]s: a link, a GET form, a history move or a write that changes one renders the whole page again; templstack generate -explain lists each with the use that makes it one"

// layoutsToo follows the cost of a write of a key that a layout's frame
// counts.
const layoutsToo = "; with its layouts, by the server, every State starting again, when the change alters what a layout renders from the key other than through a text, an attribute or an input that follows it"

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

// renderKeys returns the render keys of component with their writes, with
// files relative to the working directory.
func (c *command) renderKeys(component string) []templgen.RenderKey {
	keys := c.gen.RenderKeys()[component]
	for i := range keys {
		keys[i].File, keys[i].UseFile = c.rel(keys[i].File), c.rel(keys[i].UseFile)
		for j := range keys[i].Writes {
			keys[i].Writes[j].File = c.rel(keys[i].Writes[j].File)
		}
	}
	return keys
}

// printRenderKeys prints a line per key of keys, from renderKeys:
// render key "KEY" (at FILE:L:C): USE (at FILE:L:C): and what follows; and
// below it a note with what the author can do instead, where there is such
// (RenderKey.Advice), and one per write of the key, a Set or a field bound
// to it, with what the write costs on a page of verdict, whose program may
// have ui.ServerNavigation either way, "" for a component's, which may be
// of a page not shown in place; and, where a layout reads the key where its
// frame counts it (RenderKey.InLayout), that a change of what the layout
// renders from it takes the layouts too, by the server. On a page without
// the runtime nothing writes.
func printRenderKeys(w io.Writer, keys []templgen.RenderKey, verdict string) {
	cost := "by the server: one page request per change"
	switch verdict {
	case "":
		cost = "one request per change (where its page is shown in place, in a route tree or listed with ui.RegisterPages; elsewhere the address alone changes)"
	case verdictCSR:
		cost = "one request per change: for the page, or, under ui.ServerNavigation(false), for its data, which its view renders"
	case verdictBrowser:
		cost = "by its view: one data request per change"
	}
	for _, k := range keys {
		fmt.Fprintf(w, "  render key %q (at %s:%d:%d): %s (at %s:%d:%d): a link, a GET form, a history move or a write that changes it renders the page again\n",
			k.Key, k.File, k.Line, k.Col, k.Use, k.UseFile, k.UseLine, k.UseCol)
		if verdict == verdictNoRuntime {
			continue
		}
		if k.Advice != "" {
			fmt.Fprintf(w, "  note: %s\n", k.Advice)
		}
		layouts := ""
		if k.InLayout {
			layouts = layoutsToo
		}
		for _, by := range k.Writes {
			when := ""
			switch {
			case by.Typed:
				when = "; " + strings.TrimSuffix(by.Write, ")") + ", Lazy) renders on Enter or blur"
			case by.Chosen:
				when = "; it renders on change"
			}
			fmt.Fprintf(w, "  note: %s (at %s:%d:%d) writes the render key %q: the page is rendered again, %s, at most one a second%s%s\n",
				by.Write, by.File, by.Line, by.Col, k.Key, cost, layouts, when)
		}
	}
}
