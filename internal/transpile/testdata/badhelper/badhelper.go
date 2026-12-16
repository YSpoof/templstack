// Package badhelper exports what testdata/cross needs, but a body does not
// type-check: the import, which ignores bodies, succeeds; translating a call
// of F fails.
package badhelper

// F reads a name that is not declared.
func F() int { return missing }
