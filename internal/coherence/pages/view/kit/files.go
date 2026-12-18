package kit

import (
	"testing/fstest"

	"github.com/yspoof/templstack/ui"
)

// Static is a file set the pages of another package name (files.templ).
var Static = ui.Files("/kitfiles/", fstest.MapFS{
	"card.png":  {Data: []byte("card")},
	"a b.css":   {Data: []byte("p{}")},
	"ü/x&y.svg": {Data: []byte("<svg/>")},
})
