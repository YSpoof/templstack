package fileurls

import (
	"testing/fstest"

	"github.com/yspoof/templstack/ui"
)

// static is a set of this package, type-checked only.
var static = ui.Files("/own/", fstest.MapFS{"app.css": {}, "doc.pdf": {}})
