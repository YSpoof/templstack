// Package slug stands for a vendored copy of another module: its directory
// is under the application's root, with no go.mod of its own.
package slug

// Make lowers s.
func Make(s string) string { return s }
