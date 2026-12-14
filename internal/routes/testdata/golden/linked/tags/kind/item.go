// Package kind is a directory parameter of a type of the links package.
package kind

import (
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked/links"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked/tags"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:param kind links.T

// Item takes a type of the links package and one of a page package.
//
//templstack:page
func Item(kind links.T, name tags.Name) templ.Component {
	return templ.Text("kind.Item " + string(kind) + " " + string(name))
}
