package kit

import (
	"testing/fstest"

	"github.com/yspoof/templstack/ui"
)

// Static is a file set another package's templates name (cases_files.templ).
var Static = ui.Files("/kitfiles/", fstest.MapFS{
	"card.png":  {Data: []byte("card")},
	"key.png":   {Data: []byte("key")},
	"a b.css":   {Data: []byte("p{}")},
	"ü/x&y.svg": {Data: []byte("<svg/>")},
})
