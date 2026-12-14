package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/styles"
)

// The stylesheet files generated into the root of a route tree with
// styles/app.css, and the headers they start with.
const (
	stylesCSS       = styles.CSSFile
	stylesGo        = styles.GoFile
	stylesCSSHeader = styles.CSSHeader
	stylesGoHeader  = styles.GoHeader
)

// withStyles returns files, the generated files of the root of a route
// tree, with the stylesheet files added when the root holds styles/app.css:
// the compiler builds it now, and a failure fails the tree. The compiler is
// looked for, or downloaded, only for a tree with the entry file, and
// checked again for each build.
func (c *command) withStyles(ctx context.Context, root string, files map[string][]byte) (map[string][]byte, error) {
	if c.noStyles {
		return files, nil
	}
	entry := filepath.Join(root, styles.Entry)
	if _, err := os.Stat(entry); errors.Is(err, fs.ErrNotExist) {
		return files, nil
	} else if err != nil {
		return nil, err
	}
	// Looked for, and hashed, again for every build: a long-running
	// templstack dev trusts no earlier check of the file.
	compiler, err := styles.Tailwind(ctx, c.stderr)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.rel(entry), err)
	}
	css, err := styles.Build(ctx, compiler, root)
	if err != nil {
		if msg, ok := strings.CutPrefix(err.Error(), styles.Entry); ok {
			err = errors.New(c.rel(entry) + msg) // relative to the working directory
		}
		return nil, err
	}
	pkg, err := parser.ParseFile(token.NewFileSet(), routes.FileName, files[routes.FileName], parser.PackageClauseOnly)
	if err != nil {
		return nil, err
	}
	files = maps.Clone(files)
	files[stylesCSS] = append([]byte(stylesCSSHeader), css...)
	files[stylesGo] = []byte(stylesGoHeader + `
package ` + pkg.Name.Name + `

import (
	_ "embed"

	templstackgen "github.com/yspoof/templstack/ui/gen"
)

//go:embed ` + stylesCSS + `
var templstackStylesheet string

func init() { templstackgen.RegisterStyles(templstackStylesheet) }
`)
	return files, nil
}

// removeStaleStyles removes the stylesheet files of dir, which were not
// generated now, when each starts with its header, so a hand-written file
// of that name is never lost.
func (c *command) removeStaleStyles(dir string) {
	for name, header := range map[string]string{stylesCSS: stylesCSSHeader, stylesGo: stylesGoHeader} {
		path := filepath.Join(dir, name)
		content, err := os.ReadFile(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			c.fail(err)
		case bytes.HasPrefix(content, []byte(header)):
			if err := os.Remove(path); err != nil {
				c.fail(err)
			}
		}
	}
}
