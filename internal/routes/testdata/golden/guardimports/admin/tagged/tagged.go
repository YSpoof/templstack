//go:build ignore

// Package tagged has one file, which a build constraint leaves out: the
// package may not exist in the build that imports the root.
package tagged

// Rows stands in for what a procedure would hold.
var Rows []string
