// Package bad exports what an importer needs, but a body does not
// type-check: an import, which ignores bodies, succeeds; Source fails.
package bad

// F reads a name that is not declared.
func F() int { return missing }
