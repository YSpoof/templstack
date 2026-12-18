// Package noforms has components none of whose forms build: no forms file
// is written.
package noforms

import "context"

type viewerKey struct{}

// viewer returns the name of the visitor, which the request's ctx holds.
func viewer(ctx context.Context) string {
	name, _ := ctx.Value(viewerKey{}).(string)
	return name
}
