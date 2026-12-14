// Package mwtest holds the fixture packages of the middleware tests of ui:
// a tree of packages whose code creates procedures and shards in the ways
// an application does. The tests register a chain for some of them, as a
// generated route handler would.
package mwtest

import "context"

// UserKey is the context key under which the tests' middleware hands on
// the signed-in user.
type UserKey struct{}

// User returns the user the middleware put in ctx, or "".
func User(ctx context.Context) string {
	u, _ := ctx.Value(UserKey{}).(string)
	return u
}
