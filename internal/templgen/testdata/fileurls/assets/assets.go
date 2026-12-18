// Package assets holds a file set that templates of other packages name.
package assets

import (
	"testing/fstest"

	"github.com/yspoof/templstack/ui"
)

// Static is type-checked only.
var Static = ui.Files("/static/", fstest.MapFS{"logo.png": {}, "card.png": {}, "app.css": {}, "row.png": {}, "key.png": {}})
