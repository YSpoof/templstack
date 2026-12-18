package api

import (
	"github.com/yspoof/templstack/internal/transpile/testdata/procpkg"
	"github.com/yspoof/templstack/ui"
)

// static is a file set of this package, type-checked only.
var static *ui.FileSet

// FileCases name files of sets by constant names (transpile.FileURL).
var FileCases = map[string]any{
	"fileOwn":      static.URL("logo.png"),
	"fileOther":    procpkg.Static.URL("app.css"),
	"fileConstant": static.URL("img/" + "a b.png"),
	"fileInText":   "url(" + (static.URL)("x.svg") + ")",
}
