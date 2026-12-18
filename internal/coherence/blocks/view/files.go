package view

import (
	"testing/fstest"

	"github.com/yspoof/templstack/ui"
)

// static is a file set of this package (cases_files.templ).
var static = ui.Files("/static/", fstest.MapFS{
	"logo.png":   {Data: []byte("logo")},
	"docs/a.pdf": {Data: []byte("pdf")},
})
