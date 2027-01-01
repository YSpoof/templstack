package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/yspoof/templstack/internal/styles"
	"github.com/yspoof/templstack/internal/templgen"
)

// runDaisyui vendors daisyUI into the route tree around args[0] (default
// the working directory): it downloads the pinned plugin files, verifies
// them and writes them into styles/. It never edits styles/app.css; when
// the entry does not load the plugin yet, it prints the lines to add.
func runDaisyui(ctx context.Context, args []string, wd string, stdout, stderr io.Writer) int {
	dir, ok := optionalArgument(args)
	if !ok {
		fmt.Fprint(stderr, usage)
		return 2
	}
	if resolved, err := filepath.EvalSymlinks(wd); err == nil {
		wd = resolved
	}
	c := &command{wd: wd, stderr: stderr}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "templstack daisyui: "+format+"\n", a...)
		return 1
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(wd, dir) // wd without an argument
	}
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return fail("%v", err)
	}
	root := treeRoot(dir)
	if root == "" {
		return fail("%s is not in a route tree: no app.templ in it or above it", c.rel(dir))
	}
	if linkedRoot(root) {
		return fail(linkedRootFile, c.rel(filepath.Join(root, templgen.RootFile)))
	}
	entry := filepath.Join(root, styles.Entry)
	content, err := readRegular(entry) // not a named pipe, which would never end
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fail("%s not found; create it first (docs/styles.md)", c.rel(entry))
	case errors.Is(err, errIrregular):
		return fail("%s is not a regular file", c.rel(entry))
	case err != nil:
		return fail("%v", err)
	}
	// styles/ may be a link, but not one out of the tree: the files are
	// written where it leads.
	stylesDir, err := filepath.EvalSymlinks(filepath.Dir(entry))
	if err != nil {
		return fail("%v", err)
	}
	if rel, err := filepath.Rel(root, stylesDir); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fail("%s leads outside the route tree, to %s; refusing to write there", c.rel(filepath.Dir(entry)), stylesDir)
	}
	created, replaced, err := styles.Daisyui(ctx, stylesDir)
	if err != nil {
		return fail("%v", err)
	}
	names := func(list []string) string {
		var paths []string
		for _, name := range list {
			paths = append(paths, c.rel(filepath.Join(stylesDir, name)))
		}
		return strings.Join(paths, ", ")
	}
	version := styles.DaisyuiRelease.Version
	if len(created) > 0 {
		fmt.Fprintf(stdout, "templstack: wrote %s (daisyUI %s)\n", names(created), version)
	}
	if len(replaced) > 0 {
		fmt.Fprintf(stdout, "templstack: updated %s (daisyUI %s)\n", names(replaced), version)
	}
	if len(created)+len(replaced) == 0 {
		fmt.Fprintf(stdout, "templstack: %s unchanged (daisyUI %s)\n", names(styles.DaisyuiFiles), version)
	}
	if !bytes.Contains(content, []byte(`"./daisyui.mjs"`)) {
		fmt.Fprintf(stdout, "add to %s:\n%s", c.rel(entry), styles.DaisyuiPlugin)
	}
	return 0
}
