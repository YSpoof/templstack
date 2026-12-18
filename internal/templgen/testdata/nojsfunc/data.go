// Package nojsfunc has a csr=false page that renders a package variable of
// templ.ComponentFunc, a concrete component type, which holds a handler.
package nojsfunc

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

var banner = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error { return Clicker().Render(ctx, w) })
