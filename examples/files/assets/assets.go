// Package assets holds the application's own public files. Route packages
// cannot import the root package, so the set lives in a package of its own
// that the root and every page can import.
package assets

import (
	"embed"
	"io/fs"

	"github.com/yspoof/templstack/ui"
)

//go:embed static
var embedded embed.FS

// Static is the files of static/, which main.go mounts at /static/.
var Static = ui.Files("/static/", must(fs.Sub(embedded, "static")))

func must(fsys fs.FS, err error) fs.FS {
	if err != nil {
		panic(err)
	}
	return fsys
}
