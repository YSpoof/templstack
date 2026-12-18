// Package kit holds a component marked //templstack:server that a block
// and a page's view of another package of the module call.
package kit

import "context"

type viewerKey struct{}

// viewer returns the name of the visitor, which the request's ctx holds.
func viewer(ctx context.Context) string {
	name, _ := ctx.Value(viewerKey{}).(string)
	return name
}
