// Package kit holds components that blocks and a page's view of another
// package of the module call.
package kit

import (
	"context"

	"github.com/a-h/templ"
)

// Person is the author's data: a block that shows the name only must not
// put the email into the page.
type Person struct {
	Name  string
	Email string
}

type viewerKey struct{}

// viewer returns the name of the visitor, which the request's ctx holds.
func viewer(ctx context.Context) string {
	name, _ := ctx.Value(viewerKey{}).(string)
	return name
}

// GoBadge is a component written in Go.
func GoBadge() templ.Component { return templ.NopComponent }
