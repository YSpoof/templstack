// Package app imports a vendored package and one of its own module, for
// TestSourcesVendored.
package app

import (
	"github.com/gosimple/slug"

	"example.com/app/internal/text"
)

// Title is a slug in brackets.
var Title = text.Wrap(slug.Make("A"))
