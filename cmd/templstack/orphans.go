package main

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/yspoof/templstack/internal/templgen"
)

// orphanPage is the warning at a page of no route tree: %[1]s is the page,
// %[2]s its directory. Adding app.templ with a page of its own beside an
// index.templ would give / two pages, so the way it names is the layout or
// the new name.
const orphanPage = "page %[1]s is in no route tree: no app.templ in %[2]s or above it in its module, so no generated Handler serves it; " +
	"in the directory whose URL is /, add app.templ with the root layout (//templstack:layout), or rename the template of the page of / to app.templ; " +
	"a page the program mounts itself with ui.Page needs no //templstack:page: remove the mark"

// warnOrphans warns of the pages among dirs, sorted, that belong to no route
// tree, at the first page of each topmost directory that has one: without
// it, a tree that lacks its app.templ generates in silence, or fails with
// nothing but the undefined Handler of the program that serves it. It is no
// error: a program may serve such a page by itself, with ui.Page.
func (c *command) warnOrphans(dirs []string) {
	var told []string
	for _, dir := range dirs {
		if treeRoot(dir) != "" || slices.ContainsFunc(told, func(top string) bool { return inModuleBelow(top, dir) }) {
			continue
		}
		name, at := templgen.FirstPage(dir)
		if name == "" {
			continue
		}
		told = append(told, dir)
		c.report(templgen.ErrorList{{File: at.Filename, Line: at.Line, Column: at.Column, Msg: fmt.Sprintf(orphanPage, name, c.rel(dir))}}, "warning: ")
	}
}

// inModuleBelow reports whether dir is top or lies below it with no module
// root between them, so that an app.templ in top would be the root of both.
func inModuleBelow(top, dir string) bool {
	for d := dir; ; d = filepath.Dir(d) {
		if d == top {
			return true
		}
		if templgen.IsModuleRoot(d) || filepath.Dir(d) == d {
			return false
		}
	}
}
